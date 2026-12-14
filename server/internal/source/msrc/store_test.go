package msrc

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// storePaths call both operations for keys commit A holds.
var storePaths = []string{"/v1/msrc/vulnerabilities/CVE-2099-0001", "/v1/msrc/kbs/4000001/supersedence"}

// newStore mounts a store over root, closed when the test ends.
func newStore(t *testing.T, root string, enabled bool, logger *slog.Logger) *Store {
	t.Helper()
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	s := NewStore(root, config.MSRCSource{Enabled: enabled, Ref: "main"}, logger)
	t.Cleanup(s.Close)
	return s
}

// wantEach checks that every storePaths request answers code; for a 503 the
// body must also be today's text.
func wantEach(t *testing.T, s *Store, code int, when string) {
	t.Helper()
	a := msrcAPI(t, s)
	for _, path := range storePaths {
		rec := get(t, a, path)
		if rec.Code != code {
			t.Errorf("%s: GET %s = %d %s, want %d", when, path, rec.Code, rec.Body, code)
			continue
		}
		if code == http.StatusServiceUnavailable {
			if d := detail(t, rec); d != ErrUnavailable.Error() {
				t.Errorf("%s: GET %s detail = %q, want %q", when, path, d, ErrUnavailable.Error())
			}
		}
	}
}

// Review focus 1: a fresh deployment, with storage.dir empty or not created
// yet, answers 404 and is ready.
func TestStoreNotPublished(t *testing.T) {
	for name, root := range map[string]func(t *testing.T) string{
		"empty storage.dir":   func(t *testing.T) string { return t.TempDir() },
		"missing storage.dir": func(t *testing.T) string { return filepath.Join(t.TempDir(), "absent") },
	} {
		t.Run(name, func(t *testing.T) {
			s := newStore(t, root(t), true, nil)
			wantEach(t, s, http.StatusNotFound, "nothing published")
			if err := s.Ready(t.Context()); err != nil {
				t.Errorf("Ready = %v, want nil", err)
			}
		})
	}
}

// A generation written at another schema version cannot be read by this
// binary: 503 with today's text, the cause logged, and /readyz told why.
// While the source is disabled nothing is read, so it answers 404 (BR-002).
func TestStoreSchemaMismatch(t *testing.T) {
	e := newFileEnv(t)
	if err := e.run(t, e.source("main"), func(m *store.Meta) { m.SchemaVersion = 2 }); err != nil {
		t.Fatal(err)
	}
	var logs bytes.Buffer
	s := newStore(t, e.root, true, slog.New(slog.NewJSONHandler(&logs, nil)))
	wantEach(t, s, http.StatusServiceUnavailable, "schema version 2")
	if !strings.Contains(logs.String(), `"level":"ERROR"`) || !strings.Contains(logs.String(), "schema version 2") {
		t.Errorf("logs lack an ERROR line naming the schema version:\n%s", logs.String())
	}
	var se *store.SchemaError
	if err := s.Ready(t.Context()); !errors.As(err, &se) || se.Have != 2 || se.Want != storeSchemaVersion {
		t.Errorf("Ready = %v, want *store.SchemaError have 2, want %d", err, storeSchemaVersion)
	}

	disabled := newStore(t, e.root, false, nil)
	wantEach(t, disabled, http.StatusNotFound, "disabled")
	if err := disabled.Ready(t.Context()); err != nil {
		t.Errorf("Ready while disabled = %v, want nil (BR-002)", err)
	}
}

// Review focus 3: CURRENT names a generation that was deleted or damaged by
// hand. Reads answer 503 and the store keeps running; the next publish
// recovers the same store, with no restart.
func TestStoreMissingGeneration(t *testing.T) {
	for name, damage := range map[string]func(t *testing.T, path string){
		"deleted": func(t *testing.T, path string) {
			if err := os.Remove(path); err != nil {
				t.Fatal(err)
			}
		},
		"corrupt": func(t *testing.T, path string) {
			if err := os.WriteFile(path, []byte("not a database"), 0o600); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			e := newFileEnv(t)
			if err := e.run(t, e.source("main"), nil); err != nil {
				t.Fatal(err)
			}
			damage(t, filepath.Join(store.ItemDir(e.root, Name, Name), e.current(t).Generation))

			s := newStore(t, e.root, true, nil)
			wantEach(t, s, http.StatusServiceUnavailable, "generation "+name)
			if err := s.Ready(t.Context()); err == nil {
				t.Error("Ready = nil with the generation " + name + ", want an error")
			}

			if err := e.run(t, e.source("main"), nil); err != nil {
				t.Fatal(err)
			}
			wantEach(t, s, http.StatusOK, "after the next publish")
			if err := s.Ready(t.Context()); err != nil {
				t.Errorf("Ready after the next publish = %v, want nil", err)
			}
		})
	}
}

// A request whose client left answers 499, as the PostgreSQL store did, not
// the 503 of data that cannot be read.
func TestStoreCancelledRequest(t *testing.T) {
	e := newFileEnv(t)
	if err := e.run(t, e.source("main"), nil); err != nil {
		t.Fatal(err)
	}
	h := msrcAPI(t, newStore(t, e.root, true, nil)).Handler()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	for _, path := range storePaths {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequestWithContext(ctx, http.MethodGet, path, nil))
		if rec.Code != 499 {
			t.Errorf("GET %s with the client gone = %d %s, want 499", path, rec.Code, rec.Body)
		}
	}
}
