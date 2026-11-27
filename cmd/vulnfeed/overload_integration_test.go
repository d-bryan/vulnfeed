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
	"github.com/d-bryan/vulnfeed/internal/source/cve"
	"github.com/d-bryan/vulnfeed/internal/source/oval"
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
	{"cpe", http.MethodGet, "/v1/cpes/vendor-products", ""},                    // listCpeVendorProducts
	{"oval", http.MethodGet, "/v1/oval/debian/12/cves/CVE-2006-10003", ""},     // listOvalByCve
	{"msrc", http.MethodGet, "/v1/msrc/vulnerabilities/CVE-2024-38063", ""},    // getMsrcVulnerability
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

// Specs cve-, cpe-, oval- and msrc-source, "... answer 503 while the database
// is overloaded": scenario "Too many connections". With every serve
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

// lockSchema takes ACCESS EXCLUSIVE locks on every table of schema in a
// superuser transaction held until the test ends, so any read of them waits.
func lockSchema(t *testing.T, pg *dbtest.Postgres, schema string) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, pg.SuperuserDSN)
	if err != nil {
		t.Fatal(err)
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = tx.Rollback(ctx)
		_ = conn.Close(ctx)
	})
	var tables []string
	rows, err := tx.Query(ctx, `SELECT format('%I.%I', schemaname, tablename) FROM pg_tables WHERE schemaname = $1`, schema)
	if err == nil {
		tables, err = pgx.CollectRows(rows, pgx.RowTo[string])
	}
	if err != nil || len(tables) == 0 {
		t.Fatalf("list the %s tables: %v (%d)", schema, err, len(tables))
	}
	if _, err := tx.Exec(ctx, "LOCK TABLE "+strings.Join(tables, ", ")+" IN ACCESS EXCLUSIVE MODE"); err != nil {
		t.Fatal(err)
	}
}

// lowerServeStatementTimeout sets the serve role's statement_timeout for new
// sessions to timeout, and puts the roles.sql value back when the test ends.
func lowerServeStatementTimeout(t *testing.T, pg *dbtest.Postgres, timeout string) {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, pg.SuperuserDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, "ALTER ROLE "+dbtest.ServeRole+" SET statement_timeout = '"+timeout+"'"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		c, err := pgx.Connect(ctx, pg.SuperuserDSN)
		if err != nil {
			return
		}
		defer func() { _ = c.Close(ctx) }()
		_, _ = c.Exec(ctx, "ALTER ROLE "+dbtest.ServeRole+" SET statement_timeout = '60s'")
	})
}

// statementTimeoutHandler loads nothing itself: the caller has loaded its
// source. It lowers the serve role's statement_timeout, locks schema so every
// read outlasts it (a fixture read alone finishes well under any timeout a
// test can rely on), and builds serve's handler, whose sessions start after
// the change.
func statementTimeoutHandler(t *testing.T, pg *dbtest.Postgres, schema string) (http.Handler, *syncBuffer) {
	t.Helper()
	lowerServeStatementTimeout(t, pg, "300ms")
	lockSchema(t, pg, schema)
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	logs := newSyncBuffer()
	h, closeDB, err := newServeHandler(t.Context(), cfg, newLogger(logs))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(closeDB)
	return h, logs
}

// Spec cve-source, "CVE endpoints answer 503 while the database is
// overloaded": scenario "Statement timeout". A CVE list build cancelled at
// the serve role's statement_timeout (57014) answers 503.
func TestServeCveStatementTimeoutIs503(t *testing.T) {
	pg, _ := preparedDB(t)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", pg.IngestDSN)
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", pg.ServeDSN)
	enableCveFeeds(t, "cisco")
	withCveSteps(t, map[string]cve.LoadStep{"cisco": ciscoStep(ciscoAdv("CVE-2024-0001"))})
	if code, _, stderr := runCLI(t, "ingest", "cve"); code != 0 {
		t.Fatalf("ingest cve: exit %d; stderr:\n%s", code, stderr)
	}
	h, logs := statementTimeoutHandler(t, pg, "cve")
	check503(t, pg, do(t, h, http.MethodGet, "/v1/cves/ids", ""), logs, "cve", "listCveIds")
}

// Spec oval-source, "OVAL operations answer 503 while the database is
// overloaded": scenario "Statement timeout".
func TestServeOvalStatementTimeoutIs503(t *testing.T) {
	pg, _ := preparedDB(t)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", pg.IngestDSN)
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", pg.ServeDSN)
	withOvalSteps(t, []string{"debian"}, map[string]oval.FetchStep{"debian": debianStep(t)})
	if code, _, stderr := runCLI(t, "ingest", "oval"); code != 0 {
		t.Fatalf("ingest oval: exit %d; stderr:\n%s", code, stderr)
	}
	h, logs := statementTimeoutHandler(t, pg, "oval")
	check503(t, pg, do(t, h, http.MethodGet, "/v1/oval/debian/12/cves/CVE-2006-10003", ""), logs, "oval", "listOvalByCve")
}
