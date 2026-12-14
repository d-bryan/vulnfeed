package cve

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/server/internal/api"
)

// fakeReader answers from a map of known CVEs, or fails with err.
type fakeReader struct {
	known map[string]bool
	err   error
}

func (f fakeReader) Get(_ context.Context, id string) (CveDetail, bool, error) {
	if f.err != nil {
		return CveDetail{}, false, f.err
	}
	if !f.known[id] {
		return CveDetail{}, false, nil
	}
	return CveDetail{CveID: id, Nvd: []NvdRecord{{CveID: id}}}, true, nil
}

func (f fakeReader) Batch(ctx context.Context, ids []string) ([]CveDetail, error) {
	var out []CveDetail
	for _, id := range ids {
		d, found, err := f.Get(ctx, id)
		if err != nil {
			return nil, err
		}
		if found {
			out = append(out, d)
		}
	}
	return out, nil
}

// ListIDs lists nothing; listReader (list_test.go) gives lists.
func (f fakeReader) ListIDs(context.Context, string) ([]string, error) { return nil, f.err }

// ListAdvisories lists nothing; advisoryReader (advisories_test.go) does.
func (f fakeReader) ListAdvisories(context.Context, string) ([]AdvisoryCves, error) {
	return nil, f.err
}

// CpePage pages no ID and reads nothing; cpeReader (list_cpe_test.go)
// gives details.
func (f fakeReader) CpePage(_ context.Context, _ string, pick func([]string) (api.Page[string], error)) (api.Page[CveDetail], error) {
	if f.err != nil {
		return api.Page[CveDetail]{}, f.err
	}
	p, err := pick(nil)
	return api.Page[CveDetail]{NextCursor: p.NextCursor}, err
}

func cveAPI(t *testing.T, r Reader) *api.API {
	t.Helper()
	a, err := api.New(Register(r, slogDiscard()))
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func serve(t *testing.T, a *api.API, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, req)
	return rec
}

func isProblem(rec *httptest.ResponseRecorder) bool {
	return strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json")
}

var known = fakeReader{known: map[string]bool{"CVE-2024-3400": true, "CVE-2024-0001": true}}

// Spec cve-source, "Get a CVE": scenario "Known CVE"; every feed array is
// present in the body.
func TestGetCveKnown(t *testing.T) {
	rec := serve(t, cveAPI(t, known), http.MethodGet, "/v1/cves/CVE-2024-3400", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var body map[string]json.RawMessage
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"cveId", "nvd", "vulncheck", "euvd", "cisco", "paloalto", "mitre", "fortinet", "jvn"} {
		if _, ok := body[k]; !ok {
			t.Errorf("body has no %q", k)
		}
	}
	if string(body["cveId"]) != `"CVE-2024-3400"` {
		t.Errorf("cveId = %s", body["cveId"])
	}
}

// Spec cve-source, "Get a CVE": scenario "Unknown CVE".
func TestGetCveUnknown(t *testing.T) {
	rec := serve(t, cveAPI(t, known), http.MethodGet, "/v1/cves/CVE-2099-0001", "")
	if rec.Code != http.StatusNotFound || !isProblem(rec) {
		t.Fatalf("status = %d, content type %q; want 404 problem+json", rec.Code, rec.Header().Get("Content-Type"))
	}
}

// Spec cve-source, "CVE ID format": scenario "Malformed ID".
func TestGetCveMalformed(t *testing.T) {
	for _, id := range []string{"cve-2024-3400", "CVE-24-1", "CVE-2024-123", "CVE-2024-3400x"} {
		rec := serve(t, cveAPI(t, known), http.MethodGet, "/v1/cves/"+id, "")
		if rec.Code != http.StatusUnprocessableEntity || !isProblem(rec) {
			t.Errorf("%s: status = %d; want 422 problem+json", id, rec.Code)
		}
	}
}

// batchBody builds a getCvesBatch body with n distinct well-formed IDs.
func batchBody(n int) string {
	ids := make([]string, n)
	for i := range ids {
		ids[i] = fmt.Sprintf("%q", fmt.Sprintf("CVE-2024-%04d", i+1))
	}
	return `{"cveIds":[` + strings.Join(ids, ",") + `]}`
}

