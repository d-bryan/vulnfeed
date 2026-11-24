// Package s4 is throwaway code for spike S4 (TEST-004, EXP-004, A-004, NFR-005, ADR-001, ADR-002):
// can serve read through the upstream drivers with OpenDB() only, under a read-only role?
package s4

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"runtime/debug"
	"slices"
	"strings"
	"testing"
	"time"
	"unsafe"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/spf13/viper"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	cpeconfig "github.com/vulsio/go-cpe-dictionary/config"
	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	cpemodels "github.com/vulsio/go-cpe-dictionary/models"
	cveconfig "github.com/vulsio/go-cve-dictionary/config"
	cvedb "github.com/vulsio/go-cve-dictionary/db"
	cvemodels "github.com/vulsio/go-cve-dictionary/models"
	ovalconfig "github.com/vulsio/goval-dictionary/config"
	ovaldb "github.com/vulsio/goval-dictionary/db"
	ovalmodels "github.com/vulsio/goval-dictionary/models"
)

// D3 (S1 review): PostgreSQL 18.7, pinned by digest.
const pgImage = "docker.io/library/postgres:18.7-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71"

const (
	cveID  = "CVE-2099-0001"
	cpeFS  = "cpe:2.3:a:spikevendor:spikeproduct:1.0:*:*:*:*:*:*:*" // inserted (NVD feeds carry the 2.3 FS form)
	cpeURI = "cpe:/a:spikevendor:spikeproduct:1.0"                  // what go-cpe stores and returns (URI binding)
)

var ctr *postgres.PostgresContainer

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	ctr, err = postgres.Run(ctx, pgImage,
		postgres.WithDatabase("vulnfeed"),
		postgres.WithUsername("vulnfeed"), // superuser: stands in for the one-time admin/compose init step
		postgres.WithPassword("spike"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "start postgres:", err)
		os.Exit(1)
	}
	if err := setup(); err != nil {
		fmt.Fprintln(os.Stderr, "setup:", err)
		_ = ctr.Terminate(ctx)
		os.Exit(1)
	}
	code := m.Run()
	_ = ctr.Terminate(ctx)
	os.Exit(code)
}

func dsn(user, pass, schema string) string {
	base, err := ctr.ConnectionString(context.Background(), "sslmode=disable")
	if err != nil {
		panic(err)
	}
	base = strings.Replace(base, "vulnfeed:spike@", user+":"+pass+"@", 1)
	if schema != "" {
		base += "&search_path=" + schema
	}
	return base
}

func serveDSN(schema string) string  { return dsn("vulnfeed_serve", "serve", schema) }
func ingestDSN(schema string) string { return dsn("vulnfeed_ingest", "ingest", schema) }

func execAll(d string, stmts ...string) error {
	c, err := sql.Open("pgx", d)
	if err != nil {
		return err
	}
	defer c.Close()
	for _, s := range stmts {
		if _, err := c.Exec(s); err != nil {
			return fmt.Errorf("%s: %w", s, err)
		}
	}
	return nil
}

