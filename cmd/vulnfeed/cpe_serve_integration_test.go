//go:build integration

package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/source/cpe"
)

// The CPE fixtures of the serve tests: nvd and vuls share golang/go, nvd
// marks go 1.4 deprecated where vuls lists it current, and vulsio/only_tool
// is in vuls alone.
var (
	cpeNvdFixture = []cpeRow{
		{title: "Linux Kernel 6.1", cpe: kernelFS},
		{title: "Linux Kernel 6.2", cpe: "cpe:2.3:o:linux:linux_kernel:6.2:*:*:*:*:*:*:*"},
		{title: "Go 1.4", cpe: goFS2, deprecated: true},
	}
	cpeVulsFixture = []cpeRow{
		{title: "Go Programming Language amd64 go1.3rc1", cpe: goFS},
		{title: "Go 1.4", cpe: goFS2},
		{title: "Vuls Only Tool", cpe: "cpe:2.3:a:vulsio:only_tool:1.0:*:*:*:*:*:*:*"},
	}
)

// loadCpeFixtures ingests the nvd and vuls fixtures through the CLI.
func loadCpeFixtures(t *testing.T) {
	t.Helper()
	withCpeSteps(t, map[string]cpe.LoadStep{
		"nvd":  cpeStep(models.NVD, cpeNvdFixture...),
		"vuls": cpeStep(models.Vuls, cpeVulsFixture...),
	})
	if code, _, stderr := runCLI(t, "ingest", "cpe"); code != 0 {
		t.Fatalf("ingest cpe: exit %d; stderr:\n%s", code, stderr)
	}
}

// cpeHandler builds serve's handler for the configuration in the
// environment, as the read-only serve role.
func cpeHandler(t *testing.T) http.Handler {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeDB)
	return h
}

func getJSON[T any](t *testing.T, h http.Handler, path string) T {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1"+path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d, body %s", path, rec.Code, rec.Body)
	}
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("GET %s: decode %s: %v", path, rec.Body, err)
	}
	return v
}

// walk follows nextCursor from the first page of path at limit (0 for the
// default) and returns every item.
func walk[T any](t *testing.T, h http.Handler, path string, limit int) []T {
	t.Helper()
	var all []T
	cursor := ""
	for range 1000 {
		q := url.Values{}
		if limit > 0 {
			q.Set("limit", strconv.Itoa(limit))
		}
		if cursor != "" {
			q.Set("cursor", cursor)
		}
		p := getJSON[api.Page[T]](t, h, path+"?"+q.Encode())
		all = append(all, p.Items...)
		if p.NextCursor == "" {
			return all
		}
		cursor = p.NextCursor
	}
	t.Fatalf("walk of %s did not end", path)
	return nil
}

func pairNames(pairs []cpe.CpeVendorProduct) []string {
	out := make([]string, len(pairs))
	for i, p := range pairs {
		out[i] = p.Vendor + "/" + p.Product
	}
	return out
}

