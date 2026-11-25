package main

import (
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/config"
)

// Spec service-health, "Readiness endpoint": serve starts before the database.
func TestServeStartsWithDatabaseDown(t *testing.T) {
	cfg := config.Config{Database: config.Database{
		ServeDSN: "postgres://vulnfeed_serve@127.0.0.1:1/vulnfeed?connect_timeout=1",
	}}
	h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("newServeHandler with the database down: %v", err)
	}
	defer closeDB()
	url, cancel, done := startServe(t, h, io.Discard)
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("serve returned %v", err)
		}
	}()

	if code, body := get(t, url+"/healthz"); code != http.StatusOK {
		t.Errorf("GET /healthz = %d %s, want 200", code, body)
	}
	if code, body := get(t, url+"/readyz"); code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz = %d %s, want 503", code, body)
	}
}
