package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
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
	"github.com/d-bryan/vulnfeed/internal/source/cpe"
	"github.com/d-bryan/vulnfeed/internal/source/cve"
	"github.com/d-bryan/vulnfeed/internal/source/oval"
	"github.com/d-bryan/vulnfeed/internal/status"
	"github.com/d-bryan/vulnfeed/internal/store"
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
	if ok, err := e.Items[1].Published(t.Context()); err != nil || ok {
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

// Final review finding 2 (spec §5, "Schema version not this binary's"): a
// FileSource item reads ok only when its published generation is one this
// build reads. A schema mismatch reports the SchemaError, which names no
// path; any other unreadable generation reports fixed text and logs the cause.
func TestStatusEndpointReadable(t *testing.T) {
	const fixed = "the published data cannot be read; see the serve log"
	for _, tc := range []struct {
		name string
		// publish fills the item directory.
		publish    func(t *testing.T, root, item string)
		wantStatus string
		wantError  string
		// wantLog is text the ERROR log must hold; empty means no log.
		wantLog string
	}{
		{
			name:       "readable",
			publish:    func(t *testing.T, root, item string) { publishFake(t, root, item, ingesttest.FileSchemaVersion) },
			wantStatus: "ok",
		},
		{
			name:       "schema mismatch",
			publish:    func(t *testing.T, root, item string) { publishFake(t, root, item, ingesttest.FileSchemaVersion+1) },
			wantStatus: "unavailable",
			wantError:  fmt.Sprintf("main: data schema version %d, this vulnfeed reads %d: run vulnfeed ingest", ingesttest.FileSchemaVersion+1, ingesttest.FileSchemaVersion),
		},
		{
			name: "CURRENT names a missing generation",
			publish: func(t *testing.T, root, item string) {
				t.Helper()
				writeCurrent(t, store.ItemDir(root, ingesttest.FileName, item), "20991231T000000Z-deadbeef.sqlite")
			},
			wantStatus: "unavailable",
			wantError:  fixed,
			wantLog:    "20991231T000000Z-deadbeef.sqlite",
		},
		{
			name: "corrupt generation",
			publish: func(t *testing.T, root, item string) {
				t.Helper()
				dir := store.ItemDir(root, ingesttest.FileName, item)
				writeCurrent(t, dir, "20991231T000000Z-deadbeef.sqlite")
				if err := os.WriteFile(filepath.Join(dir, "20991231T000000Z-deadbeef.sqlite"), []byte("not a database"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
			wantStatus: "unavailable",
			wantError:  fixed,
			wantLog:    "20991231T000000Z-deadbeef.sqlite",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := ingest.Item{Feed: "main", Enabled: true}
			file := ingesttest.NewFileFake([]ingest.Item{item})
			withSources(t, file)
			cfg, err := config.Load("")
			if err != nil {
				t.Fatal(err)
			}
			cfg.Storage.Dir = t.TempDir()
			tc.publish(t, cfg.Storage.Dir, file.StoreItem(item))
			files := status.Files{Dir: filepath.Join(cfg.Storage.Dir, "status")}
			if err := files.RecordSuccess(status.Key{Source: ingesttest.FileName, Feed: "main"}, time.Now().UTC(), "v"); err != nil {
				t.Fatal(err)
			}
			before := treeOf(t, cfg.Storage.Dir)

			var logs bytes.Buffer
			e := statusEndpoint(cfg, nil, slog.New(slog.NewJSONHandler(&logs, nil)))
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
					Status    string `json:"status"`
					LastError string `json:"lastError"`
				} `json:"items"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || len(body.Items) != 1 {
				t.Fatalf("body = %s, %v", rec.Body, err)
			}
			if got := body.Items[0]; got.Status != tc.wantStatus || got.LastError != tc.wantError {
				t.Errorf("item = %+v, want status %q and lastError %q", got, tc.wantStatus, tc.wantError)
			}
			if strings.Contains(rec.Body.String(), cfg.Storage.Dir) {
				t.Errorf("the body names storage.dir: %s", rec.Body)
			}
			switch {
			case tc.wantLog == "" && logs.Len() != 0:
				t.Errorf("log = %s, want nothing", logs.String())
			case tc.wantLog != "" && (!strings.Contains(logs.String(), tc.wantLog) || !strings.Contains(logs.String(), `"level":"ERROR"`)):
				t.Errorf("log = %s, want an ERROR naming %s", logs.String(), tc.wantLog)
			}
			// serve must write nothing under storage.dir: no journal, no
			// created database file.
			if after := treeOf(t, cfg.Storage.Dir); !slices.Equal(after, before) {
				t.Errorf("storage.dir changed while reading status:\nbefore %v\nafter  %v", before, after)
			}
		})
	}
}

// publishFake publishes one empty generation of the FileFake item with the
// given schema version, as ingest would.
func publishFake(t *testing.T, root, item string, schema int) {
	t.Helper()
	b, err := store.NewBuild(t.Context(), root, ingesttest.FileName, item)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(t.Context(), store.Meta{Module: ingesttest.FileName, Item: item, SchemaVersion: schema}); err != nil {
		t.Fatal(err)
	}
}

func writeCurrent(t *testing.T, dir, generation string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "CURRENT"), []byte(generation+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

// treeOf lists every path under root with its size.
func treeOf(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out = append(out, fmt.Sprintf("%s %d", path, info.Size()))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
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

// Review focus 5 of owned-sqlite-storage phase 2: oval is a FileSource, so
// an oval item with a record from the PostgreSQL days and nothing published
// reads unavailable with the moved-source text, and ok once its generation
// is published under storage.dir.
func TestStatusEndpointOvalItems(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Storage.Dir = t.TempDir()
	cfg.Sources.OVAL = config.OVALSource{Debian: []string{"12"}}
	at := time.Now().UTC().Add(-time.Minute)
	dbRecord := status.Record{Source: "oval", Feed: "debian", Release: "12", LastAttemptAt: at, LastSuccessAt: at, UpstreamVersion: "v0.15.3"}
	e := statusEndpoint(cfg, nil, nil)
	e.List = mergedStatus(cfg.Storage.Dir, func(context.Context) ([]status.Record, error) { return []status.Record{dbRecord}, nil })
	a, err := api.New(status.Register(e))
	if err != nil {
		t.Fatal(err)
	}
	debian12 := func() (state, lastError string) {
		t.Helper()
		rec := httptest.NewRecorder()
		a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/sources", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /v1/sources = %d %s, want 200", rec.Code, rec.Body)
		}
		var body struct {
			Items []struct {
				Source    string `json:"source"`
				Feed      string `json:"feed"`
				Release   string `json:"release"`
				Status    string `json:"status"`
				LastError string `json:"lastError"`
			} `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		for _, it := range body.Items {
			if it.Source == "oval" && it.Feed == "debian" && it.Release == "12" {
				return it.Status, it.LastError
			}
		}
		t.Fatalf("no oval debian/12 item in %s", rec.Body)
		return "", ""
	}

	if state, lastError := debian12(); state != "unavailable" || lastError != "the data now lives in storage.dir; run vulnfeed ingest oval" {
		t.Errorf("before a publish: %s %q, want unavailable with the moved-source text", state, lastError)
	}

	src := oval.NewSource(cfg.Sources.OVAL)
	it := src.Items()[0]
	b, err := store.NewBuild(t.Context(), cfg.Storage.Dir, src.Name(), src.StoreItem(it))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(t.Context(), store.Meta{Module: src.Name(), Item: src.StoreItem(it), SchemaVersion: src.SchemaVersion()}); err != nil {
		t.Fatal(err)
	}
	if state, lastError := debian12(); state != "ok" || lastError != "" {
		t.Errorf("after a publish in oval/debian-12: %s %q, want ok", state, lastError)
	}
}

// Review focus 1 of owned-sqlite-storage phase 3: cpe is a FileSource, so
// after an upgrade from phase 2 a cpe feed with a record from the
// PostgreSQL days and nothing published reads unavailable with the
// moved-source text, and ok once its generation is published under
// storage.dir. jvn, disabled, stays disabled.
func TestStatusEndpointCpeItems(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Storage.Dir = t.TempDir()
	cfg.Sources.CPE = config.CPESource{NVD: true, Vuls: true}
	at := time.Now().UTC().Add(-time.Minute)
	dbRecords := []status.Record{
		{Source: "cpe", Feed: "vuls", LastAttemptAt: at, LastSuccessAt: at, UpstreamVersion: "v0.10.0"},
		{Source: "cpe", Feed: "jvn", LastAttemptAt: at, LastSuccessAt: at, UpstreamVersion: "v0.10.0"},
	}
	e := statusEndpoint(cfg, nil, nil)
	e.List = mergedStatus(cfg.Storage.Dir, func(context.Context) ([]status.Record, error) { return dbRecords, nil })
	a, err := api.New(status.Register(e))
	if err != nil {
		t.Fatal(err)
	}
	type item struct{ Status, LastError string }
	cpeItems := func() map[string]item {
		t.Helper()
		rec := httptest.NewRecorder()
		a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/sources", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /v1/sources = %d %s, want 200", rec.Code, rec.Body)
		}
		var body struct {
			Items []struct {
				Source    string `json:"source"`
				Feed      string `json:"feed"`
				Status    string `json:"status"`
				LastError string `json:"lastError"`
			} `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		out := map[string]item{}
		for _, it := range body.Items {
			if it.Source == "cpe" {
				out[it.Feed] = item{it.Status, it.LastError}
			}
		}
		return out
	}

	got := cpeItems()
	if want := (item{"unavailable", "the data now lives in storage.dir; run vulnfeed ingest cpe"}); got["vuls"] != want {
		t.Errorf("cpe/vuls before a publish = %+v, want %+v", got["vuls"], want)
	}
	if got["nvd"].Status != "never-loaded" || got["jvn"].Status != "disabled" {
		t.Errorf("cpe/nvd %+v, cpe/jvn %+v; want never-loaded and disabled", got["nvd"], got["jvn"])
	}

	src := cpe.NewSource(cfg.Sources.CPE)
	it := ingest.Item{Feed: "vuls", Enabled: true}
	b, err := store.NewBuild(t.Context(), cfg.Storage.Dir, src.Name(), src.StoreItem(it))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(t.Context(), store.Meta{Module: src.Name(), Item: src.StoreItem(it), SchemaVersion: src.SchemaVersion()}); err != nil {
		t.Fatal(err)
	}
	got = cpeItems()
	if want := (item{"ok", ""}); got["vuls"] != want {
		t.Errorf("cpe/vuls after a publish in cpe/vuls = %+v, want %+v", got["vuls"], want)
	}
	if got["jvn"].Status != "disabled" {
		t.Errorf("cpe/jvn = %+v, want disabled", got["jvn"])
	}
}

// Review focus 1 of owned-sqlite-storage phase 4: cve is a FileSource, so
// after an upgrade from phase 3 a cve feed with a record from the
// PostgreSQL days and nothing published reads unavailable with the
// moved-source text, and ok once its generation is published under
// storage.dir. jvn, disabled by default, stays disabled.
func TestStatusEndpointCveItems(t *testing.T) {
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	cfg.Storage.Dir = t.TempDir()
	at := time.Now().UTC().Add(-time.Minute)
	dbRecords := []status.Record{
		{Source: "cve", Feed: "paloalto", LastAttemptAt: at, LastSuccessAt: at, UpstreamVersion: "v0.16.2"},
		{Source: "cve", Feed: "jvn", LastAttemptAt: at, LastSuccessAt: at, UpstreamVersion: "v0.16.2"},
	}
	e := statusEndpoint(cfg, nil, nil)
	e.List = mergedStatus(cfg.Storage.Dir, func(context.Context) ([]status.Record, error) { return dbRecords, nil })
	a, err := api.New(status.Register(e))
	if err != nil {
		t.Fatal(err)
	}
	type item struct{ Status, LastError string }
	cveItems := func() map[string]item {
		t.Helper()
		rec := httptest.NewRecorder()
		a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/sources", nil))
		if rec.Code != http.StatusOK {
			t.Fatalf("GET /v1/sources = %d %s, want 200", rec.Code, rec.Body)
		}
		var body struct {
			Items []struct {
				Source    string `json:"source"`
				Feed      string `json:"feed"`
				Status    string `json:"status"`
				LastError string `json:"lastError"`
			} `json:"items"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
		out := map[string]item{}
		for _, it := range body.Items {
			if it.Source == "cve" {
				out[it.Feed] = item{it.Status, it.LastError}
			}
		}
		return out
	}

	got := cveItems()
	if want := (item{"unavailable", "the data now lives in storage.dir; run vulnfeed ingest cve"}); got["paloalto"] != want {
		t.Errorf("cve/paloalto before a publish = %+v, want %+v", got["paloalto"], want)
	}
	if got["cisco"].Status != "never-loaded" || got["jvn"].Status != "disabled" {
		t.Errorf("cve/cisco %+v, cve/jvn %+v; want never-loaded and disabled", got["cisco"], got["jvn"])
	}

	src := cve.NewSource(cfg.Sources.CVE)
	it := ingest.Item{Feed: "paloalto", Enabled: true}
	b, err := store.NewBuild(t.Context(), cfg.Storage.Dir, src.Name(), src.StoreItem(it))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(t.Context(), store.Meta{Module: src.Name(), Item: src.StoreItem(it), SchemaVersion: src.SchemaVersion()}); err != nil {
		t.Fatal(err)
	}
	got = cveItems()
	if want := (item{"ok", ""}); got["paloalto"] != want {
		t.Errorf("cve/paloalto after a publish in cve/paloalto = %+v, want %+v", got["paloalto"], want)
	}
	if got["jvn"].Status != "disabled" {
		t.Errorf("cve/jvn = %+v, want disabled", got["jvn"])
	}
}
