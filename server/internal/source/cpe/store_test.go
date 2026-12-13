package cpe

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// newTestStore returns a store over root with the given switches, closed
// when t ends.
func newTestStore(t *testing.T, root string, feeds config.CPESource) *Store {
	t.Helper()
	s := NewStore(root, feeds, discard)
	t.Cleanup(s.Close)
	return s
}

// publishParity publishes the parity fixture of each feed into root.
func publishParity(t *testing.T, root string, feeds ...string) {
	t.Helper()
	for _, f := range feeds {
		publishFeed(t, root, f, parityFeed(f))
	}
}

// publishSchema publishes an empty generation of feed that records schema
// as its schema version.
func publishSchema(t *testing.T, root, feed string, schema int) {
	t.Helper()
	b, err := store.NewBuild(t.Context(), root, Name, storeItem(feed))
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(t.Context(), store.Meta{Module: Name, Item: storeItem(feed), SchemaVersion: schema}); err != nil {
		t.Fatal(err)
	}
}

// operations runs the three operations and returns their results.
func operations(ctx context.Context, s *Store) (pairs []CpeVendorProduct, entries []CpeEntry, matches []CpeMatch, errs []error) {
	var err error
	pairs, err = s.ListPairs(ctx)
	errs = append(errs, err)
	entries, err = s.ListEntries(ctx, "golang", "go")
	errs = append(errs, err)
	matches, err = s.Search(ctx, "Go 1.4", 10)
	errs = append(errs, err)
	return pairs, entries, matches, errs
}

// Readers exist for the enabled feeds only, in feed order: a disabled feed
// is never read (BR-002).
func TestEnabledFeeds(t *testing.T) {
	for _, tc := range []struct {
		cfg  config.CPESource
		want []string
	}{
		{allCPEFeeds, []string{FeedNVD, FeedVuls, FeedJVN}},
		{defaultCPE, []string{FeedNVD, FeedVuls}},
		{config.CPESource{JVN: true, NVD: true}, []string{FeedNVD, FeedJVN}},
		{config.CPESource{}, nil},
	} {
		s := newTestStore(t, t.TempDir(), tc.cfg)
		if !slices.Equal(s.feeds, tc.want) || len(s.readers) != len(tc.want) {
			t.Errorf("NewStore(%+v): feeds %v with %d readers, want %v", tc.cfg, s.feeds, len(s.readers), tc.want)
		}
	}
}

