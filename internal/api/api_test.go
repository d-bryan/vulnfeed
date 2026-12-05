package api

import (
	"context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/danielgtaylor/huma/v2"
)

// newTestAPI builds the API with the given modules and fails the test on error.
func newTestAPI(t *testing.T, modules ...Module) *API {
	t.Helper()
	a, err := New(modules...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return a
}

// get performs a request against the API's handler.
func do(t *testing.T, a *API, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, req)
	return rec
}

type thing struct {
	Name string `json:"name"`
}

type thingOutput struct {
	Body thing
}

// thingModule registers one test operation, GET /v1/things.
func thingModule(api huma.API) {
	huma.Register(api, huma.Operation{
		OperationID: "listThings",
		Method:      http.MethodGet,
		Path:        "/v1/things",
		Tags:        []string{"test"},
	}, func(context.Context, *struct{}) (*thingOutput, error) {
		return &thingOutput{Body: thing{Name: "a"}}, nil
	})
}

var semver = regexp.MustCompile(`^(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)(-[0-9A-Za-z.-]+)?$`)

// Spec api-contract, "Contract version".
func TestInfoVersionSemver(t *testing.T) {
	a := newTestAPI(t)
	v := a.OpenAPI().Info.Version
	if !semver.MatchString(v) {
		t.Errorf("info.version %q is not semver", v)
	}
	if v != "0.1.1" {
		t.Errorf("info.version = %q, want 0.1.1 (owned-sqlite-storage O5)", v)
	}
}

// Spec api-contract, "Default server URL".
func TestServersEntry(t *testing.T) {
	a := newTestAPI(t)
	s := a.OpenAPI().Servers
	if len(s) != 1 || s[0].URL != "http://127.0.0.1:8080" {
		t.Fatalf("servers = %+v, want one entry http://127.0.0.1:8080", s)
	}
}

// Spec api-contract, "Only contract routes are served": docs UI is off.
func TestFrameworkRoutesOff(t *testing.T) {
	a := newTestAPI(t, thingModule)
	// Each is an unknown path, answered with the same 404 problem+json as
	// any other (spec api-contract, "Errors are problem+json"; CR-049).
	for _, path := range []string{"/docs", "/schemas/HealthStatus.json", "/schemas/thing.json"} {
		t.Run("GET "+path, func(t *testing.T) {
			assertProblem(t, do(t, a, http.MethodGet, path), http.StatusNotFound)
		})
	}
	for _, path := range []string{"/openapi.yaml", "/openapi-3.0.yaml", "/openapi.json", "/openapi-3.0.json"} {
		if rec := do(t, a, http.MethodGet, path); rec.Code != http.StatusOK {
			t.Errorf("GET %s = %d, want 200", path, rec.Code)
		}
	}
}
