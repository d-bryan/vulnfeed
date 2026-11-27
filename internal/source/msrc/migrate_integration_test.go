//go:build integration

package msrc

import (
	"context"
	"fmt"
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
	newer := latestVersion() + 1
	if _, err := conn.Exec(ctx, `INSERT INTO schema_migrations VALUES ($1, now())`, newer); err != nil {
		t.Fatal(err)
	}
	err := migrate(ctx, conn)
	want := fmt.Sprintf("schema version %d, but this binary knows only up to version %d", newer, latestVersion())
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("err = %v, want one containing %q", err, want)
	}
}

// loadMetaColumns reads load_meta's code_version and schema_version.
func loadMetaColumns(t *testing.T, conn *pgx.Conn) (code string, schemaVersion int) {
	t.Helper()
	err := conn.QueryRow(context.Background(), `SELECT code_version, schema_version FROM load_meta`).Scan(&code, &schemaVersion)
	if err != nil {
		t.Fatal(err)
	}
	return code, schemaVersion
}

// fix-api-data-edge-cases D5: migration 2 gives load_meta the code pin and the
// schema version the skip rule compares. A fresh database reaches version 2.
func TestMigrateReachesVersion2(t *testing.T) {
	pg := preparedDB(t)
	ctx := context.Background()
	conn := connect(t, pg.IngestDSN)
	if err := migrate(ctx, conn); err != nil {
		t.Fatal(err)
	}
	if latestVersion() != 2 {
		t.Errorf("latestVersion = %d, want 2", latestVersion())
	}
	var maxV int
	if err := conn.QueryRow(ctx, `SELECT max(version) FROM schema_migrations`).Scan(&maxV); err != nil || maxV != 2 {
		t.Errorf("schema_migrations max version = %d, %v; want 2", maxV, err)
	}
	if _, err := conn.Exec(ctx, `INSERT INTO load_meta (singleton, commit_sha, loaded_at) VALUES (true, 'abc', now())`); err != nil {
		t.Fatalf("a load_meta row with the new columns' defaults: %v", err)
	}
	if code, v := loadMetaColumns(t, conn); code != "" || v != 0 {
		t.Errorf("defaults = %q, %d; want an empty code version and schema version 0", code, v)
	}
}

// Spec msrc-source, "An unchanged commit is not reloaded", scenario "Data
// stored before the pin was recorded": a version-1 database with a load_meta
// row migrates to 2, and the row gets the defaults, which match nothing.
func TestMigrateVersion1RowGetsDefaults(t *testing.T) {
	pg := preparedDB(t)
	ctx := context.Background()
	conn := connect(t, pg.IngestDSN)
	for _, stmt := range []string{
		`CREATE TABLE schema_migrations (version int PRIMARY KEY, applied_at timestamptz NOT NULL)`,
		migrations[0].sql,
		`INSERT INTO schema_migrations VALUES (1, now())`,
		`INSERT INTO load_meta (singleton, commit_sha, loaded_at) VALUES (true, 'abc', now())`,
	} {
		if _, err := conn.Exec(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	if err := migrate(ctx, conn); err != nil {
		t.Fatal(err)
	}
	var sha string
	if err := conn.QueryRow(ctx, `SELECT commit_sha FROM load_meta`).Scan(&sha); err != nil || sha != "abc" {
		t.Fatalf("commit_sha = %q, %v; want the stored abc kept", sha, err)
	}
	if code, v := loadMetaColumns(t, conn); code != "" || v != 0 {
		t.Errorf("migrated row = %q, %d; want '' and 0", code, v)
	}
}
