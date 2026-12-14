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
	"time"

	"github.com/d-bryan/vulnfeed/server/internal/api"
)

// fakeReader answers from its fields, or fails with err.
type fakeReader struct {
	pairs   []CpeVendorProduct
	entries map[string][]CpeEntry // by vendor/product
	matches []CpeMatch
	err     error

	gotLimit     int // the limit Search last received
	entriesCalls int // the ListEntries calls

	// block, when set, holds every Search until it is closed (or ctx ends);
	// entered gets one value per Search that has started.
	block   chan struct{}
	entered chan struct{}
}

func (f *fakeReader) ListPairs(context.Context) ([]CpeVendorProduct, error) { return f.pairs, f.err }

func (f *fakeReader) ListEntries(_ context.Context, vendor, product string) ([]CpeEntry, error) {
	f.entriesCalls++
	return f.entries[vendor+"/"+product], f.err
}

func (f *fakeReader) Search(ctx context.Context, _ string, limit int) ([]CpeMatch, error) {
	if f.block != nil {
		f.entered <- struct{}{}
		select {
		case <-f.block:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
		return f.matches[:min(limit, len(f.matches))], nil
	}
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

// blockedSearches starts n searches against a reader that holds them, and
// waits until all n are inside Search (so each holds a slot). The caller
// closes r.block to let them finish; the returned func waits for them and
// returns their statuses.
func blockedSearches(t *testing.T, a *api.API, r *fakeReader, n int) func() []int {
	t.Helper()
	codes := make(chan int, n)
	for range n {
		go func() { codes <- get(t, a, "/v1/cpes/search?title=go").Code }()
	}
	for range n {
		select {
		case <-r.entered:
		case <-time.After(5 * time.Second):
			t.Fatal("a search did not start")
		}
	}
	return func() []int {
		out := make([]int, 0, n)
		for range n {
			out = append(out, <-codes)
		}
		return out
	}
}

func busyReader() *fakeReader {
	return &fakeReader{
		block: make(chan struct{}), entered: make(chan struct{}, 8),
		matches: []CpeMatch{{URI: "cpe:/a:golang:go", Title: "Go", Score: 1}},
	}
}

// withSlotWait shortens the wait for a search slot for one test.
func withSlotWait(t *testing.T, d time.Duration) {
	t.Helper()
	saved := slotWait
	t.Cleanup(func() { slotWait = saved })
	slotWait = d
}

// Spec cpe-source, "Search runs within a concurrency bound": scenario "Bound
// reached" (harden-serve-http design D5, O3).
func TestSearchBusy(t *testing.T) {
	if searchSlots != 2 || searchWait != 2*time.Second || retryAfter != "1" {
		t.Errorf("searchSlots %d, searchWait %v, retryAfter %q; want 2, 2s, 1", searchSlots, searchWait, retryAfter)
	}
	withSlotWait(t, 100*time.Millisecond)
	r := busyReader()
	a := cpeAPI(t, r)
	wait := blockedSearches(t, a, r, 2)

	start := time.Now()
	rec := get(t, a, "/v1/cpes/search?title=go")
	if rec.Code != http.StatusServiceUnavailable || !isProblem(rec) {
		t.Fatalf("third search: status %d, body %s; want 503 problem+json", rec.Code, rec.Body)
	}
	if took := time.Since(start); took < 90*time.Millisecond {
		t.Errorf("third search answered after %v, before the slot wait", took)
	}
	if got := rec.Header().Get("Retry-After"); got != "1" {
		t.Errorf("Retry-After = %q, want 1", got)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "busy") {
		t.Errorf("body %s does not say the search is busy", body)
	}
	for _, s := range []string{"127.0.0.1", "vulnfeed_serve", "postgres://", "password"} {
		if strings.Contains(body, s) {
			t.Errorf("body names %q", s)
		}
	}

	close(r.block)
	for _, code := range wait() {
		if code != http.StatusOK {
			t.Errorf("a held search answered %d, want 200", code)
		}
	}
	// Both slots are free again.
	if rec := get(t, a, "/v1/cpes/search?title=go"); rec.Code != http.StatusOK {
		t.Errorf("search after the others finished: status %d, want 200", rec.Code)
	}
}

// Spec cpe-source, "Search runs within a concurrency bound": scenario "Slot
// frees in time".
func TestSearchSlotFrees(t *testing.T) {
	withSlotWait(t, 5*time.Second)
	r := busyReader()
	a := cpeAPI(t, r)
	wait := blockedSearches(t, a, r, 2)

	third := make(chan int, 1)
	go func() { third <- get(t, a, "/v1/cpes/search?title=go").Code }()
	select {
	case code := <-third:
		t.Fatalf("third search answered %d while both slots were held", code)
	case <-time.After(150 * time.Millisecond):
	}
	// Finish the two held searches (the third waits behind them, then runs
	// against the same reader, which no longer blocks).
	close(r.block)
	select {
	case code := <-third:
		if code != http.StatusOK {
			t.Errorf("third search: status %d, want 200", code)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("third search did not finish after a slot freed")
	}
	_ = wait()
}

// Spec cpe-source, "Search runs within a concurrency bound": a request whose
// client has gone while it waits returns at once, takes no slot, and is the
// client leaving (499), not the server's overload (503).
func TestSearchWaitCancelled(t *testing.T) {
	withSlotWait(t, 5*time.Second)
	r := busyReader()
	a := cpeAPI(t, r)
	wait := blockedSearches(t, a, r, 2)

	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan *httptest.ResponseRecorder, 1)
	go func() {
		rec := httptest.NewRecorder()
		a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, "/v1/cpes/search?title=go", nil))
		done <- rec
	}()
	time.Sleep(100 * time.Millisecond) // let it reach the wait
	cancel()
	select {
	case rec := <-done:
		if rec.Code != 499 {
			t.Errorf("cancelled waiter: status %d, want 499", rec.Code)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("the waiting request did not return when its context ended")
	}
	if n := len(r.entered); n != 0 {
		t.Errorf("%d more searches entered the reader; the cancelled one must not", n)
	}
	// It took no slot: once the held searches leave, two new ones are both
	// let in (blockedSearches fails the test if one is not).
	close(r.block)
	_ = wait()
	r.block = make(chan struct{})
	wait = blockedSearches(t, a, r, 2)
	close(r.block)
	_ = wait()
}

// Spec cpe-source, "Search runs within a concurrency bound": scenario
// "Contract unchanged".
func TestSearchDeclaresSameErrors(t *testing.T) {
	op := cpeAPI(t, nil).OpenAPI().Paths["/v1/cpes/search"].Get
	var got []string
	for code := range op.Responses {
		if code != "200" && code != "default" {
			got = append(got, code)
		}
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"422", "500", "503"}) {
		t.Errorf("searchCpes declares %v besides 200, want 422, 500 and 503", got)
	}
}
