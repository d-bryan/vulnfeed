package cpe

import (
	"database/sql"
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// The oracle for the CPE reads, replayed from a recording:
// testdata/upstream/reads.golden holds go-cpe-dictionary's own
// GetVendorProducts, GetCpesByVendorProduct (per pair) and
// GetSimilarCpesByTitle (per title, at n 1 with edlib.Jaro) answers over the
// parity feeds, as go-cpe's SQLite driver gave them to the recorder
// (TestRecordUpstreamReads, last in commit ab8406a), for each feed alone, so
// no feed's rows go unchecked, and for every feed together. Our Store must answer every pair,
// every pair's CPEs and every title's CPEs the same. The recording keeps the
// oracle now that go-cpe's db package cannot link beside modernc.org/sqlite;
// it changes only on a go-cpe bump or a fixture change, re-recorded outside
// this tree as .claude/rules/upstream-cpe.md ("Re-recording reads.golden")
// says. Nothing in this file uses go-cpe's db package.

// readsGolden is the recording, one line per request:
// <feeds>\t<op>\t<key>\t<answer as JSON>, where feeds joins the case's feeds
// with "+", and key is "-" for GetVendorProducts, <vendor>/<product> for
// GetCpesByVendorProduct and the title for GetSimilarCpesByTitle.
var readsGolden = filepath.Join("testdata", "upstream", "reads.golden")

const (
	opPairs   = "GetVendorProducts"
	opEntries = "GetCpesByVendorProduct"
	opTitle   = "GetSimilarCpesByTitle"
	noKey     = "-"
)

// readCases are the feed sets the oracle loads, each alone and all together.
var readCases = [][]string{{FeedNVD}, {FeedVuls}, {FeedJVN}, parityFeedOrder}

// recordedSplit is a GetVendorProducts or GetCpesByVendorProduct answer:
// go-cpe's current and deprecated lists, each sorted so that a re-recording
// diffs only where go-cpe's answer changed. The comparison is by set.
type recordedSplit[T any] struct {
	Current    []T `json:"current"`
	Deprecated []T `json:"deprecated"`
}

// recordedRank is one entry of a GetSimilarCpesByTitle answer, its CPEs
// sorted.
type recordedRank struct {
	Title string   `json:"title"`
	CPEs  []string `json:"cpes"`
}

// recordedCase is one case's recorded answers.
type recordedCase struct {
	pairs   *recordedSplit[CpeVendorProduct]
	entries map[CpeVendorProduct]recordedSplit[string]
	titles  map[string][]recordedRank
}

// readRecorded reads the recording by case, failing t on a malformed or
// repeated line.
func readRecorded(t *testing.T) map[string]*recordedCase {
	t.Helper()
	b, err := os.ReadFile(readsGolden) //nolint:gosec // G304: this package's own testdata file
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]*recordedCase{}
	for i, l := range strings.Split(strings.TrimSuffix(string(b), "\n"), "\n") {
		f := strings.Split(l, "\t")
		if len(f) != 4 {
			t.Fatalf("%s line %d: not 4 tab-separated fields", readsGolden, i+1)
		}
		feeds, op, key, raw := f[0], f[1], f[2], []byte(f[3])
		c := out[feeds]
		if c == nil {
			c = &recordedCase{entries: map[CpeVendorProduct]recordedSplit[string]{}, titles: map[string][]recordedRank{}}
			out[feeds] = c
		}
		dup := false
		switch op {
		case opPairs:
			dup = c.pairs != nil
			c.pairs = &recordedSplit[CpeVendorProduct]{}
			err = json.Unmarshal(raw, c.pairs)
		case opEntries:
			vendor, product, _ := strings.Cut(key, "/")
			p := CpeVendorProduct{Vendor: vendor, Product: product}
			_, dup = c.entries[p]
			var v recordedSplit[string]
			err = json.Unmarshal(raw, &v)
			c.entries[p] = v
		case opTitle:
			_, dup = c.titles[key]
			var v []recordedRank
			err = json.Unmarshal(raw, &v)
			c.titles[key] = v
		default:
			t.Fatalf("%s line %d: unknown op %q", readsGolden, i+1, op)
		}
		if err != nil {
			t.Fatalf("%s line %d: %v", readsGolden, i+1, err)
		}
		if dup {
			t.Fatalf("%s line %d: %s %s %q recorded twice", readsGolden, i+1, feeds, op, key)
		}
	}
	return out
}

