package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// assertProblem checks an RFC 9457 problem response with the given status.
func assertProblem(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d", rec.Code, status)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" {
		t.Errorf("Content-Type = %q, want application/problem+json", ct)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("body is not JSON: %q: %v", rec.Body.String(), err)
	}
	if body["status"] != float64(status) {
		t.Errorf("body status = %v, want %d", body["status"], status)
	}
	if s, _ := body["title"].(string); s == "" {
		t.Errorf("body has no title: %v", body)
	}
}

// Spec api-contract, "Errors are problem+json": unknown path.
func TestUnknownPathIsProblem(t *testing.T) {
	a := newTestAPI(t, thingModule)
	assertProblem(t, do(t, a, http.MethodGet, "/v1/does-not-exist"), http.StatusNotFound)
}

// A registered path called with the wrong method gets 405 problem+json and
// keeps the Allow header.
func TestWrongMethodIsProblem(t *testing.T) {
	a := newTestAPI(t, thingModule)
	rec := do(t, a, http.MethodPost, "/v1/things")
	assertProblem(t, rec, http.StatusMethodNotAllowed)
	if allow := rec.Header().Get("Allow"); !strings.Contains(allow, http.MethodGet) {
		t.Errorf("Allow = %q, want it to list GET", allow)
	}
}

// Registered operations are unaffected by the fallback.
func TestRegisteredRouteUnaffected(t *testing.T) {
	a := newTestAPI(t, thingModule)
	rec := do(t, a, http.MethodGet, "/v1/things")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"name":"a"`) {
		t.Fatalf("GET /v1/things = %d %q", rec.Code, rec.Body.String())
	}
}
