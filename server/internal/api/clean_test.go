package api

import (
	"encoding/json"
	"net/http"
	"testing"
)

// Spec api-contract, "Clean response bodies" (ADR-004: CreateHooks = nil).
func TestNoSchemaFieldOrLinkHeader(t *testing.T) {
	a := newTestAPI(t, thingModule)
	rec := do(t, a, http.MethodGet, "/v1/things")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if _, ok := body["$schema"]; ok {
		t.Errorf("body has a $schema property: %v", body)
	}
	if link := rec.Header().Get("Link"); link != "" {
		t.Errorf("Link header = %q, want none", link)
	}
}
