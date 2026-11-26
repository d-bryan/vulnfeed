//go:build integration

package ingest_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/ingest/ingesttest"
	"github.com/d-bryan/vulnfeed/internal/status"
)

// env is a prepared database plus a log buffer.
type env struct {
	pg   *dbtest.Postgres
	logs *bytes.Buffer
}

func setup(t *testing.T) *env {
	t.Helper()
	pg := dbtest.Start(t)
	if err := db.Prepare(context.Background(), pg.IngestDSN, dbtest.ServeRole); err != nil {
		t.Fatal(err)
	}
	return &env{pg: pg, logs: &bytes.Buffer{}}
}

func discardLogger() *slog.Logger { return slog.New(slog.DiscardHandler) }

func (e *env) opts() ingest.Options {
	return ingest.Options{
		IngestDSN: e.pg.IngestDSN,
		Logger:    slog.New(slog.NewJSONHandler(e.logs, nil)),
	}
}

// run selects every enabled item of src and runs it.
func (e *env) run(t *testing.T, src ingest.Source, o ingest.Options) ingest.Result {
	t.Helper()
	items, err := ingest.Select(src, ingest.Selection{})
	if err != nil {
		t.Fatal(err)
	}
	res, err := ingest.Run(context.Background(), src, items, o)
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	return res
}

func (e *env) records(t *testing.T) map[string]status.Record {
	t.Helper()
	p, err := pgxpool.New(context.Background(), e.pg.ServeDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	recs, err := status.List(context.Background(), p)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]status.Record{}
	for _, r := range recs {
		out[r.Feed] = r
	}
	return out
}

func (e *env) logLines(t *testing.T) []map[string]any {
	t.Helper()
	var lines []map[string]any
	sc := bufio.NewScanner(bytes.NewReader(e.logs.Bytes()))
	for sc.Scan() {
		var m map[string]any
		if err := json.Unmarshal(sc.Bytes(), &m); err != nil {
			t.Fatalf("log line is not JSON: %q", sc.Text())
		}
		lines = append(lines, m)
	}
	return lines
}

// Spec ingest-runs, "A run loads a source item by item": every enabled item,
// in order; source-status: each outcome recorded.
func TestRunLoadsEnabledItemsInOrder(t *testing.T) {
	e := setup(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b", "c"))
	f.Disable("c")

	res := e.run(t, f, e.opts())
	if res != (ingest.Result{Succeeded: 2}) {
		t.Errorf("result = %+v, want 2 succeeded", res)
	}
	if got := f.Loaded(); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("loaded %v, want [a b]", got)
	}
	recs := e.records(t)
	for _, feed := range []string{"a", "b"} {
		r, ok := recs[feed]
		if !ok || r.Source != "fake" || r.LastSuccessAt.IsZero() || r.LastError != "" || r.UpstreamVersion != "fake-v1" {
			t.Errorf("record %s = %+v", feed, r)
		}
	}
}

// Spec ingest-runs: a disabled item is not loaded and its status is not changed.
func TestRunSkipsDisabled(t *testing.T) {
	e := setup(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "c"))
	f.Disable("c")
	e.run(t, f, e.opts())
	if _, ok := e.records(t)["c"]; ok {
		t.Error("a status record was written for the disabled item c")
	}
}

