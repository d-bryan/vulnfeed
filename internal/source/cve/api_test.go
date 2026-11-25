package cve

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/api"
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

// CpeDetails reads nothing; cpeReader (list_cpe_test.go) gives details.
func (f fakeReader) CpeDetails(context.Context, string, []string) ([]CveDetail, error) {
	return nil, f.err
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
