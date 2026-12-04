package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/ingest/ingesttest"
	"github.com/d-bryan/vulnfeed/internal/status"
)

// A source whose data lives in storage.dir gets a Published check on every
// item, so a status record without published data reads unavailable with the
// moved-source message. A source on PostgreSQL gets none.
func TestStatusEndpointPublishedWiring(t *testing.T) {
	file := ingesttest.NewFileFake([]ingest.Item{{Feed: "main", Enabled: true}})
	withSources(t, ingesttest.New("fakedb", []ingest.Item{{Feed: "a", Enabled: true}}), file)
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Storage.Dir = t.TempDir()
	e := statusEndpoint(cfg, nil, nil)
	if len(e.Items) != 2 {
		t.Fatalf("items = %+v, want 2", e.Items)
	}
	if e.Items[0].Published != nil {
		t.Error("a DBSource item has a Published check")
	}
	if e.Items[1].Published == nil {
		t.Fatal("a FileSource item has no Published check")
	}
	if ok, err := e.Items[1].Published(); err != nil || ok {
		t.Errorf("Published before any publish = %v, %v; want false, nil", ok, err)
	}

	// ingest recorded a success in status/, but nothing is published. The
	// database half of the list is left empty: no pool is needed here.
	files := status.Files{Dir: filepath.Join(cfg.Storage.Dir, "status")}
	if err := files.RecordSuccess(status.Key{Source: ingesttest.FileName, Feed: "main"}, time.Now().UTC(), "v"); err != nil {
		t.Fatal(err)
	}
	e.List = mergedStatus(cfg.Storage.Dir, func(context.Context) ([]status.Record, error) { return nil, nil })
	a, err := api.New(status.Register(e))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/sources", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /v1/sources = %d %s, want 200", rec.Code, rec.Body)
	}
	var body struct {
		Items []struct {
			Source    string `json:"source"`
			Status    string `json:"status"`
			LastError string `json:"lastError"`
		} `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for _, it := range body.Items {
		if it.Source != ingesttest.FileName {
			continue
		}
		want := "the data now lives in storage.dir; run vulnfeed ingest " + ingesttest.FileName
		if it.Status != "unavailable" || it.LastError != want {
			t.Errorf("unpublished item = %+v, want unavailable with the moved-source message", it)
		}
		return
	}
	t.Errorf("no %s item in %s", ingesttest.FileName, rec.Body)
}

// Spec cve-source, "CVE feeds": scenario "Listed in source status".
// /v1/sources reports one entry per configured item, in this order; with the
// default configuration the cve feeds come first and jvn is disabled.
func TestSourcesListsCveFeeds(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var feeds []string
	for _, it := range statusEndpoint(cfg, nil, nil).Items {
		if it.Source != "cve" {
			continue
		}
		feeds = append(feeds, it.Feed)
		if it.Release != "" {
			t.Errorf("cve item %s has release %q", it.Feed, it.Release)
		}
		if want := it.Feed != "jvn"; it.Enabled != want {
			t.Errorf("cve/%s enabled = %v, want %v", it.Feed, it.Enabled, want)
		}
	}
	want := []string{"nvd", "vulncheck", "euvd", "cisco", "paloalto", "mitre", "fortinet", "jvn"}
	if !slices.Equal(feeds, want) {
		t.Errorf("cve feeds = %v, want %v", feeds, want)
	}
}

// Spec cpe-source, "CPE feeds": scenario "Listed in source status". The cpe
// feeds follow the cve ones in their fixed order, and jvn is disabled by
// default.
func TestSourcesListsCpeFeeds(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var sources, cpeFeeds []string
	for _, it := range statusEndpoint(cfg, nil, nil).Items {
		if len(sources) == 0 || sources[len(sources)-1] != it.Source {
			sources = append(sources, it.Source)
		}
		if it.Source != "cpe" {
			continue
		}
		cpeFeeds = append(cpeFeeds, it.Feed)
		if want := it.Feed != "jvn"; it.Enabled != want {
			t.Errorf("cpe/%s enabled = %v, want %v", it.Feed, it.Enabled, want)
		}
	}
	if !slices.Equal(sources, []string{"cve", "cpe", "oval", "msrc"}) {
		t.Errorf("sources in order %v, want [cve cpe oval msrc]", sources)
	}
	if want := []string{"nvd", "vuls", "jvn"}; !slices.Equal(cpeFeeds, want) {
		t.Errorf("cpe feeds = %v, want %v", cpeFeeds, want)
	}
}

// Spec msrc-source, "MSRC item": scenario "Listed in source status". One
// entry with no feed or release, enabled by default, after cpe.
func TestSourcesListsMsrc(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	items := statusEndpoint(cfg, nil, nil).Items
	var msrcItems []status.Item
	for _, it := range items {
		if it.Source == "msrc" {
			msrcItems = append(msrcItems, it)
		}
	}
	if len(msrcItems) != 1 || msrcItems[0].Feed != "" || msrcItems[0].Release != "" || !msrcItems[0].Enabled {
		t.Fatalf("msrc items = %+v, want one enabled entry with no feed or release", msrcItems)
	}
	if last := items[len(items)-1]; last.Source != "msrc" {
		t.Errorf("last item is %s, want msrc", last.Source)
	}
}

// Spec oval-source, "OVAL release items": scenario "Listed in source
// status". One entry per configured release, the family as feed, in the
// fixed order, after cpe and before msrc.
func TestSourcesListsOvalReleases(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	items := statusEndpoint(cfg, nil, nil).Items
	var got []string
	first, last := -1, -1
	for i, it := range items {
		if it.Source != "oval" {
			continue
		}
		if first < 0 {
			first = i
		}
		last = i
		got = append(got, it.Feed+"/"+it.Release)
		if !it.Enabled {
			t.Errorf("oval %s/%s is disabled, want enabled", it.Feed, it.Release)
		}
	}
	if len(got) != 18 || got[0] != "debian/13" || got[17] != "opensuse-leap/15.6" {
		t.Errorf("oval entries = %v, want 18 from debian/13 to opensuse-leap/15.6", got)
	}
	if first < 1 || items[first-1].Source != "cpe" || last+1 >= len(items) || items[last+1].Source != "msrc" {
		t.Errorf("oval entries at %d..%d are not between cpe and msrc", first, last)
	}
	if last-first+1 != len(got) {
		t.Errorf("oval entries are not contiguous")
	}
}

// Spec service-config, the per-source stale threshold settings, and spec
// source-status, "Per-source stale threshold" (CR-021; strengthen-test-suite
// design D3): each source's own stale_after reaches every one of its status
// items, and the global value reaches the endpoint (Q-001).
func TestSourcesStaleAfterPerSource(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	cfg.StaleAfter = 168 * time.Hour
	cfg.Sources.CVE.StaleAfter = 1 * time.Hour
	cfg.Sources.CPE.StaleAfter = 2 * time.Hour
	cfg.Sources.OVAL.StaleAfter = 3 * time.Hour
	cfg.Sources.MSRC.StaleAfter = 4 * time.Hour
	want := map[string]time.Duration{"cve": time.Hour, "cpe": 2 * time.Hour, "oval": 3 * time.Hour, "msrc": 4 * time.Hour}

	e := statusEndpoint(cfg, nil, nil)
	if e.StaleAfter != cfg.StaleAfter {
		t.Errorf("endpoint stale_after = %v, want the global %v", e.StaleAfter, cfg.StaleAfter)
	}
	seen := map[string]int{}
	for _, it := range e.Items {
		seen[it.Source]++
		if it.StaleAfter != want[it.Source] {
			t.Errorf("%s/%s/%s stale_after = %v, want %v", it.Source, it.Feed, it.Release, it.StaleAfter, want[it.Source])
		}
	}
	for s := range want {
		if seen[s] == 0 {
			t.Errorf("no %s item", s)
		}
	}
}

// /v1/sources reads the status files that ingest writes and the status table
// that earlier runs left: a record in either is reported, and where both
// hold a key, the file record wins.
func TestStatusEndpointMergesFiles(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	files := status.Files{Dir: filepath.Join(dir, "status")}
	if err := files.RecordSuccess(status.Key{Source: "cve", Feed: "nvd"}, at, "from-file"); err != nil {
		t.Fatal(err)
	}
	if err := files.RecordSuccess(status.Key{Source: "msrc"}, at, "file-only"); err != nil {
		t.Fatal(err)
	}
	fromDB := []status.Record{
		{Source: "cve", Feed: "nvd", LastAttemptAt: at, LastSuccessAt: at, UpstreamVersion: "from-db"},
		{Source: "cpe", Feed: "vuls", LastAttemptAt: at, LastSuccessAt: at, UpstreamVersion: "db-only"},
	}
	list := mergedStatus(dir, func(context.Context) ([]status.Record, error) { return fromDB, nil })
	recs, err := list(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, r := range recs {
		got[r.Source+"/"+r.Feed] = r.UpstreamVersion
	}
	want := map[string]string{"cve/nvd": "from-file", "msrc/": "file-only", "cpe/vuls": "db-only"}
	if !maps.Equal(got, want) {
		t.Errorf("merged versions = %v, want %v", got, want)
	}

	dbErr := errors.New("db down")
	if _, err := mergedStatus(dir, func(context.Context) ([]status.Record, error) { return nil, dbErr })(t.Context()); !errors.Is(err, dbErr) {
		t.Errorf("list with the database failing = %v, want its error", err)
	}
}

// Review focus 5, serve half: a corrupt status file makes /v1/sources answer
// 503, and the log names the file.
func TestStatusEndpointCorruptFile(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Storage.Dir = t.TempDir()
	statusDir := filepath.Join(cfg.Storage.Dir, "status")
	if err := os.Mkdir(statusDir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(statusDir, "msrc.json"), []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	// No pool: the files are read first, and their failure ends the list.
	e := statusEndpoint(cfg, nil, slog.New(slog.NewJSONHandler(&logs, nil)))
	a, err := api.New(status.Register(e))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/sources", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("GET /v1/sources = %d %s, want 503", rec.Code, rec.Body)
	}
	if strings.Contains(rec.Body.String(), cfg.Storage.Dir) {
		t.Errorf("the 503 body names storage.dir: %s", rec.Body)
	}
	if !strings.Contains(logs.String(), "msrc.json") || !strings.Contains(logs.String(), `"level":"ERROR"`) {
		t.Errorf("no ERROR log line naming msrc.json: %s", logs.String())
	}
}
