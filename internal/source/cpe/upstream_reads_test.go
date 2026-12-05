package cpe

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hbollon/go-edlib"
	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	"github.com/vulsio/go-cpe-dictionary/models"
)

// The live half of the CPE read oracle: the parity feeds, inserted with
// go-cpe's own InsertCpes into go-cpe's own SQLite driver, answer through
// go-cpe's GetVendorProducts, GetCpesByVendorProduct and
// GetSimilarCpesByTitle. TestRecordUpstreamReads records those answers into
// testdata/upstream/reads.golden, which recorded_reads_test.go replays
// against our Store; TestReadsMatchUpstream compares our Store with go-cpe's
// driver directly. go-cpe's db package is linked into this test binary only;
// `go list -deps ./internal/source/cpe` shows none. Only this file uses
// go-cpe's drivers, and it goes when they leave the test binaries: the
// recording then keeps the oracle.

// upstreamCPEs inserts the parity fixture of each feed into go-cpe's own
// SQLite driver and returns it.
func upstreamCPEs(t *testing.T, feeds []string) cpedb.DB {
	t.Helper()
	upstreamSettings(t) // InsertCpes converts, and the converter reads threads
	lite, err := cpedb.NewDB("sqlite3", filepath.Join(t.TempDir(), "go-cpe.sqlite3"), false, cpedb.Option{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lite.CloseDB() }) // a test database: nothing to report
	for _, f := range feeds {
		if err := lite.InsertCpes(fetchTypes[f], parityFeed(f)); err != nil {
			t.Fatalf("go-cpe InsertCpes %s: %v", f, err)
		}
	}
	return lite
}

// upstreamTitles is every distinct non-empty title go-cpe's converter makes
// of feeds' parity fixtures.
func upstreamTitles(t *testing.T, feeds []string) []string {
	t.Helper()
	upstreamSettings(t)
	titles := map[string]bool{}
	for _, f := range feeds {
		fx := parityFeed(f)
		for _, l := range []struct {
			entries    []models.FetchedCPE
			deprecated bool
		}{{fx.CPEs, false}, {fx.Deprecated, true}} {
			for _, r := range models.ConvertToModels(l.entries, fetchTypes[f], l.deprecated) {
				if r.Title != "" {
					titles[r.Title] = true
				}
			}
		}
	}
	return slices.Sorted(maps.Keys(titles))
}

// sortedPairs is go-cpe's pairs as ours, sorted by vendor, then product.
func sortedPairs(vps []models.VendorProduct) []CpeVendorProduct {
	out := make([]CpeVendorProduct, len(vps))
	for i, vp := range vps {
		out[i] = CpeVendorProduct(vp)
	}
	slices.SortFunc(out, func(a, b CpeVendorProduct) int {
		return strings.Compare(a.Vendor+"\x00"+a.Product, b.Vendor+"\x00"+b.Product)
	})
	return out
}

// goldenLine is one recorded answer as a golden line. A field holding a tab
// or a newline would make the golden ambiguous, so it fails t.
func goldenLine(t *testing.T, feeds, op, key string, answer any) string {
	t.Helper()
	if strings.ContainsAny(feeds+op+key, "\t\n") {
		t.Fatalf("%s %s %q: a field the golden cannot hold", feeds, op, key)
	}
	b, err := json.Marshal(answer)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Join([]string{feeds, op, key, string(b)}, "\t")
}

// goldenPairKey is a pair as a golden key. The replay splits it at the first
// "/", so a vendor holding one fails t.
func goldenPairKey(t *testing.T, p CpeVendorProduct) string {
	t.Helper()
	if strings.Contains(p.Vendor, "/") {
		t.Fatalf("vendor %q holds the golden's pair separator", p.Vendor)
	}
	return p.Vendor + "/" + p.Product
}

