package main

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
)

// pingFunc adapts a function to api.Pinger.
type pingFunc func(context.Context) error

func (f pingFunc) Ping(ctx context.Context) error { return f(ctx) }

// readyzCode answers GET /readyz from p, as serve's handler does.
func readyzCode(t *testing.T, p api.Pinger) int {
	t.Helper()
	a, err := api.New(api.Readiness(p))
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	a.Handler().ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/readyz", nil))
	return rec.Code
}

var dbUp = pingFunc(func(context.Context) error { return nil })

// Review focus 1, serve half: a fresh deployment has no storage.dir yet, and
// serve is ready anyway.
func TestReadyStorageDirMissing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "absent")
	if code := readyzCode(t, newReadiness(dbUp, dir, nil)); code != http.StatusOK {
		t.Errorf("GET /readyz with storage.dir missing = %d, want 200", code)
	}
	// An unset storage.dir (tests build a Config by hand) is not an error.
	if code := readyzCode(t, newReadiness(dbUp, "", nil)); code != http.StatusOK {
		t.Errorf("GET /readyz with storage.dir unset = %d, want 200", code)
	}
}

// Any storage.dir error other than not-exist means serve cannot read its
// data, so it is not ready.
func TestReadyStorageDirUnreadable(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("root can read any directory")
	}
	parent := t.TempDir()
	if err := os.Mkdir(filepath.Join(parent, "data"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(parent, 0o000); err != nil {
		t.Fatal(err)
	}
	// A directory needs its execute bit, so the TempDir cleanup can remove it.
	t.Cleanup(func() { _ = os.Chmod(parent, 0o700) }) //nolint:gosec // G302: a directory, not a data file
	if code := readyzCode(t, newReadiness(dbUp, filepath.Join(parent, "data"), nil)); code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz with storage.dir unreadable = %d, want 503", code)
	}
}

// A mount's own readiness (a source module that cannot read its data) holds
// serve back too.
func TestReadyMountNotReady(t *testing.T) {
	dir := t.TempDir()
	notReady := func(context.Context) error { return errors.New("no data") }
	if code := readyzCode(t, newReadiness(dbUp, dir, []func(context.Context) error{notReady})); code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz with a mount not ready = %d, want 503", code)
	}
	ready := func(context.Context) error { return nil }
	if code := readyzCode(t, newReadiness(dbUp, dir, []func(context.Context) error{ready})); code != http.StatusOK {
		t.Errorf("GET /readyz with every mount ready = %d, want 200", code)
	}
}

// The database is checked first: with it down, serve is not ready whatever
// the directory holds.
func TestReadyDatabaseDown(t *testing.T) {
	down := pingFunc(func(context.Context) error { return errors.New("down") })
	if code := readyzCode(t, newReadiness(down, t.TempDir(), nil)); code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz with the database down = %d, want 503", code)
	}
}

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