// setup creates the two roles (admin step), then runs ingest as vulnfeed_ingest.
func setup() error {
	// One-time admin step: roles and database-level grants only. No per-schema grants.
	if err := execAll(dsn("vulnfeed", "spike", ""),
		"CREATE ROLE vulnfeed_ingest LOGIN PASSWORD 'ingest'",
		"CREATE ROLE vulnfeed_serve LOGIN PASSWORD 'serve'",
		"GRANT CONNECT, CREATE ON DATABASE vulnfeed TO vulnfeed_ingest",
		"GRANT CONNECT ON DATABASE vulnfeed TO vulnfeed_serve",
		"ALTER ROLE vulnfeed_serve SET default_transaction_read_only = on",
		"ALTER ROLE vulnfeed_serve SET log_statement = 'all'", // audit: every serve statement lands in the server log
	); err != nil {
		return err
	}

	// ingest, as its own role: default privileges for everything it will create, then the schemas.
	if err := execAll(ingestDSN(""),
		"ALTER DEFAULT PRIVILEGES GRANT USAGE ON SCHEMAS TO vulnfeed_serve",
		"ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO vulnfeed_serve",
		"CREATE SCHEMA IF NOT EXISTS cve",
		"CREATE SCHEMA IF NOT EXISTS cpe",
		"CREATE SCHEMA IF NOT EXISTS oval",
	); err != nil {
		return err
	}

	// ingest-only globals (CLAUDE.md invariant; D2 from S1).
	viper.Set("batch-size", 50)
	// go-cpe models.ConvertToModels sizes its worker pool from viper "threads"; unset (0) it
	// deadlocks silently. Upstream's CLI defaults it to runtime.NumCPU() (commands/fetch.go).
	viper.Set("threads", runtime.NumCPU())
	setRevisions()

	now := time.Now().UTC().Truncate(time.Second)
	cve, err := cvedb.NewDB("postgres", ingestDSN("cve"), false, cvedb.Option{})
	if err != nil {
		return fmt.Errorf("cve NewDB: %w", err)
	}
	defer cve.CloseDB()
	if err := cve.InsertFortinet([]cvemodels.Fortinet{{AdvisoryID: "FG-IR-99-001", CveID: cveID, Title: "spike S4", PublishedDate: now, LastModifiedDate: now}}); err != nil {
		return fmt.Errorf("cve InsertFortinet: %w", err)
	}
	if err := cve.UpsertFetchMeta(&cvemodels.FetchMeta{LastFetchedAt: now}); err != nil {
		return err
	}

	cpe, err := cpedb.NewDB("postgres", ingestDSN("cpe"), false, cpedb.Option{})
	if err != nil {
		return fmt.Errorf("cpe NewDB: %w", err)
	}
	defer cpe.CloseDB()
	if err := cpe.InsertCpes(cpemodels.NVD, cpemodels.FetchedCPEs{CPEs: []cpemodels.FetchedCPE{{Title: "Spike Product 1.0", CPEs: []string{cpeFS}}}}); err != nil {
		return fmt.Errorf("cpe InsertCpes: %w", err)
	}
	if err := cpe.UpsertFetchMeta(&cpemodels.FetchMeta{LastFetchedAt: now}); err != nil {
		return err
	}

	oval, err := ovaldb.NewDB("postgres", ingestDSN("oval"), false, ovaldb.Option{})
	if err != nil {
		return fmt.Errorf("oval NewDB: %w", err)
	}
	defer oval.CloseDB()
	if err := oval.InsertOval(&ovalmodels.Root{Family: "redhat", OSVersion: "9", Timestamp: now, Definitions: []ovalmodels.Definition{{
		DefinitionID: "oval:spike:def:1", Title: "spike S4",
		Advisory: ovalmodels.Advisory{Severity: "Low", Cves: []ovalmodels.Cve{{CveID: cveID}}},
	}}}); err != nil {
		return fmt.Errorf("oval InsertOval: %w", err)
	}
	return oval.UpsertFetchMeta(&ovalmodels.FetchMeta{LastFetchedAt: now})
}

// setRevisions is D2: stamp each upstream's config.Revision from the module version in build info.
func setRevisions() {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return
	}
	for _, d := range bi.Deps {
		switch d.Path {
		case "github.com/vulsio/go-cve-dictionary":
			cveconfig.Revision = d.Version
		case "github.com/vulsio/go-cpe-dictionary":
			cpeconfig.Revision = d.Version
		case "github.com/vulsio/goval-dictionary":
			ovalconfig.Revision = d.Version
		}
	}
}

// marker writes a phase marker into the server log through a serve connection.
func marker(t *testing.T, phase string) {
	t.Helper()
	if err := execAll(serveDSN(""), "SELECT 'phase:"+phase+"'"); err != nil {
		t.Fatal(err)
	}
}

// setName is workaround W2: write the unexported RDBDriver.name field through reflect and unsafe.
func setName(drv any, name string) {
	f := reflect.ValueOf(drv).Elem().FieldByName("name")
	if !f.IsValid() {
		panic(fmt.Sprintf("%T has no field name", drv))
	}
	reflect.NewAt(f.Type(), unsafe.Pointer(f.UnsafeAddr())).Elem().SetString(name)
}

