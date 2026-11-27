//go:build integration

package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// Spec service-health, "Readiness endpoint": /readyz follows the database
// through serve's read-only connection.
func TestServeReadyzFollowsDatabase(t *testing.T) {
	pg := dbtest.Start(t)
	cfg := config.Config{Database: config.Database{ServeDSN: pg.ServeDSN}}
	h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	url, cancel, done := startServe(t, h, io.Discard)
	defer func() {
		cancel()
		if err := <-done; err != nil {
			t.Errorf("serve returned %v", err)
		}
	}()

	if code, body := get(t, url+"/readyz"); code != http.StatusOK {
		t.Fatalf("GET /readyz with the database up = %d %s, want 200", code, body)
	}
	if err := pg.Container.Stop(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if code, body := get(t, url+"/readyz"); code != http.StatusServiceUnavailable {
		t.Errorf("GET /readyz with the database stopped = %d %s, want 503", code, body)
	}
}

// Spec service-health, "Readiness endpoint": /readyz follows the database
// back up as well as down (CR-051; strengthen-test-suite design D6). serve
// reaches PostgreSQL through a forwarder that is cut and restored on the
// same port, so the same handler sees the database return.
func TestServeReadyzRecovers(t *testing.T) {
	for _, tc := range []struct {
		name string
		// downAtStart cuts the forwarder before the handler is built: the
		// scenario "Serve starts before the database".
		downAtStart bool
	}{
		{"database goes away and returns", false},
		{"serve starts before the database", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pg := dbtest.Start(t)
			dsn, fw := dbtest.ViaForwarder(t, pg.ServeDSN)
			if tc.downAtStart {
				fw.Cut(t)
			}
			cfg := config.Config{Database: config.Database{ServeDSN: dsn}}
			h, closeDB, err := newServeHandler(t.Context(), cfg, slog.New(slog.DiscardHandler))
			if err != nil {
				t.Fatal(err)
			}
			defer closeDB()
			url, cancel, done := startServe(t, h, io.Discard)
			defer func() {
				cancel()
				if err := <-done; err != nil {
					t.Errorf("serve returned %v", err)
				}
			}()

			if !tc.downAtStart {
				if code, body := get(t, url+"/readyz"); code != http.StatusOK {
					t.Fatalf("GET /readyz with the database up = %d %s, want 200", code, body)
				}
				fw.Cut(t)
			}
			if code, body := get(t, url+"/readyz"); code != http.StatusServiceUnavailable {
				t.Errorf("GET /readyz with the database away = %d %s, want 503", code, body)
			}
			fw.Restore(t)
			if code, body := get(t, url+"/readyz"); code != http.StatusOK {
				t.Errorf("GET /readyz with the database back = %d %s, want 200", code, body)
			}
		})
	}
}
