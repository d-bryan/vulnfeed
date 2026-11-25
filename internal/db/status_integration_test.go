//go:build integration

package db_test

import (
	"context"
	"slices"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// Spec database-setup, "Ingest prepares the database before loading a
// source": first preparation creates the status table in meta, readable by
// the serve role (add-ingest-framework design D4).
func TestPrepareCreatesStatusTable(t *testing.T) {
	pg := dbtest.Start(t)
	prepare(t, pg)
	ctx := context.Background()

	rows, err := connect(t, pg.SuperuserDSN).Query(ctx,
		`SELECT column_name, data_type, is_nullable FROM information_schema.columns
		 WHERE table_schema = 'meta' AND table_name = 'source_status' ORDER BY ordinal_position`)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for rows.Next() {
		var name, typ, nullable string
		if err := rows.Scan(&name, &typ, &nullable); err != nil {
			t.Fatal(err)
		}
		got = append(got, name+" "+typ+" "+nullable)
	}
	rows.Close()
	want := []string{
		"source text NO",
		"feed text NO",
		"release text NO",
		"last_attempt_at timestamp with time zone NO",
		"last_success_at timestamp with time zone YES",
		"last_error text YES",
		"upstream_version text NO",
	}
	if !slices.Equal(got, want) {
		t.Errorf("meta.source_status columns:\n got %q\nwant %q", got, want)
	}

	var pk []string
	if err := connect(t, pg.SuperuserDSN).QueryRow(ctx,
		`SELECT array_agg(a.attname ORDER BY k.ord)
		 FROM pg_index i
		 CROSS JOIN LATERAL unnest(i.indkey) WITH ORDINALITY AS k(attnum, ord)
		 JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = k.attnum
		 WHERE i.indrelid = 'meta.source_status'::regclass AND i.indisprimary`).Scan(&pk); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(pk, []string{"source", "feed", "release"}) {
		t.Errorf("primary key = %v, want [source feed release]", pk)
	}

	var n int
	if err := connect(t, pg.ServeDSN).QueryRow(ctx, `SELECT count(*) FROM meta.source_status`).Scan(&n); err != nil {
		t.Fatalf("serve role cannot select from meta.source_status: %v", err)
	}
}

// Spec database-setup: repeated preparation keeps status records.
func TestPrepareKeepsStatusRows(t *testing.T) {
	pg := dbtest.Start(t)
	prepare(t, pg)
	ctx := context.Background()

	if _, err := connect(t, pg.IngestDSN).Exec(ctx,
		`INSERT INTO meta.source_status (source, feed, last_attempt_at, last_success_at, upstream_version)
		 VALUES ('cve', 'nvd', now(), now(), 'v0.16.2')`); err != nil {
		t.Fatal(err)
	}
	prepare(t, pg)

	var n int
	if err := connect(t, pg.ServeDSN).QueryRow(ctx, `SELECT count(*) FROM meta.source_status`).Scan(&n); err != nil || n != 1 {
		t.Fatalf("rows after second Prepare = %d, %v; want 1", n, err)
	}
}
