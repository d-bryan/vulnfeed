//go:build integration

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest/ingesttest"
	"github.com/d-bryan/vulnfeed/internal/status"
)

// preparedDB starts PostgreSQL, prepares it and returns it with an ingest
// pool. It also gives the test a storage.dir of its own.
func preparedDB(t *testing.T) (*dbtest.Postgres, *pgxpool.Pool) {
	t.Helper()
	useStorageDir(t)
	pg := dbtest.Start(t)
	ctx := context.Background()
	if err := db.Prepare(ctx, pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	p, err := pgxpool.New(ctx, pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(p.Close)
	return pg, p
}

// listSources calls GET /v1/sources on serve's handler for cfg.
func listSources(t *testing.T, cfg config.Config) (int, []map[string]any) {
	t.Helper()
	return listSourcesLogged(t, cfg, slog.New(slog.DiscardHandler))
}

// listSourcesLogged is listSources with serve's logger given.
func listSourcesLogged(t *testing.T, cfg config.Config, logger *slog.Logger) (int, []map[string]any) {
	t.Helper()
	h, closeDB, err := newServeHandler(t.Context(), cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1/v1/sources", nil))
	var body struct {
		Items []map[string]any `json:"items"`
	}
	if rec.Code == http.StatusOK {
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatal(err)
		}
	}
	return rec.Code, body.Items
}

// Spec source-status, "List sources endpoint": scenario "Configured items
// listed", read by serve's read-only role from rows the ingest role wrote.
func TestServeListSources(t *testing.T) {
	pg, ingestPool := preparedDB(t)
	withSources(t, ingesttest.New("fake", ingesttest.Feeds("a", "b")))
	if err := status.RecordSuccess(context.Background(), ingestPool,
		status.Key{Source: "fake", Feed: "a"}, time.Now().Add(-time.Hour), "fake-v1"); err != nil {
		t.Fatal(err)
	}

	code, items := listSources(t, config.Config{
		Database: config.Database{ServeDSN: pg.ServeDSN}, StaleAfter: 168 * time.Hour,
	})
	if code != http.StatusOK || len(items) != 2 {
		t.Fatalf("GET /v1/sources = %d %v", code, items)
	}
	if items[0]["feed"] != "a" || items[0]["status"] != "ok" || items[1]["feed"] != "b" || items[1]["status"] != "never-loaded" {
		t.Errorf("items = %v, want a ok then b never-loaded", items)
	}
}

// Spec source-status, scenario "Database unreachable".
func TestServeListSourcesDatabaseDown(t *testing.T) {
	pg, _ := preparedDB(t)
	withSources(t, ingesttest.New("fake", ingesttest.Feeds("a")))
	cfg := config.Config{Database: config.Database{ServeDSN: pg.ServeDSN}, StaleAfter: 168 * time.Hour}
	if err := pg.Container.Stop(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if code, _ := listSources(t, cfg); code != http.StatusServiceUnavailable {
		t.Errorf("GET /v1/sources with the database stopped = %d, want 503", code)
	}
}

// Spec source-status, "Sources before the first ingest": scenario "Fresh
// deployment". On a database where no ingest has run, so the status schema
// does not exist, GET /v1/sources is 200 with every item never-loaded
// (fix-api-data-edge-cases D3).
func TestServeListSourcesFreshDeployment(t *testing.T) {
	pg := dbtest.Start(t)
	withSources(t, ingesttest.New("fake", ingesttest.Feeds("a", "b")))

	code, items := listSources(t, config.Config{
		Database: config.Database{ServeDSN: pg.ServeDSN}, StaleAfter: 168 * time.Hour,
	})
	if code != http.StatusOK || len(items) != 2 {
		t.Fatalf("GET /v1/sources on a fresh database = %d %v, want 200 and two items", code, items)
	}
	for _, it := range items {
		if it["status"] != "never-loaded" {
			t.Errorf("item %v, want never-loaded", it)
		}
	}
}

// Spec source-status, "Status needs the database": scenario "Read refused".
// The status table exists and the read-only role may not read it: 503 with no
// host, role or password in the body, and one ERROR line with the cause.
func TestServeListSourcesReadRefused(t *testing.T) {
	pg, _ := preparedDB(t)
	withSources(t, ingesttest.New("fake", ingesttest.Feeds("a")))
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, pg.SuperuserDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, `REVOKE SELECT ON `+db.StatusTable+` FROM `+dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	cfg := config.Config{Database: config.Database{ServeDSN: pg.ServeDSN}, StaleAfter: 168 * time.Hour}
	h, closeDB, err := newServeHandler(t.Context(), cfg, logger)
	if err != nil {
		t.Fatal(err)
	}
	defer closeDB()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1/v1/sources", nil))
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("GET /v1/sources = %d %s, want 503", rec.Code, rec.Body)
	}
	for _, leak := range []string{dbtest.ServeRole, "127.0.0.1", "localhost", "password"} {
		if strings.Contains(rec.Body.String(), leak) {
			t.Errorf("body names %q: %s", leak, rec.Body)
		}
	}
	if out := logs.String(); !strings.Contains(out, `"level":"ERROR"`) || !strings.Contains(out, "permission denied") {
		t.Errorf("log = %q, want an ERROR line with the permission error", out)
	}
}

// snapshot returns a digest of every row of every table in the vulnfeed
// schemas, read as the superuser.
func snapshot(t *testing.T, dsn string) map[string]string {
	t.Helper()
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	rows, err := conn.Query(ctx, `SELECT table_schema, table_name FROM information_schema.tables
		WHERE table_schema = ANY($1) ORDER BY 1, 2`, db.Schemas())
	if err != nil {
		t.Fatal(err)
	}
	tables, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (string, error) {
		var s, n string
		err := r.Scan(&s, &n)
		return pgx.Identifier{s, n}.Sanitize(), err
	})
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, tbl := range tables {
		var digest *string
		if err := conn.QueryRow(ctx, `SELECT md5(string_agg(t::text, ',' ORDER BY t::text)) FROM `+tbl+` t`).Scan(&digest); err != nil {
			t.Fatal(err)
		}
		out[tbl] = "empty"
		if digest != nil {
			out[tbl] = *digest
		}
	}
	return out
}

// Spec ingest-runs, "Only ingest writes": scenario "A threshold passes with
// no ingest".
func TestOnlyIngestWrites(t *testing.T) {
	pg, ingestPool := preparedDB(t)
	withSources(t, ingesttest.New("fake", ingesttest.Feeds("a")))
	eightDays := time.Now().Add(-8 * 24 * time.Hour)
	if err := status.RecordSuccess(context.Background(), ingestPool, status.Key{Source: "fake", Feed: "a"}, eightDays, "fake-v1"); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, pg.SuperuserDSN)

	code, items := listSources(t, config.Config{
		Database: config.Database{ServeDSN: pg.ServeDSN}, StaleAfter: 7 * 24 * time.Hour,
	})
	if code != http.StatusOK || len(items) != 1 || items[0]["status"] != "stale" {
		t.Fatalf("GET /v1/sources = %d %v, want the item stale", code, items)
	}

	after := snapshot(t, pg.SuperuserDSN)
	if len(after) != len(before) {
		t.Fatalf("tables before %v, after %v", before, after)
	}
	for tbl, d := range before {
		if after[tbl] != d {
			t.Errorf("table %s changed while serving /v1/sources", tbl)
		}
	}
}
