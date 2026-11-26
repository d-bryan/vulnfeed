//go:build integration

package cve

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// Spec cve-source, "A missing CVE table after the first load is a read
// failure" (bound-serve-database-access design D7, CR-032): once the stamp
// says a feed loaded, a missing table inside a list build is a 500 problem,
// never an empty page, and the failure is not cached. Renaming the table
// away and back stands in for an upstream bump that drops it and an ingest
// that creates it again, and keeps its rows and grants.
func TestListMissingTableAfterLoad(t *testing.T) {
	pg := loadCpeRowRecords(t)
	s := serveStore(t, pg)
	a := cveAPI(t, s)
	byCpe := "/v1/cves/by-cpe?cpe=" + url.QueryEscape("cpe:/a:acme:gadget")

	for _, tc := range []struct {
		name, table, path, want string
	}{
		{"listCveIds", "nvds", "/v1/cves/ids", "CVE-2099-0002"},
		{"listCvesByCpe", "nvd_cpes", byCpe, "CVE-2099-0201"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			hide(t, pg, tc.table)
			rec := serve(t, a, http.MethodGet, tc.path, "")
			if rec.Code != http.StatusInternalServerError || !isProblem(rec) {
				t.Fatalf("%s with cve.%s missing = %d %s, want a 500 problem", tc.name, tc.table, rec.Code, rec.Body)
			}
			if strings.Contains(rec.Body.String(), tc.table) {
				t.Errorf("500 body names the table: %s", rec.Body)
			}

			restore(t, pg, tc.table)
			rec = serve(t, a, http.MethodGet, tc.path, "")
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), tc.want) {
				t.Errorf("%s after cve.%s is back = %d %s, want 200 with %s", tc.name, tc.table, rec.Code, rec.Body, tc.want)
			}
		})
	}
}

// Never loaded is still empty: the stamp reads no fetch metadata, so no list
// is built and nothing reads a missing table.
func TestListNeverLoadedStillEmpty(t *testing.T) {
	pg, _ := loadDB(t)
	a := cveAPI(t, serveStore(t, pg))
	for _, path := range []string{"/v1/cves/ids", "/v1/cves/by-cpe?cpe=" + url.QueryEscape("cpe:/a:acme:gadget")} {
		rec := serve(t, a, http.MethodGet, path, "")
		if rec.Code != http.StatusOK || strings.Contains(rec.Body.String(), "nextCursor") {
			t.Errorf("%s on a never-loaded schema = %d %s, want 200 with no items", path, rec.Code, rec.Body)
		}
	}
}

func hide(t *testing.T, pg *dbtest.Postgres, table string) {
	t.Helper()
	superExec(t, pg, `ALTER TABLE cve.`+table+` RENAME TO `+table+`_hidden`)
}

func restore(t *testing.T, pg *dbtest.Postgres, table string) {
	t.Helper()
	superExec(t, pg, `ALTER TABLE cve.`+table+`_hidden RENAME TO `+table)
}
