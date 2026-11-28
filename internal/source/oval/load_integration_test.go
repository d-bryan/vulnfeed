//go:build integration

package oval

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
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

// filesStep is a fetch step that returns files, whatever the release. Each
// call returns its own slice, as a real fetch does: a build step may clear a
// parsed file's Body (bound-ingest-memory design D2), which must not reach
// the next call.
func filesStep(files ...fetchFile) FetchStep {
	return func(string) (Fetched, error) { return Fetched{Files: slices.Clone(files)}, nil }
}

// failStep is a fetch step that fails as a missing URL does.
func failStep(msg string) FetchStep {
	return func(string) (Fetched, error) { return Fetched{}, errors.New(msg) }
}

// loadItem loads family/rel with family's fetch step replaced by step.
func loadItem(t *testing.T, sourceDSN, family, rel string, step FetchStep) error {
	t.Helper()
	src := NewSource(defaultOVAL, WithFetchSteps(map[string]FetchStep{family: step}))
	return src.Load(context.Background(), sourceDSN, ingest.Item{Family: family, Release: rel})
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
// definitions": scenario "Reload". Reloading alpine/3.24 with only main.yaml
// replaces its definitions and leaves alpine/3.23 as it was.
func TestLoadReplacesOnlyItsRelease(t *testing.T) {
	_, dsn := loadDB(t)
	both := alpineSamples(t).Files
	mustLoadItem(t, dsn, "alpine", "3.24", filesStep(both...))
	other := []fetchFile{
		sample(t, "alpine/v3.24-main.yaml", "3.23", alpineMainURL),
		sample(t, "alpine/v3.24-community.yaml", "3.23", alpineCommunityURL),
	}
	mustLoadItem(t, dsn, "alpine", "3.23", filesStep(other...))
	before := stored(t, dsn)

	mustLoadItem(t, dsn, "alpine", "3.24", filesStep(both[0]))
	after := stored(t, dsn)
	if !slices.Equal(after["alpine/3.23"], before["alpine/3.23"]) {
		t.Error("reloading alpine/3.24 changed alpine/3.23")
	}
	for _, d := range after["alpine/3.24"] {
		if strings.HasPrefix(d, "def-community-") {
			t.Errorf("alpine/3.24 still holds %s after a reload without community.yaml", d)
		}
	}
	if len(after["alpine/3.24"]) == 0 || len(after["alpine/3.24"]) >= len(before["alpine/3.24"]) {
		t.Errorf("alpine/3.24 has %d definitions after the reload, %d before; want fewer, not none", len(after["alpine/3.24"]), len(before["alpine/3.24"]))
	}
}

// Spec oval-source, "An OVAL release load replaces that release's
// definitions": scenario "Missing URL", at the store. A failed fetch writes
// nothing.
func TestLoadFetchFailureKeepsRows(t *testing.T) {
	_, dsn := loadDB(t)
	step := filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL))
	mustLoadItem(t, dsn, "debian", "12", step)
	before := stored(t, dsn)

	err := loadItem(t, dsn, "debian", "12", failStep("Failed to HTTP GET. url: https://www.debian.org/..., response: 404"))
	if err == nil || !strings.Contains(err.Error(), "404") {
		t.Fatalf("error = %v, want the fetch's 404", err)
	}
	if after := stored(t, dsn); !maps.EqualFunc(after, before, slices.Equal) {
		t.Error("a failed fetch changed the stored definitions")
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

// fedoraFetch is fedora's real fetch step, pointed at a fedoraServer.
func fedoraFetch(rel string) (Fetched, error) {
	m, err := fetchFedora([]string{rel})
	if err != nil {
		return Fetched{}, err
	}
	return Fetched{Fedora: m[rel]}, nil
}

// Spec oval-source, "An OVAL load that stores nothing fails": scenario
// "Release the feed does not hold" (design D6). Oracle's file holds no 8.9,
// so the load fails before writing: oracle/9's rows, and every other
// root's, stay as they were.
func TestLoadEmptyFailsBeforeWrite(t *testing.T) {
	_, dsn := loadDB(t)
	step := filesStep(oracleSamples(t).Files...)
	mustLoadItem(t, dsn, "oracle", "9", step)
	mustLoadItem(t, dsn, "debian", "12", filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)))
	before := stored(t, dsn)

	err := loadItem(t, dsn, "oracle", "8.9", step)
	if err == nil || !strings.Contains(err.Error(), "no definitions loaded for oracle 8.9") {
		t.Fatalf("error = %v, want \"no definitions loaded for oracle 8.9\"", err)
	}
	if after := stored(t, dsn); !maps.EqualFunc(after, before, slices.Equal) {
		t.Error("an empty load changed the stored definitions")
	}
}

