//go:build integration

package msrc

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// msrcTables are the tables migration version 1 creates (design D4).
var msrcTables = []string{"kb_supersedence", "load_meta", "schema_migrations", "vulnerabilities"}

// preparedDB starts PostgreSQL and prepares it as ingest does.
func preparedDB(t *testing.T) *dbtest.Postgres {
	t.Helper()
	pg := dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	return pg
}

// connect opens a connection to dsn with search_path set to msrc.
func connect(t *testing.T, dsn string) *pgx.Conn {
	t.Helper()
	sdsn, err := db.SourceDSN(dsn, schema)
	if err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(context.Background(), sdsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close(context.Background()) })
	return conn
}

// tablesBySchema lists every msrc table name with the schema it is in.
func tablesBySchema(t *testing.T, conn *pgx.Conn) map[string][]string {
	t.Helper()
	rows, err := conn.Query(context.Background(),
		`SELECT table_schema, table_name FROM information_schema.tables WHERE table_name = ANY($1) ORDER BY 2`, msrcTables)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string][]string{}
	for rows.Next() {
		var s, n string
		if err := rows.Scan(&s, &n); err != nil {
			t.Fatal(err)
		}
		out[s] = append(out[s], n)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

// Spec msrc-source, "Serve reads MSRC data without writing" (design D5):
// ingest migrates the four tables into msrc only, and the serve role can
// read each through the default privileges db.Prepare set.
func TestMigrateCreatesTables(t *testing.T) {
	pg := preparedDB(t)
	ctx := context.Background()
	conn := connect(t, pg.IngestDSN)
	if err := migrate(ctx, conn); err != nil {
		t.Fatal(err)
	}
	got := tablesBySchema(t, conn)
	if len(got) != 1 || !slices.Equal(got["msrc"], msrcTables) {
		t.Errorf("tables by schema = %v, want only msrc: %v", got, msrcTables)
	}
	serve := connect(t, pg.ServeDSN)
	for _, tbl := range msrcTables {
		if _, err := serve.Exec(ctx, "SELECT count(*) FROM "+pgx.Identifier{tbl}.Sanitize()); err != nil {
			t.Errorf("serve role cannot read %s: %v", tbl, err)
		}
	}
	if _, err := serve.Exec(ctx, `DELETE FROM vulnerabilities`); err == nil {
		t.Error("the serve role could write msrc.vulnerabilities")
	}
}

// A second migration applies nothing and records version 1 once.
func TestMigrateIdempotent(t *testing.T) {
	pg := preparedDB(t)
	ctx := context.Background()
	conn := connect(t, pg.IngestDSN)
	for range 2 {
		if err := migrate(ctx, conn); err != nil {
			t.Fatal(err)
		}
	}
	var n, maxV int
	if err := conn.QueryRow(ctx, `SELECT count(*), max(version) FROM schema_migrations`).Scan(&n, &maxV); err != nil {
		t.Fatal(err)
	}
	if n != len(migrations) || maxV != latestVersion() {
		t.Errorf("schema_migrations has %d rows up to %d, want %d up to %d", n, maxV, len(migrations), latestVersion())
	}
}

// Design D5: a database at a higher version than the binary knows fails,
// naming both versions, and changes nothing.
func TestMigrateNewerSchemaFails(t *testing.T) {
	pg := preparedDB(t)
	ctx := context.Background()
	conn := connect(t, pg.IngestDSN)
	if err := migrate(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO schema_migrations VALUES (99, now())`); err != nil {
		t.Fatal(err)
	}
	err := migrate(ctx, conn)
	if err == nil || !strings.Contains(err.Error(), "99") || !strings.Contains(err.Error(), "1") {
		t.Fatalf("err = %v, want one naming versions 99 and 1", err)
	}
}
