package api

import (
	"net/http"
	"slices"
	"strings"
	"testing"
)

// Spec service-health, "Liveness endpoint": process is up.
func TestHealthz(t *testing.T) {
	a := newTestAPI(t)
	rec := do(t, a, http.MethodGet, "/healthz")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"status":"ok"}` {
		t.Errorf("body = %s, want {\"status\":\"ok\"}", body)
	}
}

// Spec service-health, "Health response schema"; api-contract, "Operation identity".
func TestHealthStatusSchema(t *testing.T) {
	a := newTestAPI(t)
	for version, doc := range docs(t, a) {
		get := doc["paths"].(map[string]any)["/healthz"].(map[string]any)["get"].(map[string]any)
		if get["operationId"] != "health" {
			t.Errorf("%s: operationId = %v, want health", version, get["operationId"])
		}
		if tags, _ := get["tags"].([]any); len(tags) != 1 || tags[0] != "meta" {
			t.Errorf("%s: tags = %v, want [meta]", version, get["tags"])
		}
		ref := get["responses"].(map[string]any)["200"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)["$ref"]
		if ref != "#/components/schemas/HealthStatus" {
			t.Errorf("%s: 200 schema = %v, want HealthStatus", version, ref)
		}
		hs := components(t, doc)["HealthStatus"].(map[string]any)
		if req, _ := hs["required"].([]any); !slices.Contains(req, any("status")) {
			t.Errorf("%s: HealthStatus.required = %v, want status", version, hs["required"])
		}
		status := hs["properties"].(map[string]any)["status"].(map[string]any)
		if enum, _ := status["enum"].([]any); status["type"] != "string" || len(enum) != 1 || enum[0] != "ok" {
			t.Errorf("%s: status = %v, want string enum [ok]", version, status)
		}
	}
}

// Spec service-health, "Health rejects other methods".
func TestHealthzRejectsPost(t *testing.T) {
	a := newTestAPI(t)
	assertProblem(t, do(t, a, http.MethodPost, "/healthz"), http.StatusMethodNotAllowed)
}