// readAll runs real upstream read methods against the ingested rows.
func readAll(t *testing.T, cve cvedb.DB, cpe cpedb.DB, oval ovaldb.DB) {
	t.Helper()
	d, err := cve.Get(cveID)
	if err != nil || len(d.Fortinets) != 1 {
		t.Errorf("cve Get: fortinets=%d err=%v", len(d.Fortinets), err)
	}
	ids, err := cve.GetCveIDs()
	if err != nil || !slices.Contains(ids, cveID) {
		t.Errorf("cve GetCveIDs: %v err=%v", ids, err)
	}
	n, err := cve.CountFortinet()
	if err != nil || n != 1 {
		t.Errorf("cve CountFortinet: %d err=%v", n, err)
	}
	cfm, err := cve.GetFetchMeta()
	if err != nil {
		t.Errorf("cve GetFetchMeta: %v", err)
	}

	vps, _, err := cpe.GetVendorProducts()
	if err != nil || !slices.Contains(vps, cpemodels.VendorProduct{Vendor: "spikevendor", Product: "spikeproduct"}) {
		t.Errorf("cpe GetVendorProducts: %v err=%v", vps, err)
	}
	uris, _, err := cpe.GetCpesByVendorProduct("spikevendor", "spikeproduct")
	if err != nil || !slices.Contains(uris, cpeURI) {
		t.Errorf("cpe GetCpesByVendorProduct: %v err=%v", uris, err)
	}
	dep, err := cpe.IsDeprecated(cpeURI)
	if err != nil || dep {
		t.Errorf("cpe IsDeprecated: %v err=%v", dep, err)
	}
	pfm, err := cpe.GetFetchMeta()
	if err != nil {
		t.Errorf("cpe GetFetchMeta: %v", err)
	}

	defs, err := oval.GetByCveID("redhat", "9", cveID, "")
	if err != nil || len(defs) != 1 {
		t.Errorf("oval GetByCveID: %d defs err=%v", len(defs), err)
	}
	cnt, err := oval.CountDefs("redhat", "9")
	if err != nil || cnt != 1 {
		t.Errorf("oval CountDefs: %d err=%v", cnt, err)
	}
	if _, err := oval.GetLastModified("redhat", "9"); err != nil {
		t.Errorf("oval GetLastModified: %v", err)
	}
	ofm, err := oval.GetFetchMeta()
	if err != nil {
		t.Errorf("oval GetFetchMeta: %v", err)
	}
	if !t.Failed() {
		t.Logf("reads OK: cve Get(%s) fortinets=%d, GetCveIDs=%v, CountFortinet=%d; cpe vendorProducts=%d, cpes=%v, deprecated=%v; oval GetByCveID defs=%d, CountDefs=%d",
			cveID, len(d.Fortinets), ids, n, len(vps), uris, dep, len(defs), cnt)
		t.Logf("fetch_meta revisions (D2): cve=%q cpe=%q oval=%q", cfm.GoCVEDictRevision, pfm.GoCPEDictRevision, ofm.GovalDictRevision)
	}
}

// TestMethodAsWritten is EXP-004 literally: construct RDBDriver, call OpenDB() only.
func TestMethodAsWritten(t *testing.T) {
	marker(t, "as-written")
	errs := map[string]error{
		"cve":  (&cvedb.RDBDriver{}).OpenDB("postgres", serveDSN("cve"), false, cvedb.Option{}),
		"cpe":  (&cpedb.RDBDriver{}).OpenDB("postgres", serveDSN("cpe"), false, cpedb.Option{}),
		"oval": (&ovaldb.RDBDriver{}).OpenDB("postgres", serveDSN("oval"), false, ovaldb.Option{}),
	}
	for _, src := range []string{"cve", "cpe", "oval"} {
		t.Logf("&%s.RDBDriver{}.OpenDB(\"postgres\", ...): err=%v", src, errs[src])
		if errs[src] == nil || !strings.Contains(errs[src].Error(), "Not Supported DB dialects") {
			t.Errorf("%s: expected the unexported-name failure, got %v", src, errs[src])
		}
	}
}

// TestW2ReflectName sets the unexported name, then OpenDB() only, then reads.
func TestW2ReflectName(t *testing.T) {
	marker(t, "W2-reflect")
	cve, cpe, oval := &cvedb.RDBDriver{}, &cpedb.RDBDriver{}, &ovaldb.RDBDriver{}
	setName(cve, "postgres")
	setName(cpe, "postgres")
	setName(oval, "postgres")
	open(t, cve, cpe, oval)
}

// TestW3Linkname gets drivers from upstream's own newDB, then OpenDB() only, then reads.
func TestW3Linkname(t *testing.T) {
	marker(t, "W3-linkname")
	cve, err := cveNewDB("postgres")
	if err != nil {
		t.Fatal(err)
	}
	cpe, err := cpeNewDB("postgres")
	if err != nil {
		t.Fatal(err)
	}
	oval, err := ovalNewDB("postgres")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("linkname newDB types: %T %T %T", cve, cpe, oval)
	open(t, cve, cpe, oval)
}

func open(t *testing.T, cve cvedb.DB, cpe cpedb.DB, oval ovaldb.DB) {
	t.Helper()
	if err := cve.OpenDB("postgres", serveDSN("cve"), false, cvedb.Option{}); err != nil {
		t.Fatalf("cve OpenDB: %v", err)
	}
	defer cve.CloseDB()
	if err := cpe.OpenDB("postgres", serveDSN("cpe"), false, cpedb.Option{}); err != nil {
		t.Fatalf("cpe OpenDB: %v", err)
	}
	defer cpe.CloseDB()
	if err := oval.OpenDB("postgres", serveDSN("oval"), false, ovaldb.Option{}); err != nil {
		t.Fatalf("oval OpenDB: %v", err)
	}
	defer oval.CloseDB()
	readAll(t, cve, cpe, oval)
}

