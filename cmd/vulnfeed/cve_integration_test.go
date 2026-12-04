//go:build integration

package main

import (
	"context"
	"encoding/json"
	"errors"
	"iter"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/cve"
)

// cveFeedNames lists the sources.cve switches.
var cveFeedNames = []string{"nvd", "vulncheck", "euvd", "cisco", "paloalto", "mitre", "fortinet", "jvn"}

// enableCveFeeds turns on only the named feeds. Upstream's NVD, MITRE and
// JVN inserts download inside the insert call, so tests that must not use
// the network enable only feeds whose steps take fixtures.
func enableCveFeeds(t *testing.T, on ...string) {
	t.Helper()
	for _, f := range cveFeedNames {
		v := "false"
		for _, o := range on {
			if o == f {
				v = "true"
			}
		}
		t.Setenv("VULNFEED_SOURCES_CVE_"+strings.ToUpper(f), v)
	}
}

// withCveSteps makes the binary's cve source load the given fixture steps.
func withCveSteps(t *testing.T, steps map[string]cve.LoadStep) {
	t.Helper()
	saved := newSources
	newSources = func(cfg config.Config) []ingest.Source {
		return []ingest.Source{cve.NewSource(cfg.Sources.CVE, cve.WithLoadSteps(steps))}
	}
	t.Cleanup(func() { newSources = saved })
}

func ciscoStep(advs ...models.Cisco) cve.LoadStep {
	return func(drv cvedb.DB) error { return drv.InsertCisco(seqOf(advs)) }
}

func paloaltoStep(advs ...models.Paloalto) cve.LoadStep {
	return func(drv cvedb.DB) error { return drv.InsertPaloalto(seqOf(advs)) }
}

func failStep(msg string) cve.LoadStep {
	return func(cvedb.DB) error { return errors.New(msg) }
}

func seqOf[T any](vs []T) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		for _, v := range vs {
			if !yield(v, nil) {
				return
			}
		}
	}
}

func ciscoAdv(cveID string) models.Cisco {
	return models.Cisco{AdvisoryID: "cisco-sa-" + cveID, CveID: cveID, Title: "Cisco " + cveID}
}

func paloaltoAdv(cveID string) models.Paloalto {
	return models.Paloalto{AdvisoryID: "PAN-SA-" + cveID, CveID: cveID, Title: "PAN " + cveID}
}

