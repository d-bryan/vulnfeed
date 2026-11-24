// Package s1 is throwaway code for spike S1 (TEST-001, EXP-001, A-001, ADR-002):
// does search_path in the DSN isolate each upstream's AutoMigrate into its own schema?
package s1

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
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

// Pinned by digest (CLAUDE.md: no latest). The design names no Postgres major; 18 is a spike choice.
const pgImage = "docker.io/library/postgres:18.7-alpine@sha256:0115267ab5a509022df9319c77be365cef335adb71556c75f60f5360ee247e71"

var (
	ctr     *postgres.PostgresContainer
	sources = []string{"cve", "cpe", "oval"}
)

func TestMain(m *testing.M) {
	ctx := context.Background()
	var err error
	ctr, err = postgres.Run(ctx, pgImage,
		postgres.WithDatabase("vulnfeed"),
		postgres.WithUsername("vulnfeed"),
		postgres.WithPassword("spike"),
		postgres.BasicWaitStrategies(),
	)
	if err != nil {
		fmt.Fprintln(os.Stderr, "start postgres:", err)
		os.Exit(1)
	}
	code := m.Run()
	_ = ctr.Terminate(ctx)
	os.Exit(code)
}

// dsn returns a URL DSN for database db, with search_path when schema is non-empty.
func dsn(t *testing.T, db, schema string) string {
	t.Helper()
	base, err := ctr.ConnectionString(context.Background(), "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	base = strings.Replace(base, "/vulnfeed?", "/"+db+"?", 1)
	if schema != "" {
		base += "&search_path=" + schema
	}
	return base
}

func admin(t *testing.T, db string) *sql.DB {
	t.Helper()
	c, err := sql.Open("pgx", dsn(t, db, ""))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func exec(t *testing.T, c *sql.DB, q string) {
	t.Helper()
	if _, err := c.Exec(q); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
}

func freshDB(t *testing.T, name string, schemas ...string) {
	t.Helper()
	exec(t, admin(t, "vulnfeed"), "CREATE DATABASE "+name)
	c := admin(t, name)
	for _, s := range schemas {
		exec(t, c, "CREATE SCHEMA "+s)
	}
}

// migrator is the slice of each upstream DB interface the spike needs.
type migrator interface {
	MigrateDB() error
	CloseDB() error
}

// newDB runs the upstream NewDB (OpenDB, the IsGo*ModelV1 probe, MigrateDB) for source src.
func newDB(src, dsn string) (migrator, error) {
	switch src {
	case "cve":
		return cvedb.NewDB("postgres", dsn, false, cvedb.Option{})
	case "cpe":
		return cpedb.NewDB("postgres", dsn, false, cpedb.Option{})
	case "oval":
		return ovaldb.NewDB("postgres", dsn, false, ovaldb.Option{})
	}
	panic(src)
}

// snapshot lists every table, column (with type) and index in one schema, sorted.
func snapshot(t *testing.T, c *sql.DB, schema string) []string {
	t.Helper()
	var out []string
	q := func(prefix, query string) {
		rows, err := c.Query(query, schema)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		for rows.Next() {
			var a, b string
			if err := rows.Scan(&a, &b); err != nil {
				t.Fatal(err)
			}
			out = append(out, prefix+" "+a+" "+b)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
	}
	q("table", `SELECT table_name, table_type FROM information_schema.tables WHERE table_schema = $1`)
	q("column", `SELECT table_name || '.' || column_name, data_type FROM information_schema.columns WHERE table_schema = $1`)
	q("index", `SELECT tablename, indexname FROM pg_indexes WHERE schemaname = $1`)
	slices.Sort(out)
	return out
}

func tables(snap []string) []string {
	var out []string
	for _, l := range snap {
		if f := strings.Fields(l); f[0] == "table" {
			out = append(out, f[1])
		}
	}
	return out
}

// baseline migrates each upstream alone into its own database's public schema.
func baseline(t *testing.T, tag string) map[string][]string {
	t.Helper()
	base := map[string][]string{}
	for _, src := range sources {
		name := "baseline_" + tag + "_" + src
		freshDB(t, name)
		d, err := newDB(src, dsn(t, name, ""))
		if err != nil {
			t.Fatalf("baseline %s: %v", src, err)
		}
		_ = d.CloseDB()
		base[src] = snapshot(t, admin(t, name), "public")
		t.Logf("baseline %s: %d tables, %d snapshot lines", src, len(tables(base[src])), len(base[src]))
	}
	return base
}

func assertIsolated(t *testing.T, db string, base map[string][]string) {
	t.Helper()
	c := admin(t, db)
	if pub := snapshot(t, c, "public"); len(pub) != 0 {
		t.Errorf("public schema is not empty: %v", pub)
	}
	for _, src := range sources {
		got := snapshot(t, c, src)
		t.Logf("schema %s tables (%d): %s", src, len(tables(got)), strings.Join(tables(got), " "))
		if !slices.Equal(got, base[src]) {
			t.Errorf("schema %s differs from its solo baseline\n extra: %v\n missing: %v",
				src, diff(got, base[src]), diff(base[src], got))
		}
	}
}

func diff(a, b []string) []string {
	var out []string
	for _, x := range a {
		if !slices.Contains(b, x) {
			out = append(out, x)
		}
	}
	return out
}

// TestS1SchemaIsolation is TEST-001 as written, plus a second MigrateDB() per driver
// (ingest re-runs migrations) and a fetch_meta write/read check through the upstream API.
func TestS1SchemaIsolation(t *testing.T) {
	base := baseline(t, strings.ToLower(t.Name()))
	freshDB(t, "shared", sources...)

	drivers := map[string]migrator{}
	for _, src := range sources {
		d, err := newDB(src, dsn(t, "shared", src))
		if err != nil {
			t.Fatalf("NewDB %s: %v", src, err)
		}
		t.Cleanup(func() { _ = d.CloseDB() })
		drivers[src] = d
	}
	for _, src := range sources { // re-run: HasTable/HasColumn must resolve in the own schema
		if err := drivers[src].MigrateDB(); err != nil {
			t.Fatalf("second MigrateDB %s: %v", src, err)
		}
	}
	assertIsolated(t, "shared", base)

	// fetch_meta crosstalk: write through each upstream, read back through each upstream.
	// UpsertFetchMeta overwrites the revision with each upstream's config.Revision (an
	// ldflags var, empty when embedded), so set those vars and also mark LastFetchedAt.
	cveconfig.Revision, cpeconfig.Revision, ovalconfig.Revision = "rev-cve", "rev-cpe", "rev-oval"
	at := func(y int) time.Time { return time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC) }
	if err := drivers["cve"].(cvedb.DB).UpsertFetchMeta(&cvemodels.FetchMeta{LastFetchedAt: at(2001)}); err != nil {
		t.Fatal(err)
	}
	if err := drivers["cpe"].(cpedb.DB).UpsertFetchMeta(&cpemodels.FetchMeta{LastFetchedAt: at(2002)}); err != nil {
		t.Fatal(err)
	}
	if err := drivers["oval"].(ovaldb.DB).UpsertFetchMeta(&ovalmodels.FetchMeta{LastFetchedAt: at(2003)}); err != nil {
		t.Fatal(err)
	}
	cveFM, err := drivers["cve"].(cvedb.DB).GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}
	cpeFM, err := drivers["cpe"].(cpedb.DB).GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}
	ovalFM, err := drivers["oval"].(ovaldb.DB).GetFetchMeta()
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("GetFetchMeta: cve=%q/%d cpe=%q/%d oval=%q/%d",
		cveFM.GoCVEDictRevision, cveFM.LastFetchedAt.Year(),
		cpeFM.GoCPEDictRevision, cpeFM.LastFetchedAt.Year(),
		ovalFM.GovalDictRevision, ovalFM.LastFetchedAt.Year())
	if cveFM.GoCVEDictRevision != "rev-cve" || cveFM.LastFetchedAt.Year() != 2001 ||
		cpeFM.GoCPEDictRevision != "rev-cpe" || cpeFM.LastFetchedAt.Year() != 2002 ||
		ovalFM.GovalDictRevision != "rev-oval" || ovalFM.LastFetchedAt.Year() != 2003 {
		t.Error("fetch_meta read back another source's row")
	}
	c := admin(t, "shared")
	for _, src := range sources {
		var n int
		if err := c.QueryRow("SELECT count(*) FROM " + src + ".fetch_meta").Scan(&n); err != nil {
			t.Fatal(err)
		}
		t.Logf("%s.fetch_meta rows: %d", src, n)
		if n != 1 {
			t.Errorf("%s.fetch_meta has %d rows, want 1", src, n)
		}
	}
}

