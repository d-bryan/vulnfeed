//go:build integration

package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/source/msrc"
)

// msrcPaths calls both MSRC operations for IDs the fixtures hold.
var msrcPaths = []string{"/v1/msrc/vulnerabilities/CVE-2099-0001", "/v1/msrc/kbs/4000001/supersedence"}

// serveGet calls h as a client would.
func serveGet(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "http://127.0.0.1"+path, nil))
	return rec
}

// msrcState is what serve must never change: the msrc tables and their
// rows, read as the ingest role.
func msrcState(t *testing.T) string {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.Database.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	var tables, rows string
	if err := conn.QueryRow(ctx, `SELECT coalesce(string_agg(table_name, ',' ORDER BY table_name), '')
		FROM information_schema.tables WHERE table_schema = 'msrc'`).Scan(&tables); err != nil {
		t.Fatal(err)
	}
	if tables == "" {
		return ""
	}
	if err := conn.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM msrc.vulnerabilities)::text || '/' ||
		(SELECT count(*) FROM msrc.kb_supersedence)::text || '/' ||
		(SELECT commit_sha || '@' || loaded_at::text FROM msrc.load_meta)`).Scan(&rows); err != nil {
		t.Fatal(err)
	}
	return tables + " " + rows
}

// seedMsrcPostgres stores msrcVulns and msrcSup in the msrc schema as the
// PostgreSQL load did, as the ingest role. ingest msrc now publishes to
// storage.dir while serve still reads PostgreSQL, until owned-sqlite-storage
// Task 11 moves the reads and replaces this seed with an ingest.
func seedMsrcPostgres(t *testing.T) {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.Database.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(ctx) }()
	if _, err := conn.Exec(ctx, `
CREATE TABLE msrc.vulnerabilities (cve_id text PRIMARY KEY, record jsonb NOT NULL);
CREATE TABLE msrc.kb_supersedence (kb_id text PRIMARY KEY, superseded_by text[] NOT NULL);
CREATE TABLE msrc.load_meta (
  singleton bool PRIMARY KEY DEFAULT true CHECK (singleton), commit_sha text NOT NULL,
  loaded_at timestamptz NOT NULL, code_version text NOT NULL DEFAULT '', schema_version int NOT NULL DEFAULT 0);
INSERT INTO msrc.vulnerabilities SELECT r->>'CVEID', r FROM jsonb_array_elements('`+msrcVulns+`'::jsonb) r;
INSERT INTO msrc.kb_supersedence
  SELECT r->>'KBID', ARRAY(SELECT jsonb_array_elements_text(r->'Supersededby'->'KBIDs'))
  FROM jsonb_array_elements('`+msrcSup+`'::jsonb) r;
INSERT INTO msrc.load_meta (commit_sha, loaded_at) VALUES ('`+msrcShaA+`', now());`); err != nil {
		t.Fatal(err)
	}
}

// Spec msrc-source, "Serve reads MSRC data without writing": scenario
// "Reads succeed read-only" (TEST-004, MSRC case); "Get an MSRC
// vulnerability": scenario "Known CVE"; "Get KB supersedence": scenario
// "Superseded KB".
func TestServeMsrcReadsReadOnly(t *testing.T) {
	serveDB(t)
	seedMsrcPostgres(t)
	before := msrcState(t)
	h := cpeHandler(t) // serve's handler for the environment's configuration

	v := getJSON[msrc.MsrcVulnerability](t, h, msrcPaths[0])
	if v.CveID != "CVE-2099-0001" || len(v.Products) != 1 || len(v.Products[0].Kbs) != 1 || v.Products[0].Kbs[0].Article != "5000001" {
		t.Errorf("vulnerability = %+v, want the loaded record with its product and KB", v)
	}
	k := getJSON[msrc.KbSupersedence](t, h, msrcPaths[1])
	if k.KbID != "4000001" || len(k.SupersededBy.KbIDs) != 1 || k.SupersededBy.KbIDs[0] != "4000002" {
		t.Errorf("supersedence = %+v, want 4000001 superseded by 4000002", k)
	}
	if after := msrcState(t); after != before {
		t.Errorf("serve changed the msrc schema: %q -> %q", before, after)
	}
	for _, path := range []string{"/v1/msrc/vulnerabilities/CVE-2099-9999", "/v1/msrc/kbs/4999999/supersedence"} {
		if rec := serveGet(t, h, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, want 404", path, rec.Code)
		}
	}
}

// Spec msrc-source, "MSRC endpoints before the first load": scenario "Never
// loaded"; and "Serve reads MSRC data without writing": scenario "Empty
// schema".
func TestServeMsrcNeverLoaded(t *testing.T) {
	serveDB(t)
	withMsrc(t)
	h := cpeHandler(t)
	for _, path := range msrcPaths {
		rec := serveGet(t, h, path)
		if rec.Code != http.StatusNotFound || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/problem+json") {
			t.Errorf("%s: status %d, body %s; want 404 problem+json", path, rec.Code, rec.Body)
		}
	}
	if st := msrcState(t); st != "" {
		t.Errorf("serve created tables in msrc: %s", st)
	}
	if st := msrcStatus(t); st["status"] != "never-loaded" {
		t.Errorf("msrc status = %v, want never-loaded", st["status"])
	}
}

// Spec msrc-source, "Disabled MSRC source looks empty": scenario "Disabled
// with old rows" (TEST-014, MSRC case).
func TestServeMsrcDisabledWithOldRows(t *testing.T) {
	serveDB(t)
	withMsrc(t)
	if code, _, stderr := runCLI(t, "ingest", "msrc"); code != 0 {
		t.Fatalf("ingest msrc: exit %d; stderr:\n%s", code, stderr)
	}
	t.Setenv("VULNFEED_SOURCES_MSRC_ENABLED", "false")
	h := cpeHandler(t)
	for _, path := range msrcPaths {
		if rec := serveGet(t, h, path); rec.Code != http.StatusNotFound {
			t.Errorf("%s: status %d, body %s; want 404 while disabled", path, rec.Code, rec.Body)
		}
	}
	if st := msrcStatus(t); st["status"] != "disabled" {
		t.Errorf("msrc status = %v, want disabled", st["status"])
	}
}
