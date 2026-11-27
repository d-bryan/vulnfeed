package cpe

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/api"
)

// fakeReader answers from its fields, or fails with err.
type fakeReader struct {
	pairs   []CpeVendorProduct
	entries map[string][]CpeEntry // by vendor/product
	matches []CpeMatch
	err     error

	gotLimit     int // the limit Search last received
	entriesCalls int // the ListEntries calls
}

func (f *fakeReader) ListPairs(context.Context) ([]CpeVendorProduct, error) { return f.pairs, f.err }

func (f *fakeReader) ListEntries(_ context.Context, vendor, product string) ([]CpeEntry, error) {
	f.entriesCalls++
	return f.entries[vendor+"/"+product], f.err
}

func (f *fakeReader) Search(_ context.Context, _ string, limit int) ([]CpeMatch, error) {
	f.gotLimit = limit
	if f.err != nil {
		return nil, f.err
	}
	return f.matches[:min(limit, len(f.matches))], nil
}

func cpeAPI(t *testing.T, r Reader) *api.API {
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

func manyPairs(n int) []CpeVendorProduct {
	out := make([]CpeVendorProduct, n)
	for i := range n {
		out[i] = CpeVendorProduct{Vendor: "vendor", Product: fmt.Sprintf("p%03d", i)}
	}
	return out
}

// Spec cpe-source, "List CPE vendor/product pairs": scenario "First page";
// spec pagination: a walk follows nextCursor to the end.
func TestListCpeVendorProducts(t *testing.T) {
	a := cpeAPI(t, &fakeReader{pairs: manyPairs(60)})
	rec := get(t, a, "/v1/cpes/vendor-products")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	p := decode[api.Page[CpeVendorProduct]](t, rec)
	if len(p.Items) != 50 || p.Items[0].Product != "p000" || p.NextCursor == "" {
		t.Fatalf("first page = %d items from %v, cursor %q; want 50 and a cursor", len(p.Items), p.Items[0], p.NextCursor)
	}
	rec = get(t, a, "/v1/cpes/vendor-products?cursor="+p.NextCursor)
	p2 := decode[api.Page[CpeVendorProduct]](t, rec)
	if len(p2.Items) != 10 || p2.Items[0].Product != "p050" || p2.NextCursor != "" {
		t.Errorf("second page = %d items from %v, cursor %q; want the last 10 and no cursor", len(p2.Items), p2.Items, p2.NextCursor)
	}
}

// Spec cpe-source, "List the CPEs of a pair": scenarios "Known pair",
// "Unknown pair" and "Wildcards are literal" (the path value reaches the
// reader as given).
func TestListCpes(t *testing.T) {
	r := &fakeReader{entries: map[string][]CpeEntry{
		"golang/go": {
			{URI: "cpe:/a:golang:go:1.3", FormattedString: "cpe:2.3:a:golang:go:1.3:*:*:*:*:*:*:*"},
			{URI: "cpe:/a:golang:go:1.4", FormattedString: "cpe:2.3:a:golang:go:1.4:*:*:*:*:*:*:*", Deprecated: true},
		},
		`acme/multi\-tool`: {{URI: "cpe:/a:acme:multi-tool:1.0"}},
	}}
	a := cpeAPI(t, r)
	rec := get(t, a, "/v1/cpes/golang/go")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if p := decode[api.Page[CpeEntry]](t, rec); !slices.Equal(p.Items, r.entries["golang/go"]) || p.NextCursor != "" {
		t.Errorf("page = %+v, want the two golang/go entries", p)
	}
	if p := decode[api.Page[CpeEntry]](t, get(t, a, "/v1/cpes/acme/multi%5C-tool")); len(p.Items) != 1 {
		t.Errorf(`acme/multi\-tool page = %+v, want its entry`, p)
	}
	for _, path := range []string{"/v1/cpes/nobody/nothing", "/v1/cpes/linux/linux%25"} {
		rec := get(t, a, path)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", path, rec.Code, rec.Body)
		}
		if p := decode[api.Page[CpeEntry]](t, rec); len(p.Items) != 0 || p.NextCursor != "" {
			t.Errorf("%s: page = %+v, want empty", path, p)
		}
	}
}