// unknownPhraseUbuntu is the Ubuntu sample with every criterion's
// package phrase replaced by one the converter does not know, as a change in
// Canonical's wording would.
func unknownPhraseUbuntu(t *testing.T) fetchFile {
	t.Helper()
	f := sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)
	for _, phrase := range []string{
		"source package in noble, might be affected and may need fixing.",
		"source package in noble, is affected and has been fixed",
		"source package in noble, is affected and may need fixing.",
	} {
		f.Body = bytes.ReplaceAll(f.Body, []byte(phrase), []byte("package in noble, is subject to a new phrase"))
	}
	return f
}

// Spec oval-source, "An OVAL load that stores nothing fails": scenario
// "Definitions without packages" (design D7, CR-013). Over a loaded
// ubuntu/24.04, a feed whose criteria all use an unknown phrase builds
// definitions with no package, so the load fails before any write.
func TestLoadNoPackagesFailsBeforeWrite(t *testing.T) {
	_, dsn := loadDB(t)
	mustLoadItem(t, dsn, "ubuntu", "24.04", filesStep(sample(t, "ubuntu/oci.com.ubuntu.noble.cve.oval.xml", "24.04", ubuntuURL)))
	before := stored(t, dsn)
	if len(before["ubuntu/24.04"]) == 0 {
		t.Fatal("the first load stored no ubuntu/24.04 definitions")
	}

	err := loadItem(t, dsn, "ubuntu", "24.04", filesStep(unknownPhraseUbuntu(t)))
	if err == nil || !strings.Contains(err.Error(), "no affected packages loaded for ubuntu 24.04") {
		t.Fatalf("error = %v, want \"no affected packages loaded for ubuntu 24.04\"", err)
	}
	if after := stored(t, dsn); !maps.EqualFunc(after, before, slices.Equal) {
		t.Error("a load without packages changed the stored definitions")
	}
}

// Spec oval-source, "An OVAL load that stores nothing fails": scenario "Some
// definitions without packages". The Debian 12 sample has one definition
// without a package among its five; the load stores all five.
func TestLoadKeepsDefinitionsWithoutPackages(t *testing.T) {
	_, dsn := loadDB(t)
	mustLoadItem(t, dsn, "debian", "12", filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)))
	if got := len(stored(t, dsn)["debian/12"]); got != 5 {
		t.Errorf("debian/12 stored %d definitions, want 5", got)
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

// rootCves lists the distinct CVE IDs of goval family gfam's release rel,
// read as the ingest role.
func rootCves(t *testing.T, sourceDSN, gfam, rel string) []string {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, sourceDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, `SELECT DISTINCT c.cve_id FROM roots r
		JOIN definitions d ON d.root_id = r.id JOIN advisories a ON a.definition_id = d.id
		JOIN cves c ON c.advisory_id = a.id WHERE r.family = $1 AND r.os_version = $2 ORDER BY 1`, gfam, rel)
	if err != nil {
		t.Fatal(err)
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	return ids
}

// canonical is defs as JSON with every nested list in a fixed order. The
// order of a definition's packages, references, CVEs and other lists is
// neither specified nor stable across loads: goval's preloads read them
// with no ORDER BY.
func canonical(t *testing.T, defs []OvalDefinition) string {
	t.Helper()
	sortJSON := func(v any) {
		switch l := v.(type) {
		case []OvalPackage:
			slices.SortFunc(l, func(a, b OvalPackage) int { return strings.Compare(mustJSON(t, a), mustJSON(t, b)) })
		case []OvalReference:
			slices.SortFunc(l, func(a, b OvalReference) int { return strings.Compare(mustJSON(t, a), mustJSON(t, b)) })
		case []OvalCve:
			slices.SortFunc(l, func(a, b OvalCve) int { return strings.Compare(mustJSON(t, a), mustJSON(t, b)) })
		case []OvalBugzilla:
			slices.SortFunc(l, func(a, b OvalBugzilla) int { return strings.Compare(mustJSON(t, a), mustJSON(t, b)) })
		case []OvalResolution:
			for i := range l {
				slices.Sort(l[i].Components)
			}
			slices.SortFunc(l, func(a, b OvalResolution) int { return strings.Compare(mustJSON(t, a), mustJSON(t, b)) })
		case []string:
			slices.Sort(l)
		}
	}
	for i := range defs {
		d := &defs[i]
		sortJSON(d.AffectedPackages)
		sortJSON(d.References)
		sortJSON(d.Advisory.Cves)
		sortJSON(d.Advisory.Bugzillas)
		sortJSON(d.Advisory.AffectedResolutions)
		sortJSON(d.Advisory.AffectedCpes)
	}
	return mustJSON(t, defs)
}

// Design D6 (owner decision O2 A): the orphan delete keeps every component
// a definition still reaches. Every Red Hat answer, through PackagePage for
// each package and ByCve for each CVE of redhat/9, is the same before and
// after a reload, nested lists compared in canonical order, and the answers
// carry components.
func TestReloadKeepsReachableComponents(t *testing.T) {
	pg, dsn := loadDB(t)
	step := filesStep(redhatSamples(t).Files...)
	mustLoadItem(t, dsn, "redhat", "9", step)
	s := serveStore(t, pg.ServeDSN)

	answers := func() (map[string]string, int) {
		out, components := map[string]string{}, 0
		count := func(defs []OvalDefinition) {
			for _, d := range defs {
				for _, r := range d.Advisory.AffectedResolutions {
					components += len(r.Components)
				}
			}
		}
		for _, p := range rootPackages(t, pg)[[2]string{"redhat", "9"}] {
			got, err := allPages(t, s, "redhat", "9", p[0], "")
			if err != nil {
				t.Fatal(err)
			}
			out["package "+p[0]] = canonical(t, got)
			count(got)
		}
		for _, id := range rootCves(t, dsn, "redhat", "9") {
			got, err := s.ByCve(context.Background(), "redhat", "9", id, "")
			if err != nil {
				t.Fatal(err)
			}
			out["cve "+id] = canonical(t, got)
			count(got)
		}
		return out, components
	}
	before, n := answers()
	if n == 0 {
		t.Fatal("no Red Hat answer carries a component; the test reaches none")
	}
	mustLoadItem(t, dsn, "redhat", "9", step)
	after, m := answers()
	if !maps.Equal(after, before) || m != n {
		for k := range before {
			if after[k] != before[k] {
				t.Errorf("%s after the reload:\n got %s\nwant %s", k, after[k], before[k])
			}
		}
		t.Errorf("answers: %d before, %d after; components reached: %d before, %d after", len(before), len(after), n, m)
	}
	t.Logf("compared %d Red Hat answers reaching %d components", len(before), n)
}

// Design D3: each load of a release gives its root a new stamp, the premise
// of the advisory builds' stamp check. goval's GetLastModified returns the
// root's Timestamp, which every build step sets to time.Now().
func TestLoadStampsEachReload(t *testing.T) {
	_, dsn := loadDB(t)
	drv, err := ovaldb.NewDB(dialect, dsn, false, ovaldb.Option{})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = drv.CloseDB() }()
	step := filesStep(sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL))
	stamp := func() time.Time {
		t.Helper()
		mustLoadItem(t, dsn, "debian", "12", step)
		s, err := drv.GetLastModified(ovalconfig.Debian, "12")
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	first, second := stamp(), stamp()
	if first.Before(neverLoadedBefore) || second.Equal(first) {
		t.Errorf("stamps %v then %v; want two load times that differ", first, second)
	}
}

