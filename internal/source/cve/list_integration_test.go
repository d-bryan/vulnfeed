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
	"github.com/d-bryan/vulnfeed/internal/cveid"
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
		`INSERT INTO cve.nvds (cve_id) VALUES ('CVE-2099-0002'), ('CVE-2099-0008'), ('CVE-2024-123')`,
		`INSERT INTO cve.vulnchecks (cve_id) VALUES ('CVE-2099-0003')`,
		`INSERT INTO cve.jvns (cve_id) VALUES ('CVE-2099-0004')`,
		`INSERT INTO cve.euvd_aliases (alias) VALUES ('CVE-2099-0005'), ('GHSA-xxxx-yyyy-zzzz')`,
		`INSERT INTO cve.mitre_cve_metadata (cve_id) VALUES ('CVE-2099-0006')`,
		`INSERT INTO cve.paloaltos (cve_id, advisory_id) VALUES ('CVE-2099-0007', 'PAN-SA-2099-0007')`,
		`INSERT INTO cve.ciscos (cve_id, advisory_id) VALUES ('CVE-2099-0008', 'cisco-sa-b'), ('CVE-2099-0009', 'cisco-sa-a'), ('CVE-2099-0008', 'cisco-sa-a')`,
	)
	return pg
}

// Spec cve-source, "List advisory mappings": scenarios "Cisco advisories"
// and "Disabled feed", through upstream's GetAdvisories reads (design D5).
//
// fix-api-data-edge-cases O1, scenario "Cisco advisory without a CVE":
// upstream stores such an advisory's own ID as its cve_id, and the list
// leaves it out.
func TestListAdvisoriesOnFixtures(t *testing.T) {
	pg := loadEveryFeed(t)
	superExec(t, pg, `INSERT INTO cve.ciscos (cve_id, advisory_id) VALUES ('cisco-sa-foo', 'cisco-sa-foo')`)
	ctx := context.Background()
	s := serveStoreWith(t, pg, defaultCVE)

	cisco, err := s.ListAdvisories(ctx, FeedCisco)
	if err != nil {
		t.Fatal(err)
	}
	if len(cisco) != 2 || cisco[0].AdvisoryID != "cisco-sa-a" ||
		!slices.Equal(cisco[0].CveIDs, []string{"CVE-2099-0008", "CVE-2099-0009"}) ||
		cisco[1].AdvisoryID != "cisco-sa-b" || !slices.Equal(cisco[1].CveIDs, []string{"CVE-2099-0008"}) {
		t.Errorf("cisco advisories = %+v", cisco)
	}

	fortinet, err := s.ListAdvisories(ctx, FeedFortinet)
	if err != nil || len(fortinet) != 1 || fortinet[0].AdvisoryID != "FG-IR-99-001" {
		t.Errorf("fortinet advisories = %+v, %v; want FG-IR-99-001", fortinet, err)
	}

	noCisco := defaultCVE
	noCisco.Cisco = false
	off, err := serveStoreWith(t, pg, noCisco).ListAdvisories(ctx, FeedCisco)
	if err != nil || len(off) != 0 {
		t.Errorf("cisco disabled = %+v, %v; want none", off, err)
	}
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

	upstream, err := serveStore(t, pg).drv.Get(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	all0, err := upstream.GetCveIDs()
	if err != nil {
		t.Fatal(err)
	}
	// The one documented deviation (fix-api-data-edge-cases D1): the narrow
	// reads keep only IDs in the API's CVE form, so each is a valid cursor
	// key. Upstream's set holds the malformed CVE-2024-123 the fixtures add.
	var want []string
	for _, id := range all0 {
		if cveid.Valid(id) {
			want = append(want, id)
		}
	}
	if len(want) == len(all0) {
		t.Fatal("fixtures hold no ID outside the CVE form; the deviation is not exercised")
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

// loadCpeRecords adds, on top of loadEveryFeed, CVEs with CPE records:
//   - CVE-2099-0101: two NVD records, one for acme:widget 1.0, one for
//     acme:other;
//   - CVE-2099-0102: one NVD record for acme:widget 2.0;
//   - CVE-2099-0103: only a cisco record for acme:widget 1.0;
//   - CVE-2099-0104: one NVD record for acme:other only.
func loadCpeRecords(t *testing.T) *dbtest.Postgres {
	t.Helper()
	pg := loadEveryFeed(t)
	superExec(t, pg,
		`INSERT INTO cve.nvds (id, cve_id) VALUES (9101, 'CVE-2099-0101'), (9102, 'CVE-2099-0101'), (9103, 'CVE-2099-0102'), (9104, 'CVE-2099-0104')`,
		`INSERT INTO cve.nvd_cpes (nvd_id, uri, part, vendor, product, version) VALUES
			(9101, 'cpe:/a:acme:widget:1.0', 'a', 'acme', 'widget', '1\.0'),
			(9102, 'cpe:/a:acme:other:1.0', 'a', 'acme', 'other', '1\.0'),
			(9103, 'cpe:/a:acme:widget:2.0', 'a', 'acme', 'widget', '2\.0'),
			(9104, 'cpe:/a:acme:other:1.0', 'a', 'acme', 'other', '1\.0')`,
		`INSERT INTO cve.ciscos (id, cve_id, advisory_id) VALUES (9201, 'CVE-2099-0103', 'cisco-sa-acme')`,
		`INSERT INTO cve.cisco_products (cisco_id, uri, part, vendor, product, version) VALUES
			(9201, 'cpe:/a:acme:widget:1.0', 'a', 'acme', 'widget', '1\.0')`,
	)
	return pg
}

// Spec cve-source, "List CVE IDs by CPE": scenarios "Matching CVEs" and
// "Match only in a disabled feed"; "List CVEs by CPE": scenario "Only
// matching records" (design D4).
func TestCpeListsOnFixtures(t *testing.T) {
	pg := loadCpeRecords(t)
	ctx := context.Background()

	noCisco := defaultCVE
	noCisco.Cisco = false
	s := serveStoreWith(t, pg, noCisco)
	ids, err := s.ListIDs(ctx, "cpe:/a:acme:widget")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"CVE-2099-0101", "CVE-2099-0102"}; !slices.Equal(ids, want) {
		t.Errorf("ListIDs(acme:widget), cisco off = %v, want %v", ids, want)
	}

	details, err := s.CpeDetails(ctx, "cpe:/a:acme:widget", []string{"CVE-2099-0101"})
	if err != nil {
		t.Fatal(err)
	}
	if len(details) != 1 || len(details[0].Nvd) != 1 {
		t.Fatalf("CpeDetails(CVE-2099-0101) = %+v, want one CVE with its one matching NVD record", details)
	}
	// The kept record is fixture row 9101, the acme:widget:1.0 one, not
	// 9102 (acme:other) of the same CVE (CR-049).
	if d := details[0]; d.CveID != "CVE-2099-0101" || len(d.Nvd[0].Cpes) != 1 || d.Nvd[0].Cpes[0].URI != "cpe:/a:acme:widget:1.0" {
		t.Errorf("CpeDetails(CVE-2099-0101) kept %s with NVD CPEs %+v, want CVE-2099-0101 with only cpe:/a:acme:widget:1.0", d.CveID, d.Nvd[0].Cpes)
	}

	all := serveStoreWith(t, pg, defaultCVE)
	ids, err = all.ListIDs(ctx, "cpe:/a:acme:widget")
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"CVE-2099-0101", "CVE-2099-0102", "CVE-2099-0103"}; !slices.Equal(ids, want) {
		t.Errorf("ListIDs(acme:widget), cisco on = %v, want %v", ids, want)
	}

	versioned, err := all.ListIDs(ctx, "cpe:/a:acme:widget:1.0")
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(versioned, "CVE-2099-0102") || !slices.Contains(versioned, "CVE-2099-0101") {
		t.Errorf("ListIDs(acme:widget:1.0) = %v, want 0101 and not 0102 (version 2.0)", versioned)
	}
}

// Spec cve-source, "CVE lists hold well-formed CVE IDs only": scenario
// "Malformed stored ID" (TEST-012). The fixtures store CVE-2024-123 in an
// enabled feed. It is not listed, and a limit-1 walk answers every
// nextCursor with 200 (fix-api-data-edge-cases D1).
func TestListIDsLeavesOutMalformedIDs(t *testing.T) {
	pg := loadEveryFeed(t)
	s := serveStoreWith(t, pg, defaultCVE)

	got, err := s.ListIDs(context.Background(), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range got {
		if !cveid.Valid(id) {
			t.Errorf("ListIDs holds %q, which is not a CVE ID", id)
		}
	}
	if len(got) == 0 {
		t.Fatal("ListIDs is empty")
	}

	// walk fails the test on any non-200 page.
	walked := walk(t, cveAPI(t, s), "/v1/cves/ids?", 1, idKey)
	if !slices.Equal(walked, got) {
		t.Errorf("walk = %v\nwant %v", walked, got)
	}
}
