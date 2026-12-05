package api

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

type pingFunc func(context.Context) error

func (f pingFunc) Ping(ctx context.Context) error { return f(ctx) }

// Spec service-health, "Readiness endpoint": database reachable.
func TestReadyzReady(t *testing.T) {
	a := newTestAPI(t, Readiness(pingFunc(func(context.Context) error { return nil })))
	rec := do(t, a, http.MethodGet, "/readyz")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	if body := strings.TrimSpace(rec.Body.String()); body != `{"status":"ready"}` {
		t.Errorf("body = %s, want {\"status\":\"ready\"}", body)
	}
}

// Spec service-health: database down, by error or by timeout.
func TestReadyzDown(t *testing.T) {
	pingers := map[string]Pinger{
		"error": pingFunc(func(context.Context) error {
			return errors.New("dial tcp 10.0.0.9:5432 user=vulnfeed_serve password=s3cret: refused")
		}),
		"timeout": pingFunc(func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		}),
	}
	for name, p := range pingers {
		t.Run(name, func(t *testing.T) {
			a := newTestAPI(t, Readiness(p))
			start := time.Now()
			rec := do(t, a, http.MethodGet, "/readyz")
			if elapsed := time.Since(start); elapsed > 3*time.Second {
				t.Errorf("took %v, want the 2-second timeout to apply", elapsed)
			}
			assertProblem(t, rec, http.StatusServiceUnavailable)
			var body map[string]any
			_ = json.Unmarshal(rec.Body.Bytes(), &body)
			detail, _ := body["detail"].(string)
			if !strings.Contains(detail, "database is unreachable") {
				t.Errorf("detail = %q, want it to say the database is unreachable", detail)
			}
			for _, secret := range []string{"10.0.0.9", "s3cret", "vulnfeed_serve"} {
				if strings.Contains(rec.Body.String(), secret) {
					t.Errorf("body leaks %q: %s", secret, rec.Body.String())
				}
			}
		})
	}
}

// Spec service-health, "Readiness response schema".
func TestReadyStatusSchema(t *testing.T) {
	a := newTestAPI(t, Readiness(nil))
	for version, doc := range docs(t, a) {
		get := doc["paths"].(map[string]any)["/readyz"].(map[string]any)["get"].(map[string]any)
		if get["operationId"] != "ready" {
			t.Errorf("%s: operationId = %v, want ready", version, get["operationId"])
		}
		if tags, _ := get["tags"].([]any); len(tags) != 1 || tags[0] != "meta" {
			t.Errorf("%s: tags = %v, want [meta]", version, get["tags"])
		}
		responses := get["responses"].(map[string]any)
		ref := responses["200"].(map[string]any)["content"].(map[string]any)["application/json"].(map[string]any)["schema"].(map[string]any)["$ref"]
		if ref != "#/components/schemas/ReadyStatus" {
			t.Errorf("%s: 200 schema = %v, want ReadyStatus", version, ref)
		}
		r503, ok := responses["503"].(map[string]any)
		if !ok {
			t.Fatalf("%s: no documented 503 response", version)
		}
		ref503 := r503["content"].(map[string]any)["application/problem+json"].(map[string]any)["schema"].(map[string]any)["$ref"]
		if ref503 != "#/components/schemas/ErrorModel" {
			t.Errorf("%s: 503 schema = %v, want ErrorModel", version, ref503)
		}
		rs := components(t, doc)["ReadyStatus"].(map[string]any)
		if req, _ := rs["required"].([]any); !slices.Contains(req, any("status")) {
			t.Errorf("%s: ReadyStatus.required = %v", version, rs["required"])
		}
		status := rs["properties"].(map[string]any)["status"].(map[string]any)
		if enum, _ := status["enum"].([]any); len(enum) != 1 || enum[0] != "ready" {
			t.Errorf("%s: status enum = %v, want [ready]", version, status["enum"])
		}
	}
}

// owned-sqlite-storage O5: with PostgreSQL gone, /readyz describes what it
// checks now.
func TestReadyDescription(t *testing.T) {
	const want = "Returns 200 when storage.dir is readable and the published data of every enabled source item is in a schema this build reads, 503 otherwise."
	a := newTestAPI(t, Readiness(nil))
	for version, doc := range docs(t, a) {
		get := doc["paths"].(map[string]any)["/readyz"].(map[string]any)["get"].(map[string]any)
		if got := get["description"]; got != want {
			t.Errorf("%s: /readyz description = %q, want %q", version, got, want)
		}
	}
}

func TestReadyzRejectsPost(t *testing.T) {
	a := newTestAPI(t, Readiness(nil))
	assertProblem(t, do(t, a, http.MethodPost, "/readyz"), http.StatusMethodNotAllowed)
}
