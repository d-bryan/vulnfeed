package main

import (
	"context"
	"encoding/json"
	"errors"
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

// cpeServe points storage.dir at a new empty directory and both DSNs at a
// database that does not answer: the CPE operations read only storage.dir.
// It returns storage.dir.
func cpeServe(t *testing.T) string {
	t.Helper()
	dir := cpeStorage(t)
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", secretServeDSN)
	return dir
}

// loadCpeFixtures ingests the nvd and vuls fixtures through the CLI.
func loadCpeFixtures(t *testing.T) {
	t.Helper()
	withCpeSteps(t, map[string]cpe.FetchStep{
		"nvd":  cpeStep(cpeNvdFixture...),
		"vuls": cpeStep(cpeVulsFixture...),
	})
	if code, _, stderr := runCLI(t, "ingest", "cpe"); code != 0 {
		t.Fatalf("ingest cpe: exit %d; stderr:\n%s", code, stderr)
	}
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
// give them, served from the generations `ingest cpe` published with
// PostgreSQL unreachable; "CPE lists page with cursors": scenario "Cursor
// walk" (TEST-012).
func TestServeCpeOperations(t *testing.T) {
	cpeServe(t)
	loadCpeFixtures(t)
	h := serveHandler(t)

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
// with old rows" (TEST-014). vuls's generation stays published, unread.
func TestServeCpeDisabledFeedWithOldFile(t *testing.T) {
	dir := cpeServe(t)
	loadCpeFixtures(t)
	if m := cpeGeneration(t, dir, "vuls"); m.Records == 0 {
		t.Fatalf("vuls published %+v", m)
	}
	t.Setenv("VULNFEED_SOURCES_CPE_VULS", "false")
	h := serveHandler(t)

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
	cpeServe(t)
	loadCpeFixtures(t)
	for _, f := range []string{"NVD", "VULS", "JVN"} {
		t.Setenv("VULNFEED_SOURCES_CPE_"+f, "false")
	}
	h := serveHandler(t)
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
	cpeServe(t)
	h := serveHandler(t)
	if got := walk[cpe.CpeVendorProduct](t, h, "/v1/cpes/vendor-products", 0); len(got) != 0 {
		t.Errorf("pairs = %v, want none", got)
	}
	if got := walk[cpe.CpeEntry](t, h, "/v1/cpes/golang/go", 0); len(got) != 0 {
		t.Errorf("golang/go = %v, want none", got)
	}
	if got := getJSON[cpe.CpeSearchResult](t, h, "/v1/cpes/search?title=go"); len(got.Matches) != 0 {
		t.Errorf("search = %v, want no matches", got)
	}
	st := cpeFileStatus(t)
	for _, f := range []string{"nvd", "vuls"} {
		if st[f].Status != status.NeverLoaded {
			t.Errorf("cpe/%s status = %v, want never-loaded", f, st[f].Status)
		}
	}
	if st["jvn"].Status != status.Disabled {
		t.Errorf("cpe/jvn status = %v, want disabled", st["jvn"].Status)
	}
}

// Spec cpe-source, "CPE lists page with cursors": scenario "New pair after
// a load". The same serve handler shows a pair a later ingest added.
func TestServeCpeFollowsLoad(t *testing.T) {
	cpeServe(t)
	loadCpeFixtures(t)
	h := serveHandler(t)
	if got := pairNames(walk[cpe.CpeVendorProduct](t, h, "/v1/cpes/vendor-products", 0)); slices.Contains(got, "acme/gadget") {
		t.Fatalf("pairs before the reload = %v", got)
	}

	withCpeSteps(t, map[string]cpe.FetchStep{
		"vuls": cpeStep(append(slices.Clone(cpeVulsFixture),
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

// publishCpeSchema publishes an empty generation of feed recording schema
// as its data schema version, as a build of another vulnfeed would.
func publishCpeSchema(t *testing.T, dir, feed string, schema int) {
	t.Helper()
	b, err := store.NewBuild(t.Context(), dir, cpe.Name, feed)
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(t.Context(), store.Meta{Module: cpe.Name, Item: feed, SchemaVersion: schema}); err != nil {
		t.Fatal(err)
	}
}

// Spec section 5, "Schema version not this binary's" (review focus 2; this
// replaces TestServeCpeDatabaseDown): with vuls's generation of another
// schema version, every CPE operation answers 503 problem+json with the
// fixed text, naming no path, host, role or password.
func TestServeCpeUnreadableGeneration(t *testing.T) {
	dir := cpeServe(t)
	loadCpeFixtures(t)
	publishCpeSchema(t, dir, "vuls", cpe.NewSource(config.CPESource{}).SchemaVersion()+1)
	h := serveHandler(t)
	for _, path := range []string{"/v1/cpes/vendor-products", "/v1/cpes/golang/go", "/v1/cpes/search?title=go"} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1"+path, nil))
		if rec.Code != http.StatusServiceUnavailable || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") ||
			!strings.Contains(rec.Body.String(), `"detail":"the CPE database is unavailable"`) {
			t.Errorf("%s: status %d, body %s; want 503 problem+json with the fixed text", path, rec.Code, rec.Body)
		}
		for _, s := range []string{dir, ".sqlite", "127.0.0.1", "vulnfeed_serve", "s3cret"} {
			if strings.Contains(rec.Body.String(), s) {
				t.Errorf("%s: body names %q: %s", path, s, rec.Body)
			}
		}
	}
}

// Review focus 1 and 2, end to end through serve's readiness (phase 3
// ruling F10): with nothing published (a fresh deployment, or an upgrade
// from phase 2 whose CPE data is still in PostgreSQL) /readyz answers 200;
// an enabled feed's generation of another schema version makes it 503; the
// same file under a disabled feed changes nothing.
func TestServeReadyzFollowsCpeGeneration(t *testing.T) {
	newer := cpe.NewSource(config.CPESource{}).SchemaVersion() + 1
	defaults := config.CPESource{NVD: true, Vuls: true}
	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, dir string)
		feeds config.CPESource
		want  int
	}{
		{"never loaded", func(*testing.T, string) {}, defaults, http.StatusOK},
		{"upgrade from phase 2", func(t *testing.T, dir string) {
			// Other modules' files are there; cpe has none yet.
			publishFake(t, dir, "debian-12", 1)
		}, defaults, http.StatusOK},
		{"enabled feed, another schema", func(t *testing.T, dir string) { publishCpeSchema(t, dir, "vuls", newer) }, defaults, http.StatusServiceUnavailable},
		{"disabled feed, another schema", func(t *testing.T, dir string) { publishCpeSchema(t, dir, "jvn", newer) }, defaults, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			tc.setup(t, dir)
			m, err := cpe.Mount(dir, tc.feeds, slog.New(slog.DiscardHandler))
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
