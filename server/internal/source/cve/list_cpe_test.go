package cve

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/api"
)

const widget = "cpe:/a:acme:widget"

// cpeReader lists byCpe[cpe] and answers CpePage with one NVD record per
// picked ID, remembering the IDs it was asked for.
type cpeReader struct {
	fakeReader
	byCpe map[string][]string
	asked *[][]string
}

func (f cpeReader) ListIDs(_ context.Context, cpe string) ([]string, error) {
	if cpe == "" {
		return nil, fmt.Errorf("want a cpe")
	}
	return f.byCpe[cpe], nil
}

func (f cpeReader) CpePage(_ context.Context, cpe string, pick func([]string) (api.Page[string], error)) (api.Page[CveDetail], error) {
	page, err := pick(f.byCpe[cpe])
	if err != nil {
		return api.Page[CveDetail]{}, err
	}
	ids := page.Items
	if f.asked != nil {
		*f.asked = append(*f.asked, slices.Clone(ids))
	}
	out := make([]CveDetail, len(ids))
	for i, id := range ids {
		out[i] = CveDetail{CveID: id, Nvd: []NvdRecord{{CveID: id}}}
	}
	return api.Page[CveDetail]{Items: out, NextCursor: page.NextCursor}, nil
}

// Spec cve-source, "List CVE IDs by CPE": scenario "Not a CPE URI"; "List
// CVEs by CPE": scenario "CPE missing".
func TestCpeInputRejected(t *testing.T) {
	a := cveAPI(t, cpeReader{byCpe: map[string][]string{}})
	for path, param := range map[string]string{
		"/v1/cves/ids?cpe=paloalto":                   "query.cpe",
		"/v1/cves/by-cpe?cpe=paloalto":                "query.cpe",
		"/v1/cves/by-cpe?cpe=cpe:2.3:a:acme:widget:*": "query.cpe",
		"/v1/cves/by-cpe":                             "cpe",
	} {
		rec := serve(t, a, http.MethodGet, path, "")
		if rec.Code != http.StatusUnprocessableEntity || !isProblem(rec) || !strings.Contains(rec.Body.String(), param) {
			t.Errorf("%s: status %d, body %s; want 422 problem+json naming %s", path, rec.Code, rec.Body, param)
		}
	}
}

// Spec cve-source, "List CVEs by CPE": scenario "Details of matching CVEs":
// the details come in the same order as listCveIds?cpe=, 25 at a time, and
// only the page's IDs are read.
func TestListCvesByCpeFollowsIDs(t *testing.T) {
	var asked [][]string
	ids := manyIDs(30)
	a := cveAPI(t, cpeReader{byCpe: map[string][]string{widget: ids}, asked: &asked})
	q := "?cpe=" + url.QueryEscape(widget)

	recIDs := serve(t, a, http.MethodGet, "/v1/cves/ids"+q, "")
	if recIDs.Code != http.StatusOK {
		t.Fatalf("listCveIds?cpe: status %d: %s", recIDs.Code, recIDs.Body)
	}
	if p := decodePage[string](t, recIDs.Body.Bytes()); !slices.Equal(p.Items, ids) || p.NextCursor != "" {
		t.Errorf("listCveIds?cpe = %v, cursor %q; want the 30 IDs on one page", p.Items, p.NextCursor)
	}

	var walked []string
	cursor := ""
	for {
		rec := serve(t, a, http.MethodGet, "/v1/cves/by-cpe"+q+"&cursor="+cursor, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("listCvesByCpe: status %d: %s", rec.Code, rec.Body)
		}
		p := decodePage[CveDetail](t, rec.Body.Bytes())
		if len(p.Items) > 25 {
			t.Fatalf("page of %d details, want at most 25", len(p.Items))
		}
		for _, d := range p.Items {
			walked = append(walked, d.CveID)
		}
		if cursor = p.NextCursor; cursor == "" {
			break
		}
	}
	if !slices.Equal(walked, ids) {
		t.Errorf("listCvesByCpe walk = %v, want %v", walked, ids)
	}
	if len(asked) != 2 || len(asked[0]) != 25 || len(asked[1]) != 5 {
		t.Errorf("details read per page = %v, want 25 then 5", asked)
	}
}

// Design D6: GET /v1/cves/by-cpe is listCvesByCpe, tagged cve.
func TestListCvesByCpeOperation(t *testing.T) {
	op := cveAPI(t, nil).OpenAPI().Paths["/v1/cves/by-cpe"].Get
	if op == nil || op.OperationID != "listCvesByCpe" || !slices.Equal(op.Tags, []string{"cve"}) {
		t.Errorf("GET /v1/cves/by-cpe operation = %+v, want listCvesByCpe tagged cve", op)
	}
}
