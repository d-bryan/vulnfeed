package main

import (
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/msrc"
	"github.com/d-bryan/vulnfeed/internal/source/msrc/msrctest"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// Two commits of a fake windows-vuln-feed (hand-built fixtures).
const (
	msrcShaA  = "eaf98924d2a791efbf172a16fdf88bf20919e413"
	msrcShaB  = "7ae8c4106cc0a1b2c3d4e5f60718293a4b5c6d7e"
	msrcVulns = `[{"CVEID":"CVE-2099-0001","Title":"One","Products":[{"Name":"Windows","KBs":[{"Article":"5000001"}]}]}]`
	msrcSup   = `[{"KBID":"4000001","Supersededby":{"KBIDs":["4000002"]}}]`
)

// msrcPaths calls both MSRC operations for IDs the fixtures hold.
var msrcPaths = []string{"/v1/msrc/vulnerabilities/CVE-2099-0001", "/v1/msrc/kbs/4000001/supersedence"}

// msrcStorage points storage.dir at a new empty directory and the ingest DSN
// at a database that does not answer: `ingest msrc` loads into storage.dir
// and serve reads only it.
func msrcStorage(t *testing.T) {
	t.Helper()
	t.Setenv("VULNFEED_STORAGE_DIR", t.TempDir())
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
}

// withMsrc makes the binary know extra sources and then msrc, reading from
// up; it returns the upstream with commit A on main.
func withMsrc(t *testing.T, extra ...ingest.Source) *msrctest.Upstream {
	t.Helper()
	up := msrctest.New(t)
	up.Publish(t, "main", msrcShaA, msrcVulns, msrcSup)
	saved := newSources
	newSources = func(cfg config.Config) []ingest.Source {
		return append(append([]ingest.Source{}, extra...),
			msrc.NewSource(cfg.Sources.MSRC, cfg.Ingest.HTTPProxy, msrc.WithBaseURLs(up.URL, up.URL)))
	}
	t.Cleanup(func() { newSources = saved })
	return up
}

// msrcStatus returns the msrc entry of GET /v1/sources.
func msrcStatus(t *testing.T) map[string]any {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	code, items := listSources(t, cfg)
	if code != http.StatusOK {
		t.Fatalf("/v1/sources status = %d", code)
	}
	for _, it := range items {
		if it["source"] == "msrc" {
			return it
		}
	}
	t.Fatal("no msrc entry in /v1/sources")
	return nil
}

// serveGet calls h as a client would.
func serveGet(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1"+path, nil))
	return rec
}

// storageState lists every entry under storage.dir with its size, mode and
// modification time: what serve, which only reads, must never change.
func storageState(t *testing.T) string {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	err = filepath.WalkDir(cfg.Storage.Dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(cfg.Storage.Dir, path)
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "%s %d %s %s\n", rel, info.Size(), info.Mode(), info.ModTime().Format(time.RFC3339Nano))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return b.String()
}

// Spec msrc-source, "Serve reads MSRC data without writing": scenario
// "Reads succeed read-only" (TEST-004, MSRC case); "Get an MSRC
// vulnerability": scenario "Known CVE"; "Get KB supersedence": scenario
// "Superseded KB".
func TestServeMsrcReadsReadOnly(t *testing.T) {
	msrcStorage(t)
	withMsrc(t)
	if code, _, stderr := runCLI(t, "ingest", "msrc"); code != 0 {
		t.Fatalf("ingest msrc: exit %d; stderr:\n%s", code, stderr)
	}
	before := storageState(t)
	h := serveHandler(t) // serve's handler for the environment's configuration

	v := getJSON[msrc.MsrcVulnerability](t, h, msrcPaths[0])
	if v.CveID != "CVE-2099-0001" || len(v.Products) != 1 || len(v.Products[0].Kbs) != 1 || v.Products[0].Kbs[0].Article != "5000001" {
		t.Errorf("vulnerability = %+v, want the loaded record with its product and KB", v)
	}
	k := getJSON[msrc.KbSupersedence](t, h, msrcPaths[1])
	if k.KbID != "4000001" || len(k.SupersededBy.KbIDs) != 1 || k.SupersededBy.KbIDs[0] != "4000002" {
		t.Errorf("supersedence = %+v, want 4000001 superseded by 4000002", k)
	}
	for _, path := range []string{"/v1/msrc/vulnerabilities/CVE-2099-9999", "/v1/msrc/kbs/4999999/supersedence"} {
		if rec := serveGet(t, h, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", path, rec.Code)
		}
	}
	if st := msrcStatus(t); st["status"] != "ok" || st["upstreamVersion"] != msrcShaA {
		t.Errorf("msrc status = %v, want ok at %s", st, msrcShaA)
	}
	if after := storageState(t); after != before {
		t.Errorf("serve changed storage.dir:\n%s\n->\n%s", before, after)
	}
}

// Spec msrc-source, "MSRC endpoints before the first load": scenario "Never
// loaded"; and "Serve reads MSRC data without writing": scenario "Empty
// schema", now an empty storage.dir that serve leaves empty.
func TestServeMsrcNeverLoaded(t *testing.T) {
	msrcStorage(t)
	withMsrc(t)
	before := storageState(t)
	h := serveHandler(t)
	for _, path := range msrcPaths {
		rec := serveGet(t, h, path)
		if rec.Code != http.StatusNotFound || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
			t.Errorf("%s: status %d, body %s; want 404 problem+json", path, rec.Code, rec.Body)
		}
	}
	if st := msrcStatus(t); st["status"] != "never-loaded" {
		t.Errorf("msrc status = %v, want never-loaded", st["status"])
	}
	if after := storageState(t); after != before {
		t.Errorf("serve changed storage.dir:\n%s\n->\n%s", before, after)
	}
}