// treeState lists every path under root with its size and modification
// time; an absent root lists nothing.
func treeState(t *testing.T, root string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if errors.Is(err, fs.ErrNotExist) && p == root {
			return filepath.SkipDir
		}
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		out = append(out, fmt.Sprintf("%s %d %s", p, info.Size(), info.ModTime().Format(time.RFC3339Nano)))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// Spec cpe-source, "CPE operations before the first load": with nothing
// published, the three operations answer as never loaded, serve is ready,
// and nothing is created under storage.dir.
func TestStoreNeverLoaded(t *testing.T) {
	for name, root := range map[string]string{
		"empty storage.dir":   t.TempDir(),
		"missing storage.dir": filepath.Join(t.TempDir(), "absent"),
	} {
		t.Run(name, func(t *testing.T) {
			before := treeState(t, root)
			s := newTestStore(t, root, allCPEFeeds)
			pairs, entries, matches, errs := operations(t.Context(), s)
			if err := errors.Join(errs...); err != nil || pairs != nil || entries != nil || matches != nil {
				t.Errorf("never loaded: %v %v %v %v; want nil answers", pairs, entries, matches, err)
			}
			if err := s.Ready(t.Context()); err != nil {
				t.Errorf("Ready = %v, want nil", err)
			}
			h := cpeHandler(t, s)
			for path, want := range map[string]string{
				"/v1/cpes/vendor-products": `{"items":null}`,
				"/v1/cpes/golang/go":       `{"items":null}`,
				"/v1/cpes/search?title=go": `{"matches":null}`,
			} {
				if status, body := parityGet(t, h, path); status != http.StatusOK || string(body) != want {
					t.Errorf("GET %s = %d %s, want 200 %s", path, status, body, want)
				}
			}
			if after := treeState(t, root); !slices.Equal(before, after) {
				t.Errorf("storage.dir changed: before %v, after %v", before, after)
			}
		})
	}
}

// Review focus 2: one enabled feed's generation has another schema version
// while the others are fine. Every operation answers 503 with the fixed
// text, Ready reports the *store.SchemaError, and the Reader keeps the
// failure instead of opening the file again on every request.
func TestStoreSchemaMismatch(t *testing.T) {
	root := t.TempDir()
	publishSchema(t, root, FeedNVD, storeSchemaVersion+1)
	publishParity(t, root, FeedVuls)
	var logs bytes.Buffer
	s := NewStore(root, allCPEFeeds, slog.New(slog.NewJSONHandler(&logs, nil)))
	t.Cleanup(s.Close)

	var first *store.SchemaError
	for i := range 10 {
		_, _, _, errs := operations(t.Context(), s)
		for _, err := range errs {
			var se *store.SchemaError
			if !errors.Is(err, ErrUnavailable) || !errors.As(err, &se) {
				t.Fatalf("request %d: err = %v, want ErrUnavailable wrapping a *store.SchemaError", i, err)
			}
			if first == nil {
				first = se
			}
			if se != first {
				t.Errorf("request %d: a new *store.SchemaError %p, want the Reader's remembered %p (the file was opened again)", i, se, first)
			}
		}
	}
	var se *store.SchemaError
	if err := s.Ready(t.Context()); !errors.As(err, &se) || se.Item != FeedNVD {
		t.Errorf("Ready = %v, want nvd's *store.SchemaError", err)
	}
	if n := strings.Count(logs.String(), "the cpe data cannot be read; CPE requests answer 503 until the next ingest cpe"); n != 30 {
		t.Errorf("logged the read failure %d times for 30 failed operations, want once each:\n%s", n, logs.String())
	}
	if !strings.Contains(logs.String(), `"feed":"nvd"`) {
		t.Errorf("the failure log does not name the feed:\n%s", logs.String())
	}

	h := cpeHandler(t, s)
	for _, path := range []string{"/v1/cpes/vendor-products", "/v1/cpes/golang/go", "/v1/cpes/search?title=go"} {
		status, body := parityGet(t, h, path)
		if status != http.StatusServiceUnavailable || !strings.Contains(string(body), `"detail":"the CPE database is unavailable"`) {
			t.Errorf("GET %s = %d %s, want 503 with the fixed text", path, status, body)
		}
	}
}

// Review focus 2: a disabled feed's file is never opened, so a bad one
// changes nothing.
func TestStoreDisabledFeedNotRead(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, FeedNVD, FeedVuls)
	publishSchema(t, root, FeedJVN, storeSchemaVersion+1)
	s := newTestStore(t, root, defaultCPE)
	h := cpeHandler(t, s)
	for _, path := range []string{"/v1/cpes/vendor-products", "/v1/cpes/golang/go", "/v1/cpes/search?title=go"} {
		if status, body := parityGet(t, h, path); status != http.StatusOK {
			t.Errorf("GET %s = %d %s, want 200", path, status, body)
		}
	}
	if err := s.Ready(t.Context()); err != nil {
		t.Errorf("Ready = %v, want nil", err)
	}
}

// A generation deleted by hand answers 503 until the next publish, which
// is then read.
func TestStoreMissingGeneration(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, FeedNVD, FeedVuls)
	if err := os.Remove(filepath.Join(store.ItemDir(root, Name, storeItem(FeedVuls)), generation(t, root, FeedVuls))); err != nil {
		t.Fatal(err)
	}
	s := newTestStore(t, root, allCPEFeeds)
	if _, err := s.ListPairs(t.Context()); !errors.Is(err, ErrUnavailable) || !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("ListPairs with vuls's generation gone = %v, want ErrUnavailable wrapping not-exist", err)
	}
	if err := s.Ready(t.Context()); err == nil {
		t.Error("Ready = nil with vuls's generation gone")
	}

	publishFeed(t, root, FeedVuls, currentCPEs(parityEntry{"Acme Gadget 2.0", "cpe:2.3:a:acme:gadget:2.0:*:*:*:*:*:*:*"}))
	pairs, err := s.ListPairs(t.Context())
	if err != nil || !slices.Contains(pairs, CpeVendorProduct{Vendor: "acme", Product: "gadget"}) {
		t.Errorf("ListPairs after a new publish = %v, %v; want acme/gadget", pairs, err)
	}
	if err := s.Ready(t.Context()); err != nil {
		t.Errorf("Ready after a new publish = %v", err)
	}
}

