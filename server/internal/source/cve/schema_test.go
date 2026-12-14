package cve

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/source/cve/sqlitedb"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// newSchemaDB opens a throwaway build file with the CVE schema applied.
func newSchemaDB(t *testing.T) (context.Context, *sqlitedb.Queries, *store.Build) {
	t.Helper()
	ctx := context.Background()
	b, err := store.NewBuild(ctx, t.TempDir(), "cve", storeItem("nvd"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Discard() })
	if _, err := b.DB.ExecContext(ctx, schemaSQL); err != nil {
		t.Fatalf("apply schema: %v", err)
	}
	return ctx, sqlitedb.New(b.DB), b
}

// A schema change without a version bump would let a published generation
// with the old layout be served by code that expects the new one. The pair
// below must change together: edit the schema, raise storeSchemaVersion, then
// put the new digest here.
func TestSchemaVersionMatchesSchema(t *testing.T) {
	const (
		wantVersion = 1
		wantSHA     = "4045503c355ff4ea638e45ed5e5392fc01d817877d1321999d55b9751cd5d558"
	)
	sum := sha256.Sum256([]byte(schemaSQL))
	if got := hex.EncodeToString(sum[:]); got != wantSHA || storeSchemaVersion != wantVersion {
		t.Errorf("schema sha256 = %s, storeSchemaVersion = %d; want %s and %d (a schema change needs a version bump)",
			got, storeSchemaVersion, wantSHA, wantVersion)
	}
}

func TestStoreItem(t *testing.T) {
	if got := storeItem("nvd"); got != "nvd" {
		t.Errorf("storeItem = %q, want nvd", got)
	}
}

// Every table is STRICT, so SQLite rejects a value of the wrong type instead
// of coercing it, and WITHOUT ROWID, because each has a primary key that the
// reads search by (the key is then the table's own b-tree).
func TestSchemaIsStrict(t *testing.T) {
	ctx, _, b := newSchemaDB(t)
	for _, table := range []string{"record", "cpe_row", "advisory"} {
		var strict, withoutRowid int
		err := b.DB.QueryRowContext(ctx, `SELECT strict, wr FROM pragma_table_list WHERE schema = 'main' AND name = ?`, table).Scan(&strict, &withoutRowid)
		if err != nil {
			t.Fatalf("table %s: %v", table, err)
		}
		if strict != 1 || withoutRowid != 1 {
			t.Errorf("table %s: strict=%d wr=%d, want 1 and 1", table, strict, withoutRowid)
		}
	}
}

func schemaWantErr(t *testing.T, what string, err error, substr string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), substr) {
		t.Errorf("%s = %v, want an error containing %q", what, err, substr)
	}
}

const goodSHA = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

func TestSchemaChecks(t *testing.T) {
	ctx, q, _ := newSchemaDB(t)
	upsert := func(id string, source []byte, sum string) error {
		return q.UpsertRecord(ctx, sqlitedb.UpsertRecordParams{
			CveID: id, Model: []byte("m"), Source: source,
			SourceSha256: sql.NullString{String: sum, Valid: sum != ""},
		})
	}
	cpe := func(part, cveID string) sqlitedb.InsertCpeRowParams {
		return sqlitedb.InsertCpeRowParams{Part: part, Vendor: "v", Product: "p", CveID: cveID, Seq: 1}
	}

	// A CVE number of more than four digits is valid.
	for _, id := range []string{"CVE-2024-1234", "CVE-2024-123456", "CVE-1999-0001"} {
		if err := upsert(id, nil, ""); err != nil {
			t.Errorf("UpsertRecord(%q): %v", id, err)
		}
	}
	for _, id := range []string{"CVE-2024-123", "cve-2024-1234", "CVE-2024-12a4", "CVE-2024-1234x", "CVE-24-1234", ""} {
		schemaWantErr(t, fmt.Sprintf("UpsertRecord(%q)", id), upsert(id, nil, ""), "CHECK constraint failed")
	}

	// source and source_sha256 come as a pair.
	if err := upsert("CVE-2024-2001", []byte("raw"), goodSHA); err != nil {
		t.Errorf("UpsertRecord(source with sha): %v", err)
	}
	schemaWantErr(t, "UpsertRecord(source without sha)", upsert("CVE-2024-2002", []byte("raw"), ""), "CHECK constraint failed")
	schemaWantErr(t, "UpsertRecord(sha without source)", upsert("CVE-2024-2003", nil, goodSHA), "CHECK constraint failed")
	for name, sum := range map[string]string{
		"63 characters": goodSHA[:63],
		"65 characters": goodSHA + "0",
		"upper case":    strings.ToUpper(goodSHA),
		"non-hex":       "g" + goodSHA[1:],
	} {
		schemaWantErr(t, "UpsertRecord(sha256 "+name+")", upsert("CVE-2024-2004", []byte("raw"), sum), "CHECK constraint failed")
	}

	// A CPE row needs its record, and a part of a, o or h.
	for _, part := range []string{"a", "o", "h"} {
		if err := q.InsertCpeRow(ctx, cpe(part, "CVE-2024-1234")); err != nil {
			t.Errorf("InsertCpeRow(part %q): %v", part, err)
		}
	}
	for _, part := range []string{"x", "", "A", "*"} {
		schemaWantErr(t, fmt.Sprintf("InsertCpeRow(part %q)", part), q.InsertCpeRow(ctx, cpe(part, "CVE-2024-1234")), "CHECK constraint failed")
	}
	schemaWantErr(t, "InsertCpeRow(absent record)", q.InsertCpeRow(ctx, cpe("a", "CVE-2024-9999")), "FOREIGN KEY constraint failed")
	// The key includes seq, so the same row twice is a conflict.
	dup := cpe("a", "CVE-2024-1234")
	schemaWantErr(t, "InsertCpeRow(duplicate key)", q.InsertCpeRow(ctx, dup), "UNIQUE constraint failed")
	dup.Seq = 2
	if err := q.InsertCpeRow(ctx, dup); err != nil {
		t.Errorf("InsertCpeRow(next seq): %v", err)
	}

	// Advisories carry the same CVE ID form and ignore a repeat.
	adv := sqlitedb.InsertAdvisoryParams{AdvisoryID: "EUVD-2024-1", CveID: "CVE-2024-1234"}
	if err := q.InsertAdvisory(ctx, adv); err != nil {
		t.Errorf("InsertAdvisory(valid): %v", err)
	}
	if err := q.InsertAdvisory(ctx, adv); err != nil {
		t.Errorf("InsertAdvisory(repeat) = %v, want it ignored", err)
	}
	adv.CveID = "CVE-2024-12"
	schemaWantErr(t, "InsertAdvisory(bad CVE ID)", q.InsertAdvisory(ctx, adv), "CHECK constraint failed")
	advs, err := q.ListAdvisories(ctx)
	if err != nil || len(advs) != 1 {
		t.Errorf("ListAdvisories = %v, %v, want one row", advs, err)
	}
}

