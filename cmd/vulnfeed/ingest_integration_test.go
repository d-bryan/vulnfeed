//go:build integration

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	cpeconfig "github.com/vulsio/go-cpe-dictionary/config"
	ovalconfig "github.com/vulsio/goval-dictionary/config"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/ingest/ingesttest"
	"github.com/d-bryan/vulnfeed/internal/source/cpe"
	"github.com/d-bryan/vulnfeed/internal/source/oval"
)

// ingestDB starts PostgreSQL and points ingest at it.
func ingestDB(t *testing.T) *dbtest.Postgres {
	t.Helper()
	pg := dbtest.Start(t)
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", pg.IngestDSN)
	return pg
}

// Spec service-cli, "Exit codes": scenario "Partial success".
func TestIngestPartialExit3(t *testing.T) {
	ingestDB(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b"))
	f.Fail("b", errors.New("feed missing"))
	withSources(t, f)
	if code, _, stderr := runCLI(t, "ingest", "fake"); code != 3 {
		t.Fatalf("exit code = %d, want 3; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, "Exit codes": scenario "Every item fails".
func TestIngestAllFailExit1(t *testing.T) {
	ingestDB(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b"))
	f.Fail("a", errors.New("feed missing"))
	f.Fail("b", errors.New("feed missing"))
	withSources(t, f)
	if code, _, stderr := runCLI(t, "ingest", "fake"); code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr:\n%s", code, stderr)
	}
}

// Spec service-cli, "Exit codes": scenario "Source busy"; spec ingest-runs,
// scenario "Second run of the same source" (TEST-016).
func TestIngestBusyExit1(t *testing.T) {
	pg := ingestDB(t)
	holder := ingesttest.New("fake", ingesttest.Feeds("a"))
	started, release := holder.Hold("a")
	done := make(chan struct{})
	go func() {
		defer close(done)
		items, _ := ingest.Select(holder, ingest.Selection{})
		_, _ = ingest.Run(context.Background(), holder, items,
			ingest.Options{IngestDSN: pg.IngestDSN, Logger: slog.New(slog.DiscardHandler)})
	}()
	defer func() { release(); <-done }()
	select {
	case <-started:
	case <-time.After(30 * time.Second):
		t.Fatal("holder never started")
	}

	second := ingesttest.New("fake", ingesttest.Feeds("a"))
	withSources(t, second)
	code, _, stderr := runCLI(t, "ingest", "fake")
	if code != 1 || !strings.Contains(stderr, "already being ingested") {
		t.Fatalf("exit code = %d, want 1 saying the source is busy; stderr:\n%s", code, stderr)
	}
	if len(second.Loaded()) != 0 {
		t.Errorf("the busy run loaded %v", second.Loaded())
	}
}

// Spec ingest-runs, "Ingest all": scenario "No sources known".
func TestIngestAllNoSources(t *testing.T) {
	ingestDB(t)
	withSources(t) // a binary that knows no source
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 0 || !strings.Contains(stderr, "nothing to ingest") {
		t.Fatalf("exit code = %d, want 0 with \"nothing to ingest\"; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stderr, "preparing database") {
		t.Errorf("ingest all did not prepare the database:\n%s", stderr)
	}
}

// Spec ingest-runs, "Ingest all": a failed source does not stop the others,
// and the run exits 3. The busy case is TestIngestAllBusySourceExit3.
func TestIngestAllRunsEverySource(t *testing.T) {
	ingestDB(t)
	s := ingesttest.New("s", ingesttest.Feeds("a"))
	u := ingesttest.New("u", ingesttest.Feeds("a"))
	s.Fail("a", errors.New("feed missing"))
	withSources(t, s, u)
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 3 {
		t.Fatalf("exit code = %d, want 3 (s failed, u loaded); stderr:\n%s", code, stderr)
	}
	if len(u.Loaded()) != 1 {
		t.Errorf("u loaded %v after s failed", u.Loaded())
	}
}

// Spec ingest-runs, "Ingest all": scenario "A busy source does not stop the
// others" (CR-020; strengthen-test-suite design D2). Another session holds
// s's advisory lock, as a concurrent run would: ingest all skips s, still
// loads r before it and t after it, and exits 3 (Q-002).
func TestIngestAllBusySourceExit3(t *testing.T) {
	pg := ingestDB(t)
	ctx := context.Background()
	holder, err := pgx.Connect(ctx, pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = holder.Close(context.Background()) })
	k1, k2 := ingest.LockKeys("s")
	if _, err := holder.Exec(ctx, `SELECT pg_advisory_lock($1, $2)`, k1, k2); err != nil {
		t.Fatal(err)
	}

	first := ingesttest.New("r", ingesttest.Feeds("a"))
	busy := ingesttest.New("s", ingesttest.Feeds("a"))
	last := ingesttest.New("t", ingesttest.Feeds("a"))
	withSources(t, first, busy, last)
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 3 {
		t.Fatalf("exit code = %d, want 3 (r and t loaded, s busy); stderr:\n%s", code, stderr)
	}
	if !slices.Equal(first.Loaded(), []string{"a"}) || !slices.Equal(last.Loaded(), []string{"a"}) {
		t.Errorf("loaded: r %v, t %v; want [a] each", first.Loaded(), last.Loaded())
	}
	if len(busy.Loaded()) != 0 {
		t.Errorf("busy s loaded %v", busy.Loaded())
	}

	const busyMsg = "source is already being ingested by another run; nothing loaded"
	var events []string
	for line := range strings.SplitSeq(stderr, "\n") {
		var l struct{ Msg, Source string }
		if json.Unmarshal([]byte(line), &l) != nil {
			continue
		}
		if l.Msg == "item loaded" || l.Msg == busyMsg {
			events = append(events, l.Source+": "+l.Msg)
		}
	}
	if want := []string{"r: item loaded", "s: " + busyMsg, "t: item loaded"}; !slices.Equal(events, want) {
		t.Errorf("events in order = %q, want %q; stderr:\n%s", events, want, stderr)
	}
}

// Spec service-cli, scenario "Selected feed only".
func TestIngestSelectedFeedOnly(t *testing.T) {
	ingestDB(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b"))
	withSources(t, f)
	if code, _, stderr := runCLI(t, "ingest", "fake", "--feed", "b"); code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	if got := f.Loaded(); !slices.Equal(got, []string{"b"}) {
		t.Errorf("loaded %v, want [b]", got)
	}
}

// Spec ingest-runs, "Source upstream settings are set by ingest only": each
// planned source's own settings are applied once, before its first item
// loads, with a single source and with all (add-cve-module design D2).
func TestIngestAppliesSourceSettings(t *testing.T) {
	ingestDB(t)
	t.Run("one source", func(t *testing.T) {
		f := ingesttest.New("fake", ingesttest.Feeds("a", "b"))
		withSources(t, f)
		if code, _, stderr := runCLI(t, "ingest", "fake"); code != 0 {
			t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
		}
		if f.Applied() != 1 || f.LoadsBeforeApply() != 0 {
			t.Errorf("applied %d times, %d loads before it; want once, before any load", f.Applied(), f.LoadsBeforeApply())
		}
	})
	t.Run("all", func(t *testing.T) {
		s := ingesttest.New("s", ingesttest.Feeds("a"))
		u := ingesttest.New("u", ingesttest.Feeds("a"))
		withSources(t, s, u)
		if code, _, stderr := runCLI(t, "ingest", "all"); code != 0 {
			t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
		}
		for _, f := range []*ingesttest.Fake{s, u} {
			if f.Applied() != 1 || f.LoadsBeforeApply() != 0 {
				t.Errorf("%s: applied %d times, %d loads before it; want once, before any load", f.Name(), f.Applied(), f.LoadsBeforeApply())
			}
		}
	})
	// Spec ingest-runs, "Source upstream settings are set by ingest only":
	// scenario "CPE revision in place before the first item".
	t.Run("cpe", func(t *testing.T) {
		old := cpeconfig.Revision
		t.Cleanup(func() { cpeconfig.Revision = old })
		cpeconfig.Revision = ""
		cfg, err := config.Load("")
		if err != nil {
			t.Fatal(err)
		}
		probe := &revisionProbe{Source: cpe.NewSource(cfg.Sources.CPE)}
		withSources(t, probe)
		if code, _, stderr := runCLI(t, "ingest", "cpe", "--feed", "vuls"); code != 0 {
			t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
		}
		if probe.seen == "" || probe.seen != probe.UpstreamVersion() {
			t.Errorf("go-cpe config.Revision = %q when the first item loaded, want %q", probe.seen, probe.UpstreamVersion())
		}
	})
	// Spec ingest-runs, "Source upstream settings are set by ingest only":
	// scenario "OVAL revision in place before the first item".
	t.Run("oval", func(t *testing.T) {
		old := ovalconfig.Revision
		t.Cleanup(func() { ovalconfig.Revision = old })
		ovalconfig.Revision = ""
		cfg, err := config.Load("")
		if err != nil {
			t.Fatal(err)
		}
		probe := &ovalRevisionProbe{Source: oval.NewSource(cfg.Sources.OVAL)}
		withSources(t, probe)
		if code, _, stderr := runCLI(t, "ingest", "oval", "--family", "alpine", "--release", "3.24"); code != 0 {
			t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
		}
		if probe.seen == "" || probe.seen != probe.UpstreamVersion() {
			t.Errorf("goval config.Revision = %q when the first item loaded, want %q", probe.seen, probe.UpstreamVersion())
		}
	})
}

// revisionProbe is the cpe source with Load replaced: it records go-cpe's
// config.Revision when an item loads, and loads nothing.
type revisionProbe struct {
	*cpe.Source
	seen string
}

func (p *revisionProbe) Load(context.Context, string, ingest.Item) error {
	if p.seen == "" {
		p.seen = cpeconfig.Revision
	}
	return nil
}

// ovalRevisionProbe is revisionProbe for the oval source and goval's
// config.Revision.
type ovalRevisionProbe struct {
	*oval.Source
	seen string
}

func (p *ovalRevisionProbe) Load(context.Context, string, ingest.Item) error {
	if p.seen == "" {
		p.seen = ovalconfig.Revision
	}
	return nil
}

// fakeProxy carries credentials the test checks never leak.
const fakeProxy = "http://user:secret@proxy.internal:3128" //nolint:gosec // G101: a fake credential

// Spec ingest-runs, "Upstream library settings are set by ingest only":
// scenario "Settings in place before the first item"; the proxy is logged
// without its credentials.
func TestIngestSetsUpstreamSettings(t *testing.T) {
	ingestDB(t)
	t.Setenv("VULNFEED_INGEST_HTTP_PROXY", fakeProxy)
	withSources(t, ingesttest.New("fake", ingesttest.Feeds("a")))
	code, _, stderr := runCLI(t, "ingest", "fake")
	if code != 0 {
		t.Fatalf("exit code = %d; stderr:\n%s", code, stderr)
	}
	got := ingest.UpstreamSettings()
	if got["batch-size"] != 25 || got["log-json"] != true || got["http-proxy"] != "" {
		t.Errorf("upstream settings = %v", got)
	}
	// The proxy is on the default transport instead (harden-ingest-fetch
	// design D2, O1 b).
	tr, ok := http.DefaultTransport.(*http.Transport)
	if !ok || tr.Proxy == nil {
		t.Fatalf("http.DefaultTransport is %T with no Proxy", http.DefaultTransport)
	}
	// The default HTTP transport is set by ingest only, with the fetch
	// limits (spec ingest-runs; harden-ingest-fetch design D1).
	if http.DefaultTransport == goTransport || tr.ResponseHeaderTimeout != 60*time.Second {
		t.Errorf("http.DefaultTransport is Go's own or has no header limit (%v)", tr.ResponseHeaderTimeout)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://ghcr.io/v2/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if u, err := tr.Proxy(req); err != nil || u == nil || u.String() != fakeProxy {
		t.Errorf("transport proxy = %v, %v; want the configured proxy", u, err)
	}
	if !strings.Contains(stderr, "upstream settings") || !strings.Contains(stderr, "proxy.internal:3128") {
		t.Errorf("no log line with the upstream settings:\n%s", stderr)
	}
	if strings.Contains(stderr, "secret") {
		t.Errorf("stderr leaks the proxy credentials:\n%s", stderr)
	}
}

// Spec ingest-runs, "A source with no configured item has nothing to
// ingest": scenario "Source with no configured item" (CR-001). The real
// oval source with every release list empty loads nothing and exits 0.
func TestIngestOvalNoReleaseIsNothing(t *testing.T) {
	ingestDB(t)
	code, _, stderr := runCLI(t, "--config", noOvalReleases(t), "ingest", "oval")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0; stderr:\n%s", code, stderr)
	}
	var found bool
	for line := range strings.SplitSeq(stderr, "\n") {
		if strings.Contains(line, `"msg":"nothing to ingest"`) && strings.Contains(line, `"source":"oval"`) &&
			strings.Contains(line, `"level":"INFO"`) {
			found = true
		}
	}
	if !found {
		t.Errorf("no INFO line with source oval saying nothing to ingest:\n%s", stderr)
	}
}

// Spec ingest-runs, "A panic while loading is an item failure": scenario
// "An item panics" (CR-004). The panic no longer ends the process with
// Go's exit status 2: a loads, b is flagged, and the run exits 3.
func TestIngestPanicExit3(t *testing.T) {
	ingestDB(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b"))
	f.Panic("b", "nil map write")
	withSources(t, f)
	if code, _, stderr := runCLI(t, "ingest", "fake"); code != 3 || !strings.Contains(stderr, "load panicked") {
		t.Fatalf("exit code = %d, want 3 with the panic logged; stderr:\n%s", code, stderr)
	}
}

// terminateLockHolder ends the session that holds source's ingest lock,
// as an admin's pg_terminate_backend or a dropped connection would. The
// ingest role may end its own role's sessions.
func terminateLockHolder(ctx context.Context, dsn, source string) error {
	k1, k2 := ingest.LockKeys(source)
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(ctx) }()
	var n int
	err = conn.QueryRow(ctx, `SELECT count(pg_terminate_backend(pid)) FROM pg_locks
		WHERE locktype = 'advisory' AND objsubid = 2 AND classid::bigint = $1 AND objid::bigint = $2 AND granted`,
		int64(uint32(k1)), int64(uint32(k2))).Scan(&n) //nolint:gosec // int4 keys shown as oid, reinterpreted on purpose
	if err == nil && n != 1 {
		err = fmt.Errorf("terminated %d lock holders, want 1", n)
	}
	return err
}

// stoppedLine reports whether stderr has the ERROR line that names source
// as stopped (spec ingest-runs, "A stopped source counts against the exit
// code").
func stoppedLine(stderr, source string) bool {
	for line := range strings.SplitSeq(stderr, "\n") {
		if strings.Contains(line, `"level":"ERROR"`) && strings.Contains(line, "source run stopped") &&
			strings.Contains(line, `"source":"`+source+`"`) && strings.Contains(line, `"error":`) {
			return true
		}
	}
	return false
}

// Spec ingest-runs, "Ingest all": scenario "A source whose run stops does
// not stop the others" (CR-005). s loads a, then loses its session while b
// loads; t still runs, and the run exits 3.
func TestIngestAllSourceStopsOthersRun(t *testing.T) {
	ingestDB(t)
	s := ingesttest.New("s", ingesttest.Feeds("a", "b"))
	s.AfterLoad("b", func(ctx context.Context, sourceDSN string) error {
		return terminateLockHolder(ctx, sourceDSN, "s")
	})
	u := ingesttest.New("u", ingesttest.Feeds("a"))
	withSources(t, s, u)
	code, _, stderr := runCLI(t, "ingest", "all")
	if code != 3 {
		t.Fatalf("exit code = %d, want 3 (s stopped after a loaded, u loaded); stderr:\n%s", code, stderr)
	}
	if !stoppedLine(stderr, "s") {
		t.Errorf("no ERROR line naming s as stopped:\n%s", stderr)
	}
	if !slices.Equal(u.Loaded(), []string{"a"}) {
		t.Errorf("u loaded %v after s stopped, want [a]", u.Loaded())
	}
}

// Spec ingest-runs, "A stopped source counts against the exit code":
// scenario "Only a stopped source". s loses its session before any item is
// recorded, so nothing loaded and the run exits 1.
func TestIngestStoppedSourceExit1(t *testing.T) {
	ingestDB(t)
	s := ingesttest.New("s", ingesttest.Feeds("a", "b"))
	s.AfterLoad("a", func(ctx context.Context, sourceDSN string) error {
		return terminateLockHolder(ctx, sourceDSN, "s")
	})
	withSources(t, s)
	code, _, stderr := runCLI(t, "ingest", "s")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr:\n%s", code, stderr)
	}
	if !stoppedLine(stderr, "s") {
		t.Errorf("no ERROR line naming s as stopped:\n%s", stderr)
	}
	if !slices.Equal(s.Loaded(), []string{"a"}) {
		t.Errorf("s loaded %v, want only a", s.Loaded())
	}
}