// likeOnlyItself fails t unless every pair's vendor and product, used as
// SQLite LIKE patterns the way go-cpe's GetCpesByVendorProduct uses them
// (no escape character, `_` and `%` wildcards, ASCII case folded), match
// that pair alone: only then is go-cpe's LIKE read an exact read the oracle
// can compare with our =.
func likeOnlyItself(t *testing.T, pairs []CpeVendorProduct) {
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

// sortedSet sorts and deduplicates a copy of v.
func sortedSet(v []string) []string {
	out := slices.Clone(v)
	slices.Sort(out)
	return slices.Compact(out)
}

func TestReadsMatchRecorded(t *testing.T) {
	golden := readRecorded(t)
	if len(golden) != len(readCases) {
		t.Errorf("%s holds %d cases, want %d: re-record go-cpe's answers", readsGolden, len(golden), len(readCases))
	}
	for _, feeds := range readCases {
		name := strings.Join(feeds, "+")
		t.Run(name, func(t *testing.T) {
			g := golden[name]
			if g == nil || g.pairs == nil {
				t.Fatalf("%s holds no %s answer for %s: re-record go-cpe's answers", readsGolden, opPairs, name)
			}
			root := t.TempDir()
			publishParity(t, root, feeds...)
			s := newTestStore(t, root, allCPEFeeds)
			v := viewOf(t, s)

			// Pairs: ours equal go-cpe's current and deprecated pairs as a set,
			// each once.
			want := map[CpeVendorProduct]bool{}
			var upstreamPairs []CpeVendorProduct
			for _, vp := range slices.Concat(g.pairs.Current, g.pairs.Deprecated) {
				if !want[vp] {
					upstreamPairs = append(upstreamPairs, vp)
				}
				want[vp] = true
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
			if len(g.entries) != len(want) {
				t.Errorf("%s holds %s answers for %d pairs, go-cpe has %d: re-record go-cpe's answers", readsGolden, opEntries, len(g.entries), len(want))
			}

			// Every pair's CPEs, split by deprecated, equal go-cpe's.
			likeOnlyItself(t, upstreamPairs)
			entries := 0
			for _, p := range pairs {
				w, ok := g.entries[p]
				if !ok {
					t.Errorf("%s/%s: no %s answer recorded", p.Vendor, p.Product, opEntries)
					continue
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
				if !slices.Equal(gotCur, sortedSet(w.Current)) || !slices.Equal(gotDep, sortedSet(w.Deprecated)) || len(got) == 0 {
					t.Errorf("%s/%s: current %v deprecated %v, go-cpe's %v %v", p.Vendor, p.Product, gotCur, gotDep, sortedSet(w.Current), sortedSet(w.Deprecated))
				}
				entries += len(got)
			}

			// Every title: go-cpe ranks it first for itself, and its CPEs
			// equal ours, through the search's own flattening and, where
			// they fit in one response, through Search. The recorded titles
			// are every title go-cpe's converter makes of the feeds.
			titles := mustTitles(t, v)
			if recorded := slices.Sorted(maps.Keys(g.titles)); !slices.Equal(sortedSet(titles), recorded) || len(titles) == 0 {
				t.Fatalf("titles %v, go-cpe's converter makes %v", sortedSet(titles), recorded)
			}
			for _, title := range titles {
				ranks := g.titles[title]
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
