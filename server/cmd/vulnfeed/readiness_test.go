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
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/config"
)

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

// Review focus 1, serve half: a fresh deployment has no storage.dir yet, and
// serve is ready anyway.
func TestReadyStorageDirMissing(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "absent")
	if code := readyzCode(t, newReadiness(dir, nil)); code != http.StatusOK {
		t.Errorf("GET /readyz with storage.dir missing = %d, want 200", code)
	}
	// An unset storage.dir (tests build a Config by hand) is not an error.
	if code := readyzCode(t, newReadiness("", nil)); code != http.StatusOK {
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
	if code := readyzCode(t, newReadiness(filepath.Join(parent, "data"), nil)); code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz with storage.dir unreadable = %d, want 503", code)
	}
}

// A mount's own readiness (a source module that cannot read its data) holds
// serve back too.
func TestReadyMountNotReady(t *testing.T) {
	dir := t.TempDir()
	notReady := func(context.Context) error { return errors.New("no data") }
	if code := readyzCode(t, newReadiness(dir, []func(context.Context) error{notReady})); code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz with a mount not ready = %d, want 503", code)
	}
	ready := func(context.Context) error { return nil }
	if code := readyzCode(t, newReadiness(dir, []func(context.Context) error{ready})); code != http.StatusOK {
		t.Errorf("GET /readyz with every mount ready = %d, want 200", code)
	}
}

// O5: /readyz runs every mount's check, not just the first, so a later mount
// that cannot read its data holds serve back behind an earlier ready one.
func TestReadyEveryMountChecked(t *testing.T) {
	dir := t.TempDir()
	notReady := errors.New("no data")
	mounts := []func(context.Context) error{
		func(context.Context) error { return nil },
		func(context.Context) error { return notReady },
	}
	if code := readyzCode(t, newReadiness(dir, mounts)); code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz with the second of two mounts not ready = %d, want 503", code)
	}
	if err := newReadiness(dir, mounts).Ping(t.Context()); !errors.Is(err, notReady) {
		t.Errorf("Ping with the second of two mounts not ready = %v, want %v", err, notReady)
	}
}

// serve's readiness asks nothing of a database: a missing storage.dir is
// ready, a storage.dir it cannot stat is not and says so, and a mount's own
// error is returned as is.
func TestReadinessNeedsNoDatabase(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "absent")
	if err := newReadiness(missing, nil).Ping(t.Context()); err != nil {
		t.Errorf("Ping with storage.dir missing = %v, want nil", err)
	}

	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := newReadiness(filepath.Join(file, "data"), nil).Ping(t.Context()); err == nil || !strings.Contains(err.Error(), "storage.dir") {
		t.Errorf("Ping with storage.dir under a regular file = %v, want an error naming storage.dir", err)
	}

	notReady := errors.New("no data")
	mounts := []func(context.Context) error{func(context.Context) error { return notReady }}
	if err := newReadiness(t.TempDir(), mounts).Ping(t.Context()); !errors.Is(err, notReady) {
		t.Errorf("Ping with a mount not ready = %v, want %v", err, notReady)
	}
}

// Spec service-health, "Readiness endpoint": serve builds its handler with no
// database settings at all, and on an empty storage.dir it is live and ready.
func TestServeStartsWithoutDatabase(t *testing.T) {
	cfg := config.Config{Storage: config.Storage{Dir: t.TempDir()}}
	h, closeAll, err := newServeHandler(cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatalf("newServeHandler with no database settings: %v", err)
	}
	defer closeAll()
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
	if code, body := get(t, url+"/readyz"); code != http.StatusOK {
		t.Errorf("GET /readyz on an empty storage.dir = %d %s, want 200", code, body)
	}
}