// repeatedDefinitionID is the first definition of debian/12's sample, which
// withRepeatedDefinition repeats.
const repeatedDefinitionID = "oval:org.debian:def:71475824035904533640313774911074609996"

// withRepeatedDefinition returns r with its first <definition> element
// written twice, one after the other.
func withRepeatedDefinition(t *testing.T, r fetchFile) fetchFile {
	t.Helper()
	body := string(r.Body)
	start := strings.Index(body, `<definition id="`+repeatedDefinitionID+`"`)
	end := strings.Index(body, "</definition>")
	if start < 0 || end < start {
		t.Fatalf("%s has no definition %s first", r.URL, repeatedDefinitionID)
	}
	end += len("</definition>")
	r.Body = []byte(body[:end] + "\n" + body[start:end] + body[end:])
	return r
}

// Spec oval-source, "An OVAL load with a repeated definition ID fails":
// scenario "Repeated definition ID" (fix-oval-read-consistency design D4).
// A reload of debian/12 whose feed repeats a definition fails before any
// write, naming debian, 12 and the ID; the earlier rows remain.
func TestLoadRepeatedDefinitionIDFails(t *testing.T) {
	_, dsn := loadDB(t)
	good := sample(t, "debian/oval-definitions-bookworm.xml", "12", debianURL)
	mustLoadItem(t, dsn, "debian", "12", filesStep(good))
	before := stored(t, dsn)

	err := loadItem(t, dsn, "debian", "12", filesStep(withRepeatedDefinition(t, good)))
	if err == nil {
		t.Fatal("a load with a repeated definition ID succeeded")
	}
	for _, want := range []string{"debian", "12", repeatedDefinitionID} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
	if after := stored(t, dsn); !maps.EqualFunc(after, before, slices.Equal) {
		t.Errorf("a load with a repeated definition ID changed the stored definitions:\n got %v\nwant %v", after, before)
	}
}
