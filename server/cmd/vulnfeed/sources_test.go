package main

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
	"github.com/d-bryan/vulnfeed/server/internal/ingest/ingesttest"
)

// listSources calls GET /v1/sources on serve's handler for cfg.
func listSources(t *testing.T, cfg config.Config) (int, []map[string]any) {
	t.Helper()
	return listSourcesLogged(t, cfg, slog.New(slog.DiscardHandler))
}

// listSourcesLogged is listSources with serve's logger given.
func listSourcesLogged(t *testing.T, cfg config.Config, logger *slog.Logger) (int, []map[string]any) {
	t.Helper()
	h, closeAll, err := newServeHandler(cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1/v1/sources", nil))
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
	}
	return rec.Code, body.Items
}

// Spec source-status, "List sources endpoint": scenario "Configured items
// listed", read by serve from the status file and the generation ingest
// wrote.
func TestServeListSources(t *testing.T) {
	dir := t.TempDir()
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b"))
	withSources(t, f)
	res, err := ingest.Run(t.Context(), f, f.Items()[:1], ingest.Options{StorageDir: dir, Logger: slog.New(slog.DiscardHandler)})
	if err != nil || res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("ingest a = %+v, %v; want 1 succeeded", res, err)
	}

	code, items := listSources(t, config.Config{Storage: config.Storage{Dir: dir}, StaleAfter: 168 * time.Hour})
	if code != http.StatusOK || len(items) != 2 {
		t.Fatalf("GET /v1/sources = %d %v", code, items)
	}
	if items[0]["feed"] != "a" || items[0]["status"] != "ok" || items[0]["upstreamVersion"] != "fake-v1" ||
		items[1]["feed"] != "b" || items[1]["status"] != "never-loaded" {
		t.Errorf("items = %v, want a ok at fake-v1, then b never-loaded", items)
	}
}

// Spec source-status, "Sources before the first ingest": scenario "Fresh
// deployment". With no status directory in storage.dir, or no storage.dir
// at all, GET /v1/sources is 200 with every item never-loaded.
func TestServeListSourcesFreshDeployment(t *testing.T) {
	withSources(t, ingesttest.NewFileFake(ingesttest.Feeds("a", "b")))
	for name, dir := range map[string]string{
		"empty storage.dir":   t.TempDir(),
		"missing storage.dir": filepath.Join(t.TempDir(), "absent"),
	} {
		t.Run(name, func(t *testing.T) {
			code, items := listSources(t, config.Config{Storage: config.Storage{Dir: dir}, StaleAfter: 168 * time.Hour})
			if code != http.StatusOK || len(items) != 2 {
				t.Fatalf("GET /v1/sources = %d %v, want 200 and two items", code, items)
			}
			for _, it := range items {
				if it["status"] != "never-loaded" {
					t.Errorf("item %v, want never-loaded", it)
				}
			}
		})
	}
}

// Spec source-status, scenario "Read refused", now a status file serve
// cannot read: 503 with no path in the body, and one ERROR line naming the
// file.
func TestServeListSourcesReadRefused(t *testing.T) {
	dir := t.TempDir()
	withSources(t, ingesttest.NewFileFake(ingesttest.Feeds("a")))
	statusDir := filepath.Join(dir, "status")
	if err := os.Mkdir(statusDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(statusDir, ingesttest.FileName+".json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	h, closeAll, err := newServeHandler(config.Config{Storage: config.Storage{Dir: dir}, StaleAfter: 168 * time.Hour},
		slog.New(slog.NewJSONHandler(&logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	defer closeAll()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1/v1/sources", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /v1/sources = %d %s, want 503", rec.Code, rec.Body)
	}
	for _, leak := range []string{dir, ingesttest.FileName + ".json"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("body names %q: %s", leak, rec.Body)
		}
	}
	if out := logs.String(); !strings.Contains(out, `"level":"ERROR"`) || !strings.Contains(out, ingesttest.FileName+".json") {
		t.Errorf("log = %q, want an ERROR line naming %s.json", out, ingesttest.FileName)
	}
}
