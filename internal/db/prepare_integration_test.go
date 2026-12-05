//go:build integration

package db_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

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
	for _, s := range []string{"cve", "meta"} {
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

// msrc stores its data under storage.dir, so Prepare neither creates an msrc
// schema nor touches one an older deployment left behind (owned-sqlite-storage
// phase 1).
func TestPrepareLeavesMsrcSchemaAlone(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()
	admin := connect(t, pg.SuperuserDSN)
	exists := func() bool {
		var n int
		if err := admin.QueryRow(ctx, `SELECT count(*) FROM pg_namespace WHERE nspname = 'msrc'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n > 0
	}

	prepare(t, pg)
	if exists() {
		t.Fatal("Prepare created an msrc schema, want none")
	}

	if _, err := admin.Exec(ctx, `CREATE SCHEMA msrc; CREATE TABLE msrc.old (x int); INSERT INTO msrc.old VALUES (7)`); err != nil {
		t.Fatal(err)
	}
	prepare(t, pg)
	var x int
	if err := admin.QueryRow(ctx, `SELECT x FROM msrc.old`).Scan(&x); err != nil || x != 7 {
		t.Errorf("msrc.old after Prepare: x = %d, err = %v, want 7", x, err)
	}
}

// oval stores its data under storage.dir as well, so Prepare neither creates
// an oval schema nor touches one an older deployment left behind
// (owned-sqlite-storage phase 2). The fresh-database half fails while
// SourceSchemas still lists oval.
func TestPrepareLeavesOvalSchemaAlone(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()
	admin := connect(t, pg.SuperuserDSN)
	exists := func() bool {
		var n int
		if err := admin.QueryRow(ctx, `SELECT count(*) FROM pg_namespace WHERE nspname = 'oval'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n > 0
	}

	prepare(t, pg)
	if exists() {
		t.Fatal("Prepare created an oval schema, want none")
	}
	if slices.Contains(db.SourceSchemas, "oval") {
		t.Errorf("SourceSchemas = %v, want no oval", db.SourceSchemas)
	}

	if _, err := admin.Exec(ctx, `CREATE SCHEMA oval; CREATE TABLE oval.old (x int); INSERT INTO oval.old VALUES (7)`); err != nil {
		t.Fatal(err)
	}
	prepare(t, pg)
	var x int
	if err := admin.QueryRow(ctx, `SELECT x FROM oval.old`).Scan(&x); err != nil || x != 7 {
		t.Errorf("oval.old after Prepare: x = %d, err = %v, want 7", x, err)
	}
}

// cpe stores its data under storage.dir too, so Prepare neither creates a cpe
// schema nor touches one an older deployment left behind (owned-sqlite-storage
// phase 3). The fresh-database half fails while SourceSchemas still lists cpe.
func TestPrepareLeavesCpeSchemaAlone(t *testing.T) {
	pg := dbtest.Start(t)
	ctx := context.Background()
	admin := connect(t, pg.SuperuserDSN)
	exists := func() bool {
		var n int
		if err := admin.QueryRow(ctx, `SELECT count(*) FROM pg_namespace WHERE nspname = 'cpe'`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n > 0
	}

	prepare(t, pg)
	if exists() {
		t.Fatal("Prepare created a cpe schema, want none")
	}
	if !slices.Equal(db.SourceSchemas, []string{"cve"}) {
		t.Errorf("SourceSchemas = %v, want [cve]", db.SourceSchemas)
	}

	if _, err := admin.Exec(ctx, `CREATE SCHEMA cpe; CREATE TABLE cpe.old (x int); INSERT INTO cpe.old VALUES (7)`); err != nil {
		t.Fatal(err)
	}
	prepare(t, pg)
	var x int
	if err := admin.QueryRow(ctx, `SELECT x FROM cpe.old`).Scan(&x); err != nil || x != 7 {
		t.Errorf("cpe.old after Prepare: x = %d, err = %v, want 7", x, err)
	}
}

// privileges returns what Prepare sets, read as the superuser: each
// schema's owner and ACL, the default privileges, and the status table's
// ACL, one line each in a fixed order.
func privileges(t *testing.T, pg *dbtest.Postgres) []string {
	t.Helper()
	ctx := context.Background()
	conn := connect(t, pg.SuperuserDSN)
	var out []string
	collect := func(sql string, args ...any) {
		rows, err := conn.Query(ctx, sql, args...)
		if err != nil {
			t.Fatal(err)
		}
		lines, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, lines...)
	}
	collect(`SELECT 'schema ' || n.nspname || ' owner ' || r.rolname || ' acl ' || coalesce(n.nspacl::text, '-')
		FROM pg_namespace n JOIN pg_roles r ON r.oid = n.nspowner WHERE n.nspname = ANY($1) ORDER BY n.nspname`, db.Schemas())
	collect(`SELECT 'default ' || r.rolname || ' ' || d.defaclobjtype::text || ' ' || coalesce(n.nspname, '*') || ' ' || d.defaclacl::text
		FROM pg_default_acl d JOIN pg_roles r ON r.oid = d.defaclrole LEFT JOIN pg_namespace n ON n.oid = d.defaclnamespace
		ORDER BY 1`)
	collect(`SELECT 'table ' || $1::text || ' acl ' || coalesce(relacl::text, '-') FROM pg_class WHERE oid = to_regclass($1)`, db.StatusTable)
	return out
}

// Spec database-setup: repeated preparation. A second Prepare leaves every
// owner, schema ACL, default privilege and the status table's ACL as they
// were (CR-049; strengthen-test-suite design D4).
func TestPrepareIdempotent(t *testing.T) {
	pg := dbtest.Start(t)
	prepare(t, pg)
	before := privileges(t, pg)
	// What the first Prepare set, so equality below is not of two empty
	// snapshots: five schemas, two default privileges, the status table.
	var schemas, defaults, tables int
	for _, l := range before {
		switch {
		case strings.HasPrefix(l, "schema "):
			schemas++
			if !strings.Contains(l, dbtest.ServeRole+"=U/") {
				t.Errorf("serve has no USAGE: %s", l)
			}
		case strings.HasPrefix(l, "default "):
			defaults++
		case strings.HasPrefix(l, "table ") && strings.Contains(l, dbtest.ServeRole+"=r/"):
			tables++
		}
	}
	if schemas != 2 || defaults != 2 || tables != 1 {
		t.Fatalf("after the first Prepare: %d schemas, %d default privileges, %d readable status tables; want 2, 2, 1:\n%s",
			schemas, defaults, tables, strings.Join(before, "\n"))
	}
	prepare(t, pg)
	if after := privileges(t, pg); !reflect.DeepEqual(after, before) {
		t.Errorf("privileges changed on the second Prepare:\nbefore\n%s\nafter\n%s", strings.Join(before, "\n"), strings.Join(after, "\n"))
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
		// Refused for the role's privileges (42501) or for the read-only
		// transaction (25006), whichever PostgreSQL checks first; any other
		// error would not show that serve cannot write (CR-049).
		_, err := serve.Exec(ctx, stmt)
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || (pgErr.Code != "42501" && pgErr.Code != "25006") {
			t.Errorf("serve ran %q: err = %v, want SQLSTATE 42501 or 25006", stmt, err)
		}
	}
	admin := connect(t, pg.SuperuserDSN)
	var n int
	if err := admin.QueryRow(ctx, `SELECT count(*) FROM cve.t`).Scan(&n); err != nil || n != 0 {
		t.Errorf("cve.t has %d rows (%v), want 0", n, err)
	}
	var absent bool
	if err := admin.QueryRow(ctx, `SELECT to_regclass('cve.x') IS NULL`).Scan(&absent); err != nil || !absent {
		t.Errorf("cve.x absent = %v (%v), want no such table", absent, err)
	}
}

// Spec database-setup, "One schema per source" (TEST-001).
func TestSourceSchemaIsolation(t *testing.T) {
	pg := dbtest.Start(t)
	prepare(t, pg)
	ctx := context.Background()

	if _, err := connect(t, sourceDSN(t, pg.IngestDSN, "cve")).Exec(ctx, `CREATE TABLE iso (id int)`); err != nil {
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
	if !slices.Equal(schemas, []string{"cve"}) {
		t.Errorf("table iso is in %v, want [cve]", schemas)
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