// Spec cpe-source, "CPE lists page with cursors": scenarios "Limit above
// the page size" and "Foreign cursor".
func TestCpeListsBadInput(t *testing.T) {
	a := cpeAPI(t, &fakeReader{pairs: manyPairs(3), entries: map[string][]CpeEntry{"golang/go": {{URI: "cpe:/a:golang:go"}}}})
	foreign := base64.RawURLEncoding.EncodeToString([]byte("CVE-2024-0001"))
	for path, param := range map[string]string{
		"/v1/cpes/vendor-products?limit=51":          "query.limit",
		"/v1/cpes/vendor-products?limit=0":           "query.limit",
		"/v1/cpes/vendor-products?cursor=" + foreign: "query.cursor",
		"/v1/cpes/golang/go?limit=51":                "query.limit",
		"/v1/cpes/golang/go?cursor=" + foreign:       "query.cursor",
		"/v1/cpes/golang/go?cursor=%25%25":           "query.cursor",
		// Spec cpe-source, "Pair path value limits": scenario "Value too long".
		"/v1/cpes/" + strings.Repeat("v", 256) + "/go": "path.vendor",
		"/v1/cpes/golang/" + strings.Repeat("p", 256):  "path.product",
		"/v1/cpes/" + strings.Repeat("é", 256) + "/go": "path.vendor",
	} {
		rec := get(t, a, path)
		if rec.Code != http.StatusUnprocessableEntity || !isProblem(rec) || !strings.Contains(rec.Body.String(), param) {
			t.Errorf("%s: status %d, body %s; want 422 problem+json naming %s", path, rec.Code, rec.Body, param)
		}
	}
}

// Spec cpe-source, "Pair path value limits": scenario "Longest accepted
// value", counted in characters, as PostgreSQL's varchar(255) counts them.
func TestListCpesLongestValue(t *testing.T) {
	for name, v := range map[string]string{
		"ASCII":     strings.Repeat("v", 255),
		"multibyte": strings.Repeat("é", 255),
	} {
		for _, path := range []string{"/v1/cpes/" + v + "/go", "/v1/cpes/golang/" + v} {
			rec := get(t, cpeAPI(t, &fakeReader{}), path)
			if rec.Code != http.StatusOK {
				t.Errorf("%s value: status %d, body %.200s; want 200", name, rec.Code, rec.Body)
			}
		}
	}
}

// Spec cpe-source, "Pair path value limits": scenarios "NUL in a path value"
// and "Invalid UTF-8 in a path value". No stored CPE can hold such a value,
// so the empty page is the true answer, and nothing is read or logged
// (harden-serve-http design D4).
func TestListCpesImpossibleValues(t *testing.T) {
	for _, path := range []string{
		"/v1/cpes/a%00b/c",
		"/v1/cpes/golang/%00",
		"/v1/cpes/golang/%FF",
		"/v1/cpes/%C3%28/go", // an invalid two-byte sequence
	} {
		r := &fakeReader{}
		var logs strings.Builder
		a, err := api.New(Register(r, slog.New(slog.NewJSONHandler(&logs, nil))))
		if err != nil {
			t.Fatal(err)
		}
		rec := get(t, a, path)
		if rec.Code != http.StatusOK {
			t.Errorf("%s: status %d, body %s; want 200", path, rec.Code, rec.Body)
			continue
		}
		if p := decode[api.Page[CpeEntry]](t, rec); len(p.Items) != 0 || p.NextCursor != "" {
			t.Errorf("%s: page = %+v, want empty with no nextCursor", path, p)
		}
		if r.entriesCalls != 0 {
			t.Errorf("%s: %d reads, want 0", path, r.entriesCalls)
		}
		if logs.Len() != 0 {
			t.Errorf("%s: logged %s, want nothing", path, logs.String())
		}
	}
}

