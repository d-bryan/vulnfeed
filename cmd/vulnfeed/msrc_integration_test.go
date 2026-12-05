//go:build integration

package main

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/ingest/ingesttest"
	"github.com/d-bryan/vulnfeed/internal/source/msrc"
	"github.com/d-bryan/vulnfeed/internal/source/msrc/msrctest"
	"github.com/d-bryan/vulnfeed/internal/store"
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

// serveDB starts and prepares PostgreSQL and points both roles at it.
func serveDB(t *testing.T) {
	t.Helper()
	pg, _ := preparedDB(t)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", pg.IngestDSN)
	t.Setenv("VULNFEED_DATABASE_SERVE_DSN", pg.ServeDSN)
}

// Two commits of a fake windows-vuln-feed (hand-built fixtures).
const (
	msrcShaA  = "eaf98924d2a791efbf172a16fdf88bf20919e413"
	msrcShaB  = "7ae8c4106cc0a1b2c3d4e5f60718293a4b5c6d7e"
	msrcVulns = `[{"CVEID":"CVE-2099-0001","Title":"One","Products":[{"Name":"Windows","KBs":[{"Article":"5000001"}]}]}]`
	msrcSup   = `[{"KBID":"4000001","Supersededby":{"KBIDs":["4000002"]}}]`
)

// withMsrc makes the binary know extra sources and then msrc, reading from
// up; it returns the upstream with commit A on main.
func withMsrc(t *testing.T, extra ...ingest.Source) *msrctest.Upstream {
	t.Helper()
	up := msrctest.New(t)
	up.Publish(t, "main", msrcShaA, msrcVulns, msrcSup)
	saved := newSources
	newSources = func(cfg config.Config) []ingest.Source {
		return append(append([]ingest.Source{}, extra...),
			msrc.NewSource(cfg.Sources.MSRC, cfg.Ingest.HTTPProxy, msrc.WithBaseURLs(up.URL, up.URL)))
	}
	t.Cleanup(func() { newSources = saved })
	return up
}

// msrcStatus returns the msrc entry of GET /v1/sources.
func msrcStatus(t *testing.T) map[string]any {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	code, items := listSources(t, cfg)
	if code != http.StatusOK {
		t.Fatalf("/v1/sources status = %d", code)
	}
	for _, it := range items {
		if it["source"] == "msrc" {
			return it
		}
	}
	t.Fatal("no msrc entry in /v1/sources")
	return nil
}

