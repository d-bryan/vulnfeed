package cpe

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
)

// The storage-move parity check of owned-sqlite-storage phase 3. The goldens
// in testdata/parity record what the API answered with the parity feeds in
// PostgreSQL, one file per scenario; the SQLite read path must answer each
// line the same.

// upstreamSettings sets the upstream globals as ingest does, so that
// upstream's ConvertToModels has threads (unset, its worker pool starts no
// worker and hangs). It puts back the default transport, which
// SetUpstreamSettings replaces, when t ends.
func upstreamSettings(t *testing.T) {
	t.Helper()
	tr := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = tr })
	if err := ingest.SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
}

// parityEntry is one fixture entry: its title and its one CPE string, as
// the feed gives it (2.3 for nvd and vuls, a 2.2 URI for jvn).
type parityEntry struct{ title, cpe string }

// parityFeed returns the parity fixture of feed, built afresh on every call:
// a load may zero the entries it has read, and that must not reach a later
// load, seed list or test in the same process (phase 3 ruling F1). Every
// FetchedCPE holds exactly one CPE string: upstream's ConvertToModels reads
// one result per entry. An unknown feed has no entries.
//
// No (uri, deprecated) pair has two different formatted strings across the
// feeds (paritySeeds checks it), so which of PostgreSQL's DISTINCT rows the
// reads keep cannot change an answer.
func parityFeed(feed string) models.FetchedCPEs {
	var current, deprecated []parityEntry
	switch feed {
	case FeedNVD:
		// 120 versions of one pair under one title: listCpes walks 3 pages
		// at the default limit, and a title search at the default limit
		// cuts inside this title's group.
		for v := range 120 {
			current = append(current, parityEntry{"Linux Kernel", fmt.Sprintf("cpe:2.3:o:linux:linux_kernel:6.%d:*:*:*:*:*:*:*", v)})
		}
		current = append(current,
			// Also deprecated, under another title.
			parityEntry{"Both 2.0", "cpe:2.3:a:both_co:both:2.0:*:*:*:*:*:*:*"},
			parityEntry{"", "cpe:2.3:a:untitled:thing:1.0:*:*:*:*:*:*:*"},
			parityEntry{"   ", "cpe:2.3:a:blank:space:1.0:*:*:*:*:*:*:*"},
			// Stored as dot\.dot and x\.\.y.
			parityEntry{"Dot Dot X..Y 1.0", "cpe:2.3:a:dot.dot:x..y:1.0:*:*:*:*:*:*:*"},
		)
		deprecated = []parityEntry{
			{"Go 1.4", "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"},
			{"Old Co Legacy 1.0", "cpe:2.3:a:old_co:legacy:1.0:*:*:*:*:*:*:*"},
			{"Both 2.0 Deprecated", "cpe:2.3:a:both_co:both:2.0:*:*:*:*:*:*:*"},
		}
	case FeedVuls:
		current = []parityEntry{
			{"Go Programming Language amd64 go1.3rc1", "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*"},
			{"Go 1.4", "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"},
			{"Vuls Only Tool", "cpe:2.3:a:vulsio:only_tool:1.0:*:*:*:*:*:*:*"},
			{"Twin Tool", "cpe:2.3:a:vulsio:twin:1.0:*:*:*:*:*:*:*"},
			{"Twin Tool Alias", "cpe:2.3:a:vulsio:twin:1.0:*:*:*:*:*:*:*"},
			{"Acme Multi Tool 2.0", `cpe:2.3:a:acme:multi\-tool:2.0:*:*:*:*:*:*:*`},
		}
	case FeedJVN:
		current = []parityEntry{
			{"Acme Multi Tool 1.0", "cpe:/a:acme:multi-tool:1.0"},
			{"日本語 製品", "cpe:/a:nihon:seihin:1.0"},
			// Also in nvd, under another title.
			{"Linux カーネル 6.1", "cpe:/o:linux:linux_kernel:6.1"},
		}
	}
	fetched := func(entries []parityEntry) []models.FetchedCPE {
		out := make([]models.FetchedCPE, len(entries))
		for i, e := range entries {
			out[i] = models.FetchedCPE{Title: e.title, CPEs: []string{e.cpe}}
		}
		return out
	}
	return models.FetchedCPEs{CPEs: fetched(current), Deprecated: fetched(deprecated)}
}

