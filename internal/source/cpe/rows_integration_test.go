//go:build integration

package cpe

import (
	"context"
	"errors"
	"log/slog"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/hbollon/go-edlib"
	"github.com/jackc/pgx/v5"
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// Fixture CPEs in all three fetch types (design D5). Names include `_`,
// which upstream's LIKE would read as a wildcard; no row has a name that
// `_` or `%` would match other than itself.
var (
	nvdRows = []fx{
		{title: "Linux Kernel 6.1", cpe: "cpe:2.3:o:linux:linux_kernel:6.1:*:*:*:*:*:*:*"},
		{title: "Linux Kernel 6.2", cpe: "cpe:2.3:o:linux:linux_kernel:6.2:*:*:*:*:*:*:*"},
		{title: "Go 1.4", cpe: "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*", deprecated: true},
		{title: "Old Co Legacy 1.0", cpe: "cpe:2.3:a:old_co:legacy:1.0:*:*:*:*:*:*:*", deprecated: true},
	}
	vulsRows = []fx{
		{title: "Go Programming Language amd64 go1.3rc1", cpe: "cpe:2.3:a:golang:go:1.3:rc1:*:*:*:*:amd64:*"},
		{title: "Go 1.4", cpe: "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*"},
		{title: "Vuls Only Tool", cpe: "cpe:2.3:a:vulsio:only_tool:1.0:*:*:*:*:*:*:*"},
	}
	jvnRows = []fx{
		{title: "Acme Multi Tool 1.0", cpe: "cpe:/a:acme:multi-tool:1.0"},
	}
)

// everyFeed enables all three CPE feeds.
var everyFeed = config.CPESource{NVD: true, Vuls: true, JVN: true}

// loadFixtures loads the fixture rows of every feed as the ingest role and
// returns the database.
func loadFixtures(t *testing.T) *dbtest.Postgres {
	t.Helper()
	pg, sourceDSN := loadDB(t)
	mustLoad(t, sourceDSN, FeedNVD, fixtureStep(models.NVD, nvdRows...))
	mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, vulsRows...))
	mustLoad(t, sourceDSN, FeedJVN, fixtureStep(models.JVN, jvnRows...))
	return pg
}

