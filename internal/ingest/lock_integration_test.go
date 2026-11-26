//go:build integration

package ingest_test

import (
	"bufio"
	"context"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/db/dbtest"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/ingest/ingesttest"
)

// holdRun starts a run of src in the background with item label held, and
// returns once that item's load has begun (so the lock is taken). The
// returned function releases the item and waits for the run to end.
func holdRun(t *testing.T, e *env, src *ingesttest.Fake, label string) func() ingest.Result {
	t.Helper()
	started, release := src.Hold(label)
	done := make(chan ingest.Result, 1)
	go func() {
		items, _ := ingest.Select(src, ingest.Selection{})
		res, err := ingest.Run(context.Background(), src, items, e.opts())
		if err != nil {
			t.Errorf("held run: %v", err)
		}
		done <- res
	}()
	select {
	case <-started:
	case <-time.After(30 * time.Second):
		t.Fatal("held run never started loading")
	}
	return func() ingest.Result { release(); return <-done }
}

// Spec ingest-runs, "One run per source at a time": scenario "Second run of
// the same source" (TEST-016).
func TestLockBusy(t *testing.T) {
	e := setup(t)
	first := ingesttest.New("s", ingesttest.Feeds("a"))
	finish := holdRun(t, e, first, "a")

	second := ingesttest.New("s", ingesttest.Feeds("a"))
	e.logs.Reset()
	res := e.run(t, second, e.opts())
	if res != (ingest.Result{Busy: 1}) {
		t.Errorf("second run = %+v, want busy", res)
	}
	if len(second.Loaded()) != 0 {
		t.Errorf("second run loaded %v", second.Loaded())
	}
	if len(e.records(t)) != 0 {
		t.Errorf("second run recorded %v", e.records(t))
	}
	if !strings.Contains(e.logs.String(), "already being ingested") {
		t.Errorf("no log line saying the source is busy: %s", e.logs.String())
	}

	if res := finish(); res != (ingest.Result{Succeeded: 1}) {
		t.Errorf("first run = %+v, want 1 succeeded", res)
	}
	// The hold ends with the run: a third run proceeds.
	if res := e.run(t, second, e.opts()); res != (ingest.Result{Succeeded: 1}) {
		t.Errorf("run after release = %+v, want 1 succeeded", res)
	}
}

// Spec ingest-runs: scenario "Different sources run together".
func TestLockDifferentSources(t *testing.T) {
	e := setup(t)
	finish := holdRun(t, e, ingesttest.New("s", ingesttest.Feeds("a")), "a")
	defer finish()
	if res := e.run(t, ingesttest.New("t", ingesttest.Feeds("a")), e.opts()); res != (ingest.Result{Succeeded: 1}) {
		t.Errorf("run of t = %+v, want 1 succeeded", res)
	}
}

const helperDSNEnv = "VULNFEED_TEST_LOCK_HELPER_DSN"

// TestLockHelper is not a test on its own: TestLockReleasedOnKill runs the
// test binary again with helperDSNEnv set, and this function then holds the
// lock of source "s" until the process is killed.
func TestLockHelper(t *testing.T) {
	dsn := os.Getenv(helperDSNEnv)
	if dsn == "" {
		t.Skip("helper process only")
	}
	f := ingesttest.New("s", ingesttest.Feeds("a"))
	started, _ := f.Hold("a")
	go func() {
		<-started
		_, _ = os.Stdout.WriteString("LOCKED\n")
	}()
	items, _ := ingest.Select(f, ingest.Selection{})
	_, _ = ingest.Run(context.Background(), f, items, ingest.Options{IngestDSN: dsn, Logger: discardLogger()})
}

// Spec ingest-runs: scenario "Hold released when a run is killed".
func TestLockReleasedOnKill(t *testing.T) {
	e := setup(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestLockHelper$", "-test.v") //nolint:gosec // re-runs this test binary as the lock holder
	cmd.Env = append(os.Environ(), helperDSNEnv+"="+e.pg.IngestDSN)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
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
		_ = cmd.Process.Kill()
		t.Fatal("helper never took the lock")
	}

	s := ingesttest.New("s", ingesttest.Feeds("a"))
	if res := e.run(t, s, e.opts()); res.Busy != 1 {
		t.Fatalf("run while the helper holds the lock = %+v, want busy", res)
	}
	if err := cmd.Process.Signal(syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()

	// PostgreSQL ends the session when the killed client's socket closes;
	// allow it a moment to notice.
	deadline := time.Now().Add(10 * time.Second)
	for {
		res := e.run(t, s, e.opts())
		if res.Succeeded == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("lock still held 10s after SIGKILL: %+v", res)
		}
		time.Sleep(200 * time.Millisecond)
	}
	if got := s.Loaded(); !slices.Contains(got, "a") {
		t.Errorf("loaded %v", got)
	}
}

// Spec ingest-runs, "The hold outlasts an idle session": scenario "Hold
// survives an idle-session timeout" (CR-027; design D5; TEST-016). The
// ingest role's sessions time out after 1 s idle, the held item takes 2 s,
// and the lock connection must survive it.
func TestLockSurvivesIdleSessionTimeout(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	admin, err := pgx.Connect(ctx, e.pg.SuperuserDSN)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close(ctx) }()
	if _, err := admin.Exec(ctx, `ALTER ROLE `+dbtest.IngestRole+` SET idle_session_timeout = '1s'`); err != nil {
		t.Fatal(err)
	}

	first := ingesttest.New("s", ingesttest.Feeds("a"))
	finish := holdRun(t, e, first, "a")
	time.Sleep(2 * time.Second)

	second := ingesttest.New("s", ingesttest.Feeds("a"))
	if res := e.run(t, second, e.opts()); res != (ingest.Result{Busy: 1}) {
		t.Errorf("second run = %+v, want busy: the first run's lock was lost to the idle timeout", res)
	}
	if res := finish(); res != (ingest.Result{Succeeded: 1}) {
		t.Errorf("first run = %+v, want 1 succeeded and recorded", res)
	}
	if r := e.records(t)["a"]; r.LastSuccessAt.IsZero() {
		t.Errorf("record a = %+v, want the first run's success", r)
	}
}
