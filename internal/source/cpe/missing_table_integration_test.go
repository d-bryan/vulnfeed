//go:build integration

package cpe

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// superExec runs stmts as the superuser.
func superExec(t *testing.T, pg *dbtest.Postgres, stmts ...string) {
	t.Helper()
	conn, err := pgx.Connect(t.Context(), pg.SuperuserDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(t.Context()) }()
	for _, s := range stmts {
		if _, err := conn.Exec(t.Context(), s); err != nil {
			t.Fatalf("%s: %v", s, err)
		}
	}
}

// cpeListPaths are the three operations that read categorized_cpes.
var cpeListPaths = []string{
	"/v1/cpes/vendor-products", // listCpeVendorProducts
	"/v1/cpes/golang/go",       // listCpes
	"/v1/cpes/search?title=Go", // searchCpes
}

// Spec cpe-source, "A missing CPE table after the first load is a read
// failure" (bound-serve-database-access design D7, CR-032, owner scope
// addition): once the stamp says a feed loaded, a missing categorized_cpes
// is a 500 problem for every list operation, never an empty answer, and the
// failure is not cached. Renaming the table away and back keeps its rows and
// grants.
func TestListMissingTableAfterLoad(t *testing.T) {
	pg, sourceDSN := loadDB(t)
	mustLoad(t, sourceDSN, FeedVuls, fixtureStep(models.Vuls, vulsRows...))
	a := cpeAPI(t, serveStore(t, pg, everyFeed))

	superExec(t, pg, `ALTER TABLE cpe.categorized_cpes RENAME TO categorized_cpes_hidden`)
	for _, path := range cpeListPaths {
		rec := get(t, a, path)
		if rec.Code != http.StatusInternalServerError || !isProblem(rec) {
			t.Errorf("%s with categorized_cpes missing = %d %s, want a 500 problem", path, rec.Code, rec.Body)
		}
		if strings.Contains(rec.Body.String(), "categorized_cpes") {
			t.Errorf("%s: 500 body names the table: %s", path, rec.Body)
		}
	}

	superExec(t, pg, `ALTER TABLE cpe.categorized_cpes_hidden RENAME TO categorized_cpes`)
	rec := get(t, a, "/v1/cpes/vendor-products")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "only_tool") {
		t.Errorf("listCpeVendorProducts after the table is back = %d %s, want 200 with the pairs", rec.Code, rec.Body)
	}
}

// Never loaded is still empty: the stamp reads no fetch metadata, so nothing
// reads the missing table.
func TestListNeverLoadedStillEmpty(t *testing.T) {
	pg, _ := loadDB(t)
	a := cpeAPI(t, serveStore(t, pg, everyFeed))
	for _, path := range cpeListPaths {
		rec := get(t, a, path)
		if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "nextCursor") {
			t.Errorf("%s on a never-loaded schema = %d %s, want 200 with no items", path, rec.Code, rec.Body)
		}
	}
}