// With VULNFEED_RECORD_UPSTREAM=1 it rewrites reads.golden with go-cpe's
// answers for every case: its pairs, every pair's CPEs, and its best match
// for every title its converter makes; otherwise it skips.
func TestRecordUpstreamReads(t *testing.T) {
	if os.Getenv("VULNFEED_RECORD_UPSTREAM") != "1" {
		t.Skip("set VULNFEED_RECORD_UPSTREAM=1 to re-record " + readsGolden)
	}
	var lines []string
	for _, feeds := range readCases {
		name := strings.Join(feeds, "+")
		lite := upstreamCPEs(t, feeds)
		cur, dep, err := lite.GetVendorProducts()
		if err != nil {
			t.Fatal(err)
		}
		pairs := recordedSplit[CpeVendorProduct]{Current: sortedPairs(cur), Deprecated: sortedPairs(dep)}
		lines = append(lines, goldenLine(t, name, opPairs, noKey, pairs))
		for _, p := range slices.Compact(sortedPairs(slices.Concat(cur, dep))) {
			cur, dep, err := lite.GetCpesByVendorProduct(p.Vendor, p.Product)
			if err != nil {
				t.Fatal(err)
			}
			split := recordedSplit[string]{Current: slices.Sorted(slices.Values(cur)), Deprecated: slices.Sorted(slices.Values(dep))}
			lines = append(lines, goldenLine(t, name, opEntries, goldenPairKey(t, p), split))
		}
		for _, title := range upstreamTitles(t, feeds) {
			ranks, err := lite.GetSimilarCpesByTitle(title, 1, edlib.Jaro)
			if err != nil {
				t.Fatal(err)
			}
			rec := make([]recordedRank, len(ranks))
			for i, r := range ranks {
				rec[i] = recordedRank{Title: r.Title, CPEs: slices.Sorted(slices.Values(r.CPEs))}
			}
			lines = append(lines, goldenLine(t, name, opTitle, title, rec))
		}
	}
	if err := os.MkdirAll(filepath.Dir(readsGolden), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(readsGolden, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Logf("recorded %d requests to %s", len(lines), readsGolden)
}

func TestReadsMatchUpstream(t *testing.T) {
	for _, feeds := range readCases {
		t.Run(strings.Join(feeds, "+"), func(t *testing.T) {
			lite := upstreamCPEs(t, feeds)
			root := t.TempDir()
			publishParity(t, root, feeds...)
			s := newTestStore(t, root, allCPEFeeds)
			v := viewOf(t, s)

			// Pairs: ours equal go-cpe's current and deprecated pairs as a set,
			// each once.
			cur, dep, err := lite.GetVendorProducts()
			if err != nil {
				t.Fatal(err)
			}
			want := map[CpeVendorProduct]bool{}
			var upstreamPairs []CpeVendorProduct
			for _, vp := range slices.Concat(cur, dep) {
				if !want[CpeVendorProduct(vp)] {
					upstreamPairs = append(upstreamPairs, CpeVendorProduct(vp))
				}
				want[CpeVendorProduct(vp)] = true
			}
			pairs, err := s.ListPairs(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if len(pairs) == 0 || len(pairs) != len(want) {
				t.Errorf("pairs = %v, go-cpe's = %v", pairs, slices.Collect(maps.Keys(want)))
			}
			for _, p := range pairs {
				if !want[p] {
					t.Errorf("pair %v is not go-cpe's", p)
				}
			}

			// Every pair's CPEs, split by deprecated, equal go-cpe's.
			likeOnlyItself(t, upstreamPairs)
			entries := 0
			for _, p := range pairs {
				wantCur, wantDep, err := lite.GetCpesByVendorProduct(p.Vendor, p.Product)
				if err != nil {
					t.Fatal(err)
				}
				got, err := s.ListEntries(t.Context(), p.Vendor, p.Product)
				if err != nil {
					t.Fatal(err)
				}
				var gotCur, gotDep []string
				for _, e := range got {
					if e.Deprecated {
						gotDep = append(gotDep, e.URI)
					} else {
						gotCur = append(gotCur, e.URI)
					}
				}
				if !slices.Equal(gotCur, sortedSet(wantCur)) || !slices.Equal(gotDep, sortedSet(wantDep)) || len(got) == 0 {
					t.Errorf("%s/%s: current %v deprecated %v, go-cpe's %v %v", p.Vendor, p.Product, gotCur, gotDep, sortedSet(wantCur), sortedSet(wantDep))
				}
				entries += len(got)
			}

			// Every title: go-cpe ranks it first for itself, and its CPEs
			// equal ours, through the search's own flattening and, where
			// they fit in one response, through Search.
			titles := mustTitles(t, v)
			if !slices.Equal(sortedSet(titles), upstreamTitles(t, feeds)) || len(titles) == 0 {
				t.Fatalf("titles %v, go-cpe's converter makes %v", sortedSet(titles), upstreamTitles(t, feeds))
			}
			for _, title := range titles {
				ranks, err := lite.GetSimilarCpesByTitle(title, 1, edlib.Jaro)
				if err != nil {
					t.Fatal(err)
				}
				if len(ranks) != 1 || ranks[0].Title != title {
					t.Fatalf("go-cpe's best match for %q = %+v, want the title itself", title, ranks)
				}
				wantURIs := sortedSet(ranks[0].CPEs)
				rows := mustTitleCPEs(t, v, []string{title})
				var ours []string
				for _, m := range flatten([]scored{{title: title, score: 1}}, rows, len(rows)+1) {
					ours = append(ours, m.URI)
				}
				if !slices.Equal(sortedSet(ours), wantURIs) || len(ours) == 0 {
					t.Errorf("CPEs of %q = %v, go-cpe's = %v", title, sortedSet(ours), wantURIs)
				}
				var searched []string
				for _, m := range mustSearch(t, s, title, 50) {
					if m.Title == title {
						searched = append(searched, m.URI)
					}
				}
				if len(ours) <= 50 && !slices.Equal(sortedSet(searched), wantURIs) {
					t.Errorf("Search(%q) gives %v of the title, go-cpe's = %v", title, sortedSet(searched), wantURIs)
				}
			}
			t.Logf("compared %d pairs, %d CPEs of pairs and %d titles", len(pairs), entries, len(titles))
		})
	}
}
