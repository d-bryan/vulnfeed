package msrc

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/source/msrc/sqlitedb"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// The schema is first used in production by the loader; this keeps the
// constants referenced until then.
var (
	_ = storeSchemaVersion
	_ = schemaSQL
)

// newSchemaDB opens a throwaway build file with the MSRC schema applied.
func newSchemaDB(t *testing.T) (context.Context, *sqlitedb.Queries, *store.Build) {
	t.Helper()
	ctx := context.Background()
	b, err := store.NewBuild(ctx, t.TempDir(), "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Discard() })
	if _, err := b.DB.ExecContext(ctx, schemaSQL); err != nil {
		t.Fatalf("apply schema: %v", err)
	}
	return ctx, sqlitedb.New(b.DB), b
}

// The table CHECKs are the last line of defence for the keys the API looks
// up: a loader bug must fail the build, not publish a row nothing can find.
func TestSchemaRejectsInvalidKeys(t *testing.T) {
	ctx, q, _ := newSchemaDB(t)

	badVuln := []string{
		"cve-2024-0001",  // lower case
		"CVE-2024-001",   // three-digit sequence
		"CVE-2024-0001x", // trailing non-digit
		"CVE-24-0001",    // two-digit year
		"ADV990001",      // not a CVE ID
		"",
	}
	for _, id := range badVuln {
		err := q.InsertVulnerability(ctx, sqlitedb.InsertVulnerabilityParams{CveID: id, Record: []byte("x")})
		if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
			t.Errorf("InsertVulnerability(%q) = %v, want a CHECK failure", id, err)
		}
	}

	badKB := []string{
		"123456789", // nine digits
		"1234",      // four digits
		"12a456",    // non-digit
		"",
	}
	for _, id := range badKB {
		err := q.InsertSupersedence(ctx, sqlitedb.InsertSupersedenceParams{KbID: id, SupersededBy: "[]"})
		if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
			t.Errorf("InsertSupersedence(%q) = %v, want a CHECK failure", id, err)
		}
	}
	for _, v := range []string{"not json", `{"a":1}`, `"4503327"`} {
		err := q.InsertSupersedence(ctx, sqlitedb.InsertSupersedenceParams{KbID: "4503327", SupersededBy: v})
		if err == nil || !strings.Contains(err.Error(), "CHECK constraint failed") {
			t.Errorf("InsertSupersedence(superseded_by=%q) = %v, want a CHECK failure", v, err)
		}
	}

	for _, id := range []string{"CVE-2024-0001", "CVE-2024-123456"} {
		if err := q.InsertVulnerability(ctx, sqlitedb.InsertVulnerabilityParams{CveID: id, Record: []byte("x")}); err != nil {
			t.Errorf("InsertVulnerability(%q): %v", id, err)
		}
	}
	for _, id := range []string{"12345", "4503327", "12345678"} {
		if err := q.InsertSupersedence(ctx, sqlitedb.InsertSupersedenceParams{KbID: id, SupersededBy: `["5000001"]`}); err != nil {
			t.Errorf("InsertSupersedence(%q): %v", id, err)
		}
	}
}

// STRICT makes SQLite reject a value of the wrong type instead of coercing
// it (spec section 2).
func TestSchemaIsStrict(t *testing.T) {
	ctx, _, b := newSchemaDB(t)
	rows, err := b.DB.QueryContext(ctx, `SELECT name, strict, wr FROM pragma_table_list WHERE schema = 'main' AND name IN ('vulnerability', 'kb_supersedence') ORDER BY name`)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var name string
		var strict, withoutRowid int
		if err := rows.Scan(&name, &strict, &withoutRowid); err != nil {
			t.Fatal(err)
		}
		if strict != 1 || withoutRowid != 1 {
			t.Errorf("table %s: strict=%d wr=%d, want 1 and 1", name, strict, withoutRowid)
		}
		got = append(got, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	if want := "kb_supersedence,vulnerability"; strings.Join(got, ",") != want {
		t.Fatalf("tables = %v, want %s", got, want)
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

// A lookup by key must be a primary-key search, never a scan: serve reads
// run with four connections, so a scan of a table of this size would show up
// as latency on every request (spec, Verification: Query plans).
func TestQueryPlans(t *testing.T) {
	ctx, q, b := newSchemaDB(t)
	for i := range 10 {
		if err := q.InsertVulnerability(ctx, sqlitedb.InsertVulnerabilityParams{
			CveID: fmt.Sprintf("CVE-2024-%04d", i+1), Record: []byte("r"),
		}); err != nil {
			t.Fatal(err)
		}
		if err := q.InsertSupersedence(ctx, sqlitedb.InsertSupersedenceParams{
			KbID: fmt.Sprintf("45033%02d", i), SupersededBy: "[]",
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"GetVulnerability", "GetSupersedence"} {
		rows, err := b.DB.QueryContext(ctx, "EXPLAIN QUERY PLAN "+queryText(t, name), "x")
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		n := 0
		for rows.Next() {
			var id, parent, notused int
			var detail string
			if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
				_ = rows.Close()
				t.Fatalf("%s: %v", name, err)
			}
			n++
			t.Logf("%s plan: %s", name, detail)
			if strings.HasPrefix(detail, "SCAN") || !strings.HasPrefix(detail, "SEARCH ") {
				t.Errorf("%s plan line %q, want SEARCH and no SCAN", name, detail)
			}
		}
		if err := rows.Err(); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		_ = rows.Close()
		if n == 0 {
			t.Errorf("%s: no plan lines", name)
		}
	}
}
