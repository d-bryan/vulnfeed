package cpe

import (
	"database/sql"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hbollon/go-edlib"
	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/store"
)

// The oracle for the CPE reads, which replaces the PostgreSQL-backed
// TestReadsMatchUpstream: the parity feeds, inserted with go-cpe's own
// InsertCpes into go-cpe's own SQLite driver and published through LoadFile
// into our generations, answer every pair, every pair's CPEs and every
// title's CPEs the same through our Store as through go-cpe's
// GetVendorProducts, GetCpesByVendorProduct and GetSimilarCpesByTitle. It
// runs for each feed alone, so no feed's rows go unchecked, and for every
// feed together. go-cpe's db package is linked into this test binary only;
// `go list -deps ./internal/source/cpe` shows none. Phase 4 drops go-cpe's
// database drivers, and these comparisons then become recorded goldens.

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

// likeOnlyItself fails t unless every pair's vendor and product, used as
// SQLite LIKE patterns the way go-cpe's GetCpesByVendorProduct uses them
// (no escape character, `_` and `%` wildcards, ASCII case folded), match
// that pair alone: only then is go-cpe's LIKE read an exact read the oracle
// can compare with our =.
func likeOnlyItself(t *testing.T, pairs []models.VendorProduct) {
	t.Helper()
	db, err := sql.Open(store.Driver, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }() // in memory: nothing to lose
	like := func(value, pattern string) bool {
		var ok bool
		if err := db.QueryRowContext(t.Context(), "SELECT ? LIKE ?", value, pattern).Scan(&ok); err != nil {
			t.Fatal(err)
		}
		return ok
	}
	for _, p := range pairs {
		for _, o := range pairs {
			if o != p && like(o.Vendor, p.Vendor) && like(o.Product, p.Product) {
				t.Fatalf("%s/%s, as a LIKE pattern, also matches %s/%s: go-cpe's read is not exact", p.Vendor, p.Product, o.Vendor, o.Product)
			}
		}
	}
}

func TestReadsMatchUpstream(t *testing.T) {
	cases := [][]string{{FeedNVD}, {FeedVuls}, {FeedJVN}, parityFeedOrder}
	for _, feeds := range cases {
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
			var upstreamPairs []models.VendorProduct
			for _, vp := range slices.Concat(cur, dep) {
				if !want[CpeVendorProduct(vp)] {
					upstreamPairs = append(upstreamPairs, vp)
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

// sortedSet sorts and deduplicates a copy of v.
func sortedSet(v []string) []string {
	out := slices.Clone(v)
	slices.Sort(out)
	return slices.Compact(out)
}
