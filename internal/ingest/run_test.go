package ingest_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/ingest/ingesttest"
	"github.com/d-bryan/vulnfeed/internal/status"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// testIngestDSN is an ingest connection string for redaction: no test
// connects to it.
const (
	testDBPassword = "pw-s3cret"                                                                        //nolint:gosec // G101: a fake password the tests check never leaks
	testIngestDSN  = "postgres://vulnfeed_ingest:" + testDBPassword + "@db.internal:5432/vulnfeed_data" //nolint:gosec // G101: as above
	testCode       = "v9.9.9-test"
)

// env is a storage root, a clock and a log buffer.
type env struct {
	dir  string
	now  time.Time
	logs *bytes.Buffer
}

func newEnv(t *testing.T) *env {
	t.Helper()
	return &env{
		dir:  t.TempDir(),
		now:  time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		logs: &bytes.Buffer{},
	}
}

func (e *env) opts() ingest.Options {
	return ingest.Options{
		IngestDSN:   testIngestDSN,
		StorageDir:  e.dir,
		CodeVersion: testCode,
		Logger:      slog.New(slog.NewJSONHandler(e.logs, nil)),
		Now:         func() time.Time { return e.now },
	}
}

// run selects every enabled item of src and runs it; Run must not fail.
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

// records returns the status file records by feed.
func (e *env) records(t *testing.T) map[string]status.Record {
	t.Helper()
	recs, err := status.Files{Dir: filepath.Join(e.dir, "status")}.List()
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]status.Record{}
	for _, r := range recs {
		out[r.Feed] = r
	}
	return out
}

