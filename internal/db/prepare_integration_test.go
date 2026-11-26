//go:build integration

package db_test

import (
	"context"
	"slices"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

func prepare(t *testing.T, pg *dbtest.Postgres) {
	t.Helper()
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatalf("Prepare: %v", err)
	}
}

func sourceDSN(t *testing.T, base, schema string) string {
	t.Helper()
	dsn, err := db.SourceDSN(base, schema)
	if err != nil {
		t.Fatal(err)
	}
	return dsn
}

// schemaOwners returns schema -> owner for the vulnfeed schemas that exist.
func schemaOwners(t *testing.T, pg *dbtest.Postgres) map[string]string {
	t.Helper()
	rows, err := connect(t, pg.SuperuserDSN).Query(context.Background(),
		`SELECT n.nspname, r.rolname FROM pg_namespace n JOIN pg_roles r ON r.oid = n.nspowner
		 WHERE n.nspname = ANY($1)`, db.Schemas())
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	out := map[string]string{}
	for rows.Next() {
		var s, o string
		if err := rows.Scan(&s, &o); err != nil {
			t.Fatal(err)
		}
		out[s] = o
	}
	return out
}

// Spec database-setup, "Ingest prepares the database before loading a source": first preparation.
func TestPrepareCreatesSchemas(t *testing.T) {
	pg := dbtest.Start(t)
	prepare(t, pg)

	owners := schemaOwners(t, pg)
	for _, s := range []string{"cve", "cpe", "oval", "msrc", "meta"} {
		if owners[s] != dbtest.IngestRole {
			t.Errorf("schema %s owner = %q, want %s", s, owners[s], dbtest.IngestRole)
		}
	}
	var publicTables int
	if err := connect(t, pg.SuperuserDSN).QueryRow(context.Background(),
		`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'`).Scan(&publicTables); err != nil {
		t.Fatal(err)
	}
	if publicTables != 0 {
		t.Errorf("public holds %d tables, want 0", publicTables)
	}
}

// Spec database-setup: repeated preparation.
func TestPrepareIdempotent(t *testing.T) {
	pg := dbtest.Start(t)
	prepare(t, pg)
	before := schemaOwners(t, pg)
	prepare(t, pg)
	if after := schemaOwners(t, pg); len(after) != len(before) || len(after) != 5 {
		t.Errorf("schemas before %v, after %v", before, after)
	}
}

// Spec database-setup, "Serve can read everything ingest creates": table created after preparation.
func TestServeReadsTableCreatedAfter(t *testing.T) {
	pg := dbtest.Start(t)
	prepare(t, pg)
	ctx := context.Background()

	ingest := connect(t, sourceDSN(t, pg.IngestDSN, "cve"))
	if _, err := ingest.Exec(ctx, `CREATE TABLE later (id int); INSERT INTO later VALUES (42)`); err != nil {
		t.Fatal(err)
	}
	var id int
	if err := connect(t, pg.ServeDSN).QueryRow(ctx, `SELECT id FROM cve.later`).Scan(&id); err != nil || id != 42 {
		t.Fatalf("serve select = %d, %v; want 42", id, err)
	}
}

// Spec database-setup: table created before preparation.
func TestServeReadsTableCreatedBefore(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()

	ingest := connect(t, pg.IngestDSN)
	if _, err := ingest.Exec(ctx, `CREATE SCHEMA cve; CREATE TABLE cve.early (id int); INSERT INTO cve.early VALUES (7)`); err != nil {
		t.Fatal(err)
	}
	prepare(t, pg)

	var id int
	if err := connect(t, pg.ServeDSN).QueryRow(ctx, `SELECT id FROM cve.early`).Scan(&id); err != nil || id != 7 {
		t.Fatalf("serve select = %d, %v; want 7", id, err)
	}
}

// Spec database-setup, "Serve uses a read-only connection" (TEST-004, NFR-005).
func TestServeCannotWrite(t *testing.T) {
	pg := dbtest.Start(t)
	prepare(t, pg)
	ctx := context.Background()

	if _, err := connect(t, sourceDSN(t, pg.IngestDSN, "cve")).Exec(ctx, `CREATE TABLE t (id int)`); err != nil {
		t.Fatal(err)
	}
	serve := connect(t, pg.ServeDSN)
	for _, stmt := range []string{
		`CREATE TABLE cve.x (id int)`,
		`INSERT INTO cve.t VALUES (1)`,
		`SET SESSION CHARACTERISTICS AS TRANSACTION READ WRITE; INSERT INTO cve.t VALUES (2)`,
	} {
		if _, err := serve.Exec(ctx, stmt); err == nil {
			t.Errorf("serve ran %q, want it refused", stmt)
		}
	}
	var n int
	if err := connect(t, pg.SuperuserDSN).QueryRow(ctx, `SELECT count(*) FROM cve.t`).Scan(&n); err != nil || n != 0 {
		t.Errorf("cve.t has %d rows (%v), want 0", n, err)
	}
}

// Spec database-setup, "One schema per source" (TEST-001).
func TestSourceSchemaIsolation(t *testing.T) {
	pg := dbtest.Start(t)
	prepare(t, pg)
	ctx := context.Background()

	if _, err := connect(t, sourceDSN(t, pg.IngestDSN, "cpe")).Exec(ctx, `CREATE TABLE iso (id int)`); err != nil {
		t.Fatal(err)
	}
	rows, err := connect(t, pg.SuperuserDSN).Query(ctx,
		`SELECT table_schema FROM information_schema.tables WHERE table_name = 'iso'`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var schemas []string
	for rows.Next() {
		var s string
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		schemas = append(schemas, s)
	}
	if !slices.Equal(schemas, []string{"cpe"}) {
		t.Errorf("table iso is in %v, want [cpe]", schemas)
	}
}

// prepareAtOnce runs n preparations at the same moment and returns their
// errors.
func prepareAtOnce(pg *dbtest.Postgres, n int) []error {
	start := make(chan struct{})
	errs := make([]error, n)
	var wg sync.WaitGroup
	for i := range n {
		wg.Go(func() {
			<-start
			errs[i] = db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole)
		})
	}
	close(start)
	wg.Wait()
	return errs
}

// Spec database-setup, "Concurrent preparations are serialized": scenarios
// "Concurrent preparations on a fresh database" and "… on a prepared
// database" (CR-006; harden-ingest-runs design D7). Two ingest processes
// for different sources prepare at the same moment, as two timers firing
// together would.
func TestPrepareConcurrent(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()
	admin := connect(t, pg.SuperuserDSN)
	const n = 8

	for round := range 10 {
		// A fresh database: only the roles exist.
		for _, s := range db.Schemas() {
			if _, err := admin.Exec(ctx, `DROP SCHEMA IF EXISTS `+pgx.Identifier{s}.Sanitize()+` CASCADE`); err != nil {
				t.Fatal(err)
			}
		}
		for i, err := range prepareAtOnce(pg, n) {
			if err != nil {
				t.Fatalf("fresh round %d: preparation %d: %v", round, i, err)
			}
		}
	}

	if _, err := admin.Exec(ctx, `INSERT INTO `+db.StatusTable+` (source, last_attempt_at) VALUES ('cve', now())`); err != nil {
		t.Fatal(err)
	}
	for round := range 20 {
		for i, err := range prepareAtOnce(pg, n) {
			if err != nil {
				t.Fatalf("prepared round %d: preparation %d: %v", round, i, err)
			}
		}
	}
	var rows int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM `+db.StatusTable).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	if rows != 1 {
		t.Errorf("status table holds %d rows after the preparations, want the 1 it had", rows)
	}
}