// Spec cve-source, "Batch size limits" (TEST-013) and "CVE ID format":
// scenario "Malformed ID in a batch".
func TestGetCvesBatchLimits(t *testing.T) {
	a := cveAPI(t, known)
	for _, tc := range []struct {
		name, body string
		want       int
	}{
		{"fifty", batchBody(50), http.StatusOK},
		{"fifty-one", batchBody(51), http.StatusUnprocessableEntity},
		{"empty", `{"cveIds":[]}`, http.StatusUnprocessableEntity},
		// Arrays are nullable (api-contract), so null must not slip past minItems.
		{"null", `{"cveIds":null}`, http.StatusUnprocessableEntity},
		{"missing", `{}`, http.StatusUnprocessableEntity},
		{"malformed", `{"cveIds":["CVE-2024-0001","not-a-cve"]}`, http.StatusUnprocessableEntity},
	} {
		rec := serve(t, a, http.MethodPost, "/v1/cves/batch", tc.body)
		if rec.Code != tc.want {
			t.Errorf("%s: status = %d, want %d; body %s", tc.name, rec.Code, tc.want, rec.Body)
		}
		if tc.want != http.StatusOK && !isProblem(rec) {
			t.Errorf("%s: content type %q, want problem+json", tc.name, rec.Header().Get("Content-Type"))
		}
	}
}

// Spec cve-source, "Get CVEs in a batch": the body holds the found CVEs
// under cves.
func TestGetCvesBatchBody(t *testing.T) {
	rec := serve(t, cveAPI(t, known), http.MethodPost, "/v1/cves/batch",
		`{"cveIds":["CVE-2024-3400","CVE-2099-0001","CVE-2024-0001"]}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body %s", rec.Code, rec.Body)
	}
	var body struct {
		Cves []struct {
			CveID string `json:"cveId"`
		} `json:"cves"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Cves) != 2 || body.Cves[0].CveID != "CVE-2024-3400" || body.Cves[1].CveID != "CVE-2024-0001" {
		t.Errorf("cves = %+v, want CVE-2024-3400 then CVE-2024-0001", body.Cves)
	}
}

// Spec cve-source, "CVE endpoints need the database": scenario "Database
// down". The body names no host, role or password.
func TestCveEndpointsUnavailable(t *testing.T) {
	a := cveAPI(t, fakeReader{err: fmt.Errorf("open: %w", ErrUnavailable)})
	for _, rec := range []*httptest.ResponseRecorder{
		serve(t, a, http.MethodGet, "/v1/cves/CVE-2024-3400", ""),
		serve(t, a, http.MethodPost, "/v1/cves/batch", `{"cveIds":["CVE-2024-3400"]}`),
	} {
		if rec.Code != http.StatusServiceUnavailable || !isProblem(rec) {
			t.Errorf("status = %d; want 503 problem+json", rec.Code)
		}
		for _, s := range []string{"127.0.0.1", "vulnfeed_serve", "s3cret", "postgres://"} {
			if strings.Contains(rec.Body.String(), s) {
				t.Errorf("body names %q: %s", s, rec.Body)
			}
		}
	}
}

// Any other read error is a 500 whose body hides the cause.
func TestCveEndpointsReadError(t *testing.T) {
	a := cveAPI(t, fakeReader{err: errors.New(`Failed to fill Nvd. err: ERROR: secret detail`)})
	rec := serve(t, a, http.MethodGet, "/v1/cves/CVE-2024-3400", "")
	if rec.Code != http.StatusInternalServerError || !isProblem(rec) || strings.Contains(rec.Body.String(), "secret detail") {
		t.Errorf("status = %d, body %s; want a 500 problem+json without the cause", rec.Code, rec.Body)
	}
}

