package oval

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/api"
)

// fakeReader answers from its fields, after resolving the release as the
// store does, or fails with err.
type fakeReader struct {
	store      *Store // resolves family and release
	defs       []OvalDefinition
	advisories []OvalAdvisoryCves
	err        error

	gotArch string // the arch the last lookup received
}

func newFakeReader() *fakeReader {
	// The store only resolves: it never reads, so its storage.dir is never opened.
	return &fakeReader{store: NewStore(".", defaultOVAL, slog.New(slog.DiscardHandler))}
}

func (f *fakeReader) lookup(family, release, arch string) ([]OvalDefinition, error) {
	if _, err := f.store.resolve(family, release); err != nil {
		return nil, err
	}
	f.gotArch = arch
	if f.err != nil {
		return nil, f.err
	}
	if f.defs == nil {
		return []OvalDefinition{}, nil
	}
	return f.defs, nil
}

// definitionOrder pages the fake's definitions as the store pages keys.
var definitionOrder = api.Order[OvalDefinition]{
	Key:     func(d OvalDefinition) string { return d.DefinitionID },
	Compare: strings.Compare,
	Valid:   func(key string) bool { return key != "" },
}

func (f *fakeReader) PackagePage(_ context.Context, family, release, _, arch, cursor string, limit int) (api.Page[OvalDefinition], error) {
	defs, err := f.lookup(family, release, arch)
	if err != nil {
		return api.Page[OvalDefinition]{}, err
	}
	return api.Paginate(defs, definitionOrder, cursor, limit)
}

func (f *fakeReader) ByCve(_ context.Context, family, release, _, arch string) ([]OvalDefinition, error) {
	return f.lookup(family, release, arch)
}

func (f *fakeReader) Advisories(_ context.Context, family, release string) ([]OvalAdvisoryCves, error) {
	if _, err := f.store.resolve(family, release); err != nil {
		return nil, err
	}
	if f.err != nil {
		return nil, f.err
	}
	if f.advisories == nil {
		return []OvalAdvisoryCves{}, nil
	}
	return f.advisories, nil
}

func ovalAPI(t *testing.T, r Reader) *api.API {
	t.Helper()
	a, err := api.New(Register(r, slog.New(slog.DiscardHandler)))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func get(t *testing.T, a *api.API, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))
	return rec
}

func isProblem(rec *httptest.ResponseRecorder) bool {
	return strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json")
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %s: %v", rec.Body, err)
	}
	return v
}

// Every OVAL operation has its explicit operation ID and the tag oval
// (06-ARCHITECTURE.md, API surface).
func TestOvalOperations(t *testing.T) {
	a := ovalAPI(t, nil)
	for path, id := range map[string]string{
		"/v1/oval/{family}/{release}/packages/{name}": "listOvalByPackage",
		"/v1/oval/{family}/{release}/cves/{cveId}":    "listOvalByCve",
		"/v1/oval/{family}/{release}/advisories":      "listOvalAdvisories",
	} {
		item := a.OpenAPI().Paths[path]
		if item == nil || item.Get == nil {
			t.Errorf("no GET %s", path)
			continue
		}
		if item.Get.OperationID != id || !slices.Equal(item.Get.Tags, []string{"oval"}) {
			t.Errorf("GET %s = %s %v, want %s tagged oval", path, item.Get.OperationID, item.Get.Tags, id)
		}
	}
}

// Spec oval-source, "Only configured releases are served": scenarios
// "Unconfigured release" and "Unknown family": 404 problem+json naming
// what is configured.
func TestOvalNotConfigured(t *testing.T) {
	a := ovalAPI(t, newFakeReader())
	for path, want := range map[string]string{
		"/v1/oval/debian/11/packages/openssl":             "configured: 13, 12",
		"/v1/oval/debian/11/cves/CVE-2024-6387":           "configured: 13, 12",
		"/v1/oval/gentoo/1/advisories":                    "not an OVAL family",
		"/v1/oval/suse-enterprise-server/15.x/advisories": "configured: 15, 12",
	} {
		rec := get(t, a, path)
		if rec.Code != http.StatusNotFound || !isProblem(rec) || !strings.Contains(rec.Body.String(), want) {
			t.Errorf("GET %s = %d %s, want 404 problem+json saying %q", path, rec.Code, rec.Body, want)
		}
	}
}