// builds counts the list-cache build log lines for entry.
func builds(logs *syncBuffer, entry string) int {
	return strings.Count(logs.String(), `"entry":"`+entry+`"`)
}

// syncBuffer is a log sink safe for concurrent writes.
type syncBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// Spec section 5, "List caches": the lists are stamped by the generations
// they read, so a republish is seen on the next request and each list is
// built once per generation tuple.
func TestListsFollowGeneration(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, FeedNVD, FeedVuls)
	logs := &syncBuffer{}
	s := NewStore(root, allCPEFeeds, slog.New(slog.NewJSONHandler(logs, nil)))
	t.Cleanup(s.Close)
	gadget := CpeVendorProduct{Vendor: "acme", Product: "gadget"}

	pairs, err := s.ListPairs(t.Context())
	if err != nil || slices.Contains(pairs, gadget) {
		t.Fatalf("ListPairs = %v, %v", pairs, err)
	}
	if _, err := s.ListPairs(t.Context()); err != nil || builds(logs, pairsKey) != 1 {
		t.Fatalf("two ListPairs on one generation built the pairs %d times (err %v), want 1", builds(logs, pairsKey), err)
	}

	vuls := parityFeed(FeedVuls)
	vuls.CPEs = append(vuls.CPEs, models.FetchedCPE{Title: "Acme Gadget 2.0", CPEs: []string{"cpe:2.3:a:acme:gadget:2.0:*:*:*:*:*:*:*"}})
	publishFeed(t, root, FeedVuls, vuls)
	pairs, err = s.ListPairs(t.Context())
	if err != nil || !slices.Contains(pairs, gadget) {
		t.Errorf("ListPairs after the republish = %v, %v; want acme/gadget", pairs, err)
	}
	if n := builds(logs, pairsKey); n != 2 {
		t.Errorf("the pairs were built %d times after the republish, want 2", n)
	}
	if _, err := s.ListPairs(t.Context()); err != nil || builds(logs, pairsKey) != 2 {
		t.Errorf("a third ListPairs built the pairs again (%d builds, err %v)", builds(logs, pairsKey), err)
	}
}

// Phase 3 final review, finding 1: one ingest cpe run publishes nvd, then
// vuls. A request whose view was taken between the two holds a tuple
// (nvd new, vuls old) the cache never saw, and asks only after the full new
// tuple was built. It gets a value built for it alone; the cache stays on
// the new tuple, so later requests get its lists, with no rebuild.
func TestListsIgnoreIntermediateView(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, FeedNVD, FeedVuls)
	logs := &syncBuffer{}
	s := NewStore(root, allCPEFeeds, slog.New(slog.NewJSONHandler(logs, nil)))
	t.Cleanup(s.Close)
	pairBuilds := func() int { return strings.Count(logs.String(), `"entry":"`+pairPrefix) }

	pairs, err := s.ListPairs(t.Context())
	if err != nil || len(pairs) == 0 {
		t.Fatalf("ListPairs = %v, %v", pairs, err)
	}
	p := pairs[0]
	if _, err := s.ListEntries(t.Context(), p.Vendor, p.Product); err != nil {
		t.Fatal(err)
	}

	publishParity(t, root, FeedNVD)
	mid, err := s.acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer mid.release()
	publishParity(t, root, FeedVuls)
	if pairs, err = s.ListPairs(t.Context()); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListEntries(t.Context(), p.Vendor, p.Product); err != nil {
		t.Fatal(err)
	}
	if builds(logs, pairsKey) != 2 || pairBuilds() != 2 {
		t.Fatalf("builds over two tuples: pairs %d, pair lists %d; want 2 each", builds(logs, pairsKey), pairBuilds())
	}

	marker := []CpeVendorProduct{{Vendor: "from-the-intermediate-view"}}
	v, built, err := s.lists.GetAt(t.Context(), mid.stamp(), pairsKey, func(context.Context) (any, int, error) {
		return marker, 1, nil
	})
	if err != nil || !slices.Equal(v.([]CpeVendorProduct), marker) || !built.Equal(mid.stamp()) {
		t.Fatalf("GetAt on the intermediate view = %v at %v, %v; want its own build", v, built, err)
	}

	for range 3 {
		got, err := s.ListPairs(t.Context())
		if err != nil || !slices.Equal(got, pairs) {
			t.Errorf("ListPairs after the intermediate view = %v, %v; want the new tuple's pairs", got, err)
		}
		if _, err := s.ListEntries(t.Context(), p.Vendor, p.Product); err != nil {
			t.Error(err)
		}
	}
	if n := builds(logs, pairsKey); n != 3 {
		t.Errorf("pairs built %d times, want 3: two tuples and the intermediate view's own", n)
	}
	if n := pairBuilds(); n != 2 {
		t.Errorf("pair lists built %d times, want 2: the new tuple's list was not kept", n)
	}
}

