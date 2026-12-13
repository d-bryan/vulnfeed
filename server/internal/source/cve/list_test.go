package cve

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/cveid"
)

// listReader is a Reader whose lists come from fields: ids is the sorted
// set of listCveIds without cpe.
type listReader struct {
	fakeReader
	ids []string
}

func (f listReader) ListIDs(_ context.Context, cpe string) ([]string, error) {
	if f.err != nil {
		return nil, f.err
	}
	if cpe != "" {
		return nil, fmt.Errorf("unexpected cpe %q", cpe)
	}
	return f.ids, nil
}

// manyIDs returns n IDs in numeric order.
func manyIDs(n int) []string {
	out := make([]string, n)
	for i := range n {
		out[i] = fmt.Sprintf("CVE-2024-%04d", i+1)
	}
	return out
}

func decodePage[T any](t *testing.T, body []byte) api.Page[T] {
	t.Helper()
	var p api.Page[T]
	if err := json.Unmarshal(body, &p); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return p
}

// Spec pagination, "Page size": scenario "Default limit"; spec cve-source,
// "List CVE IDs": scenario "First page".
func TestListCveIdsDefaultLimit(t *testing.T) {
	a := cveAPI(t, listReader{ids: manyIDs(120)})
	rec := serve(t, a, http.MethodGet, "/v1/cves/ids", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	p := decodePage[string](t, rec.Body.Bytes())
	if len(p.Items) != 50 || p.Items[0] != "CVE-2024-0001" || p.NextCursor == "" {
		t.Errorf("first page = %d items from %v, cursor %q; want 50 from CVE-2024-0001 with a cursor", len(p.Items), p.Items[:1], p.NextCursor)
	}

	walked := slices.Clone(p.Items)
	for p.NextCursor != "" {
		rec = serve(t, a, http.MethodGet, "/v1/cves/ids?cursor="+p.NextCursor, "")
		p = decodePage[string](t, rec.Body.Bytes())
		walked = append(walked, p.Items...)
	}
	if !slices.Equal(walked, manyIDs(120)) {
		t.Errorf("walk returned %d IDs, want the 120 once each, in order", len(walked))
	}
}

// Spec pagination, "Page size" and "Cursor": 422 cases name the parameter.
func TestListCveIdsBadInput(t *testing.T) {
	a := cveAPI(t, listReader{ids: manyIDs(3)})
	notCve := base64.RawURLEncoding.EncodeToString([]byte("EUVD-2024-1"))
	for path, param := range map[string]string{
		"/v1/cves/ids?limit=51":         "query.limit",
		"/v1/cves/ids?limit=0":          "query.limit",
		"/v1/cves/ids?cursor=%25%25%25": "query.cursor",
		"/v1/cves/ids?cursor=" + notCve: "query.cursor",
	} {
		rec := serve(t, a, http.MethodGet, path, "")
		if rec.Code != http.StatusUnprocessableEntity || !isProblem(rec) || !strings.Contains(rec.Body.String(), param) {
			t.Errorf("%s: status %d, body %s; want 422 problem+json naming %s", path, rec.Code, rec.Body, param)
		}
	}
}

// Spec pagination, "Cursor": scenario "Empty set".
func TestListCveIdsEmpty(t *testing.T) {
	rec := serve(t, cveAPI(t, listReader{}), http.MethodGet, "/v1/cves/ids", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if p := decodePage[string](t, rec.Body.Bytes()); len(p.Items) != 0 || p.NextCursor != "" {
		t.Errorf("empty set page = %+v, want no items and no cursor", p)
	}
}

// Design D6: /v1/cves/ids is listCveIds, not getCve with cveId "ids".
func TestListCveIdsRoute(t *testing.T) {
	a := cveAPI(t, listReader{ids: []string{"CVE-2024-3400"}})
	rec := serve(t, a, http.MethodGet, "/v1/cves/ids", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if p := decodePage[string](t, rec.Body.Bytes()); !slices.Equal(p.Items, []string{"CVE-2024-3400"}) {
		t.Errorf("items = %v", p.Items)
	}
	op := a.OpenAPI().Paths["/v1/cves/ids"].Get
	if op == nil || op.OperationID != "listCveIds" || !slices.Equal(op.Tags, []string{"cve"}) {
		t.Errorf("GET /v1/cves/ids operation = %+v, want listCveIds tagged cve", op)
	}
}

// Spec cve-source, "CVE endpoints need the database": scenario "Database
// down, paged"; spec runs without a reader.
func TestListCveIdsUnavailable(t *testing.T) {
	for name, r := range map[string]Reader{
		"database down": listReader{fakeReader: fakeReader{err: ErrUnavailable}},
		"no reader":     nil,
	} {
		rec := serve(t, cveAPI(t, r), http.MethodGet, "/v1/cves/ids", "")
		if rec.Code != http.StatusServiceUnavailable || !isProblem(rec) {
			t.Errorf("%s: status %d, body %s; want 503 problem+json", name, rec.Code, rec.Body)
		}
	}
}

// Spec cve-source, "List CVE IDs": scenario "Numeric order" (design D2).
func TestCveIDOrder(t *testing.T) {
	got := []string{"CVE-2024-10000", "CVE-2023-99999", "CVE-2024-9999", "CVE-2024-0001"}
	cveid.Sort(got)
	want := []string{"CVE-2023-99999", "CVE-2024-0001", "CVE-2024-9999", "CVE-2024-10000"}
	if !slices.Equal(got, want) {
		t.Errorf("sorted = %v, want %v", got, want)
	}
	if !cveOrder.Valid("CVE-2024-10000") || cveOrder.Valid("cve-2024-1") || cveOrder.Valid("EUVD-2024-1") {
		t.Error("cveOrder.Valid accepts the wrong keys")
	}
}