// serveStore returns a store over the cpe schema as the read-only serve
// role, with the given feed switches.
func serveStore(t *testing.T, pg *dbtest.Postgres, feeds config.CPESource) *Store {
	t.Helper()
	s, err := NewStore(pg.ServeDSN, feeds, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func mustPairs(t *testing.T, s *Store) []pairRow {
	t.Helper()
	got, err := s.pairs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func mustEntries(t *testing.T, s *Store, vendor, product string) []cpeRow {
	t.Helper()
	got, err := s.entries(context.Background(), vendor, product)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func mustTitles(t *testing.T, s *Store) []string {
	t.Helper()
	got, err := s.titles(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func mustTitleCPEs(t *testing.T, s *Store, titles []string) []titleCpe {
	t.Helper()
	got, err := s.titleCPEs(context.Background(), titles)
	if err != nil {
		t.Fatal(err)
	}
	return got
}

// sortedSet sorts and deduplicates a copy of v.
func sortedSet(v []string) []string {
	out := slices.Clone(v)
	slices.Sort(out)
	return slices.Compact(out)
}

// Design D5, O1: with every feed enabled, our narrow reads equal upstream's
// own reads, through the linknamed driver as the serve role. Held on every
// go-cpe bump.
func TestReadsMatchUpstream(t *testing.T) {
	pg := loadFixtures(t)
	s := serveStore(t, pg, everyFeed)
	drv, err := s.drv.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	cur, dep, err := drv.GetVendorProducts()
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, vp := range slices.Concat(cur, dep) {
		want = append(want, vp.Vendor+"/"+vp.Product)
	}
	var got []string
	for _, p := range mustPairs(t, s) {
		got = append(got, p.vendor+"/"+p.product)
	}
	if !slices.Equal(sortedSet(got), sortedSet(want)) || len(got) != len(sortedSet(got)) {
		t.Errorf("pairs = %v, upstream's = %v", got, sortedSet(want))
	}

	for _, p := range mustPairs(t, s) {
		// Upstream matches with LIKE, whose escape character is `\`: a
		// stored WFN value such as multi\-tool would not match itself, and
		// `_` would match any character. Escaped, its read is exact.
		cur, dep, err := drv.GetCpesByVendorProduct(likeLiteral(p.vendor), likeLiteral(p.product))
		if err != nil {
			t.Fatal(err)
		}
		var wantCur, wantDep, gotCur, gotDep []string
		wantCur, wantDep = sortedSet(cur), sortedSet(dep)
		for _, e := range mustEntries(t, s, p.vendor, p.product) {
			if e.deprecated {
				gotDep = append(gotDep, e.uri)
			} else {
				gotCur = append(gotCur, e.uri)
			}
		}
		if !slices.Equal(sortedSet(gotCur), wantCur) || !slices.Equal(sortedSet(gotDep), wantDep) {
			t.Errorf("%s/%s: entries current %v deprecated %v, upstream's %v %v", p.vendor, p.product, gotCur, gotDep, wantCur, wantDep)
		}
	}

	titles := mustTitles(t, s)
	if len(titles) == 0 {
		t.Fatal("no titles read")
	}
	for _, title := range titles {
		ranks, err := drv.GetSimilarCpesByTitle(title, 1, edlib.Jaro)
		if err != nil {
			t.Fatal(err)
		}
		if len(ranks) != 1 || ranks[0].Title != title {
			t.Fatalf("upstream's best match for %q = %+v, want the title itself", title, ranks)
		}
		var ours []string
		for _, c := range mustTitleCPEs(t, s, []string{title}) {
			if c.title != title {
				t.Errorf("titleCPEs(%q) returned title %q", title, c.title)
			}
			ours = append(ours, c.uri)
		}
		if !slices.Equal(sortedSet(ours), sortedSet(ranks[0].CPEs)) {
			t.Errorf("CPEs of %q = %v, upstream's = %v", title, sortedSet(ours), sortedSet(ranks[0].CPEs))
		}
	}
}

// Spec cpe-source, "Disabled CPE feeds look empty": scenario "Disabled feed
// with old rows" at the read level (BR-002; design D9).
func TestReadsMaskDisabledFeeds(t *testing.T) {
	pg := loadFixtures(t)
	s := serveStore(t, pg, config.CPESource{NVD: true, JVN: true})

	for _, p := range mustPairs(t, s) {
		if p.vendor == "vulsio" {
			t.Errorf("pair %v comes from the disabled vuls feed", p)
		}
	}
	for _, e := range mustEntries(t, s, "golang", "go") {
		if !e.deprecated {
			t.Errorf("golang/go entry %v: only nvd's deprecated go 1.4 should remain", e)
		}
	}
	titles := mustTitles(t, s)
	for _, title := range []string{"Vuls Only Tool", "Go Programming Language amd64 go1.3rc1"} {
		if slices.Contains(titles, title) {
			t.Errorf("title %q comes from the disabled vuls feed", title)
		}
	}
	if got := mustTitleCPEs(t, s, []string{"Vuls Only Tool"}); len(got) != 0 {
		t.Errorf("CPEs of a vuls-only title = %v, want none", got)
	}

	none := serveStore(t, pg, config.CPESource{})
	if len(mustPairs(t, none)) != 0 || len(mustEntries(t, none, "golang", "go")) != 0 ||
		len(mustTitles(t, none)) != 0 || len(mustTitleCPEs(t, none, []string{"Go 1.4"})) != 0 {
		t.Error("with every feed disabled, a read returned rows")
	}
}

// Spec cpe-source, "List the CPEs of a pair": scenario "Wildcards are
// literal" at the read level (design D5).
func TestReadsWildcardsLiteral(t *testing.T) {
	pg := loadFixtures(t)
	s := serveStore(t, pg, everyFeed)
	if got := mustEntries(t, s, "linux", "linux_kernel"); len(got) != 2 {
		t.Fatalf("linux/linux_kernel entries = %v, want 2", got)
	}
	for _, product := range []string{"linux%", "linux_kerne_", "%"} {
		if got := mustEntries(t, s, "linux", product); len(got) != 0 {
			t.Errorf("linux/%s entries = %v, want none", product, got)
		}
	}
	if got := mustEntries(t, s, "acme", `multi\-tool`); len(got) != 1 || got[0].uri != "cpe:/a:acme:multi-tool:1.0" {
		t.Errorf(`acme/multi\-tool entries = %v, want the jvn CPE (vendor and product as upstream stores them)`, got)
	}
}

// cpeTables lists the cpe schema's tables with their row counts, read as
// the superuser.
func cpeTables(t *testing.T, pg *dbtest.Postgres) map[string]int64 {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, pg.SuperuserDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, "SELECT tablename FROM pg_tables WHERE schemaname = 'cpe'")
	if err != nil {
		t.Fatal(err)
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]int64{}
	for _, tbl := range tables {
		var n int64
		if err := conn.QueryRow(ctx, "SELECT count(*) FROM cpe."+pgx.Identifier{tbl}.Sanitize()).Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[tbl] = n
	}
	return out
}

// readAll runs every read the store has, and the driver's fetch_meta read.
func readAll(t *testing.T, s *Store) {
	t.Helper()
	mustPairs(t, s)
	mustEntries(t, s, "golang", "go")
	mustTitleCPEs(t, s, mustTitles(t, s))
	drv, err := s.drv.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := drv.GetFetchMeta(); err != nil && !db.IsUndefinedTable(err) {
		t.Fatal(err)
	}
}

// Spec cpe-source, "Serve reads CPE data without writing": scenario "Reads
// succeed read-only" (TEST-004, CPE).
func TestServeReadsReadOnly(t *testing.T) {
	pg := loadFixtures(t)
	before := cpeTables(t, pg)
	if len(before) == 0 {
		t.Fatal("the fixture load created no table")
	}
	readAll(t, serveStore(t, pg, everyFeed))
	if after := cpeTables(t, pg); !maps.Equal(before, after) {
		t.Errorf("cpe tables changed under serve's reads: before %v, after %v", before, after)
	}
}

// Spec cpe-source, "CPE operations need the database": the database goes
// away and comes back (CR-051; strengthen-test-suite design D6). The store
// reaches PostgreSQL through a forwarder that is cut and restored on the
// same port: during the outage the pairs read is ErrUnavailable (503), and
// afterwards the same store reads the pairs again.
func TestStoreCpeRecoversAfterOutage(t *testing.T) {
	pg := loadFixtures(t)
	dsn, fw := dbtest.ViaForwarder(t, pg.ServeDSN)
	s, err := NewStore(dsn, everyFeed, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	ctx := context.Background()
	before := mustPairs(t, s)
	if len(before) == 0 {
		t.Fatal("no pairs before the outage")
	}

	fw.Cut(t)
	for i := range 2 {
		if _, err := s.pairs(ctx); !errors.Is(err, ErrUnavailable) {
			t.Fatalf("pairs read %d during the outage: err = %v, want ErrUnavailable", i+1, err)
		}
	}

	fw.Restore(t)
	after, err := s.pairs(ctx)
	if err != nil || !slices.Equal(after, before) {
		t.Errorf("pairs after the database is back = %v, %v; want %v", after, err, before)
	}
}

// readOperations runs the three CPE operations' reads, which decide never
// loaded from the stamp before any narrow read, opens the driver, and
// returns how many results they gave in all.
func readOperations(t *testing.T, s *Store) int {
	t.Helper()
	ctx := t.Context()
	pairs, err := s.ListPairs(ctx)
	if err != nil {
		t.Fatalf("ListPairs = %v", err)
	}
	entries, err := s.ListEntries(ctx, "golang", "go")
	if err != nil {
		t.Fatalf("ListEntries = %v", err)
	}
	matches, err := s.Search(ctx, "Go 1.4", 10)
	if err != nil {
		t.Fatalf("Search = %v", err)
	}
	drv, err := s.drv.Get(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := drv.GetFetchMeta(); err != nil && !db.IsUndefinedTable(err) {
		t.Fatal(err)
	}
	return len(pairs) + len(entries) + len(matches)
}

// Spec cpe-source, "Serve reads CPE data without writing": scenario "Empty
// schema". The reads go through the operations: the narrow reads run only
// after the stamp said a feed loaded, and read a missing table as a failure
// (bound-serve-database-access design D7).
func TestServeEmptySchemaCreatesNothing(t *testing.T) {
	pg := dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	readOperations(t, serveStore(t, pg, everyFeed))
	if got := cpeTables(t, pg); len(got) != 0 {
		t.Errorf("serve created tables in the cpe schema: %v", got)
	}
}

// Spec cpe-source, "CPE operations before the first load": every operation
// on a never-loaded schema answers nothing, not an error (design D9). Never
// loaded is decided by the stamp (bound-serve-database-access design D7).
func TestReadsNeverLoaded(t *testing.T) {
	pg := dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	if n := readOperations(t, serveStore(t, pg, everyFeed)); n != 0 {
		t.Errorf("the operations on a never-loaded schema returned %d results, want none", n)
	}
}

// likeLiteral escapes LIKE's special characters, so a LIKE pattern matches
// s exactly.
func likeLiteral(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