func (e *env) current(t *testing.T, item string) store.Meta {
	t.Helper()
	m, err := store.Current(context.Background(), e.dir, ingesttest.FileName, item)
	if err != nil {
		t.Fatalf("Current(%s): %v", item, err)
	}
	return m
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

// hasLog reports whether a log line at level has every attribute in want.
func (e *env) hasLog(t *testing.T, level string, want map[string]string) bool {
	t.Helper()
	return slices.ContainsFunc(e.logLines(t), func(l map[string]any) bool {
		if l["level"] != level {
			return false
		}
		for k, v := range want {
			if s, _ := l[k].(string); !strings.Contains(s, v) {
				return false
			}
		}
		return true
	})
}

// tempFiles lists every *.tmp file under dir.
func tempFiles(t *testing.T, dir string) []string {
	t.Helper()
	var out []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.HasSuffix(d.Name(), ".tmp") {
			out = append(out, p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// A FileSource item is built, published with the meta Run owns, and its
// success recorded in <storage.dir>/status/msrc.json.
func TestRunPublishesFileItem(t *testing.T) {
	e := newEnv(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("result = %+v, want 1 succeeded", res)
	}
	m := e.current(t, "a")
	if m.Module != "msrc" || m.Item != "a" || m.CodeVersion != testCode ||
		m.SchemaVersion != ingesttest.FileSchemaVersion || !m.LoadedAt.Equal(e.now) || m.Records != 1 {
		t.Errorf("published meta = %+v", m)
	}
	if _, err := os.Stat(filepath.Join(e.dir, "status", "msrc.json")); err != nil {
		t.Fatalf("status file: %v", err)
	}
	r := e.records(t)["a"]
	if r.Source != "msrc" || !r.LastSuccessAt.Equal(e.now) || r.LastError != "" || r.UpstreamVersion != "fake-v1" {
		t.Errorf("record a = %+v", r)
	}
	if tmp := tempFiles(t, e.dir); len(tmp) != 0 {
		t.Errorf("temporary files left: %v", tmp)
	}
}

// Spec ingest-runs, "A failed item is skipped and flagged" (TEST-011,
// framework half; ADR-006, BR-004): the failed item's published data stays,
// its record keeps the earlier success, and the other items load.
func TestRunFailedFileItemKeepsCurrent(t *testing.T) {
	e := newEnv(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b", "c"))
	e.run(t, f, e.opts())
	before := e.current(t, "b")
	firstSuccess := e.now

	e.now = e.now.Add(time.Hour)
	f.Fail("b", errors.New("feed file missing: 404"))
	e.logs.Reset()
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Succeeded: 2, Failed: 1}) {
		t.Errorf("result = %+v, want 2 succeeded, 1 failed", res)
	}
	if after := e.current(t, "b"); after.Generation != before.Generation {
		t.Errorf("b's CURRENT moved from %s to %s after a failed load", before.Generation, after.Generation)
	}
	recs := e.records(t)
	if b := recs["b"]; b.LastError != "feed file missing: 404" || !b.LastSuccessAt.Equal(firstSuccess) ||
		!b.LastAttemptAt.Equal(e.now) {
		t.Errorf("record b = %+v, want the error and the earlier success time", b)
	}
	if recs["a"].LastError != "" || recs["c"].LastError != "" {
		t.Errorf("a or c recorded an error: %+v", recs)
	}
	if !e.hasLog(t, "ERROR", map[string]string{"source": "msrc", "item": "b", "error": "feed file missing: 404"}) {
		t.Errorf("no ERROR line naming source, item and error: %v", e.logLines(t))
	}
	if tmp := tempFiles(t, e.dir); len(tmp) != 0 {
		t.Errorf("temporary files left: %v", tmp)
	}
}

// ErrUnchanged keeps the published generation, discards the build and
// records a success.
func TestRunUnchangedRecordsSuccess(t *testing.T) {
	e := newEnv(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	e.run(t, f, e.opts())
	before := e.current(t, "a")

	e.now = e.now.Add(time.Hour)
	f.Fail("a", ingest.ErrUnchanged)
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Succeeded: 1}) {
		t.Errorf("result = %+v, want 1 succeeded", res)
	}
	if after := e.current(t, "a"); after.Generation != before.Generation {
		t.Errorf("CURRENT moved from %s to %s on an unchanged load", before.Generation, after.Generation)
	}
	if r := e.records(t)["a"]; !r.LastSuccessAt.Equal(e.now) || r.LastError != "" || r.UpstreamVersion != "fake-v1" {
		t.Errorf("record a = %+v, want a success at %v", r, e.now)
	}
	if tmp := tempFiles(t, e.dir); len(tmp) != 0 {
		t.Errorf("temporary files left: %v", tmp)
	}
}

// Spec ingest-runs, "One run per source at a time": scenario "Second run of
// the same source" (TEST-016). While another holder has the source's lock,
// Run loads and records nothing; once it lets go, a run proceeds.
func TestRunBusy(t *testing.T) {
	e := newEnv(t)
	l, ok, err := store.TryLock(e.dir, ingesttest.FileName)
	if err != nil || !ok {
		t.Fatalf("TryLock = %v, %v", ok, err)
	}
	f := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Busy: 1}) {
		t.Errorf("result = %+v, want busy", res)
	}
	if len(f.Loaded()) != 0 {
		t.Errorf("busy run loaded %v", f.Loaded())
	}
	if _, err := os.Stat(filepath.Join(e.dir, "status")); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("busy run wrote status: stat = %v", err)
	}
	if !strings.Contains(e.logs.String(), "already being ingested") {
		t.Errorf("no log line saying the source is busy: %s", e.logs.String())
	}

	if err := l.Unlock(); err != nil {
		t.Fatal(err)
	}
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Succeeded: 1}) {
		t.Errorf("run after release = %+v, want 1 succeeded", res)
	}
}

const lockHelperDirEnv = "VULNFEED_TEST_LOCK_HELPER_DIR"

// TestLockHelper is not a test on its own: TestRunLockReleasedOnKill runs
// the test binary again with lockHelperDirEnv set, and this function then
// holds the msrc lock in that directory until the process is killed.
func TestLockHelper(t *testing.T) {
	dir := os.Getenv(lockHelperDirEnv)
	if dir == "" {
		t.Skip("helper process only")
	}
	if _, ok, err := store.TryLock(dir, ingesttest.FileName); err != nil || !ok {
		t.Fatalf("TryLock = %v, %v", ok, err)
	}
	_, _ = os.Stdout.WriteString("LOCKED\n")
	// Sleep rather than block forever, which the runtime may report as a
	// deadlock and so end the process before the kill.
	time.Sleep(10 * time.Minute)
}

