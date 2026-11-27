//go:build integration

package oval

import (
	"context"
	"encoding/json"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5"
	ovaldb "github.com/vulsio/goval-dictionary/db"
	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// walkPages returns every page of PackagePage at limit, concatenated.
func walkPages(t *testing.T, s *Store, family, release, name, arch string, limit int) ([]OvalDefinition, error) {
	t.Helper()
	out := []OvalDefinition{}
	cursor := ""
	for range 100_000 {
		p, err := s.PackagePage(context.Background(), family, release, name, arch, cursor, limit)
		if err != nil {
			return nil, err
		}
		if len(p.Items) > limit {
			t.Fatalf("a page of %d items at limit %d", len(p.Items), limit)
		}
		out = append(out, p.Items...)
		if cursor = p.NextCursor; cursor == "" {
			return out, nil
		}
	}
	t.Fatal("the walk did not end")
	return nil, nil
}

// allPages is walkPages at the default page size.
func allPages(t *testing.T, s *Store, family, release, name, arch string) ([]OvalDefinition, error) {
	t.Helper()
	return walkPages(t, s, family, release, name, arch, api.ObjectPageSize)
}

// loadEveryFamily loads a fixture release of every family.
func loadEveryFamily(t *testing.T, ingestDSN string) {
	t.Helper()
	loadFixtures(t, ingestDSN) // debian/12, amazon/2023, SLES 15
	mustLoadItem(t, ingestDSN, "ubuntu", "24.04", filesStep(sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)))
	mustLoadItem(t, ingestDSN, "alpine", "3.24", filesStep(alpineSamples(t).Files...))
	mustLoadItem(t, ingestDSN, "redhat", "9", filesStep(redhatSamples(t).Files...))
	mustLoadItem(t, ingestDSN, "oracle", "9", filesStep(oracleSamples(t).Files...))
	mustLoadItem(t, ingestDSN, "amazon", "2", func(string) (Fetched, error) { return amazonSamples(t, "2"), nil })
	newFedoraServer(t, "pub", "45")
	mustLoadItem(t, ingestDSN, "fedora", "45", fedoraFetch)
	mustLoadItem(t, ingestDSN, "opensuse-leap", "16.0", filesStep(sample(t, "suse/opensuse.leap.16.0.xml", "16.0", leapURL)))
}