// Spec cpe-source: the three operations end to end, as the spec's examples
// give them; "CPE lists page with cursors": scenario "Cursor walk"
// (TEST-012).
func TestServeCpeOperations(t *testing.T) {
	serveDB(t)
	loadCpeFixtures(t)
	h := cpeHandler(t)

	wantPairs := []string{"golang/go", "linux/linux_kernel", "vulsio/only_tool"}
	for _, limit := range []int{1, 0} {
		if got := pairNames(walk[cpe.CpeVendorProduct](t, h, "/v1/cpes/vendor-products", limit)); !slices.Equal(got, wantPairs) {
			t.Errorf("pair walk at limit %d = %v, want %v", limit, got, wantPairs)
		}
	}

	wantEntries := []cpe.CpeEntry{
		{URI: "cpe:/a:golang:go:1.3:rc1:~~~~amd64~", FormattedString: goFS},
		{URI: "cpe:/a:golang:go:1.4", FormattedString: goFS2},
		{URI: "cpe:/a:golang:go:1.4", FormattedString: goFS2, Deprecated: true},
	}
	for _, limit := range []int{1, 0} {
		if got := walk[cpe.CpeEntry](t, h, "/v1/cpes/golang/go", limit); !slices.Equal(got, wantEntries) {
			t.Errorf("golang/go walk at limit %d = %+v, want %+v", limit, got, wantEntries)
		}
	}
	if got := walk[cpe.CpeEntry](t, h, "/v1/cpes/linux/linux%25", 0); len(got) != 0 {
		t.Errorf("linux/linux%% = %+v, want no items (wildcards literal)", got)
	}

	res := getJSON[cpe.CpeSearchResult](t, h, "/v1/cpes/search?title=Go%20Programming%20Language%20amd64%20go1.3rc1&limit=1")
	if len(res.Matches) != 1 || res.Matches[0].Title != "Go Programming Language amd64 go1.3rc1" ||
		res.Matches[0].Score != 1 || res.Matches[0].FormattedString != goFS || !strings.HasPrefix(res.Matches[0].URI, "cpe:/a:golang:go") {
		t.Errorf("exact search = %+v, want that title with score 1 and its CPE", res.Matches)
	}
	res = getJSON[cpe.CpeSearchResult](t, h, "/v1/cpes/search?title=go&limit=3")
	if len(res.Matches) > 3 {
		t.Errorf("limit=3 gave %d matches", len(res.Matches))
	}
	res = getJSON[cpe.CpeSearchResult](t, h, "/v1/cpes/search?title=Go%201.4&limit=2")
	if len(res.Matches) != 2 || res.Matches[0].Title != "Go 1.4" || res.Matches[0].Deprecated || !res.Matches[1].Deprecated {
		t.Errorf("Go 1.4 search = %+v, want its current then its deprecated CPE", res.Matches)
	}
}

// Spec cpe-source, "Disabled CPE feeds look empty": scenario "Disabled feed
// with old rows" (TEST-014).
func TestServeCpeDisabledFeedWithOldRows(t *testing.T) {
	serveDB(t)
	loadCpeFixtures(t)
	t.Setenv("VULNFEED_SOURCES_CPE_VULS", "false") // vuls's rows remain
	h := cpeHandler(t)

	if got := pairNames(walk[cpe.CpeVendorProduct](t, h, "/v1/cpes/vendor-products", 0)); slices.Contains(got, "vulsio/only_tool") {
		t.Errorf("pairs = %v, want none from vuls", got)
	}
	want := []cpe.CpeEntry{{URI: "cpe:/a:golang:go:1.4", FormattedString: goFS2, Deprecated: true}}
	if got := walk[cpe.CpeEntry](t, h, "/v1/cpes/golang/go", 0); !slices.Equal(got, want) {
		t.Errorf("golang/go = %+v, want only nvd's %+v", got, want)
	}
	for _, title := range []string{"Vuls%20Only%20Tool", "Go%20Programming%20Language%20amd64%20go1.3rc1"} {
		for _, m := range getJSON[cpe.CpeSearchResult](t, h, "/v1/cpes/search?title="+title).Matches {
			if m.Title == "Vuls Only Tool" || m.Title == "Go Programming Language amd64 go1.3rc1" || (m.Title == "Go 1.4" && !m.Deprecated) {
				t.Errorf("search %s matched %+v, which only vuls has", title, m)
			}
		}
	}
}

// Spec cpe-source, "Disabled CPE feeds look empty": scenario "All feeds
// disabled".
func TestServeCpeAllFeedsDisabled(t *testing.T) {
	serveDB(t)
	loadCpeFixtures(t)
	for _, f := range []string{"NVD", "VULS", "JVN"} {
		t.Setenv("VULNFEED_SOURCES_CPE_"+f, "false")
	}
	h := cpeHandler(t)
	if got := walk[cpe.CpeVendorProduct](t, h, "/v1/cpes/vendor-products", 0); len(got) != 0 {
		t.Errorf("pairs = %v, want none", got)
	}
	if got := walk[cpe.CpeEntry](t, h, "/v1/cpes/golang/go", 0); len(got) != 0 {
		t.Errorf("golang/go = %v, want none", got)
	}
	if got := getJSON[cpe.CpeSearchResult](t, h, "/v1/cpes/search?title=Go%201.4"); len(got.Matches) != 0 {
		t.Errorf("search = %v, want no matches", got)
	}
}

