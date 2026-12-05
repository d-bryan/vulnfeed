package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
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

// cveServe points storage.dir at a new empty directory and both DSNs at a
// database that does not answer: the CVE operations read only storage.dir.
// It returns storage.dir.
func cveServe(t *testing.T) string {
	t.Helper()
	dir := cveStorage(t)
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", secretServeDSN)
	return dir
}

func ciscoAdv(cveID string) models.Cisco {
	return models.Cisco{AdvisoryID: "cisco-sa-" + cveID, CveID: cveID, Title: "Cisco " + cveID}
}

// serveCve sends one request to h.
func serveCve(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "http://127.0.0.1"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// Spec cve-source, "Disabled CVE feeds look empty": scenarios "Disabled
// feed with old rows" and "Only in a disabled feed" (TEST-014), served from
// the generations `ingest cve` published with PostgreSQL unreachable.
// cisco's generation stays published, unread.
func TestServeCveDisabledFeedWithOldFile(t *testing.T) {
	dir := cveServe(t)
	enableCveFeeds(t, "cisco", "paloalto")
	withCveSteps(t, map[string]cve.FetchStep{
		"cisco":    cveStep(ciscoAdv("CVE-2024-0001"), ciscoAdv("CVE-2024-0009")),
		"paloalto": cveStep(paloaltoAdv("CVE-2024-0001")),
	})
	if code, _, stderr := runCLI(t, "ingest", "cve"); code != 0 {
		t.Fatalf("ingest: exit %d; stderr:\n%s", code, stderr)
	}
	if m := cveGeneration(t, dir, "cisco"); m.Records != 2 {
		t.Fatalf("cisco published %+v", m)
	}

	enableCveFeeds(t, "paloalto") // cisco now disabled; its file remains
	h := serveHandler(t)
	rec := serveCve(t, h, http.MethodGet, "/v1/cves/CVE-2024-0001", "")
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
	if rec := serveCve(t, h, http.MethodGet, "/v1/cves/CVE-2024-0009", ""); rec.Code != http.StatusNotFound {
		t.Errorf("cisco-only CVE with cisco disabled: status %d, want 404", rec.Code)
	}
	rec = serveCve(t, h, http.MethodPost, "/v1/cves/batch", `{"cveIds":["CVE-2024-0009","CVE-2024-0001"]}`)
	var b struct {
		Cves []struct {
			CveID string `json:"cveId"`
		} `json:"cves"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &b); err != nil || len(b.Cves) != 1 || b.Cves[0].CveID != "CVE-2024-0001" {
		t.Errorf("batch = %s (%v); want only CVE-2024-0001", rec.Body, err)
	}
	if rec := serveCve(t, h, http.MethodGet, "/v1/cves/advisories/cisco", ""); rec.Code != http.StatusOK || rec.Body.String() != "{\"items\":null}\n" {
		t.Errorf("cisco advisories with cisco disabled = %d %s, want an empty page", rec.Code, rec.Body)
	}
}

// Spec cve-source, "CVE endpoints before the first load": scenario "Never
// loaded".
func TestServeCveNeverLoaded(t *testing.T) {
	cveServe(t)
	enableCveFeeds(t, "cisco", "paloalto")
	h := serveHandler(t)
	if rec := serveCve(t, h, http.MethodGet, "/v1/cves/CVE-2024-3400", ""); rec.Code != http.StatusNotFound {
		t.Errorf("getCve: status %d, want 404; body %s", rec.Code, rec.Body)
	}
	rec := serveCve(t, h, http.MethodPost, "/v1/cves/batch", `{"cveIds":["CVE-2024-3400"]}`)
	if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "CVE-2024-3400") {
		t.Errorf("batch: status %d, body %s; want 200 with no CVEs", rec.Code, rec.Body)
	}
	st := cveFileStatus(t)
	for _, f := range []string{"cisco", "paloalto"} {
		if st[f].Status != status.NeverLoaded {
			t.Errorf("cve/%s status = %v, want never-loaded", f, st[f].Status)
		}
	}
	if st["jvn"].Status != status.Disabled {
		t.Errorf("cve/jvn status = %v, want disabled", st["jvn"].Status)
	}
}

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
	cveServe(t)
	enableCveFeeds(t, "nvd", "cisco")
	h := serveHandler(t)
	for _, path := range cveListPaths {
		rec := serveCve(t, h, http.MethodGet, path, "")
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

// publishCveSchema publishes an empty generation of feed recording schema
// as its data schema version, as a build of another vulnfeed would.
func publishCveSchema(t *testing.T, dir, feed string, schema int) {
	t.Helper()
	b, err := store.NewBuild(t.Context(), dir, cve.Name, feed)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(t.Context(), store.Meta{Module: cve.Name, Item: feed, SchemaVersion: schema}); err != nil {
		t.Fatal(err)
	}
}

// Spec section 5, "Schema version not this binary's" (this replaces
// TestServeCveListsDatabaseDown): with cisco's generation of another
// schema version, every CVE operation answers 503 problem+json with the
// fixed text, naming no path, host, role or password.
func TestServeCveUnreadableGeneration(t *testing.T) {
	dir := cveServe(t)
	enableCveFeeds(t, "cisco", "paloalto")
	withCveSteps(t, map[string]cve.FetchStep{"paloalto": cveStep(paloaltoAdv("CVE-2024-0002"))})
	if code, _, stderr := runCLI(t, "ingest", "cve", "--feed", "paloalto"); code != 0 {
		t.Fatalf("ingest: exit %d; stderr:\n%s", code, stderr)
	}
	publishCveSchema(t, dir, "cisco", cve.NewSource(config.CVESource{}).SchemaVersion()+1)
	h := serveHandler(t)
	reqs := [][2]string{
		{http.MethodGet, "/v1/cves/CVE-2024-0002"},
		{http.MethodPost, "/v1/cves/batch"},
	}
	for _, p := range cveListPaths {
		reqs = append(reqs, [2]string{http.MethodGet, p})
	}
	for _, r := range reqs {
		body := ""
		if r[0] == http.MethodPost {
			body = `{"cveIds":["CVE-2024-0002"]}`
		}
		rec := serveCve(t, h, r[0], r[1], body)
		if rec.Code != http.StatusServiceUnavailable || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") ||
			!strings.Contains(rec.Body.String(), `"detail":"the CVE database is unavailable"`) {
			t.Errorf("%s %s: status %d, body %s; want 503 problem+json with the fixed text", r[0], r[1], rec.Code, rec.Body)
		}
		for _, s := range []string{dir, ".sqlite", "127.0.0.1", "vulnfeed_serve", "s3cret"} {
			if strings.Contains(rec.Body.String(), s) {
				t.Errorf("%s %s: body names %q: %s", r[0], r[1], s, rec.Body)
			}
		}
	}
}

// Review focus 1 and 2, end to end through serve's readiness: with nothing
// published (a fresh deployment, or an upgrade from phase 3 whose CVE data
// is still in PostgreSQL) /readyz answers 200; an enabled feed's
// generation of another schema version makes it 503; the same file under a
// disabled feed changes nothing.
func TestServeReadyzFollowsCveGeneration(t *testing.T) {
	newer := cve.NewSource(config.CVESource{}).SchemaVersion() + 1
	defaults := config.CVESource{NVD: true, VulnCheck: true, EUVD: true, Cisco: true, PaloAlto: true, Mitre: true, Fortinet: true}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, dir string)
		want  int
	}{
		{"never loaded", func(*testing.T, string) {}, http.StatusOK},
		{"upgrade from phase 3", func(t *testing.T, dir string) {
			// Other modules' files are there; cve has none yet.
			publishFake(t, dir, "debian-12", 1)
		}, http.StatusOK},
		{"enabled feed, another schema", func(t *testing.T, dir string) { publishCveSchema(t, dir, "cisco", newer) }, http.StatusServiceUnavailable},
		{"disabled feed, another schema", func(t *testing.T, dir string) { publishCveSchema(t, dir, "jvn", newer) }, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.setup(t, dir)
			m, err := cve.Mount(dir, defaults, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(m.Close)
			if code := readyzCode(t, newReadiness(dbUp, dir, []func(context.Context) error{m.Ready})); code != tc.want {
				t.Errorf("GET /readyz = %d, want %d", code, tc.want)
			}
		})
	}
}