// TestS1Concurrent runs the three NewDB calls at once, as a parallel ingest would.
func TestS1Concurrent(t *testing.T) {
	base := baseline(t, strings.ToLower(t.Name()))
	freshDB(t, "concurrent", sources...)
	var wg sync.WaitGroup
	errs := make([]error, len(sources))
	for i, src := range sources {
		wg.Go(func() {
			d, err := newDB(src, dsn(t, "concurrent", src))
			if err == nil {
				_ = d.CloseDB()
			}
			errs[i] = err
		})
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("NewDB %s: %v", sources[i], err)
		}
	}
	assertIsolated(t, "concurrent", base)
}

// TestHazardMissingSchema records what happens when ingest forgets CREATE SCHEMA.
func TestHazardMissingSchema(t *testing.T) {
	freshDB(t, "noschema") // no schemas created
	for _, src := range sources {
		_, err := newDB(src, dsn(t, "noschema", src))
		t.Logf("NewDB %s with search_path=%s but no schema: err=%v", src, src, err)
		if err == nil {
			t.Errorf("%s: expected an error when the schema does not exist", src)
		}
	}
	if pub := snapshot(t, admin(t, "noschema"), "public"); len(pub) != 0 {
		t.Errorf("tables leaked into public: %v", tables(pub))
	}
}