// Each feed's install number sits at its index in the enabled feeds, and a
// feed with nothing published has 0.
func TestViewStampOrder(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, FeedVuls)
	s := newTestStore(t, root, allCPEFeeds)
	v, err := s.acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer v.release()
	if got, want := v.stamp().Order, []uint64{0, 1, 0}; !slices.Equal(got, want) {
		t.Errorf("stamp Order = %v, want %v", got, want)
	}
}

// retitled is the vuls parity feed with "Vuls Only Tool"'s CPE under
// another title.
func retitled() models.FetchedCPEs {
	vuls := parityFeed(FeedVuls)
	for i := range vuls.CPEs {
		if vuls.CPEs[i].Title == "Vuls Only Tool" {
			vuls.CPEs[i].Title = "Vuls Renamed Tool"
		}
	}
	return vuls
}

var vulsOnlyMatch = []CpeMatch{{
	Title: "Vuls Only Tool", Score: 1,
	URI: "cpe:/a:vulsio:only_tool:1.0", FormattedString: "cpe:2.3:a:vulsio:only_tool:1.0:*:*:*:*:*:*:*",
}}

// Review focus 3: a republish lands between the ranking and the read of the
// ranked titles' CPEs. That response comes wholly from generation 1; the
// next search ranks generation 2's titles, and the title list is built once
// per generation.
func TestSearchDuringRepublish(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, FeedNVD, FeedVuls)
	logs := &syncBuffer{}
	s := NewStore(root, allCPEFeeds, slog.New(slog.NewJSONHandler(logs, nil)))
	t.Cleanup(s.Close)
	g1 := generation(t, root, FeedVuls)
	s.betweenReads = func() {
		s.betweenReads = nil
		publishFeed(t, root, FeedVuls, retitled())
	}

	got, err := s.Search(t.Context(), "Vuls Only Tool", 1)
	if err != nil || !slices.Equal(got, vulsOnlyMatch) {
		t.Fatalf("the search across the republish = %+v, %v; want generation 1's %+v", got, err, vulsOnlyMatch)
	}
	if generation(t, root, FeedVuls) == g1 {
		t.Fatal("betweenReads did not republish vuls")
	}

	got, err = s.Search(t.Context(), "Vuls Renamed Tool", 1)
	if err != nil || len(got) != 1 || got[0].Title != "Vuls Renamed Tool" || got[0].Score != 1 {
		t.Errorf("the next search = %+v, %v; want generation 2's title", got, err)
	}
	for _, m := range mustSearch(t, s, "Vuls Only Tool", 50) {
		if m.Title == "Vuls Only Tool" {
			t.Errorf("generation 1's title is still ranked: %+v", m)
		}
	}
	if n := builds(logs, titlesKey); n != 2 {
		t.Errorf("the titles were built %d times over two generations, want 2", n)
	}
}