// Spec cpe-source, "CPE operations before the first load": scenario "Never
// loaded".
func TestServeCpeNeverLoaded(t *testing.T) {
	serveDB(t)
	h := cpeHandler(t)
	if got := walk[cpe.CpeVendorProduct](t, h, "/v1/cpes/vendor-products", 0); len(got) != 0 {
		t.Errorf("pairs = %v, want none", got)
	}
	if got := walk[cpe.CpeEntry](t, h, "/v1/cpes/golang/go", 0); len(got) != 0 {
		t.Errorf("golang/go = %v, want none", got)
	}
	if got := getJSON[cpe.CpeSearchResult](t, h, "/v1/cpes/search?title=go"); len(got.Matches) != 0 {
		t.Errorf("search = %v, want no matches", got)
	}
	st := cpeStatus(t)
	for _, f := range []string{"nvd", "vuls"} {
		if st[f]["status"] != "never-loaded" {
			t.Errorf("cpe/%s status = %v, want never-loaded", f, st[f]["status"])
		}
	}
	if st["jvn"]["status"] != "disabled" {
		t.Errorf("cpe/jvn status = %v, want disabled", st["jvn"]["status"])
	}
}

// cpePaths calls every CPE operation.
var cpePaths = []string{"/v1/cpes/vendor-products", "/v1/cpes/golang/go", "/v1/cpes/search?title=go"}

// Spec cpe-source, "CPE operations need the database": scenario "Database
// down". One serve handler, as in serve, with PostgreSQL stopped either
// before the first request (the driver's open fails) or after a load and a
// first answer (the open driver and pool fail their reads). Each operation
// answers 503 problem+json naming no host, port, role or password.
// ("Database back" is shown at unit level by TestOpenRetries and
// TestListsErrorsNotCached: a restarted test container comes back on
// another port.)
func TestServeCpeDatabaseDown(t *testing.T) {
	for _, tc := range []struct {
		name   string
		loaded bool
	}{
		{"before the first request", false},
		{"after a load and a first answer", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pg, _ := preparedDB(t)
			t.Setenv("VULNFEED_DATABASE_INGEST_DSN", pg.IngestDSN)
			t.Setenv("VULNFEED_DATABASE_SERVE_DSN", pg.ServeDSN)
			if tc.loaded {
				loadCpeFixtures(t)
			}
			h := cpeHandler(t)
			if tc.loaded {
				for _, path := range cpePaths {
					getJSON[json.RawMessage](t, h, path) // opens the driver and the pool, builds the caches
				}
			}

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
			for _, path := range cpePaths {
				rec := httptest.NewRecorder()
				h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1"+path, nil))
				if rec.Code != http.StatusServiceUnavailable || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
					t.Errorf("%s: status %d, body %s; want 503 problem+json", path, rec.Code, rec.Body)
				}
				for _, s := range secrets {
					if s != "" && strings.Contains(rec.Body.String(), s) {
						t.Errorf("%s: body names %q: %s", path, s, rec.Body)
					}
				}
			}
		})
	}
}

// Spec cpe-source, "CPE lists page with cursors": scenario "New pair after
// a load". The same serve handler shows a pair a later ingest added.
func TestServeCpeFollowsLoad(t *testing.T) {
	serveDB(t)
	loadCpeFixtures(t)
	h := cpeHandler(t)
	if got := pairNames(walk[cpe.CpeVendorProduct](t, h, "/v1/cpes/vendor-products", 0)); slices.Contains(got, "acme/gadget") {
		t.Fatalf("pairs before the reload = %v", got)
	}

	withCpeSteps(t, map[string]cpe.LoadStep{
		"vuls": cpeStep(models.Vuls, append(slices.Clone(cpeVulsFixture),
			cpeRow{title: "Acme Gadget 2.0", cpe: "cpe:2.3:a:acme:gadget:2.0:*:*:*:*:*:*:*"})...),
	})
	if code, _, stderr := runCLI(t, "ingest", "cpe", "--feed", "vuls"); code != 0 {
		t.Fatalf("reload: exit %d; stderr:\n%s", code, stderr)
	}
	if got := pairNames(walk[cpe.CpeVendorProduct](t, h, "/v1/cpes/vendor-products", 0)); !slices.Contains(got, "acme/gadget") {
		t.Errorf("pairs after the reload = %v, want acme/gadget", got)
	}
	if got := getJSON[cpe.CpeSearchResult](t, h, "/v1/cpes/search?title=Acme%20Gadget%202.0&limit=1"); len(got.Matches) != 1 || got.Matches[0].Score != 1 {
		t.Errorf("search after the reload = %+v, want the new title", got)
	}
}