// TestHazardPublicTable records the IsGo*ModelV1 probes when public holds an unrelated table.
// go-cve and go-cpe count any table in public as a v1 database when their own fetch_meta is absent.
func TestHazardPublicTable(t *testing.T) {
	freshDB(t, "publictable", sources...)
	exec(t, admin(t, "publictable"), "CREATE TABLE public.unrelated (id int)")
	got := map[string]error{}
	for _, src := range sources {
		d, err := newDB(src, dsn(t, "publictable", src))
		if err == nil {
			_ = d.CloseDB()
		}
		got[src] = err
		t.Logf("NewDB %s on a fresh schema with a table in public: err=%v", src, err)
	}
	if got["cve"] == nil || got["cpe"] == nil {
		t.Errorf("expected go-cve and go-cpe to refuse (v1 probe); got cve=%v cpe=%v", got["cve"], got["cpe"])
	}
	if got["oval"] != nil {
		t.Errorf("expected goval to migrate (its probe is HasColumn); got %v", got["oval"])
	}
	// Once fetch_meta exists in the schema, the probe short-circuits: a re-run succeeds.
	exec(t, admin(t, "publictable"), "DROP TABLE public.unrelated")
	for _, src := range []string{"cve", "cpe"} {
		d, err := newDB(src, dsn(t, "publictable", src))
		if err != nil {
			t.Fatalf("NewDB %s after dropping public.unrelated: %v", src, err)
		}
		_ = d.CloseDB()
	}
	exec(t, admin(t, "publictable"), "CREATE TABLE public.unrelated (id int)")
	for _, src := range []string{"cve", "cpe"} {
		d, err := newDB(src, dsn(t, "publictable", src))
		t.Logf("NewDB %s on a migrated schema with a table in public: err=%v", src, err)
		if err != nil {
			t.Errorf("%s: re-run on a migrated schema should pass the probe: %v", src, err)
		} else {
			_ = d.CloseDB()
		}
	}
}
