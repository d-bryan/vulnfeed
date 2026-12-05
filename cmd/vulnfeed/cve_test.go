package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/cve"
	"github.com/d-bryan/vulnfeed/internal/status"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// cveFeedNames lists the sources.cve switches.
var cveFeedNames = []string{"nvd", "vulncheck", "euvd", "cisco", "paloalto", "mitre", "fortinet", "jvn"}

// enableCveFeeds turns on only the named feeds, so a run never reaches the
// network through a feed whose step the test did not replace.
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

// cveStorage points storage.dir at a new empty directory and the ingest DSN
// at a database that does not answer: `ingest cve` loads into storage.dir
// and must never need PostgreSQL. It returns storage.dir.
func cveStorage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("VULNFEED_STORAGE_DIR", dir)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	return dir
}

// withCveSteps makes the binary know only the cve source, fetching through
// the given steps.
func withCveSteps(t *testing.T, steps map[string]cve.FetchStep) {
	t.Helper()
	saved := newSources
	newSources = func(cfg config.Config) []ingest.Source {
		return []ingest.Source{cve.NewSource(cfg.Sources.CVE, cve.WithFetchSteps(steps))}
	}
	t.Cleanup(func() { newSources = saved })
}

// cveStep is a fetch step that emits each record, without source. The
// records are values, so each call emits its own copies of their fields
// (the cmd fixtures hold no slices).
func cveStep(recs ...any) cve.FetchStep {
	return func(_ context.Context, emit cve.Emit) error {
		for _, r := range recs {
			if err := emit(r, nil); err != nil {
				return err
			}
		}
		return nil
	}
}

func failCveStep(msg string) cve.FetchStep {
	return func(context.Context, cve.Emit) error { return errors.New(msg) }
}

func paloaltoAdv(cveID string) models.Paloalto {
	return models.Paloalto{AdvisoryID: "PAN-SA-" + cveID, CveID: cveID, Title: "PAN " + cveID}
}

// cveFileStatus returns each cve entry of GET /v1/sources by feed, as serve
// derives it from the status files and the published generations in
// storage.dir; the PostgreSQL half of the list is left empty.
func cveFileStatus(t *testing.T) map[string]status.SourceStatus {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	e := statusEndpoint(cfg, nil, nil)
	e.List = mergedStatus(cfg.Storage.Dir, func(context.Context) ([]status.Record, error) { return nil, nil })
	a, err := api.New(status.Register(e))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/sources", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/sources = %d %s", rec.Code, rec.Body)
	}
	var body status.SourceList
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	out := map[string]status.SourceStatus{}
	for _, it := range body.Items {
		if it.Source == cve.Name {
			out[it.Feed] = it
		}
	}
	return out
}

// cveGeneration is the meta of feed's published generation, or the zero
// Meta when nothing is published.
func cveGeneration(t *testing.T, dir, feed string) store.Meta {
	t.Helper()
	m, err := store.Current(t.Context(), dir, cve.Name, feed)
	if errors.Is(err, store.ErrNotPublished) {
		return store.Meta{}
	}
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Spec cve-source, "A CVE feed load replaces that feed's data": scenario
// "Unreachable feed" (TEST-011, CVE case). A run where cisco fails exits 3,
// publishes paloalto and flags cisco unavailable with nothing published,
// all without PostgreSQL.
func TestIngestCveFeedFailsExit3(t *testing.T) {
	dir := cveStorage(t)
	enableCveFeeds(t, "cisco", "paloalto")
	withCveSteps(t, map[string]cve.FetchStep{
		"cisco":    failCveStep("download cisco: connection refused"),
		"paloalto": cveStep(paloaltoAdv("CVE-2024-0002"), paloaltoAdv("CVE-2024-0003")),
	})
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 3 {
		t.Fatalf("exit %d, want 3; stderr:\n%s", code, stderr)
	}
	if strings.Contains(stderr, "preparing database") {
		t.Errorf("ingest cve prepared the database:\n%s", stderr)
	}

	if m := cveGeneration(t, dir, "paloalto"); m.Records != 2 || m.Module != cve.Name {
		t.Errorf("paloalto published %+v, want 2 cve records", m)
	}
	if m := cveGeneration(t, dir, "cisco"); m != (store.Meta{}) {
		t.Errorf("cisco published %+v, want nothing", m)
	}
	st := cveFileStatus(t)
	if s := st["paloalto"]; s.Status != status.OK || s.UpstreamVersion != "v0.16.2" {
		t.Errorf("paloalto status = %+v, want ok with upstreamVersion v0.16.2", s)
	}
	if s := st["cisco"]; s.Status != status.Unavailable || !strings.Contains(s.LastError, "connection refused") {
		t.Errorf("cisco status = %+v, want unavailable with the error", s)
	}
}

// Spec ingest-runs, "One run per source at a time" re-run with cve
// (TEST-016): while another holder has cve's lock in storage.dir, ingest
// cve loads nothing and exits 1.
func TestIngestCveBusyExit1(t *testing.T) {
	dir := cveStorage(t)
	enableCveFeeds(t, "cisco")
	holder, ok, err := store.TryLock(dir, cve.Name)
	if err != nil || !ok {
		t.Fatalf("TryLock = %v, %v", ok, err)
	}
	t.Cleanup(func() { _ = holder.Unlock() })

	loaded := false
	withCveSteps(t, map[string]cve.FetchStep{"cisco": func(context.Context, cve.Emit) error { loaded = true; return nil }})
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 1 || !strings.Contains(stderr, "already being ingested") {
		t.Fatalf("exit %d, want 1 saying cve is busy; stderr:\n%s", code, stderr)
	}
	if loaded {
		t.Error("the busy run loaded a feed")
	}
	if m := cveGeneration(t, dir, "cisco"); m != (store.Meta{}) {
		t.Errorf("cisco published %+v on a busy run", m)
	}
}

// `ingest cve` is a file source run: with the ingest DSN unreachable, one
// feed loads, publishes and exits 0.
func TestIngestCveNeedsNoDatabase(t *testing.T) {
	dir := cveStorage(t)
	withCveSteps(t, map[string]cve.FetchStep{"paloalto": cveStep(paloaltoAdv("CVE-2024-0002"))})
	code, _, stderr := runCLI(t, "ingest", "cve", "--feed", "paloalto")
	if code != 0 || strings.Contains(stderr, "preparing database") {
		t.Fatalf("exit %d, want 0 without preparing the database; stderr:\n%s", code, stderr)
	}
	if m := cveGeneration(t, dir, "paloalto"); m.Records != 1 || m.Module != cve.Name {
		t.Errorf("paloalto published %+v, want 1 cve record", m)
	}
	if m := cveGeneration(t, dir, "cisco"); m != (store.Meta{}) {
		t.Errorf("cisco published %+v on a paloalto-only run", m)
	}
}
