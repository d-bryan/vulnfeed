//go:build integration

package oval

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	ovaldb "github.com/vulsio/goval-dictionary/db"
	"github.com/vulsio/goval-dictionary/models"
	gormschema "gorm.io/gorm/schema"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// loadDB starts PostgreSQL, prepares it as ingest does (schemas, grants),
// sets the upstream globals and goval's revision, and returns the ingest
// role's oval DSN.
func loadDB(t *testing.T) (pg *dbtest.Postgres, sourceDSN string) {
	t.Helper()
	pg = dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	if err := ingest.SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	NewSource(defaultOVAL).ApplyUpstreamSettings()
	sourceDSN, err := db.SourceDSN(pg.IngestDSN, schema)
	if err != nil {
		t.Fatal(err)
	}
	return pg, sourceDSN
}

// loadItem loads family/rel with family's fetch step replaced by step.
func loadItem(t *testing.T, sourceDSN, family, rel string, step FetchStep) error {
	t.Helper()
	src := NewSource(defaultOVAL, WithFetchSteps(map[string]FetchStep{family: step}))
	return src.loadPostgres(context.Background(), sourceDSN, ingest.Item{Family: family, Release: rel})
}

func mustLoadItem(t *testing.T, sourceDSN, family, rel string, step FetchStep) {
	t.Helper()
	if err := loadItem(t, sourceDSN, family, rel, step); err != nil {
		t.Fatalf("load %s/%s: %v", family, rel, err)
	}
}

// stored lists each root's definitions as "definition_id title", by
// "family/os_version", sorted.
func stored(t *testing.T, sourceDSN string) map[string][]string {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, sourceDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, `SELECT r.family, r.os_version, d.definition_id, d.title
		FROM roots r JOIN definitions d ON d.root_id = r.id ORDER BY 1, 2, 3, 4`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string][]string{}
	for rows.Next() {
		var fam, rel, id, title string
		if err := rows.Scan(&fam, &rel, &id, &title); err != nil {
			t.Fatal(err)
		}
		out[fam+"/"+rel] = append(out[fam+"/"+rel], id+" "+title)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// longID is a definition ID one character over its varchar(255) column, so
// InsertOval fails on it after deleting the root's earlier rows.
var longID = "oval:test:def:" + strings.Repeat("9", 242)

// Spec oval-source, "OVAL loads record the upstream version": an empty
// schema is migrated and fetch_meta records goval's version and a recent
// LastFetchedAt, also for fedora, whose upstream command skips the stamp.
func TestLoadMigratesAndStampsFetchMeta(t *testing.T) {
	_, dsn := loadDB(t)
	mustLoadItem(t, dsn, "alpine", "3.24", filesStep(alpineSamples(t).Files...))

	newFedoraServer(t, "pub", "45")
	mustLoadItem(t, dsn, "fedora", "45", fedoraFetch)

	drv, err := ovaldb.NewDB(dialect, dsn, false, ovaldb.Option{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = drv.CloseDB() }()
	meta, err := drv.GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}
	if meta.GovalDictRevision != "v0.15.3" {
		t.Errorf("fetch_meta revision = %q, want v0.15.3", meta.GovalDictRevision)
	}
	if time.Since(meta.LastFetchedAt) > time.Minute {
		t.Errorf("fetch_meta LastFetchedAt = %v, want the fedora load's time", meta.LastFetchedAt)
	}
	got := stored(t, dsn)
	if len(got["alpine/3.24"]) == 0 || len(got["fedora/45"]) == 0 {
		t.Errorf("stored roots %v, want alpine/3.24 and fedora/45", slices.Sorted(maps.Keys(got)))
	}
}

// Spec oval-source, "An OVAL release load replaces that release's
// definitions": scenario "Insert fails part way". InsertOval deletes
// debian/12's rows, then fails on a definition ID too long for its column;
// its transaction rolls back and the earlier rows remain.
func TestLoadInsertFailureKeepsRows(t *testing.T) {
	_, dsn := loadDB(t)
	good := sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)
	mustLoadItem(t, dsn, "debian", "12", filesStep(good))
	before := stored(t, dsn)

	bad := withBody(t, good, `id="oval:org.debian:def:71475824035904533640313774911074609996"`, `id="`+longID+`"`)
	if err := loadItem(t, dsn, "debian", "12", filesStep(bad)); err == nil {
		t.Fatal("a load with an over-long definition ID succeeded")
	}
	if after := stored(t, dsn); !maps.EqualFunc(after, before, slices.Equal) {
		t.Errorf("a failed insert changed the stored definitions:\n got %v\nwant %v", after, before)
	}
}

// Spec oval-source, "An OVAL release load replaces that release's
// definitions": scenario "SUSE service pack fails part way". The sample's
// roots load in release order 15, 15.6, 15.7; a reload whose 15.7 root fails
// leaves 15 and 15.6 new and 15.7 old.
func TestLoadSUSEPartialFailure(t *testing.T) {
	_, dsn := loadDB(t)
	good := slesSamples(t).Files[0]
	mustLoadItem(t, dsn, "suse-enterprise-server", "15", filesStep(good))
	before := stored(t, dsn)

	reload := withBody(t, good, `<title>CVE-2011-2513</title>`, `<title>NEW CVE-2011-2513</title>`)
	reload = withBody(t, reload, `<title>CVE-2017-15612</title>`, `<title>NEW CVE-2017-15612</title>`)
	reload = withBody(t, reload, `id="oval:org.opensuse.security:def:20153644"`, `id="`+longID+`"`)
	if err := loadItem(t, dsn, "suse-enterprise-server", "15", filesStep(reload)); err == nil || !strings.Contains(err.Error(), "release 15.7") {
		t.Fatalf("error = %v, want a failure inserting release 15.7", err)
	}
	after := stored(t, dsn)
	const fam = "suse.linux.enterprise.server/"
	for _, rel := range []string{"15", "15.6"} {
		if !slices.ContainsFunc(after[fam+rel], func(d string) bool { return strings.Contains(d, " NEW ") }) {
			t.Errorf("%s holds %v, want the reload's definitions", rel, after[fam+rel])
		}
	}
	if !slices.Equal(after[fam+"15.7"], before[fam+"15.7"]) {
		t.Errorf("15.7 holds %v, want the earlier %v", after[fam+"15.7"], before[fam+"15.7"])
	}
}