// Spec api-contract, "Operation identity": explicit IDs and the tag cve.
// `spec` registers with no reader; the operations are the same.
func TestCveOperations(t *testing.T) {
	a := cveAPI(t, nil)
	ops := map[string]string{}
	for path, item := range a.OpenAPI().Paths {
		if item.Get != nil {
			ops["GET "+path] = item.Get.OperationID + " " + strings.Join(item.Get.Tags, ",")
		}
		if item.Post != nil {
			ops["POST "+path] = item.Post.OperationID + " " + strings.Join(item.Post.Tags, ",")
		}
	}
	want := map[string]string{
		"GET /v1/cves/{cveId}": "getCve cve",
		"POST /v1/cves/batch":  "getCvesBatch cve",
	}
	for k, v := range want {
		if ops[k] != v {
			t.Errorf("%s = %q, want %q", k, ops[k], v)
		}
	}
	rec := serve(t, a, http.MethodGet, "/v1/cves/CVE-2024-3400", "")
	if rec.Code != http.StatusServiceUnavailable {
		t.Errorf("no reader: status = %d, want 503", rec.Code)
	}
}

// Spec api-contract, "Body-reading operations declare the framework's body
// errors": scenario "Declared responses" (harden-serve-http design D7, O5).
func TestGetCvesBatchDeclaresBodyErrors(t *testing.T) {
	op := cveAPI(t, nil).OpenAPI().Paths["/v1/cves/batch"].Post
	for _, code := range []string{"400", "408", "413", "415", "422", "500", "503"} {
		resp := op.Responses[code]
		if resp == nil {
			t.Errorf("getCvesBatch does not declare %s", code)
			continue
		}
		if resp.Content["application/problem+json"] == nil {
			t.Errorf("getCvesBatch %s has no application/problem+json content: %+v", code, resp.Content)
		}
	}
}

// The statuses Huma answers for a body it cannot read, all problem+json:
// scenarios "Malformed JSON", "Body too large" and "Unsupported content
// type".
func TestGetCvesBatchBodyErrors(t *testing.T) {
	a := cveAPI(t, known)
	tests := []struct {
		name        string
		contentType string
		body        string
		want        int
	}{
		{"malformed JSON", "application/json", `{"cveIds": [`, http.StatusBadRequest},
		{"empty body", "application/json", ``, http.StatusBadRequest},
		{"too large", "application/json", `{"cveIds":["` + strings.Repeat("A", 1<<20) + `"]}`, http.StatusRequestEntityTooLarge},
		{"unsupported content type", "text/plain", `{"cveIds":["CVE-2024-3400"]}`, http.StatusUnsupportedMediaType},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/cves/batch", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", tt.contentType)
			rec := httptest.NewRecorder()
			a.Handler().ServeHTTP(rec, req)
			if rec.Code != tt.want || !isProblem(rec) {
				t.Errorf("status %d, content type %q, body %.200s; want %d problem+json",
					rec.Code, rec.Header().Get("Content-Type"), rec.Body, tt.want)
			}
		})
	}
}

// Scenario "Body sent too slowly": a client that sends the headers and then
// stalls past Huma's 5 s BodyReadTimeout gets 408 problem+json. It needs a
// real connection, because the timeout is a read deadline on it.
func TestGetCvesBatchBodyTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("waits for Huma's 5 s body read timeout")
	}
	srv := httptest.NewServer(cveAPI(t, known).Handler())
	defer srv.Close()
	conn, err := net.Dial("tcp", srv.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	if _, err := fmt.Fprint(conn, "POST /v1/cves/batch HTTP/1.1\r\nHost: 127.0.0.1\r\n"+
		"Content-Type: application/json\r\nContent-Length: 100\r\n\r\n{\"cveIds\":"); err != nil {
		t.Fatal(err)
	}
	// The body never completes; the response arrives after about 5 s.
	_ = conn.SetReadDeadline(time.Now().Add(15 * time.Second))
	resp, err := http.ReadResponse(bufio.NewReader(conn), nil)
	if err != nil {
		t.Fatalf("no response to a stalled body: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusRequestTimeout ||
		!strings.HasPrefix(resp.Header.Get("Content-Type"), "application/problem+json") {
		t.Errorf("stalled body: status %d, content type %q; want 408 problem+json",
			resp.StatusCode, resp.Header.Get("Content-Type"))
	}
}