func mustSearch(t *testing.T, s *Store, query string, limit int) []CpeMatch {
	t.Helper()
	got, err := s.Search(t.Context(), query, limit)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// Phase 3 ruling F2: a request holding generation 1 asks the title cache
// after another request has built generation 2's titles. The cache answers
// with generation 2's list, so the search ranks generation 1's own titles
// uncached rather than reading generation 1's CPEs for generation 2's
// titles.
func TestSearchRanksOwnGeneration(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, FeedNVD, FeedVuls)
	logs := &syncBuffer{}
	s := NewStore(root, allCPEFeeds, slog.New(slog.NewJSONHandler(logs, nil)))
	t.Cleanup(s.Close)
	mustSearch(t, s, "Go", 1) // the cache now holds generation 1's titles

	v1, err := s.acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer v1.release()
	publishFeed(t, root, FeedVuls, retitled())
	mustSearch(t, s, "Go", 1) // builds generation 2's titles
	if n := builds(logs, titlesKey); n != 2 {
		t.Fatalf("titles built %d times, want once per generation", n)
	}

	got, err := s.search(t.Context(), v1, "Vuls Only Tool", 1)
	if err != nil || !slices.Equal(got, vulsOnlyMatch) {
		t.Errorf("generation 1's search after generation 2's titles were cached = %+v, %v; want %+v", got, err, vulsOnlyMatch)
	}
	if n := builds(logs, titlesKey); n != 2 {
		t.Errorf("the uncached ranking was kept in the cache (%d builds)", n)
	}
}

// Review focus 4: a listCpes walk at limit 1 is paused, and nvd republishes
// with an entry that sorts before the cursor. The next page is the entry
// after the cursor's key, with no 422 and no repeat: keys are content.
func TestCursorAcrossRepublish(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, parityFeedOrder...)
	s := newTestStore(t, root, allCPEFeeds)
	h := cpeHandler(t, s)
	const path = "/v1/cpes/linux/linux_kernel?limit=1"

	var page struct {
		Items      []CpeEntry `json:"items"`
		NextCursor string     `json:"nextCursor"`
	}
	get := func(p string) {
		t.Helper()
		status, body := parityGet(t, h, p)
		if status != http.StatusOK {
			t.Fatalf("GET %s = %d %s", p, status, body)
		}
		page.Items, page.NextCursor = nil, ""
		if err := json.Unmarshal(body, &page); err != nil {
			t.Fatal(err)
		}
	}
	get(path)
	for range 2 {
		get(path + "&cursor=" + page.NextCursor)
	}
	third := page.Items[0]
	cursor := page.NextCursor

	nvd := parityFeed(FeedNVD)
	nvd.CPEs = append(nvd.CPEs, models.FetchedCPE{Title: "Linux Kernel", CPEs: []string{"cpe:2.3:o:linux:linux_kernel:6.0.0:*:*:*:*:*:*:*"}})
	publishFeed(t, root, FeedNVD, nvd)

	all, err := s.ListEntries(t.Context(), "linux", "linux_kernel")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.ContainsFunc(all, func(e CpeEntry) bool { return e.URI == "cpe:/o:linux:linux_kernel:6.0.0" }) {
		t.Fatalf("the republished list lacks 6.0.0: %v", all)
	}
	i := slices.IndexFunc(all, func(e CpeEntry) bool { return entryOrder.Key(e) > entryOrder.Key(third) })
	if i < 0 || entryOrder.Key(all[0]) >= entryOrder.Key(third) {
		t.Fatalf("the fixture puts no entry on both sides of %v", third)
	}
	get(path + "&cursor=" + cursor)
	if len(page.Items) != 1 || page.Items[0] != all[i] {
		t.Errorf("the page after the republish = %+v, want %+v (the entry after %+v)", page.Items, all[i], third)
	}
}

// marked is a vuls fetch of generation n: the pair marker/tool with one
// version n, and the pair marker/tool_g<n>, both under the title
// "Marker Tool g<n>".
func marked(n int) models.FetchedCPEs {
	title := fmt.Sprintf("Marker Tool g%d", n)
	return currentCPEs(
		parityEntry{title, fmt.Sprintf("cpe:2.3:a:marker:tool:%d:*:*:*:*:*:*:*", n)},
		parityEntry{title, fmt.Sprintf("cpe:2.3:a:marker:tool_g%d:1.0:*:*:*:*:*:*:*", n)},
	)
}

