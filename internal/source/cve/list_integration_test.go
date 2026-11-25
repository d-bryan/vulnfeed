//go:build integration

package cve

import (
	"context"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// superExec runs statements in the cve schema as the superuser. Only
// tests use it, to give feeds whose upstream insert downloads (NVD, JVN,
// MITRE) a row without the network.
func superExec(t *testing.T, pg *dbtest.Postgres, stmts ...string) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, pg.SuperuserDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	for _, s := range stmts {
		if _, err := conn.Exec(ctx, s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

// loadEveryFeed migrates the cve schema with one Fortinet load, then gives
// every other feed one CVE, and cisco a CVE no other feed has.
func loadEveryFeed(t *testing.T) *dbtest.Postgres {
	t.Helper()
	pg, sourceDSN := loadDB(t)
	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(fortinetAdv("CVE-2099-0001", "one"))})
	if err := NewSource(defaultCVE).Load(context.Background(), sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}
	superExec(t, pg,
		`INSERT INTO cve.nvds (cve_id) VALUES ('CVE-2099-0002'), ('CVE-2099-0008')`,
		`INSERT INTO cve.vulnchecks (cve_id) VALUES ('CVE-2099-0003')`,
		`INSERT INTO cve.jvns (cve_id) VALUES ('CVE-2099-0004')`,
		`INSERT INTO cve.euvd_aliases (alias) VALUES ('CVE-2099-0005'), ('GHSA-xxxx-yyyy-zzzz')`,
		`INSERT INTO cve.mitre_cve_metadata (cve_id) VALUES ('CVE-2099-0006')`,
		`INSERT INTO cve.paloaltos (cve_id) VALUES ('CVE-2099-0007')`,
		`INSERT INTO cve.ciscos (cve_id) VALUES ('CVE-2099-0008'), ('CVE-2099-0009')`,
	)
	return pg
}

func serveStoreWith(t *testing.T, pg *dbtest.Postgres, feeds config.CVESource) *Store {
	t.Helper()
	s, err := NewStore(pg.ServeDSN, feeds, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return s
}

func set(ids []string) map[string]bool {
	m := map[string]bool{}
	for _, id := range ids {
		m[id] = true
	}
	return m
}

// add-cursor-pagination design D3: the narrow per-feed reads give, over
// every feed, exactly the set upstream's GetCveIDs gives. A bump that
// renames a table or column, or changes what GetCveIDs counts, fails here.
func TestFeedIDReadsMatchUpstream(t *testing.T) {
	pg := loadEveryFeed(t)
	all := config.CVESource{NVD: true, VulnCheck: true, EUVD: true, Cisco: true, PaloAlto: true, Mitre: true, Fortinet: true, JVN: true}

	upstream, err := serveStore(t, pg).driver()
	if err != nil {
		t.Fatal(err)
	}
	want, err := upstream.GetCveIDs()
	if err != nil {
		t.Fatal(err)
	}

	before := cveTables(t, pg)
	got, err := serveStoreWith(t, pg, all).enabledIDs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(set(got), set(want)) {
		gk, wk := slices.Sorted(maps.Keys(set(got))), slices.Sorted(maps.Keys(set(want)))
		t.Errorf("narrow reads = %v\nupstream GetCveIDs = %v", gk, wk)
	}

	// Serve reads CVE data without writing (TEST-021): the reads, as the
	// read-only role, change no table or row.
	after := cveTables(t, pg)
	if !maps.Equal(before, after) {
		t.Errorf("cve tables changed by the reads: before %v, after %v", before, after)
	}
}

// Spec cve-source, "List CVE IDs": scenario "Only in a disabled feed"
// (TEST-014): with cisco disabled, a CVE only cisco has is left out, and a
// CVE cisco shares with NVD stays.
func TestFeedIDReadsMaskDisabledFeeds(t *testing.T) {
	pg := loadEveryFeed(t)
	noCisco := defaultCVE
	noCisco.Cisco = false

	got, err := serveStoreWith(t, pg, noCisco).enabledIDs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ids := set(got)
	if ids["CVE-2099-0009"] {
		t.Error("CVE-2099-0009, only in disabled cisco, is listed")
	}
	if !ids["CVE-2099-0008"] {
		t.Error("CVE-2099-0008, also in nvd, is missing")
	}
	if ids["CVE-2099-0004"] {
		t.Error("CVE-2099-0004, only in jvn (off by default), is listed")
	}
	if ids["GHSA-xxxx-yyyy-zzzz"] {
		t.Error("a non-CVE EUVD alias is listed")
	}
}

// Spec cve-source, "List CVE IDs": the store's list is the masked set in
// numeric order (design D2, D3), served from the cache.
func TestListIDsMasksAndSorts(t *testing.T) {
	pg := loadEveryFeed(t)
	superExec(t, pg, `INSERT INTO cve.nvds (cve_id) VALUES ('CVE-2099-10000')`)
	noCisco := defaultCVE
	noCisco.Cisco = false

	got, err := serveStoreWith(t, pg, noCisco).ListIDs(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"CVE-2099-0001", "CVE-2099-0002", "CVE-2099-0003", "CVE-2099-0005",
		"CVE-2099-0006", "CVE-2099-0007", "CVE-2099-0008", "CVE-2099-10000",
	}
	if !slices.Equal(got, want) {
		t.Errorf("ListIDs = %v\nwant %v", got, want)
	}
}

// Spec cve-source, "CVE endpoints before the first load": a never-loaded
// schema lists no IDs and is not an error.
func TestListIDsNeverLoaded(t *testing.T) {
	pg := dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	got, err := serveStore(t, pg).ListIDs(context.Background(), "")
	if err != nil || len(got) != 0 {
		t.Fatalf("ListIDs on a never-loaded schema = %v, %v; want none, no error", got, err)
	}
}