// relation is one parent-child link of goval's models: child rows point at
// their parent's row ID through fk.
type relation struct {
	child  any
	fk     string
	parent any
}

// relations are every parent-child link in goval's models at v0.15.3
// (models/models.go), as design D6 lists them.
var relations = []relation{
	{&models.Definition{}, "RootID", &models.Root{}},
	{&models.Package{}, "DefinitionID", &models.Definition{}},
	{&models.Reference{}, "DefinitionID", &models.Definition{}},
	{&models.Advisory{}, "DefinitionID", &models.Definition{}},
	{&models.Debian{}, "DefinitionID", &models.Definition{}},
	{&models.Cve{}, "AdvisoryID", &models.Advisory{}},
	{&models.Bugzilla{}, "AdvisoryID", &models.Advisory{}},
	{&models.Resolution{}, "AdvisoryID", &models.Advisory{}},
	{&models.Cpe{}, "AdvisoryID", &models.Advisory{}},
	{&models.Component{}, "ResolutionID", &models.Resolution{}},
}

// rowCounts returns, per child table of relations, its row count and the
// number of its rows whose parent row is gone, read as the ingest role.
// Table and column names come from goval's models with GORM's default
// naming strategy, as tableNames does.
func rowCounts(t *testing.T, sourceDSN string) (rows, orphans map[string]int64) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, sourceDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	cache := &sync.Map{}
	parse := func(m any) *gormschema.Schema {
		s, err := gormschema.Parse(m, cache, gormschema.NamingStrategy{})
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	column := func(s *gormschema.Schema, field string) string {
		f := s.LookUpField(field)
		if f == nil || f.DBName == "" {
			t.Fatalf("goval's %s has no column for %s", s.Name, field)
		}
		return f.DBName
	}
	rows, orphans = map[string]int64{}, map[string]int64{}
	for _, r := range relations {
		c, p := parse(r.child), parse(r.parent)
		key := c.Table + "." + column(c, r.fk) + " -> " + p.Table
		var total, lost int64
		q := fmt.Sprintf(`SELECT count(*), count(*) FILTER (WHERE NOT EXISTS (SELECT 1 FROM %s p WHERE p.%s = c.%s)) FROM %s c`,
			pgx.Identifier{p.Table}.Sanitize(), pgx.Identifier{column(p, "ID")}.Sanitize(),
			pgx.Identifier{column(c, r.fk)}.Sanitize(), pgx.Identifier{c.Table}.Sanitize())
		if err := conn.QueryRow(ctx, q).Scan(&total, &lost); err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		rows[key], orphans[key] = total, lost
	}
	return rows, orphans
}

// CR-014 (design D6, owner decision O2 A); spec scenario "Reload leaves no
// orphan rows": a reload of every fixture family leaves no child row whose
// parent row is gone. goval's InsertOval deletes a root's advisories with
// Select(clause.Associations), and gorm v1.25.7 builds the nested has-many
// delete from an empty Resolution, so a reload leaves the old components;
// load deletes them. The counts per table are logged.
func TestReloadOrphans(t *testing.T) {
	_, dsn := loadDB(t)
	loadEveryFamily(t, dsn)
	firstRows, firstOrphans := rowCounts(t, dsn)
	loadEveryFamily(t, dsn)
	rows, orphans := rowCounts(t, dsn)

	for _, k := range slices.Sorted(maps.Keys(orphans)) {
		t.Logf("%-40s first load: %6d rows, %4d orphans; after the reload: %6d rows, %4d orphans",
			k, firstRows[k], firstOrphans[k], rows[k], orphans[k])
	}
	for _, k := range slices.Sorted(maps.Keys(orphans)) {
		if orphans[k] != 0 {
			t.Errorf("%s: %d orphan rows after a reload", k, orphans[k])
		}
	}
}

// loadEveryFamily loads a fixture release of every family.
func loadEveryFamily(t *testing.T, ingestDSN string) {
	t.Helper()
	mustLoadItem(t, ingestDSN, "debian", "12", filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)))
	mustLoadItem(t, ingestDSN, "amazon", "2023", func(string) (Fetched, error) { return amazonSamples(t, "2023"), nil })
	mustLoadItem(t, ingestDSN, "suse-enterprise-server", "15", filesStep(slesSamples(t).Files...))
	mustLoadItem(t, ingestDSN, "ubuntu", "24.04", filesStep(sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)))
	mustLoadItem(t, ingestDSN, "alpine", "3.24", filesStep(alpineSamples(t).Files...))
	mustLoadItem(t, ingestDSN, "redhat", "9", filesStep(redhatSamples(t).Files...))
	mustLoadItem(t, ingestDSN, "oracle", "9", filesStep(oracleSamples(t).Files...))
	mustLoadItem(t, ingestDSN, "amazon", "2", func(string) (Fetched, error) { return amazonSamples(t, "2"), nil })
	newFedoraServer(t, "pub", "45")
	mustLoadItem(t, ingestDSN, "fedora", "45", fedoraFetch)
	mustLoadItem(t, ingestDSN, "opensuse-leap", "16.0", filesStep(sample(t, "suse/opensuse.leap.16.0.xml", "16.0", leapURL)))
}