// Spec ingest-runs, scenario "Nothing enabled".
func TestRunNothingEnabled(t *testing.T) {
	e := setup(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a"))
	f.Disable("a")
	if res := e.run(t, f, e.opts()); res != (ingest.Result{}) {
		t.Errorf("result = %+v, want zero", res)
	}
	lines := e.logLines(t)
	if !slices.ContainsFunc(lines, func(l map[string]any) bool {
		return l["level"] == "INFO" && strings.Contains(l["msg"].(string), "nothing to ingest")
	}) {
		t.Errorf("no INFO line saying nothing to ingest: %v", lines)
	}
}

// Spec ingest-runs, "A failed item is skipped and flagged" (TEST-011,
// framework half; ADR-006, BR-004).
func TestRunSkipsAndFlagsFailedItem(t *testing.T) {
	e := setup(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b", "c"))
	e.run(t, f, e.opts())
	before := e.records(t)["b"]

	f.Fail("b", errors.New("feed file missing: 404"))
	e.logs.Reset()
	res := e.run(t, f, e.opts())
	if res != (ingest.Result{Succeeded: 2, Failed: 1}) {
		t.Errorf("result = %+v, want 2 succeeded, 1 failed", res)
	}

	recs := e.records(t)
	if b := recs["b"]; b.LastError != "feed file missing: 404" || !b.LastSuccessAt.Equal(before.LastSuccessAt) {
		t.Errorf("record b = %+v, want the error and the earlier success time", b)
	}
	if recs["a"].LastError != "" || recs["c"].LastError != "" {
		t.Errorf("a or c recorded an error: %+v", recs)
	}
	rows, err := ingesttest.Rows(context.Background(), e.pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	if rows["b"] != ingesttest.RowsPerLoad {
		t.Errorf("b rows = %d, want the %d it held before", rows["b"], ingesttest.RowsPerLoad)
	}
	if !slices.ContainsFunc(e.logLines(t), func(l map[string]any) bool {
		return l["level"] == "ERROR" && l["source"] == "fake" && l["item"] == "b" && l["error"] == "feed file missing: 404"
	}) {
		t.Errorf("no ERROR line naming source, item and error: %v", e.logLines(t))
	}
}

// Spec ingest-runs, "Recorded errors carry no secrets".
func TestRunRedactsSecrets(t *testing.T) {
	e := setup(t)
	cfg, err := pgconn.ParseConfig(e.pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Password == "" {
		t.Fatal("the test needs an ingest DSN with a password")
	}
	o := e.opts()
	o.HTTPProxy = "http://user:secret@proxy.internal:3128"

	f := ingesttest.New("fake", ingesttest.Feeds("a"))
	f.Fail("a", errors.New("dial "+e.pg.IngestDSN+" via http://user:secret@proxy.internal:3128 (password "+cfg.Password+")"))
	e.run(t, f, o)

	stored := e.records(t)["a"].LastError
	for _, secret := range []string{"secret", cfg.Password} {
		if strings.Contains(stored, secret) {
			t.Errorf("stored error contains a secret: %q", stored)
		}
		if strings.Contains(e.logs.String(), secret) {
			t.Errorf("logs contain a secret: %s", e.logs.String())
		}
	}
	if !strings.Contains(stored, "proxy.internal") {
		t.Errorf("redaction removed more than the secrets: %q", stored)
	}
}

// Status times come from Options.Now when set.
func TestRunUsesClock(t *testing.T) {
	e := setup(t)
	at := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	o := e.opts()
	o.Now = func() time.Time { return at }
	e.run(t, ingesttest.New("fake", ingesttest.Feeds("a")), o)
	if r := e.records(t)["a"]; !r.LastSuccessAt.Equal(at) {
		t.Errorf("last success = %v, want %v", r.LastSuccessAt, at)
	}
}

// versionedFake reports the data revision each successful load loaded, as
// msrc does (add-msrc-module design D7).
type versionedFake struct {
	*ingesttest.Fake
	rev    string
	loaded map[string]string
}

func newVersionedFake(feeds ...string) *versionedFake {
	return &versionedFake{Fake: ingesttest.New("fake", ingesttest.Feeds(feeds...)), loaded: map[string]string{}}
}

func (v *versionedFake) Load(ctx context.Context, dsn string, it ingest.Item) error {
	if err := v.Fake.Load(ctx, dsn, it); err != nil {
		return err
	}
	v.loaded[it.String()] = v.rev
	return nil
}

func (v *versionedFake) LoadedVersion(it ingest.Item) string { return v.loaded[it.String()] }

// Spec source-status, "Data revision" and "Revision on failure".
func TestRunRecordsLoadedVersion(t *testing.T) {
	e := setup(t)
	f := newVersionedFake("a")
	var _ ingest.LoadedVersioner = f

	f.Fail("a", errors.New("ref not found"))
	e.run(t, f, e.opts())
	if r := e.records(t)["a"]; r.UpstreamVersion != "" {
		t.Errorf("first-ever failure: version = %q, want none (not the library version)", r.UpstreamVersion)
	}

	f.Fail("a", nil)
	f.rev = "sha-a"
	e.run(t, f, e.opts())
	if r := e.records(t)["a"]; r.UpstreamVersion != "sha-a" || r.LastError != "" {
		t.Errorf("after success: record = %+v, want version sha-a", r)
	}

	f.rev = "sha-b"
	f.Fail("a", errors.New("download failed"))
	e.run(t, f, e.opts())
	if r := e.records(t)["a"]; r.UpstreamVersion != "sha-a" || r.LastError != "download failed" {
		t.Errorf("after failure: record = %+v, want version sha-a kept", r)
	}

	// A success that reports no revision records the library version.
	f.Fail("a", nil)
	f.rev = ""
	e.run(t, f, e.opts())
	if r := e.records(t)["a"]; r.UpstreamVersion != "fake-v1" {
		t.Errorf("success without a revision: version = %q, want fake-v1", r.UpstreamVersion)
	}
}

// Spec source-status, "Ingest records each item's outcome": scenarios
// "Library version", "Library version on failure" and "First load fails"
// (harden-ingest-runs design D8, owner decision O2). A source without the
// hook records its library version on success; a later failure by a binary
// with another version keeps the version of the data served; an item that
// never loaded has none.
func TestRunFailureKeepsLibraryVersion(t *testing.T) {
	e := setup(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b"))
	if _, ok := any(f).(ingest.LoadedVersioner); ok {
		t.Fatal("ingesttest.Fake should not implement LoadedVersioner")
	}
	f.Fail("b", errors.New("first load fails"))
	e.run(t, f, e.opts())
	recs := e.records(t)
	if r := recs["a"]; r.UpstreamVersion != "fake-v1" {
		t.Errorf("success: version = %q, want fake-v1", r.UpstreamVersion)
	}
	if r := recs["b"]; r.UpstreamVersion != "" || r.LastError != "first load fails" {
		t.Errorf("first-ever failure: record = %+v, want no version", r)
	}

	f.SetUpstreamVersion("fake-v2")
	f.Fail("a", errors.New("boom"))
	e.run(t, f, e.opts())
	if r := e.records(t)["a"]; r.UpstreamVersion != "fake-v1" || r.LastError != "boom" {
		t.Errorf("failure by fake-v2: record = %+v, want version fake-v1 kept", r)
	}
}

// A source with a single unnamed item, such as msrc, has its item labelled
// with the source name in log lines, never "" (add-msrc-module verify).
func TestRunLabelsUnnamedItem(t *testing.T) {
	e := setup(t)
	f := ingesttest.New("solo", []ingest.Item{{Enabled: true, Switch: "sources.solo.enabled"}})
	e.run(t, f, e.opts())
	f.Fail("", errors.New("boom"))
	e.run(t, f, e.opts())
	var msgs []string
	for _, l := range e.logLines(t) {
		if l["source"] != "solo" || l["item"] == nil {
			continue
		}
		if l["item"] != "solo" {
			t.Errorf("%q logged item %q, want solo", l["msg"], l["item"])
		}
		msgs = append(msgs, l["msg"].(string))
	}
	for _, want := range []string{"loading item", "item loaded", "item failed; skipped and flagged unavailable"} {
		if !slices.Contains(msgs, want) {
			t.Errorf("no %q line naming the item; got %v", want, msgs)
		}
	}
}

// Spec ingest-runs, "A panic while loading is an item failure": scenario
// "An item panics" (CR-004; TEST-011). The panic is recorded as b's
// failure, its rows are kept, the log line carries the stack, and the run
// goes on with c.
func TestRunRecoversPanic(t *testing.T) {
	e := setup(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b", "c"))
	e.run(t, f, e.opts())

	f.Panic("b", "index out of range")
	e.logs.Reset()
	res := e.run(t, f, e.opts())
	if res != (ingest.Result{Succeeded: 2, Failed: 1}) {
		t.Errorf("result = %+v, want 2 succeeded, 1 failed", res)
	}
	recs := e.records(t)
	if b := recs["b"]; !strings.Contains(b.LastError, "load panicked") || !strings.Contains(b.LastError, "index out of range") {
		t.Errorf("record b = %+v, want an error saying the load panicked", b)
	}
	if recs["a"].LastError != "" || recs["c"].LastError != "" {
		t.Errorf("a or c recorded an error: %+v", recs)
	}
	rows, err := ingesttest.Rows(context.Background(), e.pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	if rows["b"] != ingesttest.RowsPerLoad {
		t.Errorf("b rows = %d, want the %d it held before", rows["b"], ingesttest.RowsPerLoad)
	}
	if !slices.ContainsFunc(e.logLines(t), func(l map[string]any) bool {
		stack, _ := l["stack"].(string)
		return l["level"] == "ERROR" && l["source"] == "fake" && l["item"] == "b" &&
			strings.Contains(l["error"].(string), "load panicked") && strings.Contains(stack, "ingesttest")
	}) {
		t.Errorf("no ERROR line naming b, the panic and its stack: %v", e.logLines(t))
	}
}

// execAs runs one statement through dsn, for test hooks.
func execAs(ctx context.Context, dsn, sql string) error {
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(ctx) }()
	_, err = conn.Exec(ctx, sql)
	return err
}

// Spec ingest-runs, "An unrecorded outcome fails the item": scenario "An
// outcome cannot be recorded" (CR-005; design D4). b loads, but a check
// constraint added by its hook refuses b's status row. The connection is
// still usable, so b counts as failed and c still loads and is recorded.
func TestRunUnrecordedOutcomeContinues(t *testing.T) {
	e := setup(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b", "c"))
	f.AfterLoad("b", func(ctx context.Context, sourceDSN string) error {
		return execAs(ctx, sourceDSN, `ALTER TABLE `+db.StatusTable+` ADD CONSTRAINT refuse_b CHECK (feed <> 'b')`)
	})
	items, err := ingest.Select(f, ingest.Selection{})
	if err != nil {
		t.Fatal(err)
	}
	res, err := ingest.Run(context.Background(), f, items, e.opts())
	if err != nil || res != (ingest.Result{Succeeded: 2, Failed: 1}) {
		t.Fatalf("Run = %+v, %v; want 2 succeeded, 1 failed and no error", res, err)
	}
	if got := f.Loaded(); !slices.Equal(got, []string{"a", "b", "c"}) {
		t.Errorf("loaded %v, want [a b c]", got)
	}
	recs := e.records(t)
	if _, ok := recs["b"]; ok {
		t.Errorf("b has a record: %+v", recs["b"])
	}
	if c := recs["c"]; c.LastSuccessAt.IsZero() {
		t.Errorf("record c = %+v, want a success", c)
	}
	if !slices.ContainsFunc(e.logLines(t), func(l map[string]any) bool {
		msg, _ := l["error"].(string)
		return l["level"] == "ERROR" && l["source"] == "fake" && l["item"] == "b" && strings.Contains(msg, "refuse_b")
	}) {
		t.Errorf("no ERROR line naming b and the write error: %v", e.logLines(t))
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

// Spec ingest-runs, "A lost hold stops the source": scenario "Hold lost"
// (CR-005, CR-027; design D4, D5). The session holding the lock ends while
// a loads, so a's outcome cannot be written, b is never loaded, and the
// source counts as stopped.
func TestRunStopsWhenSessionLost(t *testing.T) {
	e := setup(t)
	f := ingesttest.New("fake", ingesttest.Feeds("a", "b"))
	f.AfterLoad("a", func(ctx context.Context, sourceDSN string) error {
		return terminateLockHolder(ctx, sourceDSN, "fake")
	})
	items, err := ingest.Select(f, ingest.Selection{})
	if err != nil {
		t.Fatal(err)
	}
	res, err := ingest.Run(context.Background(), f, items, e.opts())
	if err == nil || !strings.Contains(err.Error(), "stopped") {
		t.Errorf("Run error = %v, want one saying the run stopped", err)
	}
	if res != (ingest.Result{Failed: 1, Stopped: 1}) {
		t.Errorf("result = %+v, want a failed and the source stopped", res)
	}
	if got := f.Loaded(); !slices.Equal(got, []string{"a"}) {
		t.Errorf("loaded %v, want only a", got)
	}
}

// Spec source-status, "Recorded errors name no database location":
// scenario "Connection string in a failure" (CR-023; design D6, owner
// decision O1). The stored error loses the host, port, database and role
// of the ingest connection; the ERROR log line keeps the host.
func TestRunRecordsNoLocation(t *testing.T) {
	e := setup(t)
	cfg, err := pgconn.ParseConfig(e.pg.IngestDSN)
	if err != nil {
		t.Fatal(err)
	}
	src, err := db.SourceDSN(e.pg.IngestDSN, ingesttest.Schema)
	if err != nil {
		t.Fatal(err)
	}
	f := ingesttest.New("fake", ingesttest.Feeds("a"))
	f.Fail("a", fmt.Errorf("Failed to open DB. dbtype: postgres, dbpath: %s, err: migration failed", src)) //nolint:staticcheck // upstream's capitalised text, copied
	e.run(t, f, e.opts())

	stored := e.records(t)["a"].LastError
	port := fmt.Sprint(cfg.Port)
	for _, gone := range []string{cfg.Host, ":" + port, cfg.User, "/" + cfg.Database} {
		if strings.Contains(stored, gone) {
			t.Errorf("stored error %q names %q", stored, gone)
		}
	}
	if !strings.Contains(stored, "migration failed") {
		t.Errorf("stored error %q lost the cause", stored)
	}
	if !slices.ContainsFunc(e.logLines(t), func(l map[string]any) bool {
		msg, _ := l["error"].(string)
		return l["level"] == "ERROR" && l["item"] == "a" && strings.Contains(msg, cfg.Host)
	}) {
		t.Errorf("the ERROR log line lost the host %q: %v", cfg.Host, e.logLines(t))
	}
}