// parityFeedOrder lists the feeds with parity fixtures, in load order.
var parityFeedOrder = []string{FeedNVD, FeedVuls, FeedJVN}

// parityScenario is one golden file's setting: the sources.cpe switches
// serve reads with, and the feeds loaded before it does.
type parityScenario struct {
	Name   string
	Feeds  config.CPESource
	Loaded []string
}

// parityScenarios are the settings the goldens record, one file each.
var parityScenarios = []parityScenario{
	{Name: "all", Feeds: config.CPESource{NVD: true, Vuls: true, JVN: true}, Loaded: parityFeedOrder},
	{Name: "nvd-jvn", Feeds: config.CPESource{NVD: true, JVN: true}, Loaded: parityFeedOrder},
	{Name: "vuls-only", Feeds: config.CPESource{NVD: true, Vuls: true, JVN: true}, Loaded: []string{FeedVuls}},
	{Name: "never", Feeds: config.CPESource{NVD: true, Vuls: true, JVN: true}},
	{Name: "none", Feeds: config.CPESource{}, Loaded: parityFeedOrder},
}

// parityGoldenNames is every golden file the check expects, without
// .golden: the scenario names, sorted.
func parityGoldenNames() []string {
	out := make([]string, len(parityScenarios))
	for i, s := range parityScenarios {
		out[i] = s.Name
	}
	slices.Sort(out)
	return out
}

// parityRows converts every parity feed with upstream's ConvertToModels,
// as InsertCpes does, and fails t unless each entry gave one row and no
// (uri, deprecated) pair has two formatted strings.
func parityRows(t *testing.T) []models.CategorizedCpe {
	t.Helper()
	upstreamSettings(t)
	var out []models.CategorizedCpe
	for _, feed := range parityFeedOrder {
		f := parityFeed(feed)
		for _, list := range []struct {
			entries    []models.FetchedCPE
			deprecated bool
		}{{f.CPEs, false}, {f.Deprecated, true}} {
			rows := models.ConvertToModels(list.entries, fetchTypes[feed], list.deprecated)
			if len(rows) != len(list.entries) {
				t.Fatalf("%s: %d entries converted to %d rows", feed, len(list.entries), len(rows))
			}
			out = append(out, rows...)
		}
	}
	fs := map[string]string{}
	for _, r := range out {
		key := r.CpeURI + keySep + strconv.FormatBool(r.Deprecated)
		if prev, ok := fs[key]; ok && prev != r.CpeFS {
			t.Fatalf("%s (deprecated %v) has two formatted strings, %s and %s: the reads keep either", r.CpeURI, r.Deprecated, prev, r.CpeFS)
		}
		fs[key] = r.CpeFS
	}
	return out
}