// Spec cpe-source, "Search CPEs by title" and "Search input limits".
func TestSearchCpes(t *testing.T) {
	matches := make([]CpeMatch, 60)
	for i := range matches {
		matches[i] = CpeMatch{Title: "Go", Score: 1, URI: fmt.Sprintf("cpe:/a:golang:go:%d", i)}
	}
	r := &fakeReader{matches: matches}
	a := cpeAPI(t, r)

	rec := get(t, a, "/v1/cpes/search?title=Go&limit=3")
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	if res := decode[CpeSearchResult](t, rec); len(res.Matches) != 3 || r.gotLimit != 3 {
		t.Errorf("limit=3 gave %d matches (reader got limit %d)", len(res.Matches), r.gotLimit)
	}
	if res := decode[CpeSearchResult](t, get(t, a, "/v1/cpes/search?title=Go")); len(res.Matches) != 50 || r.gotLimit != 50 {
		t.Errorf("no limit gave %d matches (reader got %d), want at most 50", len(res.Matches), r.gotLimit)
	}

	r.gotLimit = 0
	for path, param := range map[string]string{
		"/v1/cpes/search":                                                "title",
		"/v1/cpes/search?title=":                                         "title",
		"/v1/cpes/search?title=" + strings.Repeat("a", 129):              "title",
		"/v1/cpes/search?title=Go&limit=0":                               "limit",
		"/v1/cpes/search?title=Go&limit=51":                              "limit",
		"/v1/cpes/search?title=" + strings.Repeat("a", 128) + "&limit=x": "limit",
	} {
		rec := get(t, a, path)
		if rec.Code != http.StatusUnprocessableEntity || !isProblem(rec) || !strings.Contains(rec.Body.String(), param) {
			t.Errorf("%s: status %d, body %s; want 422 problem+json naming %s", path[:min(len(path), 60)], rec.Code, rec.Body, param)
		}
	}
	if r.gotLimit != 0 {
		t.Error("a rejected search reached the reader")
	}
	if rec := get(t, a, "/v1/cpes/search?title="+strings.Repeat("a", 128)); rec.Code != http.StatusOK {
		t.Errorf("a 128-character title: status %d, want 200", rec.Code)
	}
	if res := decode[CpeSearchResult](t, get(t, cpeAPI(t, &fakeReader{}), "/v1/cpes/search?title=zzz")); len(res.Matches) != 0 {
		t.Errorf("no match gave %+v, want none", res)
	}
}

// Spec cpe-source, "CPE operations need the database": scenario "Database
// down"; another read error is a 500 that hides its cause; spec runs
// without a reader.
func TestCpeReadFailures(t *testing.T) {
	paths := []string{"/v1/cpes/vendor-products", "/v1/cpes/golang/go", "/v1/cpes/search?title=go"}
	for name, r := range map[string]Reader{
		"database down": &fakeReader{err: ErrUnavailable},
		"no reader":     nil,
	} {
		for _, path := range paths {
			rec := get(t, cpeAPI(t, r), path)
			if rec.Code != http.StatusServiceUnavailable || !isProblem(rec) {
				t.Errorf("%s %s: status %d, body %s; want 503 problem+json", name, path, rec.Code, rec.Body)
			}
			for _, s := range []string{"127.0.0.1", "vulnfeed_serve", "s3cret", "postgres://"} {
				if strings.Contains(rec.Body.String(), s) {
					t.Errorf("%s %s: body names %q", name, path, s)
				}
			}
		}
	}
	secret := &fakeReader{err: errors.New("read the vendor/product pairs: relation secret_table: permission denied")}
	for _, path := range paths {
		rec := get(t, cpeAPI(t, secret), path)
		if rec.Code != http.StatusInternalServerError || !isProblem(rec) || strings.Contains(rec.Body.String(), "secret_table") {
			t.Errorf("%s: status %d, body %s; want a 500 hiding its cause", path, rec.Code, rec.Body)
		}
	}
}

// Every CPE operation has its explicit operation ID and the tag cpe.
func TestCpeOperations(t *testing.T) {
	a := cpeAPI(t, nil)
	for path, id := range map[string]string{
		"/v1/cpes/vendor-products":    "listCpeVendorProducts",
		"/v1/cpes/{vendor}/{product}": "listCpes",
		"/v1/cpes/search":             "searchCpes",
	} {
		item := a.OpenAPI().Paths[path]
		if item == nil || item.Get == nil {
			t.Errorf("no GET %s", path)
			continue
		}
		if item.Get.OperationID != id || !slices.Equal(item.Get.Tags, []string{"cpe"}) {
			t.Errorf("GET %s = %s %v, want %s tagged cpe", path, item.Get.OperationID, item.Get.Tags, id)
		}
	}
}

// Spec cpe-source, "Pair path value limits": scenario "Limit in the
// contract".
func TestListCpesMaxLengthInContract(t *testing.T) {
	op := cpeAPI(t, nil).OpenAPI().Paths["/v1/cpes/{vendor}/{product}"].Get
	for _, name := range []string{"vendor", "product"} {
		var found bool
		for _, p := range op.Parameters {
			if p.Name != name {
				continue
			}
			found = true
			if p.Schema == nil || p.Schema.MaxLength == nil || *p.Schema.MaxLength != 255 {
				t.Errorf("listCpes parameter %s: schema %+v, want maxLength 255", name, p.Schema)
			}
		}
		if !found {
			t.Errorf("listCpes has no parameter %s", name)
		}
	}
}
