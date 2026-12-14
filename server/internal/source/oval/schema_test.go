package oval

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/source/oval/sqlitedb"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

const goodSHA = "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"

// newSchemaDB opens a throwaway build file with the OVAL schema applied.
func newSchemaDB(t *testing.T) (context.Context, *sqlitedb.Queries, *store.Build) {
	t.Helper()
	ctx := context.Background()
	b, err := store.NewBuild(ctx, t.TempDir(), "oval", storeItem("debian", "12"))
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
		wantSHA     = "9daa725d71d317c27c5979834f4c4bcdf13dd286e37d3a3dfcf736266e55641e"
	)
	sum := sha256.Sum256([]byte(schemaSQL))
	if got := hex.EncodeToString(sum[:]); got != wantSHA || storeSchemaVersion != wantVersion {
		t.Errorf("schema sha256 = %s, storeSchemaVersion = %d; want %s and %d (a schema change needs a version bump)",
			got, storeSchemaVersion, wantSHA, wantVersion)
	}
}

func TestStoreItem(t *testing.T) {
	if got := storeItem("debian", "12"); got != "debian-12" {
		t.Errorf("storeItem = %q, want debian-12", got)
	}
}

// STRICT makes SQLite reject a value of the wrong type instead of coercing
// it, and WITHOUT ROWID makes the primary key the table's own b-tree, which
// the query plans below rely on (spec section 2).
func TestSchemaIsStrict(t *testing.T) {
	ctx, _, b := newSchemaDB(t)
	rows, err := b.DB.QueryContext(ctx, `SELECT name, strict, wr FROM pragma_table_list WHERE schema = 'main' AND name IN ('definition', 'package', 'cve', 'advisory') ORDER BY name`)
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
	if want := "advisory,cve,definition,package"; strings.Join(got, ",") != want {
		t.Fatalf("tables = %v, want %s", got, want)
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
	def := func(id string) sqlitedb.InsertDefinitionParams {
		return sqlitedb.InsertDefinitionParams{OsVersion: "12", DefID: id, Model: []byte("m")}
	}
	if err := q.InsertDefinition(ctx, def("d1")); err != nil {
		t.Fatalf("InsertDefinition: %v", err)
	}

	// cve.cve_id carries the API's form, so listOvalByCve can find every row.
	for _, id := range []string{"cve-2024-0001", "CVE-2024-001", "CVE-2024-0001x", "CVE-24-0001", "RHSA-2024:0001", ""} {
		err := q.InsertCve(ctx, sqlitedb.InsertCveParams{OsVersion: "12", CveID: id, DefID: "d1"})
		wantErr(t, fmt.Sprintf("InsertCve(%q)", id), err, "CHECK constraint failed")
	}
	// advisory.cve_id has no form check on purpose: listOvalAdvisories
	// returns a CVE ID that is not of the API's form, sorted last.
	if err := q.InsertAdvisory(ctx, sqlitedb.InsertAdvisoryParams{OsVersion: "12", AdvisoryID: "a1", CveID: "not-a-cve"}); err != nil {
		t.Errorf("InsertAdvisory with a free-form CVE ID: %v", err)
	}

	// Foreign keys are enforced on build connections.
	err := q.InsertPackage(ctx, sqlitedb.InsertPackageParams{OsVersion: "12", Name: "p", DefID: "missing", Arch: "x86_64"})
	wantErr(t, "InsertPackage(missing definition)", err, "FOREIGN KEY constraint failed")
	err = q.InsertPackage(ctx, sqlitedb.InsertPackageParams{OsVersion: "13", Name: "p", DefID: "d1", Arch: "x86_64"})
	wantErr(t, "InsertPackage(other os_version)", err, "FOREIGN KEY constraint failed")
	err = q.InsertCve(ctx, sqlitedb.InsertCveParams{OsVersion: "12", CveID: "CVE-2024-0001", DefID: "missing"})
	wantErr(t, "InsertCve(missing definition)", err, "FOREIGN KEY constraint failed")

	// A source needs its digest and the digest must be 64 lower-case hex.
	sha := goodSHA
	bad := def("d2")
	bad.Source = []byte("s")
	wantErr(t, "InsertDefinition(source without sha)", q.InsertDefinition(ctx, bad), "CHECK constraint failed")

	bad = def("d3")
	bad.SourceSha256 = sql.NullString{String: sha, Valid: true}
	wantErr(t, "InsertDefinition(sha without source)", q.InsertDefinition(ctx, bad), "CHECK constraint failed")

	for _, s := range []string{goodSHA[:63], goodSHA + "0", strings.ToUpper(goodSHA), "g" + goodSHA[1:], ""} {
		bad = def("d4")
		bad.Source = []byte("s")
		bad.SourceSha256 = sql.NullString{String: s, Valid: true}
		wantErr(t, fmt.Sprintf("InsertDefinition(sha %q)", s), q.InsertDefinition(ctx, bad), "CHECK constraint failed")
	}

	// Valid rows insert.
	good := def("d5")
	good.Source = []byte("s")
	good.SourceSha256 = sql.NullString{String: sha, Valid: true}
	if err := q.InsertDefinition(ctx, good); err != nil {
		t.Errorf("InsertDefinition(source and sha): %v", err)
	}
	if err := q.InsertPackage(ctx, sqlitedb.InsertPackageParams{OsVersion: "12", Name: "p", DefID: "d1", Arch: "x86_64"}); err != nil {
		t.Errorf("InsertPackage: %v", err)
	}
	for _, id := range []string{"CVE-2024-0001", "CVE-2024-123456"} {
		if err := q.InsertCve(ctx, sqlitedb.InsertCveParams{OsVersion: "12", CveID: id, DefID: "d1"}); err != nil {
			t.Errorf("InsertCve(%q): %v", id, err)
		}
	}
	src, err := q.GetDefinitionSource(ctx, sqlitedb.GetDefinitionSourceParams{OsVersion: "12", DefID: "d5"})
	if err != nil || string(src.Source) != "s" || !src.SourceSha256.Valid || src.SourceSha256.String != goodSHA {
		t.Errorf("GetDefinitionSource = %+v, %v", src, err)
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

// A read must be an index search, never a scan: serve reads run with four
// connections, so a scan would show up as latency on every request. A temp
// b-tree means the key order does not match the ORDER BY, which the API's
// stable page order depends on (spec, Verification: Query plans).
func TestQueryPlans(t *testing.T) {
	ctx, q, b := newSchemaDB(t)
	for _, osv := range []string{"11", "12", "13"} {
		for i := range 50 {
			def := fmt.Sprintf("def-%03d", i)
			if err := q.InsertDefinition(ctx, sqlitedb.InsertDefinitionParams{OsVersion: osv, DefID: def, Model: []byte("m")}); err != nil {
				t.Fatal(err)
			}
			for j := range 5 {
				if err := q.InsertPackage(ctx, sqlitedb.InsertPackageParams{
					OsVersion: osv, Name: fmt.Sprintf("pkg-%d", j), DefID: def, Arch: "x86_64",
				}); err != nil {
					t.Fatal(err)
				}
			}
			for j := range 3 {
				if err := q.InsertCve(ctx, sqlitedb.InsertCveParams{
					OsVersion: osv, CveID: fmt.Sprintf("CVE-2024-%04d", i*3+j+1), DefID: def,
				}); err != nil {
					t.Fatal(err)
				}
			}
			for j := range 2 {
				if err := q.InsertAdvisory(ctx, sqlitedb.InsertAdvisoryParams{
					OsVersion: osv, AdvisoryID: fmt.Sprintf("ADV-%03d", i), CveID: fmt.Sprintf("CVE-2024-%04d", i*2+j+1),
				}); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	noSort := map[string]bool{
		"ListDefinitionIDsByPackage": true, "ListDefinitionIDsByPackageArch": true, "ListDefinitionIDsByCve": true,
	}
	for _, name := range []string{
		"GetDefinition", "GetDefinitionSource", "ListDefinitionIDsByPackage", "ListDefinitionIDsByPackageArch",
		"ListDefinitionIDsByCve", "ListAdvisoryCves",
	} {
		text := queryText(t, name)
		args := make([]any, strings.Count(text, "?"))
		for i := range args {
			args[i] = "x"
		}
		n := 0
		func() {
			rows, err := b.DB.QueryContext(ctx, "EXPLAIN QUERY PLAN "+text, args...)
			if err != nil {
				t.Fatalf("%s: %v", name, err)
			}
			defer func() { _ = rows.Close() }() // read-only: a close error loses nothing
			for rows.Next() {
				var id, parent, notused int
				var detail string
				if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
				n++
				t.Logf("%s plan: %s", name, detail)
				if strings.HasPrefix(detail, "SCAN") {
					t.Errorf("%s plan line %q, want no SCAN", name, detail)
				}
				if noSort[name] && strings.Contains(detail, "USE TEMP B-TREE") {
					t.Errorf("%s plan line %q, want no temp b-tree", name, detail)
				}
			}
			if err := rows.Err(); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}()
		if n == 0 {
			t.Errorf("%s: no plan lines", name)
		}
	}
}
