package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/cpe"
	"github.com/d-bryan/vulnfeed/internal/status"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// cpeStorage points storage.dir at a new empty directory and the ingest DSN
// at a database that does not answer: `ingest cpe` loads into storage.dir
// and must never need PostgreSQL. It returns storage.dir.
func cpeStorage(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("VULNFEED_STORAGE_DIR", dir)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	return dir
}

// withCpeSteps makes the binary know only the cpe source, fetching through
// the given steps.
func withCpeSteps(t *testing.T, steps map[string]cpe.FetchStep) {
	t.Helper()
	saved := newSources
	newSources = func(cfg config.Config) []ingest.Source {
		return []ingest.Source{cpe.NewSource(cfg.Sources.CPE, cpe.WithFetchSteps(steps))}
	}
	t.Cleanup(func() { newSources = saved })
}

// cpeRow is one fixture CPE: its title, its CPE 2.3 string (2.2 URI for
// jvn) and whether it is deprecated.
type cpeRow struct {
	title, cpe string
	deprecated bool
}

// cpeStep is a fetch step returning rows, one CPE per FetchedCPE, as the real
// fetchers return them. Each call builds new lists, because a load zeroes
// the entries it has read (phase 3 ruling F1).
func cpeStep(rows ...cpeRow) cpe.FetchStep {
	return func() (models.FetchedCPEs, error) {
		var cpes models.FetchedCPEs
		for _, r := range rows {
			f := models.FetchedCPE{Title: r.title, CPEs: []string{r.cpe}}
			if r.deprecated {
				cpes.Deprecated = append(cpes.Deprecated, f)
			} else {
				cpes.CPEs = append(cpes.CPEs, f)
			}
		}
		return cpes, nil
	}
}

func failCpeStep(msg string) cpe.FetchStep {
	return func() (models.FetchedCPEs, error) { return models.FetchedCPEs{}, errors.New(msg) }
}

const (
	kernelFS = "cpe:2.3:o:linux:linux_kernel:6.1:*:*:*:*:*:*:*"
	goFS     = "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*"
	goFS2    = "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"
)

// The CPE fixtures: nvd and vuls share golang/go, nvd marks go 1.4
// deprecated where vuls lists it current, and vulsio/only_tool is in vuls
// alone.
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

// cpeFileStatus returns each cpe entry of GET /v1/sources by feed, as serve
// derives it from the status files and the published generations in
// storage.dir; the PostgreSQL half of the list is left empty.
func cpeFileStatus(t *testing.T) map[string]status.SourceStatus {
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
		if it.Source == cpe.Name {
			out[it.Feed] = it
		}
	}
	return out
}

// cpeGeneration is the meta of feed's published generation, or the zero
// Meta when nothing is published.
func cpeGeneration(t *testing.T, dir, feed string) store.Meta {
	t.Helper()
	m, err := store.Current(t.Context(), dir, cpe.Name, feed)
	if errors.Is(err, store.ErrNotPublished) {
		return store.Meta{}
	}
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Spec cpe-source, "A CPE feed load replaces that feed's data": scenario
// "Unreachable feed" (TEST-011, CPE case); "CPE loads record the upstream
// version": scenario "Version recorded". A run where vuls fails exits 3,
// publishes nvd and flags vuls unavailable with nothing published, all
// without PostgreSQL.
func TestIngestCpeFeedFailsExit3(t *testing.T) {
	dir := cpeStorage(t)
	withCpeSteps(t, map[string]cpe.FetchStep{
		"nvd":  cpeStep(cpeNvdFixture...),
		"vuls": failCpeStep("download vuls: connection refused"),
	})
	code, _, stderr := runCLI(t, "ingest", "cpe")
	if code != 3 {
		t.Fatalf("exit %d, want 3; stderr:\n%s", code, stderr)
	}
	if strings.Contains(stderr, "preparing database") {
		t.Errorf("ingest cpe prepared the database:\n%s", stderr)
	}

	if m := cpeGeneration(t, dir, "nvd"); m.Records != int64(len(cpeNvdFixture)) {
		t.Errorf("nvd published %+v, want %d records", m, len(cpeNvdFixture))
	}
	if m := cpeGeneration(t, dir, "vuls"); m != (store.Meta{}) {
		t.Errorf("vuls published %+v, want nothing", m)
	}
	st := cpeFileStatus(t)
	if s := st["nvd"]; s.Status != status.OK || s.UpstreamVersion != "v0.10.0" {
		t.Errorf("nvd status = %+v, want ok with upstreamVersion v0.10.0", s)
	}
	if s := st["vuls"]; s.Status != status.Unavailable || !strings.Contains(s.LastError, "connection refused") {
		t.Errorf("vuls status = %+v, want unavailable with the error", s)
	}
}

// `ingest cpe` is a file source run: with the ingest DSN unreachable, one
// feed loads, publishes and exits 0.
func TestIngestCpeNeedsNoDatabase(t *testing.T) {
	dir := cpeStorage(t)
	withCpeSteps(t, map[string]cpe.FetchStep{"vuls": cpeStep(cpeVulsFixture...)})
	code, _, stderr := runCLI(t, "ingest", "cpe", "--feed", "vuls")
	if code != 0 || strings.Contains(stderr, "preparing database") {
		t.Fatalf("exit %d, want 0 without preparing the database; stderr:\n%s", code, stderr)
	}
	if m := cpeGeneration(t, dir, "vuls"); m.Records != int64(len(cpeVulsFixture)) || m.Module != cpe.Name {
		t.Errorf("vuls published %+v, want %d cpe records", m, len(cpeVulsFixture))
	}
	if m := cpeGeneration(t, dir, "nvd"); m != (store.Meta{}) {
		t.Errorf("nvd published %+v on a vuls-only run", m)
	}
}
