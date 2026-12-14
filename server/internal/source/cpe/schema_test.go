package cpe

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/source/cpe/sqlitedb"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// newSchemaDB opens a throwaway build file with the CPE schema applied.
func newSchemaDB(t *testing.T) (context.Context, *sqlitedb.Queries, *store.Build) {
	t.Helper()
	ctx := context.Background()
	b, err := store.NewBuild(ctx, t.TempDir(), "cpe", storeItem("nvd"))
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
		wantSHA     = "b0df44a6b3f1a46852919091fdc0e1c9d7058ecba1eac76ceabf3260f2af25b8"
	)
	sum := sha256.Sum256([]byte(schemaSQL))
	if got := hex.EncodeToString(sum[:]); got != wantSHA || storeSchemaVersion != wantVersion {
		t.Errorf("schema sha256 = %s, storeSchemaVersion = %d; want %s and %d (a schema change needs a version bump)",
			got, storeSchemaVersion, wantSHA, wantVersion)
	}
}

func TestStoreItem(t *testing.T) {
	if got := storeItem("vuls"); got != "vuls" {
		t.Errorf("storeItem = %q, want vuls", got)
	}
}

// STRICT makes SQLite reject a value of the wrong type instead of coercing
// it. The table keeps its rowid: no column set is unique, because upstream
// stores one row per CPE and the reads select DISTINCT.
func TestSchemaIsStrict(t *testing.T) {
	ctx, _, b := newSchemaDB(t)
	var strict, withoutRowid int
	err := b.DB.QueryRowContext(ctx, `SELECT strict, wr FROM pragma_table_list WHERE schema = 'main' AND name = 'cpe'`).Scan(&strict, &withoutRowid)
	if err != nil {
		t.Fatal(err)
	}
	if strict != 1 || withoutRowid != 0 {
		t.Errorf("table cpe: strict=%d wr=%d, want 1 and 0", strict, withoutRowid)
	}
	var ddl string
	if err := b.DB.QueryRowContext(ctx, `SELECT sql FROM sqlite_schema WHERE type = 'table' AND name = 'cpe'`).Scan(&ddl); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.ToUpper(ddl), "WITHOUT ROWID") {
		t.Errorf("cpe DDL = %q, want no WITHOUT ROWID", ddl)
	}
}

func wantErr(t *testing.T, what string, err error, substr string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), substr) {
		t.Errorf("%s = %v, want an error containing %q", what, err, substr)
	}
}

func TestSchemaChecks(t *testing.T) {
	ctx, q, _ := newSchemaDB(t)
	row := func(title string, deprecated int64) sqlitedb.InsertCpeParams {
		return sqlitedb.InsertCpeParams{
			Vendor: "v", Product: "p", CpeUri: "cpe:/a:v:p", CpeFs: "cpe:2.3:a:v:p:*:*:*:*:*:*:*:*",
			Title: title, Deprecated: deprecated,
		}
	}
	if err := q.InsertCpe(ctx, row("Title", 0)); err != nil {
		t.Fatalf("InsertCpe(valid): %v", err)
	}
	// An empty title is a valid row: most NVD entries have none.
	if err := q.InsertCpe(ctx, row("", 1)); err != nil {
		t.Errorf("InsertCpe(empty title, deprecated): %v", err)
	}
	for _, d := range []int64{2, -1} {
		wantErr(t, fmt.Sprintf("InsertCpe(deprecated %d)", d), q.InsertCpe(ctx, row("t", d)), "CHECK constraint failed")
	}
}

// A NULL cannot come through the generated params, which take plain strings,
// so the constraint is checked with SQL.
func TestSchemaNotNull(t *testing.T) {
	ctx, _, b := newSchemaDB(t)
	for _, col := range []string{"vendor", "product", "cpe_uri", "cpe_fs", "title"} {
		vals := map[string]string{"vendor": "'v'", "product": "'p'", "cpe_uri": "'u'", "cpe_fs": "'f'", "title": "'t'"}
		vals[col] = "NULL"
		stmt := fmt.Sprintf("INSERT INTO cpe (vendor, product, cpe_uri, cpe_fs, title, deprecated) VALUES (%s, %s, %s, %s, %s, 0)",
			vals["vendor"], vals["product"], vals["cpe_uri"], vals["cpe_fs"], vals["title"])
		_, err := b.DB.ExecContext(ctx, stmt)
		wantErr(t, "insert with NULL "+col, err, "NOT NULL constraint failed")
	}
}