// Spec msrc-source, "Disabled MSRC source looks empty": scenario "Disabled
// with old rows" (TEST-014, MSRC case), now a published generation.
func TestServeMsrcDisabledWithOldFile(t *testing.T) {
	msrcStorage(t)
	withMsrc(t)
	if code, _, stderr := runCLI(t, "ingest", "msrc"); code != 0 {
		t.Fatalf("ingest msrc: exit %d; stderr:\n%s", code, stderr)
	}
	t.Setenv("VULNFEED_SOURCES_MSRC_ENABLED", "false")
	h := serveHandler(t)
	for _, path := range msrcPaths {
		if rec := serveGet(t, h, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, body %s; want 404 while disabled", path, rec.Code, rec.Body)
		}
	}
	if st := msrcStatus(t); st["status"] != "disabled" {
		t.Errorf("msrc status = %v, want disabled", st["status"])
	}
}

// msrc's Mount.Ready reaches serve's /readyz through newServeHandler: a
// generation this binary cannot read holds serve back, and an empty
// storage.dir is ready (review focus 1). A disabled msrc never holds serve
// back, whatever its generation holds (BR-002). No database is configured,
// so msrc alone decides.
func TestServeReadyzFollowsMsrcGeneration(t *testing.T) {
	wrongSchema := func(t *testing.T, dir string) {
		t.Helper()
		b, err := store.NewBuild(t.Context(), dir, "msrc", "msrc")
		if err != nil {
			t.Fatal(err)
		}
		if err := b.Publish(t.Context(), store.Meta{Module: "msrc", Item: "msrc", SchemaVersion: 999}); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		name    string
		enabled bool
		prepare func(t *testing.T, dir string)
		want    int
	}{
		{"empty storage.dir", true, func(*testing.T, string) {}, http.StatusOK},
		{"wrong schema version", true, wrongSchema, http.StatusServiceUnavailable},
		{"disabled, wrong schema version", false, wrongSchema, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.prepare(t, dir)
			cfg := config.Config{
				Storage: config.Storage{Dir: dir},
				Sources: config.Sources{MSRC: config.MSRCSource{Enabled: tc.enabled}},
			}
			h, closeAll, err := newServeHandler(cfg, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			defer closeAll()
			if rec := serveGet(t, h, "/readyz"); rec.Code != tc.want {
				t.Errorf("GET /readyz = %d %s, want %d", rec.Code, rec.Body, tc.want)
			}
		})
	}
}