// A release that is blank, very long or full of dots is not configured, on
// every operation: a 404, and the handler does not panic (a blank Amazon
// release once did, in the release normalization that ran before the
// configured check).
func TestOvalOddReleasesNotConfigured(t *testing.T) {
	a := ovalAPI(t, newFakeReader())
	releases := map[string]string{
		"space":    "%20",
		"tab":      "%09",
		"dots":     "1.2.3.4.5",
		"long":     strings.Repeat("9", 300),
		"longdots": "15." + strings.Repeat("9.", 150),
	}
	for _, family := range []string{"amazon", "debian", "suse-enterprise-server", "opensuse-leap"} {
		for name, rel := range releases {
			for _, op := range []string{"packages/x", "cves/CVE-2024-6387", "advisories"} {
				path := "/v1/oval/" + family + "/" + rel + "/" + op
				t.Run(family+"/"+name+"/"+op, func(t *testing.T) {
					rec := get(t, a, path)
					if rec.Code != http.StatusNotFound || !isProblem(rec) {
						t.Errorf("GET %.120s = %d %.200s, want 404 problem+json", path, rec.Code, rec.Body)
					}
				})
			}
		}
	}
}

// Input checks answer 422 before any read: a malformed cveId (spec
// "Malformed CVE ID"), an empty or 257-character package name, and limit 26
// (spec "Limit too large").
func TestOvalInputChecks(t *testing.T) {
	f := newFakeReader()
	a := ovalAPI(t, f)
	for _, path := range []string{
		"/v1/oval/redhat/9/cves/cve-2024-6387",
		"/v1/oval/redhat/9/cves/CVE-24-6387",
		"/v1/oval/debian/12/packages/" + strings.Repeat("a", 257),
		"/v1/oval/debian/12/advisories?limit=26",
		"/v1/oval/debian/12/advisories?limit=0",
		"/v1/oval/debian/12/advisories?cursor=!!",
	} {
		rec := get(t, a, path)
		if rec.Code != http.StatusUnprocessableEntity || !isProblem(rec) {
			t.Errorf("GET %s = %d %s, want 422 problem+json", path, rec.Code, rec.Body)
		}
	}
	// An empty name does not match the route at all.
	if rec := get(t, a, "/v1/oval/debian/12/packages/"); rec.Code != http.StatusNotFound {
		t.Errorf("GET .../packages/ = %d, want 404", rec.Code)
	}
	if rec := get(t, a, "/v1/oval/debian/12/packages/"+strings.Repeat("a", 256)); rec.Code != http.StatusOK {
		t.Errorf("a 256-character name = %d, want 200", rec.Code)
	}
}

// Spec oval-source, "OVAL answers before the first load and while the
// database is away": scenario "Database unreachable" (503 naming no host,
// role or password); any other read error is a 500 that hides its cause.
func TestOvalReadErrors(t *testing.T) {
	for _, tc := range []struct {
		err   error
		code  int
		leaks []string
	}{
		{ErrUnavailable, http.StatusServiceUnavailable, []string{"127.0.0.1", "vulnfeed_serve", "s3cret"}},
		{fmt.Errorf("read the definitions: %w", errors.New("pq: relation oops at 10.0.0.5")), http.StatusInternalServerError, []string{"oops", "10.0.0.5"}},
	} {
		f := newFakeReader()
		f.err = tc.err
		a := ovalAPI(t, f)
		for _, path := range []string{
			"/v1/oval/debian/12/packages/openssl",
			"/v1/oval/debian/12/cves/CVE-2024-6387",
			"/v1/oval/debian/12/advisories",
		} {
			rec := get(t, a, path)
			if rec.Code != tc.code || !isProblem(rec) {
				t.Errorf("GET %s with %v = %d, want %d problem+json", path, tc.err, rec.Code, tc.code)
			}
			for _, leak := range tc.leaks {
				if strings.Contains(rec.Body.String(), leak) {
					t.Errorf("GET %s body names %q: %s", path, leak, rec.Body)
				}
			}
		}
	}
	// spec registers with a nil reader: a call answers 503.
	if rec := get(t, ovalAPI(t, nil), "/v1/oval/debian/12/advisories"); rec.Code != http.StatusServiceUnavailable {
		t.Errorf("nil reader = %d, want 503", rec.Code)
	}
}