// serveCve calls a CVE endpoint on serve's handler for the configuration
// in the environment, as the read-only serve role.
func serveCve(t *testing.T, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	req := httptest.NewRequestWithContext(t.Context(), method, "http://127.0.0.1"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// cveStatus returns each cve feed's state from GET /v1/sources.
func cveStatus(t *testing.T) map[string]map[string]any {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	code, items := listSources(t, cfg)
	if code != http.StatusOK {
		t.Fatalf("/v1/sources status = %d", code)
	}
	out := map[string]map[string]any{}
	for _, it := range items {
		if it["source"] == "cve" {
			out[it["feed"].(string)] = it
		}
	}
	return out
}

// serveDB starts and prepares PostgreSQL and points both roles at it.
func serveDB(t *testing.T) {
	t.Helper()
	pg, _ := preparedDB(t)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", pg.IngestDSN)
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", pg.ServeDSN)
}

// Spec cve-source, "A CVE feed load replaces that feed's data": scenario
// "Unreachable feed" (TEST-011, CVE case).
func TestIngestCveFeedFailsExit3(t *testing.T) {
	serveDB(t)
	enableCveFeeds(t, "cisco", "paloalto")

	withCveSteps(t, map[string]cve.LoadStep{
		"cisco":    ciscoStep(ciscoAdv("CVE-2024-0001")),
		"paloalto": paloaltoStep(paloaltoAdv("CVE-2024-0002")),
	})
	if code, _, stderr := runCLI(t, "ingest", "cve"); code != 0 {
		t.Fatalf("first run: exit %d; stderr:\n%s", code, stderr)
	}

	withCveSteps(t, map[string]cve.LoadStep{
		"cisco":    failStep("download cisco: connection refused"),
		"paloalto": paloaltoStep(paloaltoAdv("CVE-2024-0003")),
	})
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 3 {
		t.Fatalf("second run: exit %d, want 3; stderr:\n%s", code, stderr)
	}

	if rec := serveCve(t, http.MethodGet, "/v1/cves/CVE-2024-0001", ""); rec.Code != http.StatusOK {
		t.Errorf("cisco CVE after the failed reload: status %d, want 200 (rows kept)", rec.Code)
	}
	if rec := serveCve(t, http.MethodGet, "/v1/cves/CVE-2024-0003", ""); rec.Code != http.StatusOK {
		t.Errorf("reloaded paloalto CVE: status %d, want 200", rec.Code)
	}
	st := cveStatus(t)
	if st["cisco"]["status"] != "unavailable" || !strings.Contains(st["cisco"]["lastError"].(string), "connection refused") {
		t.Errorf("cisco status = %v, want unavailable with the error", st["cisco"])
	}
	if st["paloalto"]["status"] != "ok" {
		t.Errorf("paloalto status = %v, want ok", st["paloalto"])
	}
}

// Spec cve-source, "Disabled CVE feeds look empty": scenarios "Disabled
// feed with old rows" and "Only in a disabled feed" (TEST-014). Palo Alto
// stands in for the spec's NVD, whose insert downloads by itself.
func TestServeCveDisabledFeedWithOldRows(t *testing.T) {
	serveDB(t)
	enableCveFeeds(t, "cisco", "paloalto")
	withCveSteps(t, map[string]cve.LoadStep{
		"cisco":    ciscoStep(ciscoAdv("CVE-2024-0001"), ciscoAdv("CVE-2024-0009")),
		"paloalto": paloaltoStep(paloaltoAdv("CVE-2024-0001")),
	})
	if code, _, stderr := runCLI(t, "ingest", "cve"); code != 0 {
		t.Fatalf("ingest: exit %d; stderr:\n%s", code, stderr)
	}

	enableCveFeeds(t, "paloalto") // cisco now disabled; its rows remain
	rec := serveCve(t, http.MethodGet, "/v1/cves/CVE-2024-0001", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var d struct {
		Cisco    []any `json:"cisco"`
		Paloalto []any `json:"paloalto"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if len(d.Cisco) != 0 || len(d.Paloalto) != 1 {
		t.Errorf("cisco %d, paloalto %d records; want 0 and 1", len(d.Cisco), len(d.Paloalto))
	}
	if rec := serveCve(t, http.MethodGet, "/v1/cves/CVE-2024-0009", ""); rec.Code != http.StatusNotFound {
		t.Errorf("cisco-only CVE with cisco disabled: status %d, want 404", rec.Code)
	}
	rec = serveCve(t, http.MethodPost, "/v1/cves/batch", `{"cveIds":["CVE-2024-0009","CVE-2024-0001"]}`)
	var b struct {
		Cves []struct {
			CveID string `json:"cveId"`
		} `json:"cves"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil || len(b.Cves) != 1 || b.Cves[0].CveID != "CVE-2024-0001" {
		t.Errorf("batch = %s (%v); want only CVE-2024-0001", rec.Body, err)
	}
}

// Spec cve-source, "CVE endpoints before the first load": scenario "Never
// loaded".
func TestServeCveNeverLoaded(t *testing.T) {
	serveDB(t)
	enableCveFeeds(t, "cisco", "paloalto")
	if rec := serveCve(t, http.MethodGet, "/v1/cves/CVE-2024-3400", ""); rec.Code != http.StatusNotFound {
		t.Errorf("getCve: status %d, want 404; body %s", rec.Code, rec.Body)
	}
	rec := serveCve(t, http.MethodPost, "/v1/cves/batch", `{"cveIds":["CVE-2024-3400"]}`)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "CVE-2024-3400") {
		t.Errorf("batch: status %d, body %s; want 200 with no CVEs", rec.Code, rec.Body)
	}
	st := cveStatus(t)
	for _, f := range []string{"cisco", "paloalto"} {
		if st[f]["status"] != "never-loaded" {
			t.Errorf("%s status = %v, want never-loaded", f, st[f]["status"])
		}
	}
}

// Spec ingest-runs, "One run per source at a time" re-run with cve
// (TEST-016): a second ingest cve while the first holds the lock loads
// nothing and exits 1.
func TestIngestCveBusyExit1(t *testing.T) {
	serveDB(t)
	enableCveFeeds(t, "cisco")
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}

	started, release := make(chan struct{}), make(chan struct{})
	holder := cve.NewSource(cfg.Sources.CVE, cve.WithLoadSteps(map[string]cve.LoadStep{
		"cisco": func(drv cvedb.DB) error {
			close(started)
			<-release
			return drv.InsertCisco(seqOf([]models.Cisco{ciscoAdv("CVE-2024-0001")}))
		},
	}))
	done := make(chan struct{})
	go func() {
		defer close(done)
		items, _ := ingest.Select(holder, ingest.Selection{})
		_ = ingest.SetUpstreamSettings("")
		_, _ = ingest.Run(context.Background(), holder, items,
			ingest.Options{IngestDSN: cfg.Database.IngestDSN, StorageDir: cfg.Storage.Dir, Logger: slog.New(slog.DiscardHandler)})
	}()
	defer func() { close(release); <-done }()
	select {
	case <-started:
	case <-time.After(60 * time.Second):
		t.Fatal("holder never started")
	}

	loaded := false
	withCveSteps(t, map[string]cve.LoadStep{"cisco": func(cvedb.DB) error { loaded = true; return nil }})
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 1 || !strings.Contains(stderr, "already being ingested") {
		t.Fatalf("exit %d, want 1 saying cve is busy; stderr:\n%s", code, stderr)
	}
	if loaded {
		t.Error("the busy run loaded a feed")
	}
}