// queryStrings returns the first column of every row the query yields.
func queryStrings(t *testing.T, b *store.Build, query string, args ...any) []string {
	t.Helper()
	rows, err := b.DB.QueryContext(context.Background(), query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }() // read-only: a close error loses nothing
	var out []string
	for rows.Next() {
		var s sql.NullString
		if err := rows.Scan(&s); err != nil {
			t.Fatal(err)
		}
		out = append(out, s.String)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestSchemaIndexes(t *testing.T) {
	_, _, b := newSchemaDB(t)
	want := map[string]string{"cpe_vendor_product": "vendor,product", "cpe_title": "title"}
	names := queryStrings(t, b, `SELECT name FROM pragma_index_list('cpe')`)
	if len(names) != len(want) {
		t.Errorf("indexes on cpe = %v, want exactly %d", names, len(want))
	}
	for name, cols := range want {
		got := queryStrings(t, b, `SELECT name FROM pragma_index_info(?) ORDER BY seqno`, name)
		if strings.Join(got, ",") != cols {
			t.Errorf("index %s columns = %v, want %s", name, got, cols)
		}
	}
}

// queryText returns the SQL of the named query in sql/query.sql, the file
// sqlc generates from, so the plan check runs the statements that ship.
func queryText(t *testing.T, name string) string {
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

// A read must be an index search or a covering-index walk, never a table
// scan: serve reads run with four connections, so a scan would show up as
// latency on every request. A temp b-tree for DISTINCT means the index does
// not cover the query (spec, Verification: Query plans). Only ListPairs may
// walk an index: it has no filter, so it reads every pair. The fixture is
// three feeds' worth of rows, shaped like the real data: 200 pairs with many
// CPEs each, and about 375 distinct non-empty titles shared by several CPEs.
func TestQueryPlans(t *testing.T) {
	ctx, q, b := newSchemaDB(t)
	for f := range 3 {
		for i := range 2000 / 3 {
			pair := i % 200
			title := ""
			if i%4 != 0 {
				title = fmt.Sprintf("Title %03d", i%500)
			}
			if err := q.InsertCpe(ctx, sqlitedb.InsertCpeParams{
				Vendor: fmt.Sprintf("vendor%03d", pair/2), Product: fmt.Sprintf("product%03d", pair),
				CpeUri: fmt.Sprintf("cpe:/a:vendor%03d:product%03d:%d", pair/2, pair, i),
				CpeFs:  fmt.Sprintf("cpe:2.3:a:vendor%03d:product%03d:%d:*:*:*:*:*:*:*", pair/2, pair, i),
				Title:  title, Deprecated: int64((i + f) % 2),
			}); err != nil {
				t.Fatal(err)
			}
		}
	}
	// The planner picks plans from statistics, as it will on a published file.
	if _, err := b.DB.ExecContext(ctx, "ANALYZE"); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name     string
		wantArgs int
		want     string // the prefix a plan line must have
		walkOK   bool   // a SCAN of cpe is allowed
		noTemp   bool   // no temp b-tree for DISTINCT
	}{
		{"ListEntries", 2, "SEARCH cpe USING INDEX", false, false},
		{"ListTitleCpes", 1, "SEARCH cpe USING INDEX", false, false},
		{"ListPairs", 0, "SCAN cpe USING COVERING INDEX", true, true},
		{"ListTitles", 0, "SEARCH cpe USING COVERING INDEX", false, true},
	} {
		text := queryText(t, tc.name)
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
			if !tc.walkOK && strings.HasPrefix(d, "SCAN cpe") {
				t.Errorf("%s plan line %q, want no SCAN of cpe", tc.name, d)
			}
			if tc.noTemp && strings.Contains(d, "USE TEMP B-TREE FOR DISTINCT") {
				t.Errorf("%s plan line %q, want no temp b-tree for DISTINCT", tc.name, d)
			}
		}
		if !saw {
			t.Errorf("%s plan %v, want a line starting %q", tc.name, details, tc.want)
		}
	}
}