// TestW1NewDBAsServe: what if serve used NewDB (OpenDB + v1 probe + MigrateDB) on an up-to-date schema?
func TestW1NewDBAsServe(t *testing.T) {
	marker(t, "W1-newdb")
	cve, cerr := cvedb.NewDB("postgres", serveDSN("cve"), false, cvedb.Option{})
	cpe, perr := cpedb.NewDB("postgres", serveDSN("cpe"), false, cpedb.Option{})
	oval, oerr := ovaldb.NewDB("postgres", serveDSN("oval"), false, ovaldb.Option{})
	t.Logf("NewDB as vulnfeed_serve: cve err=%v; cpe err=%v; oval err=%v", cerr, perr, oerr)
	if cerr == nil && perr == nil && oerr == nil {
		defer cve.CloseDB()
		defer cpe.CloseDB()
		defer oval.CloseDB()
		readAll(t, cve, cpe, oval)
	}
}

// TestW1StaleSchemaAsServe: NewDB as serve when the schema is behind the binary
// (one column dropped by ingest). MigrateDB must try DDL; the read-only role must stop it.
func TestW1StaleSchemaAsServe(t *testing.T) {
	if err := execAll(ingestDSN("cpe"), "ALTER TABLE categorized_cpes DROP COLUMN other"); err != nil {
		t.Fatal(err)
	}
	marker(t, "W1-stale")
	_, err := cpedb.NewDB("postgres", serveDSN("cpe"), false, cpedb.Option{})
	t.Logf("NewDB cpe as vulnfeed_serve on a stale schema: err=%v", err)
	if err == nil {
		t.Error("expected MigrateDB to fail under the read-only role")
	}
	marker(t, "end")
}

var (
	stmtRe  = regexp.MustCompile(`LOG:\s+(?:statement|execute [^:]*):\s+(.*)`)
	phaseRe = regexp.MustCompile(`'phase:([^']+)'`)
	writeRe = regexp.MustCompile(`(?i)^\s*(INSERT|UPDATE|DELETE|MERGE|CREATE|ALTER|DROP|TRUNCATE|GRANT|REVOKE|COPY|COMMENT|VACUUM|ANALYZE|REINDEX|LOCK)\b`)
	errRe   = regexp.MustCompile(`ERROR:\s+(.*)`)
)

// TestZAudit classifies every statement vulnfeed_serve sent, per phase, from the server log.
func TestZAudit(t *testing.T) {
	rc, err := ctr.Logs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer rc.Close()
	type tally struct {
		total  int
		kinds  map[string]int
		writes []string
		errors []string
	}
	phases := map[string]*tally{}
	var order []string
	cur := ""
	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		line := sc.Text()
		if m := phaseRe.FindStringSubmatch(line); m != nil && strings.Contains(line, "LOG:") {
			cur = m[1]
			if _, ok := phases[cur]; !ok {
				phases[cur] = &tally{kinds: map[string]int{}}
				order = append(order, cur)
			}
			continue
		}
		if cur == "" || cur == "end" {
			continue
		}
		p := phases[cur]
		if m := stmtRe.FindStringSubmatch(line); m != nil {
			p.total++
			kind := strings.ToUpper(strings.Fields(m[1] + " ?")[0])
			p.kinds[kind]++
			if writeRe.MatchString(m[1]) {
				p.writes = append(p.writes, m[1])
			}
		} else if m := errRe.FindStringSubmatch(line); m != nil {
			p.errors = append(p.errors, m[1])
		}
	}
	for _, ph := range order {
		if ph == "end" {
			continue
		}
		p := phases[ph]
		t.Logf("phase %-11s statements=%d kinds=%v writes=%d errors=%d", ph, p.total, p.kinds, len(p.writes), len(p.errors))
		for _, w := range p.writes {
			t.Logf("  write attempted: %s", w)
		}
		for _, e := range p.errors {
			t.Logf("  server error: %s", e)
		}
	}
	// OpenDB()-only paths must not attempt a write. W1 (NewDB) is measured, not asserted.
	for _, ph := range []string{"as-written", "W2-reflect", "W3-linkname"} {
		if p := phases[ph]; p != nil && len(p.writes) > 0 {
			t.Errorf("phase %s attempted %d writes", ph, len(p.writes))
		}
	}
}