// markers returns the generation markers a response holds: the n of every
// tool_g<n> pair, tool version, or title "Marker Tool g<n>".
func markers(pairs []CpeVendorProduct, entries []CpeEntry, matches []CpeMatch) map[string]bool {
	out := map[string]bool{}
	for _, p := range pairs {
		if n, ok := strings.CutPrefix(p.Product, "tool_g"); ok && p.Vendor == "marker" {
			out[n] = true
		}
	}
	for _, e := range entries {
		if n, ok := strings.CutPrefix(e.URI, "cpe:/a:marker:tool:"); ok {
			out[n] = true
		}
	}
	for _, m := range matches {
		if n, ok := strings.CutPrefix(m.Title, "Marker Tool g"); ok {
			out[n] = true
		}
		if n, ok := strings.CutPrefix(m.URI, "cpe:/a:marker:tool:"); ok {
			out[n] = true
		}
		if rest, ok := strings.CutPrefix(m.URI, "cpe:/a:marker:tool_g"); ok {
			out[strings.TrimSuffix(rest, ":1.0")] = true
		}
	}
	return out
}

// Spec Verification, "Generation safety" (phase 3 ruling F17): requests
// read continuously while vuls publishes ten generations. No read fails,
// and every response holds exactly one generation's marker.
func TestStoreConcurrentReads(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, FeedNVD)
	publishFeed(t, root, FeedVuls, marked(0))
	s := newTestStore(t, root, allCPEFeeds)

	ctx := t.Context()
	var stop atomic.Bool
	var reads atomic.Int64
	var seenMu sync.Mutex
	seen := map[string]bool{} // every generation a response came from
	var wg sync.WaitGroup
	errs := make(chan error, 64)
	report := func(err error) {
		select {
		case errs <- err:
		default:
		}
	}
	for range 16 {
		wg.Go(func() {
			for !stop.Load() {
				pairs, err := s.ListPairs(ctx)
				if err != nil {
					report(fmt.Errorf("ListPairs: %w", err))
					return
				}
				entries, err := s.ListEntries(ctx, "marker", "tool")
				if err != nil {
					report(fmt.Errorf("ListEntries: %w", err))
					return
				}
				matches, err := s.Search(ctx, "Marker Tool g", 50)
				if err != nil {
					report(fmt.Errorf("Search: %w", err))
					return
				}
				for what, m := range map[string]map[string]bool{
					"pairs":   markers(pairs, nil, nil),
					"entries": markers(nil, entries, nil),
					"matches": markers(nil, nil, matches),
				} {
					if len(m) != 1 {
						report(fmt.Errorf("a %s response holds generation markers %v, want exactly one", what, m))
						return
					}
					seenMu.Lock()
					maps.Copy(seen, m)
					seenMu.Unlock()
				}
				reads.Add(1)
			}
		})
	}
	// The publishes are spread over the 2 s, so reads overlap each of them.
	start := time.Now()
	for n := 1; n <= 10; n++ {
		time.Sleep(time.Until(start.Add(time.Duration(n) * 180 * time.Millisecond)))
		publishFeed(t, root, FeedVuls, marked(n))
	}
	time.Sleep(time.Until(start.Add(2 * time.Second)))
	stop.Store(true)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	if reads.Load() == 0 {
		t.Error("no read completed")
	}
	// Responses from a single generation would hold one marker whatever
	// the store did.
	if len(seen) < 3 {
		t.Errorf("responses came from generations %v, want reads across the republishes", seen)
	}
	t.Logf("%d rounds of three reads, from generations %v", reads.Load(), slices.Sorted(maps.Keys(seen)))
}

// TEST-004 for cpe: serve's reads write nothing under storage.dir.
func TestStoreWritesNothing(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, parityFeedOrder...)
	publishSchema(t, root, FeedJVN, storeSchemaVersion+1) // a disabled feed's file
	before := treeState(t, root)
	s := newTestStore(t, root, defaultCPE)
	if _, _, _, errs := operations(t.Context(), s); errors.Join(errs...) != nil {
		t.Fatal(errors.Join(errs...))
	}
	if _, err := s.ListEntries(t.Context(), "linux", "linux_kernel"); err != nil {
		t.Fatal(err)
	}
	if err := s.Ready(t.Context()); err != nil {
		t.Fatal(err)
	}
	s.Close()
	if after := treeState(t, root); !slices.Equal(before, after) {
		t.Errorf("storage.dir changed under serve's reads:\nbefore %v\nafter  %v", before, after)
	}
}