// schemaQueryText returns the SQL of the named query in sql/query.sql, the
// file sqlc generates from, so the plan check runs the statements that ship.
func schemaQueryText(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("sql/query.sql")
	if err != nil {
		t.Fatal(err)
	}
	_, rest, ok := strings.Cut(string(b), "-- name: "+name+" ")
	if !ok {
		t.Fatalf("sql/query.sql has no query %s", name)
	}
	_, rest, _ = strings.Cut(rest, "\n") // the rest of the name line
	body, _, _ := strings.Cut(rest, "-- name:")
	return strings.TrimSpace(body)
}

// A read must be a primary-key search or, for a read of everything, a walk of
// the key's own order: serve reads run with four connections, so a scan with a
// filter, or a sort the key does not give, would show up as latency on every
// request (spec, Verification: Query plans). The fixture has the shape of
// real data: 2,000 records, 20,000 CPE rows over 300 products, 3,000
// advisories.
func TestQueryPlans(t *testing.T) {
	ctx, q, b := newSchemaDB(t)
	tx, err := b.DB.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	qt := q.WithTx(tx)
	for i := range 2000 {
		if err := qt.UpsertRecord(ctx, sqlitedb.UpsertRecordParams{CveID: fmt.Sprintf("CVE-2024-%04d", i+1), Model: []byte("m")}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 20000 {
		p := i % 300
		if err := qt.InsertCpeRow(ctx, sqlitedb.InsertCpeRowParams{
			Part: "a", Vendor: fmt.Sprintf("vendor%03d", p/3), Product: fmt.Sprintf("product%03d", p),
			CveID: fmt.Sprintf("CVE-2024-%04d", i%2000+1), Seq: int64(i),
			Uri: fmt.Sprintf("cpe:/a:vendor%03d:product%03d", p/3, p),
		}); err != nil {
			t.Fatal(err)
		}
	}
	for i := range 3000 {
		if err := qt.InsertAdvisory(ctx, sqlitedb.InsertAdvisoryParams{
			AdvisoryID: fmt.Sprintf("ADV-%04d", i%1500), CveID: fmt.Sprintf("CVE-2024-%04d", i%2000+1),
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	// The planner picks plans from statistics, as it will on a published file.
	if _, err := b.DB.ExecContext(ctx, "ANALYZE"); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name     string
		wantArgs int
		want     string // the prefix a plan line must have
		walkOK   bool   // a SCAN is allowed: the query has no filter
	}{
		{"GetRecord", 1, "SEARCH record USING PRIMARY KEY", false},
		{"GetRecordForMerge", 1, "SEARCH record USING PRIMARY KEY", false},
		{"ListCpeRows", 3, "SEARCH cpe_row USING PRIMARY KEY (part=? AND vendor=? AND product=?)", false},
		{"ListRecordIDs", 0, "SCAN record", true},
		{"ListAdvisories", 0, "SCAN advisory", true},
	} {
		text := schemaQueryText(t, tc.name)
		if n := strings.Count(text, "?"); n != tc.wantArgs {
			t.Fatalf("%s has %d parameters, want %d", tc.name, n, tc.wantArgs)
		}
		args := make([]any, tc.wantArgs)
		for i := range args {
			args[i] = "x"
		}
		var details []string
		func() {
			rows, err := b.DB.QueryContext(ctx, "EXPLAIN QUERY PLAN "+text, args...)
			if err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
			defer func() { _ = rows.Close() }() // read-only: a close error loses nothing
			for rows.Next() {
				var id, parent, notused int
				var detail string
				if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
					t.Fatalf("%s: %v", tc.name, err)
				}
				t.Logf("%s plan: %s", tc.name, detail)
				details = append(details, detail)
			}
			if err := rows.Err(); err != nil {
				t.Fatalf("%s: %v", tc.name, err)
			}
		}()
		if len(details) == 0 {
			t.Errorf("%s: no plan lines", tc.name)
		}
		var saw bool
		for _, d := range details {
			if strings.HasPrefix(d, tc.want) {
				saw = true
			}
			if !tc.walkOK && strings.HasPrefix(d, "SCAN") {
				t.Errorf("%s plan line %q, want no SCAN", tc.name, d)
			}
			if strings.Contains(d, "USE TEMP B-TREE") {
				t.Errorf("%s plan line %q, want no temp b-tree", tc.name, d)
			}
		}
		if !saw {
			t.Errorf("%s plan %v, want a line starting %q", tc.name, details, tc.want)
		}
	}
}