// rootPackages lists each root's distinct package names and arches, read
// as the ingest role, by goval family and release.
func rootPackages(t *testing.T, pg *dbtest.Postgres) map[[2]string][][2]string {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, `SELECT DISTINCT r.family, r.os_version, p.name, p.arch
		FROM oval.roots r JOIN oval.definitions d ON d.root_id = r.id JOIN oval.packages p ON p.definition_id = d.id`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[[2]string][][2]string{}
	for rows.Next() {
		var fam, rel, name, arch string
		if err := rows.Scan(&fam, &rel, &name, &arch); err != nil {
			t.Fatal(err)
		}
		out[[2]string{fam, rel}] = append(out[[2]string{fam, rel}], [2]string{name, arch})
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// ours maps goval's family string to our family name.
func ours(gfam string) string {
	for i := range families {
		if families[i].goval == gfam {
			return families[i].name
		}
	}
	return ""
}

// Design D16 (owner decision O9): for every package of every fixture root,
// with and without its arch, walking every page at limit 1 and at the
// default gives exactly the unpaged answer, goval's GetByPackName through
// definitions(). SLES service-pack roots are reached through release 15.
func TestPackagePagesMatchUpstream(t *testing.T) {
	pg, ingestDSN := loadDB(t)
	loadEveryFamily(t, ingestDSN)
	s := serveStore(t, pg.ServeDSN)
	ctx := context.Background()

	compared := map[string]int{}
	for root, pkgs := range rootPackages(t, pg) {
		gfam, rel := root[0], root[1]
		family := ours(gfam)
		seen := map[string]bool{}
		for _, p := range pkgs {
			for _, arch := range []string{"", p[1]} {
				key := p[0] + "\x00" + arch
				if seen[key] {
					continue
				}
				seen[key] = true

				var defs []models.Definition
				if _, err := s.query(ctx, "upstream", func(d ovaldb.DB) (err error) {
					defs, err = d.GetByPackName(gfam, rel, p[0], arch)
					return err
				}); err != nil {
					t.Fatal(err)
				}
				want := mustJSON(t, definitions(defs))
				for _, limit := range []int{1, api.ObjectPageSize} {
					got, err := walkPages(t, s, family, rel, p[0], arch, limit)
					if err != nil {
						t.Fatalf("%s/%s %q arch %q: %v", family, rel, p[0], arch, err)
					}
					if g := mustJSON(t, got); g != want {
						t.Errorf("%s/%s %q arch %q at limit %d:\n got %s\nwant %s", family, rel, p[0], arch, limit, g, want)
					}
				}
				compared[family]++
			}
		}
	}
	for i := range families {
		if compared[families[i].name] == 0 {
			t.Errorf("no package of %s was compared", families[i].name)
		}
	}
	t.Logf("compared %v package walks per family", compared)
}

// everyRootCves lists each root's distinct CVE IDs, read as the ingest
// role, by goval family and release.
func everyRootCves(t *testing.T, sourceDSN string) map[[2]string][]string {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, sourceDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, `SELECT DISTINCT r.family, r.os_version, c.cve_id FROM roots r
		JOIN definitions d ON d.root_id = r.id JOIN advisories a ON a.definition_id = d.id
		JOIN cves c ON c.advisory_id = a.id ORDER BY 1, 2, 3`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[[2]string][]string{}
	for rows.Next() {
		var fam, rel, cve string
		if err := rows.Scan(&fam, &rel, &cve); err != nil {
			t.Fatal(err)
		}
		out[[2]string{fam, rel}] = append(out[[2]string{fam, rel}], cve)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Spec oval-source, "OVAL definitions by CVE": scenario "Same as upstream"
// (fix-oval-read-consistency design D2, owner decision O1 a). For every CVE
// of every fixture root, with no arch and with each arch the root's
// packages carry, ByCve equals goval's GetByCveID through definitions().
// Nested lists are compared in canonical order: their order is not
// specified. SLES service-pack roots are reached through their release.
func TestCveLookupMatchesUpstream(t *testing.T) {
	pg, ingestDSN := loadDB(t)
	loadEveryFamily(t, ingestDSN)
	s := serveStore(t, pg.ServeDSN)
	ctx := context.Background()
	packages := rootPackages(t, pg)

	compared := map[string]int{}
	for root, cves := range everyRootCves(t, ingestDSN) {
		gfam, rel := root[0], root[1]
		family := ours(gfam)
		arches := []string{""}
		for _, p := range packages[root] {
			if p[1] != "" && !slices.Contains(arches, p[1]) {
				arches = append(arches, p[1])
			}
		}
		for _, cve := range cves {
			for _, arch := range arches {
				var defs []models.Definition
				if _, err := s.query(ctx, "upstream", func(d ovaldb.DB) (err error) {
					defs, err = d.GetByCveID(gfam, rel, cve, arch)
					return err
				}); err != nil {
					t.Fatal(err)
				}
				want := definitions(defs)
				if len(want) == 0 {
					t.Fatalf("%s/%s %s arch %q: upstream finds nothing for a CVE the root names", family, rel, cve, arch)
				}
				got, err := s.ByCve(ctx, family, rel, cve, arch)
				if err != nil {
					t.Fatalf("%s/%s %s arch %q: %v", family, rel, cve, arch, err)
				}
				if g, w := canonical(t, got), canonical(t, want); g != w {
					t.Errorf("%s/%s %s arch %q:\n got %s\nwant %s", family, rel, cve, arch, g, w)
				}
				compared[family]++
			}
		}
	}
	for i := range families {
		if compared[families[i].name] == 0 {
			t.Errorf("no CVE of %s was compared", families[i].name)
		}
	}
	t.Logf("compared %v CVE lookups per family", compared)
}

// A never-loaded schema gives an empty page, and an unknown package an
// empty page with no cursor.
func TestPackagePagesEmpty(t *testing.T) {
	pg, ingestDSN := loadDB(t)
	s := serveStore(t, pg.ServeDSN)
	p, err := s.PackagePage(context.Background(), "debian", "12", "openssl", "", "", api.ObjectPageSize)
	if err != nil || len(p.Items) != 0 || p.Items == nil || p.NextCursor != "" {
		t.Errorf("never loaded: %+v, %v; want an empty page", p, err)
	}
	loadFixtures(t, ingestDSN)
	p, err = s.PackagePage(context.Background(), "debian", "12", "no-such-package", "", "", api.ObjectPageSize)
	if err != nil || len(p.Items) != 0 || p.Items == nil || p.NextCursor != "" {
		t.Errorf("unknown package: %+v, %v; want an empty page", p, err)
	}
}

func mustJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