// paritySeeds returns the request paths every golden starts from, in
// order, derived only from what upstream's ConvertToModels makes of the
// parity feeds. The recorder walks each paged answer through nextCursor.
func paritySeeds(t *testing.T) []string {
	t.Helper()
	rows := parityRows(t)
	pairs := map[[2]string]bool{}
	titles := map[string]bool{}
	for _, r := range rows {
		pairs[[2]string{r.Vendor, r.Product}] = true
		if r.Title != "" {
			titles[r.Title] = true
		}
	}

	var out []string
	add := func(format string, a ...any) { out = append(out, fmt.Sprintf(format, a...)) }

	// AAAA decodes to three NUL bytes, no key of either order: 422, as !!
	// (no base64) is.
	for _, q := range []string{"", "?limit=1", "?limit=2", "?limit=0", "?limit=51", "?cursor=!!", "?cursor=AAAA"} {
		add("/v1/cpes/vendor-products%s", q)
	}

	sortedPairs := slices.SortedFunc(maps.Keys(pairs), func(a, b [2]string) int {
		return strings.Compare(a[0]+keySep+a[1], b[0]+keySep+b[1])
	})
	for _, p := range sortedPairs {
		base := "/v1/cpes/" + url.PathEscape(p[0]) + "/" + url.PathEscape(p[1])
		add("%s", base)
		add("%s?limit=1", base)
	}

	// Matched literally, never as LIKE patterns.
	add("/v1/cpes/linux/linux%%25")
	add("/v1/cpes/linux/linux_kerne_")
	add("/v1/cpes/nosuch/pair")
	// A NUL and a byte that is not UTF-8: empty, with no read.
	add("/v1/cpes/a%%00b/x")
	add("/v1/cpes/%%FF/x")
	// The longest values accepted, and one character more (422).
	add("/v1/cpes/%s/x", strings.Repeat("v", 255))
	add("/v1/cpes/%s/x", strings.Repeat("v", 256))
	add("/v1/cpes/linux/%s", strings.Repeat("p", 255))
	add("/v1/cpes/linux/linux_kernel?cursor=!!")
	// Dot-heavy values, and a stored pair asked without its escapes (phase
	// 3 ruling F13). A literal dot segment never reaches the operation (the
	// mux redirects it), but an escaped one does: the values . and ..
	add("/v1/cpes/.../...")
	add("/v1/cpes/a..b/c.d.e")
	add("/v1/cpes/%%2E%%2E/%%2E")
	add("/v1/cpes/dot.dot/x..y")

	for _, title := range slices.Sorted(maps.Keys(titles)) {
		add("/v1/cpes/search?title=%s&limit=1", url.QueryEscape(title))
	}
	add("/v1/cpes/search?title=go&limit=3")
	add("/v1/cpes/search?title=Go%%201.4&limit=2")
	add("/v1/cpes/search?title=linux%%20kernel")
	add("/v1/cpes/search?title=%%E6%%97%%A5%%E6%%9C%%AC")
	add("/v1/cpes/search?title=zzzzqqqq")
	// Whitespace only (phase 3 ruling F13).
	add("/v1/cpes/search?title=%%20")
	long := strings.Repeat("Linux Kernel ", 10)
	add("/v1/cpes/search?title=%s", url.QueryEscape(long[:128]))
	// The 422s: no title, an empty one, one too long, and limits out of
	// range.
	add("/v1/cpes/search")
	add("/v1/cpes/search?title=")
	add("/v1/cpes/search?title=%s", url.QueryEscape(long[:129]))
	add("/v1/cpes/search?title=go&limit=0")
	add("/v1/cpes/search?title=go&limit=51")
	return out
}

// cpeHandler serves r through the full API, as serve does.
func cpeHandler(t *testing.T, r Reader) http.Handler {
	t.Helper()
	a, err := api.New(Register(r, slog.New(slog.DiscardHandler)))
	if err != nil {
		t.Fatal(err)
	}
	return a.Handler()
}

// parityGet asks h for path and returns the status and the body without
// its trailing newline. A body must be one line, so a golden line holds it
// whole.
func parityGet(t *testing.T, h http.Handler, path string) (status int, body []byte) {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	b := rec.Body.Bytes()
	if len(b) > 0 {
		trimmed, ok := bytes.CutSuffix(b, []byte("\n"))
		if !ok || bytes.ContainsAny(trimmed, "\n\r\t") {
			t.Fatalf("GET %s: body %q is not one line ending in a newline", path, b)
		}
		b = trimmed
	}
	return rec.Code, slices.Clone(b)
}

// parityLine is one recorded answer.
type parityLine struct {
	Path   string
	Status int
	Body   []byte
}

