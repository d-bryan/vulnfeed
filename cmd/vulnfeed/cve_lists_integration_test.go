//go:build integration

package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// cveListPaths are a request to each CVE list operation.
var cveListPaths = []string{
	"/v1/cves/ids",
	"/v1/cves/ids?cpe=" + url.QueryEscape("cpe:/a:paloaltonetworks:pan-os"),
	"/v1/cves/by-cpe?cpe=" + url.QueryEscape("cpe:/a:paloaltonetworks:pan-os"),
	"/v1/cves/advisories/cisco",
}

// Spec cve-source, "CVE endpoints before the first load": scenario "Never
// loaded, paged".
func TestServeCveListsNeverLoaded(t *testing.T) {
	serveDB(t)
	enableCveFeeds(t, "nvd", "cisco")
	for _, path := range cveListPaths {
		rec := serveCve(t, http.MethodGet, path, "")
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status %d, body %s; want 200", path, rec.Code, rec.Body)
			continue
		}
		var page struct {
			Items      []json.RawMessage `json:"items"`
			NextCursor *string           `json:"nextCursor"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil || len(page.Items) != 0 || page.NextCursor != nil {
			t.Errorf("%s: body %s; want no items and no nextCursor", path, rec.Body)
		}
	}
}

// Spec cve-source, "CVE endpoints need the database": scenario "Database
// down, paged". One serve handler, as in serve; its body names no host,
// role or password. ("Database back" is shown at unit level by
// TestOpenRetries and TestListsErrorsNotCached: a restarted test container
// comes back on another port.)
func TestServeCveListsDatabaseDown(t *testing.T) {
	pg, _ := preparedDB(t)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", pg.IngestDSN)
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", pg.ServeDSN)
	enableCveFeeds(t, "nvd", "cisco")
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()

	if err := pg.Container.Stop(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(pg.ServeDSN)
	if err != nil {
		t.Fatal(err)
	}
	secrets := []string{u.Hostname(), u.Port(), dbtest.ServeRole}
	if pw, ok := u.User.Password(); ok {
		secrets = append(secrets, pw)
	}
	for _, path := range cveListPaths {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1"+path, nil)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusServiceUnavailable || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
			t.Errorf("%s: status %d, body %s; want 503 problem+json", path, rec.Code, rec.Body)
		}
		for _, s := range secrets {
			if s != "" && strings.Contains(rec.Body.String(), s) {
				t.Errorf("%s: body names %q: %s", path, s, rec.Body)
			}
		}
	}
}