// msrcCVEs lists the CVE IDs of the published generation in storage.dir,
// or none when nothing is published.
func msrcCVEs(t *testing.T) []string {
	t.Helper()
	cfg, err := config.Load("")
	if err != nil {
		t.Fatal(err)
	}
	dir := store.ItemDir(cfg.Storage.Dir, "msrc", "msrc")
	cur, err := os.ReadFile(filepath.Join(dir, "CURRENT")) //nolint:gosec // G304: a path under the test's storage.dir
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	conn, err := sql.Open(store.Driver, "file:"+filepath.Join(dir, strings.TrimSpace(string(cur)))+"?mode=ro&immutable=1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	rows, err := conn.QueryContext(t.Context(), "SELECT cve_id FROM vulnerability ORDER BY 1")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rows.Close() }()
	var got []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		got = append(got, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return got
}

// Spec msrc-source, "MSRC data comes from one commit of the configured
// ref": scenario "Default ref"; source-status, "Data revision".
func TestIngestMsrc(t *testing.T) {
	serveDB(t)
	withMsrc(t)
	if code, _, stderr := runCLI(t, "ingest", "msrc"); code != 0 {
		t.Fatalf("exit %d; stderr:\n%s", code, stderr)
	}
	if got := msrcCVEs(t); len(got) != 1 || got[0] != "CVE-2099-0001" {
		t.Errorf("stored CVEs = %v", got)
	}
	st := msrcStatus(t)
	if st["status"] != "ok" || st["upstreamVersion"] != msrcShaA || st["feed"] != nil || st["release"] != nil {
		t.Errorf("msrc status = %v, want ok with upstreamVersion %s and no feed or release", st, msrcShaA)
	}
}

// Spec msrc-source, "A failed MSRC load keeps the data": scenario
// "Unreachable file" (TEST-011, MSRC case); source-status, "Revision on
// failure"; and "Unknown ref".
func TestIngestMsrcFailsExit1(t *testing.T) {
	serveDB(t)
	up := withMsrc(t)
	if code, _, stderr := runCLI(t, "ingest", "msrc"); code != 0 {
		t.Fatalf("first run: exit %d; stderr:\n%s", code, stderr)
	}

	up.Publish(t, "main", msrcShaB, `[{"CVEID":"CVE-2099-0009"}]`, msrcSup)
	up.SetFile(msrcShaB, msrctest.SupersedenceFile, nil)
	code, _, stderr := runCLI(t, "ingest", "msrc")
	if code != 1 {
		t.Fatalf("second run: exit %d, want 1; stderr:\n%s", code, stderr)
	}
	if got := msrcCVEs(t); len(got) != 1 || got[0] != "CVE-2099-0001" {
		t.Errorf("CVEs after the failed reload = %v, want commit A's", got)
	}
	st := msrcStatus(t)
	if st["status"] != "unavailable" || !strings.Contains(st["lastError"].(string), "404") || st["upstreamVersion"] != msrcShaA {
		t.Errorf("msrc status = %v, want unavailable with the error and upstreamVersion %s kept", st, msrcShaA)
	}

	t.Setenv("VULNFEED_SOURCES_MSRC_REF", "no-such-branch")
	code, _, stderr = runCLI(t, "ingest", "msrc")
	if code != 1 {
		t.Fatalf("unknown ref: exit %d, want 1; stderr:\n%s", code, stderr)
	}
	if st := msrcStatus(t); st["status"] != "unavailable" || !strings.Contains(st["lastError"].(string), `"no-such-branch"`) {
		t.Errorf("msrc status = %v, want unavailable naming the ref", st)
	}
}

// Spec msrc-source, "MSRC item": scenario "Included in ingest all"; and "A
// failed MSRC load keeps the data": scenario "Failure inside ingest all".
func TestIngestAllIncludesMsrc(t *testing.T) {
	serveDB(t)
	other := ingesttest.New("other", ingesttest.Feeds("a"))
	up := withMsrc(t, other)
	if code, _, stderr := runCLI(t, "ingest", "all"); code != 0 {
		t.Fatalf("exit %d, want 0; stderr:\n%s", code, stderr)
	}
	if got := msrcCVEs(t); len(got) != 1 {
		t.Errorf("ingest all stored msrc CVEs %v, want one", got)
	}

	up.Point("main", "0000000000000000000000000000000000000000") // no files
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 3 {
		t.Fatalf("msrc failing: exit %d, want 3; stderr:\n%s", code, stderr)
	}
	if n := len(other.Loaded()); n != 2 {
		t.Errorf("the other source loaded %d times, want 2", n)
	}
}

// Spec ingest-runs, scenario "Second run of the same source" (TEST-016,
// MSRC re-run): a second msrc run while one holds the lock loads nothing.
func TestIngestMsrcBusyExit1(t *testing.T) {
	serveDB(t)
	up := withMsrc(t)
	holder := ingesttest.New("msrc", ingesttest.Feeds("a"))
	started, release := holder.Hold("a")
	done := make(chan struct{})
	go func() {
		defer close(done)
		items, _ := ingest.Select(holder, ingest.Selection{})
		_, _ = ingest.Run(context.Background(), holder, items,
			ingest.Options{
				IngestDSN:  os.Getenv("VULNFEED_DATABASE_INGEST_DSN"),
				StorageDir: os.Getenv("VULNFEED_STORAGE_DIR"),
				Logger:     slog.New(slog.DiscardHandler),
			})
	}()
	defer func() { release(); <-done }()
	select {
	case <-started:
	case <-time.After(30 * time.Second):
		t.Fatal("holder never started")
	}

	code, _, stderr := runCLI(t, "ingest", "msrc")
	if code != 1 || !strings.Contains(stderr, "already being ingested") {
		t.Fatalf("exit code = %d, want 1 saying msrc is busy; stderr:\n%s", code, stderr)
	}
	if n := up.FileRequests(); n != 0 {
		t.Errorf("the busy run downloaded %d files", n)
	}
}
