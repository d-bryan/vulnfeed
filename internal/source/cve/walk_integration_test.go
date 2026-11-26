//go:build integration

package cve

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/cveid"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

const widgetCpe = "cpe:/a:acme:widget"

// walk follows nextCursor from the first page of path (which has a query
// string) at limit, returning each page's item keys in order.
func walk(t *testing.T, a *api.API, path string, limit int, key func(json.RawMessage) string) []string {
	t.Helper()
	var out []string
	cursor := ""
	for pages := 0; ; pages++ {
		if pages > 1000 {
			t.Fatalf("%s: no last page after 1000 pages", path)
		}
		q := path
		if limit > 0 {
			q += fmt.Sprintf("&limit=%d", limit)
		}
		if cursor != "" {
			q += "&cursor=" + url.QueryEscape(cursor)
		}
		rec := serve(t, a, http.MethodGet, q, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", q, rec.Code, rec.Body)
		}
		var p api.Page[json.RawMessage]
		if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
			t.Fatal(err)
		}
		if limit > 0 && len(p.Items) > limit {
			t.Fatalf("%s: %d items, limit %d", q, len(p.Items), limit)
		}
		for _, it := range p.Items {
			out = append(out, key(it))
		}
		if p.NextCursor == "" {
			return out
		}
		cursor = p.NextCursor
	}
}

func idKey(raw json.RawMessage) string {
	var s string
	_ = json.Unmarshal(raw, &s)
	return s
}

func fieldKey(field string) func(json.RawMessage) string {
	return func(raw json.RawMessage) string {
		var m map[string]any
		_ = json.Unmarshal(raw, &m)
		return fmt.Sprint(m[field])
	}
}

// TEST-012; spec pagination, "Full walk returns each item once": every
// paged CVE operation, walked at limit 1 and at its default, returns each
// item of the store's list exactly once, in order.
func TestCursorWalk(t *testing.T) {
	pg := loadCpeRecords(t)
	ctx := context.Background()
	s := serveStoreWith(t, pg, defaultCVE)
	a := cveAPI(t, s)

	ids, err := s.ListIDs(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	cpeIDs, err := s.ListIDs(ctx, widgetCpe)
	if err != nil {
		t.Fatal(err)
	}
	q := "cpe=" + url.QueryEscape(widgetCpe)
	cases := []struct {
		name string
		path string
		key  func(json.RawMessage) string
		want []string
	}{
		{"listCveIds", "/v1/cves/ids?", idKey, ids},
		{"listCveIds?cpe", "/v1/cves/ids?" + q, idKey, cpeIDs},
		{"listCvesByCpe", "/v1/cves/by-cpe?" + q, fieldKey("cveId"), cpeIDs},
	}
	for _, feed := range []string{FeedEUVD, FeedFortinet, FeedPaloAlto, FeedCisco} {
		advs, err := s.ListAdvisories(ctx, feed)
		if err != nil {
			t.Fatal(err)
		}
		var keys []string
		for _, a := range advs {
			keys = append(keys, a.AdvisoryID)
		}
		cases = append(cases, struct {
			name string
			path string
			key  func(json.RawMessage) string
			want []string
		}{"listCveAdvisories/" + feed, "/v1/cves/advisories/" + feed + "?", fieldKey("advisoryId"), keys})
	}

	if len(ids) < 3 || len(cpeIDs) < 2 {
		t.Fatalf("fixtures too small for a walk: %d IDs, %d CPE IDs", len(ids), len(cpeIDs))
	}
	for _, c := range cases {
		for _, limit := range []int{1, 0} {
			got := walk(t, a, c.path, limit, c.key)
			if !slices.Equal(got, c.want) {
				t.Errorf("%s at limit %d: walk = %v, want %v", c.name, limit, got, c.want)
			}
		}
	}
}

// fortinetReload returns the ingest role's cve DSN, for a second load.
func fortinetReload(t *testing.T, pg *dbtest.Postgres) string {
	t.Helper()
	dsn, err := db.SourceDSN(pg.IngestDSN, schema)
	if err != nil {
		t.Fatal(err)
	}
	return dsn
}

// Spec pagination, "Cursors survive a re-ingest" and "Lists follow the
// latest load": a cursor taken before a load still pages after it, and a
// new walk sees the new CVE without a new store (no serve restart).
func TestCursorAcrossReload(t *testing.T) {
	pg := loadEveryFeed(t)
	ctx := context.Background()
	s := serveStoreWith(t, pg, defaultCVE)
	a := cveAPI(t, s)

	rec := serve(t, a, http.MethodGet, "/v1/cves/ids?limit=2", "")
	first := decodePage[string](t, rec.Body.Bytes())
	if len(first.Items) != 2 || first.NextCursor == "" {
		t.Fatalf("first page = %+v", first)
	}

	sourceDSN := fortinetReload(t, pg)
	withSteps(t, map[string]feedStep{FeedFortinet: fortinetStep(
		fortinetAdv("CVE-2099-0001", "one"), fortinetAdv("CVE-2099-0050", "new"))})
	if err := NewSource(defaultCVE).Load(ctx, sourceDSN, ingest.Item{Feed: FeedFortinet}); err != nil {
		t.Fatal(err)
	}

	rec = serve(t, a, http.MethodGet, "/v1/cves/ids?limit=2&cursor="+url.QueryEscape(first.NextCursor), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("old cursor after a load: status %d: %s", rec.Code, rec.Body)
	}
	next := decodePage[string](t, rec.Body.Bytes())
	if len(next.Items) == 0 || cveid.Compare(next.Items[0], first.Items[1]) <= 0 {
		t.Errorf("page after the old cursor = %v, want IDs after %s", next.Items, first.Items[1])
	}

	all := walk(t, a, "/v1/cves/ids?", 0, idKey)
	if !slices.Contains(all, "CVE-2099-0050") {
		t.Errorf("walk after the load = %v, want CVE-2099-0050", all)
	}
}