// readParityGolden reads testdata/parity/<name>.golden: one
// "<path>\t<status>\t<body>" line per answer, in request order.
func readParityGolden(t *testing.T, name string) []parityLine {
	t.Helper()
	path := filepath.Join("testdata", "parity", name+".golden")
	b, err := os.ReadFile(path) //nolint:gosec // G304: a golden name under testdata/
	if err != nil {
		t.Fatal(err)
	}
	var out []parityLine
	sc := bufio.NewScanner(bytes.NewReader(b))
	sc.Buffer(nil, 64<<20)
	for n := 1; sc.Scan(); n++ {
		parts := strings.SplitN(sc.Text(), "\t", 3)
		if len(parts) != 3 {
			t.Fatalf("%s:%d: not <path>\\t<status>\\t<body>", path, n)
		}
		status, err := strconv.Atoi(parts[1])
		if err != nil || len(parts[1]) != 3 {
			t.Fatalf("%s:%d: status %q", path, n, parts[1])
		}
		out = append(out, parityLine{Path: parts[0], Status: status, Body: []byte(parts[2])})
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// parityNextCursor is the nextCursor of a 200 page of a paged operation,
// or "" for the last page and every other answer.
func parityNextCursor(t *testing.T, path string, status int, body []byte) string {
	t.Helper()
	p, _, _ := strings.Cut(path, "?")
	if status != http.StatusOK || p == "/v1/cpes/search" {
		return ""
	}
	var page struct {
		NextCursor string `json:"nextCursor"`
	}
	if err := json.Unmarshal(body, &page); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return page.NextCursor
}

// parityWithCursor is seed with its cursor set to cursor. The path part is
// kept byte for byte.
func parityWithCursor(t *testing.T, seed, cursor string) string {
	t.Helper()
	p, raw, _ := strings.Cut(seed, "?")
	q, err := url.ParseQuery(raw)
	if err != nil {
		t.Fatal(err)
	}
	q.Set("cursor", cursor)
	return p + "?" + q.Encode()
}

// The recorded goldens are exactly one file per scenario. In each, the
// lines are the seeds in order, each followed by the further pages of its
// walk, every one carrying the previous page's nextCursor. A scenario with
// nothing to read answers only empty pages, empty matches and 422s.
func TestParityGoldens(t *testing.T) {
	names := parityGoldenNames()
	files, err := filepath.Glob(filepath.Join("testdata", "parity", "*.golden"))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, f := range files {
		got = append(got, strings.TrimSuffix(filepath.Base(f), ".golden"))
	}
	if !slices.Equal(got, names) {
		t.Fatalf("golden files %v, want %v", got, names)
	}

	seeds := paritySeeds(t)
	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			lines := readParityGolden(t, name)
			next, seed, cursor := 0, "", ""
			for i, l := range lines {
				switch {
				case cursor != "":
					if want := parityWithCursor(t, seed, cursor); l.Path != want {
						t.Fatalf("line %d: %s, want the next page %s", i+1, l.Path, want)
					}
				case next < len(seeds) && l.Path == seeds[next]:
					seed = seeds[next]
					next++
				default:
					t.Fatalf("line %d: %s, want the seed %s", i+1, l.Path, seeds[min(next, len(seeds)-1)])
				}
				cursor = parityNextCursor(t, l.Path, l.Status, l.Body)
			}
			if cursor != "" {
				t.Errorf("the last line has a nextCursor with no page after it")
			}
			if next != len(seeds) {
				t.Errorf("recorded %d of the %d seeds; the next is %s", next, len(seeds), seeds[next])
			}
			if name != "never" && name != "none" {
				return
			}
			// Today's empty answers carry null, not [], and the SQLite path
			// must answer the same bytes.
			for _, l := range lines {
				empty := l.Status == http.StatusOK && (string(l.Body) == `{"items":null}` || string(l.Body) == `{"matches":null}`)
				if !empty && l.Status != http.StatusUnprocessableEntity {
					t.Errorf("%s: %d %s, want an empty answer or a 422", l.Path, l.Status, l.Body)
				}
			}
		})
	}
}