// Spec ingest-runs: scenario "Hold released when a run is killed". The
// kernel drops a killed process's flock with its open files.
func TestRunLockReleasedOnKill(t *testing.T) {
	e := newEnv(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestLockHelper$", "-test.v") //nolint:gosec // re-runs this test binary as the lock holder
	cmd.Env = append(os.Environ(), lockHelperDirEnv+"="+e.dir)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	locked := make(chan bool, 1)
	go func() {
		sc := bufio.NewScanner(out)
		for sc.Scan() {
			if sc.Text() == "LOCKED" {
				locked <- true
				return
			}
		}
		locked <- false
	}()
	select {
	case ok := <-locked:
		if !ok {
			t.Fatal("helper exited without taking the lock")
		}
	case <-time.After(60 * time.Second):
		t.Fatal("helper never took the lock")
	}

	f := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Busy: 1}) {
		t.Fatalf("run while the helper holds the lock = %+v, want busy", res)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait() // killed: the exit status is the kill
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Succeeded: 1}) {
		t.Errorf("run after the holder was killed = %+v, want 1 succeeded", res)
	}
}

// Spec ingest-runs: scenario "Different sources run together".
func TestRunOtherSourceLocked(t *testing.T) {
	e := newEnv(t)
	l, ok, err := store.TryLock(e.dir, "cve")
	if err != nil || !ok {
		t.Fatalf("TryLock = %v, %v", ok, err)
	}
	defer func() { _ = l.Unlock() }() // the test ends here
	if res := e.run(t, ingesttest.NewFileFake(ingesttest.Feeds("a")), e.opts()); res != (ingest.Result{Succeeded: 1}) {
		t.Errorf("result = %+v, want 1 succeeded", res)
	}
}

// Spec ingest-runs, "A panic while loading is an item failure": scenario
// "An item panics" (CR-004; TEST-011). The panic is b's failure, its build
// is discarded, the log line carries the stack, and the run goes on with c.
func TestRunRecoversPanic(t *testing.T) {
	e := newEnv(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b", "c"))
	e.run(t, f, e.opts())
	before := e.current(t, "b")

	f.Panic("b", "index out of range")
	e.logs.Reset()
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Succeeded: 2, Failed: 1}) {
		t.Errorf("result = %+v, want 2 succeeded, 1 failed", res)
	}
	recs := e.records(t)
	if b := recs["b"]; !strings.HasPrefix(b.LastError, "load panicked: ") || !strings.Contains(b.LastError, "index out of range") {
		t.Errorf("record b = %+v, want an error saying the load panicked", b)
	}
	if recs["a"].LastError != "" || recs["c"].LastError != "" {
		t.Errorf("a or c recorded an error: %+v", recs)
	}
	if after := e.current(t, "b"); after.Generation != before.Generation {
		t.Errorf("b's CURRENT moved after a panic")
	}
	if tmp := tempFiles(t, e.dir); len(tmp) != 0 {
		t.Errorf("temporary files left: %v", tmp)
	}
	if !slices.ContainsFunc(e.logLines(t), func(l map[string]any) bool {
		stack, _ := l["stack"].(string)
		msg, _ := l["error"].(string)
		return l["level"] == "ERROR" && l["source"] == "msrc" && l["item"] == "b" &&
			strings.Contains(msg, "load panicked") && strings.Contains(stack, "ingesttest")
	}) {
		t.Errorf("no ERROR line naming b, the panic and its stack: %v", e.logLines(t))
	}
}