// Spec oval-source, "OVAL answers before the first load and while the
// database is away": scenario "Never loaded": an empty definitions list
// and an empty page, as arrays.
func TestOvalEmptyBeforeLoad(t *testing.T) {
	a := ovalAPI(t, newFakeReader())
	if rec := get(t, a, "/v1/oval/debian/13/cves/CVE-2024-6387"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"definitions":[]`) {
		t.Errorf("by CVE = %d %s, want 200 with an empty definitions array", rec.Code, rec.Body)
	}
	for _, path := range []string{"/v1/oval/debian/13/packages/openssl", "/v1/oval/debian/13/advisories"} {
		rec := get(t, a, path)
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"items":[]`) || strings.Contains(rec.Body.String(), "nextCursor") {
			t.Errorf("GET %s = %d %s, want 200 with an empty page", path, rec.Code, rec.Body)
		}
	}
}

// Spec oval-source, "OVAL definitions by package" (owner decision O9):
// scenarios "Many definitions" and "Cursor walk", and the page query's 422s
// ("Limit too large", a bad cursor).
func TestOvalPackagePages(t *testing.T) {
	f := newFakeReader()
	for i := range 30 {
		f.defs = append(f.defs, OvalDefinition{DefinitionID: fmt.Sprintf("oval:test:def:%04d", i)})
	}
	a := ovalAPI(t, f)

	first := decode[api.Page[OvalDefinition]](t, get(t, a, "/v1/oval/debian/12/packages/linux"))
	if len(first.Items) != 25 || first.NextCursor == "" {
		t.Fatalf("first page: %d items, cursor %q; want 25 and a cursor", len(first.Items), first.NextCursor)
	}
	for _, limit := range []int{1, 25} {
		var got []string
		cursor := ""
		for range 100 {
			path := fmt.Sprintf("/v1/oval/debian/12/packages/linux?limit=%d", limit)
			if cursor != "" {
				path += "&cursor=" + cursor
			}
			p := decode[api.Page[OvalDefinition]](t, get(t, a, path))
			for _, d := range p.Items {
				got = append(got, d.DefinitionID)
			}
			if cursor = p.NextCursor; cursor == "" {
				break
			}
		}
		if len(got) != 30 || !slices.IsSorted(got) || len(slices.Compact(slices.Clone(got))) != 30 {
			t.Errorf("walk at limit %d returned %d definitions, want each of 30 once, in order", limit, len(got))
		}
	}
	for _, path := range []string{
		"/v1/oval/debian/12/packages/linux?limit=26",
		"/v1/oval/debian/12/packages/linux?limit=0",
		"/v1/oval/debian/12/packages/linux?cursor=!!",
	} {
		if rec := get(t, a, path); rec.Code != http.StatusUnprocessableEntity || !isProblem(rec) {
			t.Errorf("GET %s = %d %s, want 422 problem+json", path, rec.Code, rec.Body)
		}
	}
}

// Spec oval-source, "OVAL definitions by package": arch reaches the
// reader; and "List OVAL advisories": scenarios "First page" and "Cursor
// walk" over a fake list.
func TestOvalPagingAndArch(t *testing.T) {
	f := newFakeReader()
	f.defs = []OvalDefinition{{DefinitionID: "a"}}
	for i := range 30 {
		f.advisories = append(f.advisories, OvalAdvisoryCves{AdvisoryID: fmt.Sprintf("DSA-%04d", i), CveIDs: []string{}})
	}
	a := ovalAPI(t, f)

	if rec := get(t, a, "/v1/oval/amazon/2023/packages/kernel?arch=aarch64"); rec.Code != http.StatusOK || f.gotArch != "aarch64" {
		t.Errorf("arch = %q (status %d), want aarch64 passed through", f.gotArch, rec.Code)
	}

	first := decode[api.Page[OvalAdvisoryCves]](t, get(t, a, "/v1/oval/debian/12/advisories"))
	if len(first.Items) != 25 || first.NextCursor == "" {
		t.Fatalf("first page: %d items, cursor %q; want 25 and a cursor", len(first.Items), first.NextCursor)
	}
	for _, limit := range []int{1, 25} {
		var got []string
		cursor := ""
		for range 100 {
			path := fmt.Sprintf("/v1/oval/debian/12/advisories?limit=%d", limit)
			if cursor != "" {
				path += "&cursor=" + cursor
			}
			p := decode[api.Page[OvalAdvisoryCves]](t, get(t, a, path))
			for _, it := range p.Items {
				got = append(got, it.AdvisoryID)
			}
			if cursor = p.NextCursor; cursor == "" {
				break
			}
		}
		if len(got) != 30 || !slices.IsSorted(got) || len(slices.Compact(slices.Clone(got))) != 30 {
			t.Errorf("walk at limit %d returned %d advisories (sorted %v), want each of 30 once, in order", limit, len(got), slices.IsSorted(got))
		}
	}
}
