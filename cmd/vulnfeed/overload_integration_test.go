//go:build integration

package main

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
)

// serveRoleLimit is the serve role's CONNECTION LIMIT in deploy/sql/roles.sql.
const serveRoleLimit = 50

// holdServeConnections opens n connections as the serve role and keeps them
// open until the test ends.
func holdServeConnections(t *testing.T, pg *dbtest.Postgres, n int) {
	t.Helper()
	conns := make([]*pgx.Conn, n)
	var wg sync.WaitGroup
	for i := range conns {
		wg.Go(func() {
			c, err := pgx.Connect(context.Background(), pg.ServeDSN)
			if err != nil {
				t.Errorf("serve connection %d: %v", i+1, err)
				return
			}
			conns[i] = c
		})
	}
	wg.Wait()
	t.Cleanup(func() {
		for _, c := range conns {
			if c != nil {
				_ = c.Close(context.Background())
			}
		}
	})
	if t.Failed() {
		t.FailNow()
	}
}

// Spec local-deployment, "First run creates the roles": scenario "Ingest
// connects while serve is at its limit" (bound-serve-database-access design
// D8).
func TestServeRoleLimitKeepsIngest(t *testing.T) {
	pg := dbtest.Start(t)
	holdServeConnections(t, pg, serveRoleLimit)

	in, err := pgx.Connect(t.Context(), pg.IngestDSN)
	if err != nil {
		t.Fatalf("ingest connection with serve at its limit: %v", err)
	}
	_ = in.Close(t.Context())

	c, err := pgx.Connect(t.Context(), pg.ServeDSN)
	if err == nil {
		_ = c.Close(t.Context())
		t.Fatal("a 51st serve connection succeeded")
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "53300" {
		t.Errorf("51st serve connection = %v, want SQLSTATE 53300", err)
	}
}

// overloadedRequest is one request per source that needs a new connection.
type overloadedRequest struct {
	source, method, path, body string
}

var overloadedRequests = []overloadedRequest{
	{"cve", http.MethodPost, "/v1/cves/batch", `{"cveIds":["CVE-2024-3400"]}`}, // getCvesBatch
	// cpe, oval and msrc read their generations in storage.dir and need no
	// connection.
}

// do sends one request to h.
func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, "http://127.0.0.1"+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// check503 asserts a 503 problem that names no host, role or password, and a
// log line saying the source's database is overloaded.
func check503(t *testing.T, pg *dbtest.Postgres, rec *httptest.ResponseRecorder, logs *syncBuffer, source, what string) {
	t.Helper()
	if rec.Code != http.StatusServiceUnavailable || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
		t.Errorf("%s = %d %s, want a 503 problem", what, rec.Code, rec.Body)
	}
	u, err := url.Parse(pg.ServeDSN)
	if err != nil {
		t.Fatal(err)
	}
	pw, _ := u.User.Password()
	for _, leak := range []string{u.Hostname(), u.Port(), u.User.Username(), pw} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("%s: 503 body %s names %q", what, rec.Body, leak)
		}
	}
	if want := "the " + source + " database is overloaded"; !strings.Contains(logs.String(), want) {
		t.Errorf("%s: log lacks %q:\n%s", what, want, logs)
	}
}

// Spec cve-source, "... answer 503 while the database is overloaded":
// scenario "Too many connections". With every serve
// connection held, each source's first request needs a new connection and
// answers 503, logged as overloaded (bound-serve-database-access design D6).
func TestServeTooManyConnectionsIs503(t *testing.T) {
	pg, _ := preparedDB(t)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", pg.IngestDSN)
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", pg.ServeDSN)
	holdServeConnections(t, pg, serveRoleLimit)

	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	logs := newSyncBuffer()
	h, closeDB, err := newServeHandler(t.Context(), cfg, newLogger(logs))
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	for _, r := range overloadedRequests {
		check503(t, pg, do(t, h, r.method, r.path, r.body), logs, r.source, r.method+" "+r.path)
	}
}