// Spec ingest-runs, "An unrecorded outcome fails the item" (CR-005): a
// status write that fails counts the item as failed, and the run goes on
// to every other item. A file lock cannot be lost, so nothing stops it.
func TestRunStatusWriteFailsContinues(t *testing.T) {
	e := newEnv(t)
	if err := os.WriteFile(filepath.Join(e.dir, "status"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b"))
	f.Fail("b", errors.New("feed missing"))
	items, err := ingest.Select(f, ingest.Selection{})
	if err != nil {
		t.Fatal(err)
	}
	res, err := ingest.Run(context.Background(), f, items, e.opts())
	if err != nil || res != (ingest.Result{Failed: 2}) {
		t.Fatalf("Run = %+v, %v; want 2 failed and no error", res, err)
	}
	if got := f.Loaded(); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("loaded %v, want [a b]", got)
	}
	for _, item := range []string{"a", "b"} {
		if !e.hasLog(t, "ERROR", map[string]string{"item": item, "msg": "could not be recorded", "error": "status"}) {
			t.Errorf("no ERROR line naming %s and the write error: %v", item, e.logLines(t))
		}
	}
}

// Spec ingest-runs, "Recorded errors carry no secrets".
func TestRunRedactsSecrets(t *testing.T) {
	e := newEnv(t)
	o := e.opts()
	o.HTTPProxy = "http://user:secret@proxy.internal:3128"
	f := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	f.Fail("a", errors.New("dial "+testIngestDSN+" via http://user:secret@proxy.internal:3128 (password "+testDBPassword+")"))
	e.run(t, f, o)

	stored := e.records(t)["a"].LastError
	raw, err := os.ReadFile(filepath.Join(e.dir, "status", "msrc.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{"secret", testDBPassword} {
		if strings.Contains(string(raw), secret) {
			t.Errorf("status file contains a secret: %s", raw)
		}
		if strings.Contains(e.logs.String(), secret) {
			t.Errorf("logs contain a secret: %s", e.logs.String())
		}
	}
	if !strings.Contains(stored, "proxy.internal") {
		t.Errorf("redaction removed more than the secrets: %q", stored)
	}
}

// Spec source-status, "Recorded errors name no database location":
// scenario "Connection string in a failure" (CR-023; design D6, owner
// decision O1). The stored error loses the host, port, database and role
// of the ingest connection; the ERROR log line keeps the host.
func TestRunRecordsNoLocation(t *testing.T) {
	e := newEnv(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	f.Fail("a", fmt.Errorf("Failed to open DB. dbtype: postgres, dbpath: %s?search_path=msrc, err: migration failed", testIngestDSN)) //nolint:staticcheck // upstream's capitalised text, copied
	e.run(t, f, e.opts())

	stored := e.records(t)["a"].LastError
	for _, gone := range []string{"db.internal", ":5432", "vulnfeed_ingest", "/vulnfeed_data"} {
		if strings.Contains(stored, gone) {
			t.Errorf("stored error %q names %q", stored, gone)
		}
	}
	if !strings.Contains(stored, "migration failed") {
		t.Errorf("stored error %q lost the cause", stored)
	}
	if !e.hasLog(t, "ERROR", map[string]string{"item": "a", "error": "db.internal"}) {
		t.Errorf("the ERROR log line lost the host: %v", e.logLines(t))
	}
}

// Review focus 1, a fresh deployment: a storage.dir that cannot be created
// or is not writable fails the run with an error naming it, before any item
// loads.
func TestRunStorageDirUnwritable(t *testing.T) {
	cases := map[string]func(t *testing.T) string{
		// Under a regular file, so it fails even for root.
		"under a file": func(t *testing.T) string {
			file := filepath.Join(t.TempDir(), "file")
			if err := os.WriteFile(file, nil, 0o600); err != nil {
				t.Fatal(err)
			}
			return filepath.Join(file, "data")
		},
		"read-only": func(t *testing.T) string {
			if os.Geteuid() == 0 {
				t.Skip("root ignores directory permissions")
			}
			dir := filepath.Join(t.TempDir(), "ro")
			if err := os.Mkdir(dir, 0o500); err != nil {
				t.Fatal(err)
			}
			return dir
		},
	}
	for name, dirFor := range cases {
		t.Run(name, func(t *testing.T) {
			e := newEnv(t)
			e.dir = dirFor(t)
			f := ingesttest.NewFileFake(ingesttest.Feeds("a"))
			res, err := ingest.Run(context.Background(), f, f.Items(), e.opts())
			if err == nil || !strings.Contains(err.Error(), e.dir) {
				t.Errorf("Run error = %v, want one naming %s", err, e.dir)
			}
			if res != (ingest.Result{Stopped: 1}) {
				t.Errorf("result = %+v, want the source stopped", res)
			}
			if len(f.Loaded()) != 0 {
				t.Errorf("loaded %v", f.Loaded())
			}
		})
	}
}

// Review focus 1, a fresh deployment: a missing storage.dir is created.
func TestRunCreatesStorageDir(t *testing.T) {
	e := newEnv(t)
	e.dir = filepath.Join(e.dir, "new", "data")
	f := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Succeeded: 1}) {
		t.Fatalf("result = %+v, want 1 succeeded", res)
	}
	e.current(t, "a")
}

// Spec ingest-runs, "A run loads a source item by item": every enabled item,
// in order, each outcome recorded; a disabled item is neither loaded nor
// recorded.
func TestRunLoadsEnabledItemsInOrder(t *testing.T) {
	e := newEnv(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b", "c"))
	f.Disable("c")
	if res := e.run(t, f, e.opts()); res != (ingest.Result{Succeeded: 2}) {
		t.Errorf("result = %+v, want 2 succeeded", res)
	}
	if got := f.Loaded(); !slices.Equal(got, []string{"a", "b"}) {
		t.Errorf("loaded %v, want [a b]", got)
	}
	recs := e.records(t)
	for _, feed := range []string{"a", "b"} {
		if r, ok := recs[feed]; !ok || r.LastSuccessAt.IsZero() || r.LastError != "" {
			t.Errorf("record %s = %+v", feed, r)
		}
	}
	if _, ok := recs["c"]; ok {
		t.Error("a status record was written for the disabled item c")
	}
}

// Spec ingest-runs, scenario "Nothing enabled": nothing loads, and
// storage.dir is not touched.
func TestRunNothingEnabled(t *testing.T) {
	e := newEnv(t)
	e.dir = filepath.Join(e.dir, "absent")
	f := ingesttest.NewFileFake(ingesttest.Feeds("a"))
	f.Disable("a")
	if res := e.run(t, f, e.opts()); res != (ingest.Result{}) {
		t.Errorf("result = %+v, want zero", res)
	}
	if !e.hasLog(t, "INFO", map[string]string{"msg": "nothing to ingest"}) {
		t.Errorf("no INFO line saying nothing to ingest: %v", e.logLines(t))
	}
	if _, err := os.Stat(e.dir); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("storage.dir was created for nothing: stat = %v", err)
	}
}

// versionedFileFake reports the data revision each successful load loaded,
// as msrc does (add-msrc-module design D7).
type versionedFileFake struct {
	*ingesttest.FileFake
	rev    string
	loaded map[string]string
}

func (v *versionedFileFake) LoadFile(ctx context.Context, b *store.Build, it ingest.Item) (store.Meta, error) {
	m, err := v.FileFake.LoadFile(ctx, b, it)
	if err == nil || errors.Is(err, ingest.ErrUnchanged) {
		v.loaded[it.String()] = v.rev
	}
	return m, err
}

func (v *versionedFileFake) LoadedVersion(it ingest.Item) string { return v.loaded[it.String()] }

// Spec source-status, "Data revision" and "Revision on failure"; an
// unchanged load records its revision as a load does.
func TestRunRecordsLoadedVersion(t *testing.T) {
	e := newEnv(t)
	f := &versionedFileFake{FileFake: ingesttest.NewFileFake(ingesttest.Feeds("a")), loaded: map[string]string{}}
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

	f.rev = "sha-c"
	f.Fail("a", ingest.ErrUnchanged)
	e.run(t, f, e.opts())
	if r := e.records(t)["a"]; r.UpstreamVersion != "sha-c" || r.LastError != "" {
		t.Errorf("after an unchanged load: record = %+v, want version sha-c", r)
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
// (harden-ingest-runs design D8, owner decision O2).
func TestRunFailureKeepsLibraryVersion(t *testing.T) {
	e := newEnv(t)
	f := ingesttest.NewFileFake(ingesttest.Feeds("a", "b"))
	if _, ok := any(f).(ingest.LoadedVersioner); ok {
		t.Fatal("ingesttest.FileFake should not implement LoadedVersioner")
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
	e := newEnv(t)
	f := ingesttest.NewFileFake([]ingest.Item{{Enabled: true, Switch: "sources.msrc.enabled"}})
	e.run(t, f, e.opts())
	f.Fail("", errors.New("boom"))
	e.run(t, f, e.opts())
	var msgs []string
	for _, l := range e.logLines(t) {
		if l["item"] == nil {
			continue
		}
		if l["item"] != "msrc" {
			t.Errorf("%q logged item %q, want msrc", l["msg"], l["item"])
		}
		msgs = append(msgs, l["msg"].(string))
	}
	for _, want := range []string{"loading item", "item loaded", "item failed; skipped and flagged unavailable"} {
		if !slices.Contains(msgs, want) {
			t.Errorf("no %q line naming the item; got %v", want, msgs)
		}
	}
	e.current(t, "msrc")
}

// dbStub is a DBSource whose loads connect nowhere: they only note the DSN
// they were given.
type dbStub struct {
	items []ingest.Item
	dsns  []string
	fail  error
}

func (d *dbStub) Name() string              { return "cve" }
func (d *dbStub) Schema() string            { return "cve" }
func (d *dbStub) Items() []ingest.Item      { return d.items }
func (d *dbStub) StaleAfter() time.Duration { return 0 }
func (d *dbStub) UpstreamVersion() string   { return "fake-v1" }
func (d *dbStub) ApplyUpstreamSettings()    {}
func (d *dbStub) Load(_ context.Context, dsn string, _ ingest.Item) error {
	d.dsns = append(d.dsns, dsn)
	return d.fail
}

// A DBSource item loads through the source's search_path DSN, and its
// outcome is recorded in the status files like any other: the lock and the
// status move to storage.dir for every source.
func TestRunDBSourceRecordsInFiles(t *testing.T) {
	e := newEnv(t)
	src := &dbStub{items: ingesttest.Feeds("nvd", "jvn")}
	if res := e.run(t, src, e.opts()); res != (ingest.Result{Succeeded: 2}) {
		t.Fatalf("result = %+v, want 2 succeeded", res)
	}
	if len(src.dsns) != 2 || !strings.Contains(src.dsns[0], "search_path=cve") {
		t.Errorf("Load DSNs = %q, want the cve search_path", src.dsns)
	}
	recs := e.records(t)
	if r := recs["nvd"]; r.Source != "cve" || !r.LastSuccessAt.Equal(e.now) || r.UpstreamVersion != "fake-v1" {
		t.Errorf("record nvd = %+v", r)
	}

	src.fail = errors.New("dbpath: " + testIngestDSN + ", err: boom")
	if res := e.run(t, src, e.opts()); res != (ingest.Result{Failed: 2}) {
		t.Fatalf("result = %+v, want 2 failed", res)
	}
	if r := e.records(t)["jvn"]; !strings.Contains(r.LastError, "boom") || strings.Contains(r.LastError, "db.internal") {
		t.Errorf("record jvn = %+v, want the redacted error", r)
	}
	if _, err := store.Current(context.Background(), e.dir, "cve", "nvd"); !errors.Is(err, store.ErrNotPublished) {
		t.Errorf("a DBSource item was published to storage.dir: Current error = %v, want ErrNotPublished", err)
	}
}
