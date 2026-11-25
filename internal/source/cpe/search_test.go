package cpe

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/hbollon/go-edlib"
)

var searchTitles = []string{
	"Go Programming Language amd64 go1.3rc1",
	"Go 1.4",
	"Go 1.3",
	"Linux Kernel 6.1",
	"Linux Kernel 6.2",
	"Acme Multi Tool 1.0",
}

// Spec cpe-source, "Search CPEs by title": scenario "Exact title".
func TestSearchExactTitleScoresOne(t *testing.T) {
	got := rankTitles("Linux Kernel 6.1", searchTitles, 1, 4)
	if len(got) != 1 || got[0].title != "Linux Kernel 6.1" || got[0].score != 1 {
		t.Errorf("rank = %+v, want Linux Kernel 6.1 with score 1", got)
	}
}

// Spec cpe-source, "Search CPEs by title": score descending, then title,
// then uri, and the same order on every call (scenario "Ties ordered by
// title").
func TestSearchOrder(t *testing.T) {
	// "Go 1.3" and "Go 1.4" score the same against "Go 1.x".
	ranked := rankTitles("Go 1.x", searchTitles, 50, 3)
	for i := 1; i < len(ranked); i++ {
		a, b := ranked[i-1], ranked[i]
		if a.score < b.score || (a.score == b.score && a.title >= b.title) {
			t.Fatalf("rank %d (%+v) before %d (%+v) breaks score-then-title order", i-1, a, i, b)
		}
	}
	idx13, idx14 := indexOf(ranked, "Go 1.3"), indexOf(ranked, "Go 1.4")
	if idx13 < 0 || idx14 != idx13+1 || ranked[idx13].score != ranked[idx14].score {
		t.Fatalf("tied titles Go 1.3 and Go 1.4 not adjacent in title order: %+v", ranked)
	}
	for range 20 {
		if again := rankTitles("Go 1.x", shuffled(searchTitles), 50, 3); !slices.Equal(again, ranked) {
			t.Fatalf("rank changed between calls: %+v then %+v", ranked, again)
		}
	}

	cpes := []titleCpe{
		{title: "Go 1.4", cpeRow: cpeRow{uri: "cpe:/a:golang:go:1.4", fs: "b", deprecated: true}},
		{title: "Go 1.4", cpeRow: cpeRow{uri: "cpe:/a:golang:go:1.4", fs: "b"}},
		{title: "Go 1.3", cpeRow: cpeRow{uri: "cpe:/a:golang:go:1.3", fs: "a"}},
		{title: "Go 1.4", cpeRow: cpeRow{uri: "cpe:/a:golang:go:1.4.1", fs: "c"}},
	}
	got := flatten([]scored{{"Go 1.3", 0.9}, {"Go 1.4", 0.9}}, cpes, 50)
	var uris []string
	for _, m := range got {
		uris = append(uris, fmt.Sprintf("%s %s %v %v", m.Title, m.URI, m.Deprecated, m.Score))
	}
	want := []string{
		"Go 1.3 cpe:/a:golang:go:1.3 false 0.9",
		"Go 1.4 cpe:/a:golang:go:1.4 false 0.9",
		"Go 1.4 cpe:/a:golang:go:1.4 true 0.9",
		"Go 1.4 cpe:/a:golang:go:1.4.1 false 0.9",
	}
	if !slices.Equal(uris, want) {
		t.Errorf("matches =\n%v\nwant\n%v", uris, want)
	}
}

// Spec cpe-source, "Search CPEs by title": scenario "Nothing similar". A
// title sharing no character with the query scores 0 and is dropped.
func TestSearchDropsZeroScores(t *testing.T) {
	if got := rankTitles("ZZZ", []string{"abc", "def"}, 50, 2); len(got) != 0 {
		t.Errorf("rank = %+v, want no matches", got)
	}
	if got := rankTitles("abc", []string{"xyz", "abd"}, 50, 2); len(got) != 1 || got[0].title != "abd" {
		t.Errorf("rank = %+v, want only abd", got)
	}
}

// Spec cpe-source, "Search CPEs by title": scenario "Limit counts CPEs".
// The top limit titles are flattened, each title's CPEs together, and the
// list is cut at limit items.
func TestSearchLimitCountsItems(t *testing.T) {
	ranked := []scored{{"a", 0.9}, {"b", 0.8}, {"c", 0.7}}
	cpes := []titleCpe{
		{title: "a", cpeRow: cpeRow{uri: "cpe:/a:x:a1"}},
		{title: "a", cpeRow: cpeRow{uri: "cpe:/a:x:a2"}},
		{title: "b", cpeRow: cpeRow{uri: "cpe:/a:x:b1"}},
		{title: "b", cpeRow: cpeRow{uri: "cpe:/a:x:b2"}},
		{title: "c", cpeRow: cpeRow{uri: "cpe:/a:x:c1"}},
	}
	got := flatten(ranked, cpes, 3)
	var uris []string
	for _, m := range got {
		uris = append(uris, m.URI)
	}
	if want := []string{"cpe:/a:x:a1", "cpe:/a:x:a2", "cpe:/a:x:b1"}; !slices.Equal(uris, want) {
		t.Errorf("matches = %v, want %v", uris, want)
	}
}

// Design D8: the chunked parallel scan returns what one goroutine scoring
// every title with edlib.StringsSimilarity(..., edlib.Jaro) returns.
func TestSearchParallelMatchesSerial(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // G404: a seeded, reproducible test input
	words := []string{"linux", "kernel", "go", "golang", "acme", "tool", "server", "1.0", "2.3", "amd64", "x"}
	titles := make([]string, 5000)
	for i := range titles {
		n := 1 + r.IntN(5)
		var s string
		for j := range n {
			if j > 0 {
				s += " "
			}
			s += words[r.IntN(len(words))]
		}
		titles[i] = fmt.Sprintf("%s %d", s, r.IntN(50))
	}
	// The title set is distinct, as the cached one is.
	slices.Sort(titles)
	titles = slices.Compact(titles)
	for _, q := range []string{"linux kernel", "go 1.0", "acme tool server 7"} {
		for _, limit := range []int{1, 7, 50} {
			want := serialRank(t, q, titles, limit)
			for _, workers := range []int{1, 3, 8, 64} {
				if got := rankTitles(q, titles, limit, workers); !slices.Equal(got, want) {
					t.Fatalf("%q limit %d, %d workers: parallel %+v, serial %+v", q, limit, workers, got, want)
				}
			}
		}
	}
}

// serialRank scores every distinct title, drops zeros, sorts by score then
// title, and keeps n.
func serialRank(t *testing.T, query string, titles []string, n int) []scored {
	t.Helper()
	var all []scored
	seen := map[string]bool{}
	for _, title := range titles {
		if seen[title] {
			continue
		}
		seen[title] = true
		s, err := edlib.StringsSimilarity(query, title, edlib.Jaro)
		if err != nil {
			t.Fatal(err)
		}
		if s > 0 {
			all = append(all, scored{title, s})
		}
	}
	slices.SortFunc(all, compareScored)
	return all[:min(n, len(all))]
}

func indexOf(s []scored, title string) int {
	return slices.IndexFunc(s, func(x scored) bool { return x.title == title })
}

func shuffled(s []string) []string {
	out := slices.Clone(s)
	rand.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] }) //nolint:gosec // G404: test input order
	return out
}
