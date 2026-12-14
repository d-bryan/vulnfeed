package cpe

import (
	"slices"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/source/cpe/sqlitedb"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// viewOf acquires a view of s, released when t ends.
func viewOf(t *testing.T, s *Store) *view {
	t.Helper()
	v, err := s.acquire(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(v.release)
	return v
}

func mustPairs(t *testing.T, v *view) []pairRow {
	t.Helper()
	got, err := v.pairs(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func mustEntries(t *testing.T, v *view, vendor, product string) []cpeRow {
	t.Helper()
	got, err := v.entries(t.Context(), vendor, product)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func mustTitles(t *testing.T, v *view) []string {
	t.Helper()
	got, err := v.titles(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func mustTitleCPEs(t *testing.T, v *view, titles []string) []titleCpe {
	t.Helper()
	got, err := v.titleCPEs(t.Context(), titles)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// Spec cpe-source, "Disabled CPE feeds look empty": scenario "Disabled feed
// with old rows" at the read level (BR-002). vuls has a published file but
// is disabled, so none of its rows is read; with every feed disabled,
// nothing is.
func TestReadsMaskDisabledFeeds(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, parityFeedOrder...)
	v := viewOf(t, newTestStore(t, root, config.CPESource{NVD: true, JVN: true}))

	for _, p := range mustPairs(t, v) {
		if p.vendor == "vulsio" {
			t.Errorf("pair %v comes from the disabled vuls feed", p)
		}
	}
	want := []cpeRow{{uri: "cpe:/a:golang:go:1.4", fs: "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*", deprecated: true}}
	if got := mustEntries(t, v, "golang", "go"); !slices.Equal(got, want) {
		t.Errorf("golang/go = %+v, want only nvd's deprecated 1.4 %+v", got, want)
	}
	titles := mustTitles(t, v)
	for _, title := range []string{"Vuls Only Tool", "Go Programming Language amd64 go1.3rc1"} {
		if slices.Contains(titles, title) {
			t.Errorf("title %q comes from the disabled vuls feed", title)
		}
	}
	if got := mustTitleCPEs(t, v, []string{"Vuls Only Tool"}); len(got) != 0 {
		t.Errorf("CPEs of a vuls-only title = %v, want none", got)
	}

	none := viewOf(t, newTestStore(t, root, config.CPESource{}))
	if !none.empty() || len(mustPairs(t, none)) != 0 || len(mustEntries(t, none, "golang", "go")) != 0 ||
		len(mustTitles(t, none)) != 0 || len(mustTitleCPEs(t, none, []string{"Go 1.4"})) != 0 {
		t.Error("with every feed disabled, a read returned rows")
	}
}

// Spec cpe-source, "List the CPEs of a pair": scenario "Wildcards are
// literal". Vendor and product are matched with =, never LIKE, and as
// upstream stores them (WFN escapes kept).
func TestReadsWildcardsLiteral(t *testing.T) {
	root := t.TempDir()
	publishParity(t, root, parityFeedOrder...)
	s := newTestStore(t, root, allCPEFeeds)
	if got, err := s.ListEntries(t.Context(), "linux", "linux_kernel"); err != nil || len(got) != 120 {
		t.Fatalf("linux/linux_kernel = %d entries, %v; want 120", len(got), err)
	}
	v := viewOf(t, s)
	for _, product := range []string{"linux%", "linux_kerne_", "%"} {
		if got := mustEntries(t, v, "linux", product); len(got) != 0 {
			t.Errorf("linux/%s = %v, want none", product, got)
		}
	}
	got, err := s.ListEntries(t.Context(), "acme", `multi\-tool`)
	want := []CpeEntry{
		{URI: "cpe:/a:acme:multi-tool:1.0", FormattedString: "cpe:2.3:a:acme:multi-tool:1.0:*:*:*:*:*:*:*"},
		{URI: "cpe:/a:acme:multi-tool:2.0", FormattedString: "cpe:2.3:a:acme:multi-tool:2.0:*:*:*:*:*:*:*"},
	}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf(`acme/multi\-tool = %+v, %v; want the jvn and the vuls CPE %+v`, got, err, want)
	}
}

// publishRows publishes rows as feed's generation, bypassing the converter,
// in the order given.
func publishRows(t *testing.T, root, feed string, rows ...sqlitedb.InsertCpeParams) {
	t.Helper()
	ctx := t.Context()
	b, err := store.NewBuild(ctx, root, Name, storeItem(feed))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.DB.ExecContext(ctx, schemaSQL); err != nil {
		t.Fatal(err)
	}
	q := sqlitedb.New(b.DB)
	for _, r := range rows {
		if err := q.InsertCpe(ctx, r); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.Publish(ctx, store.Meta{Module: Name, Item: storeItem(feed), SchemaVersion: storeSchemaVersion, Records: int64(len(rows))}); err != nil {
		t.Fatal(err)
	}
}

// Global constraints, Order: the one free choice, which formatted string a
// repeated (uri, deprecated) keeps, is fixed. The first feed in feed order
// wins, then the smallest formatted string in byte order, in a pair's list
// and in a search alike.
func TestEntriesDuplicateKeyIsFixed(t *testing.T) {
	root := t.TempDir()
	row := func(fs string) sqlitedb.InsertCpeParams {
		return sqlitedb.InsertCpeParams{Vendor: "dup", Product: "x", CpeUri: "cpe:/a:dup:x:1.0", CpeFs: fs, Title: "Dup X 1.0"}
	}
	// Inserted largest first, so the smallest is not simply the first row.
	publishRows(t, root, FeedNVD, row("cpe:2.3:a:dup:x:1.0:*:*:*:*:*:*:z"), row("cpe:2.3:a:dup:x:1.0:*:*:*:*:*:*:y"))
	publishRows(t, root, FeedVuls, row("cpe:2.3:a:dup:x:1.0:*:*:*:*:*:*:a"))
	s := newTestStore(t, root, allCPEFeeds)

	const want = "cpe:2.3:a:dup:x:1.0:*:*:*:*:*:*:y"
	entries, err := s.ListEntries(t.Context(), "dup", "x")
	if err != nil || len(entries) != 1 || entries[0].FormattedString != want {
		t.Errorf("dup/x = %+v, %v; want one entry with nvd's smallest %s", entries, err, want)
	}
	matches, err := s.Search(t.Context(), "Dup X 1.0", 10)
	if err != nil || len(matches) != 1 || matches[0].FormattedString != want {
		t.Errorf("search = %+v, %v; want one match with nvd's smallest %s", matches, err, want)
	}

	// With nvd disabled, vuls's own string is the answer.
	vulsOnly := newTestStore(t, root, config.CPESource{Vuls: true})
	entries, err = vulsOnly.ListEntries(t.Context(), "dup", "x")
	if err != nil || len(entries) != 1 || entries[0].FormattedString != "cpe:2.3:a:dup:x:1.0:*:*:*:*:*:*:a" {
		t.Errorf("dup/x with nvd disabled = %+v, %v; want vuls's string", entries, err)
	}
}
