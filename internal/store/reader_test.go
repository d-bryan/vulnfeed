package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// publishValue publishes a generation whose table t holds the single value v
// (the generation's own name when v is empty) at the given schema version,
// and returns the generation name.
func publishValue(t *testing.T, root, v string, schema int) string {
	t.Helper()
	ctx := context.Background()
	b, err := NewBuild(ctx, root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	if v == "" {
		v = b.Generation
	}
	if _, err := b.DB.ExecContext(ctx, "CREATE TABLE t (v TEXT) STRICT"); err != nil {
		t.Fatal(err)
	}
	if _, err := b.DB.ExecContext(ctx, "INSERT INTO t (v) VALUES (?)", v); err != nil {
		t.Fatal(err)
	}
	m := testMeta()
	m.SchemaVersion = schema
	if err := b.Publish(ctx, m); err != nil {
		t.Fatal(err)
	}
	return b.Generation
}

// dbReader returns a Reader whose Q is the read-only database itself.
func dbReader(root string, schema int) *Reader[*sql.DB] {
	return NewReader(root, "msrc", "msrc", schema,
		func(_ context.Context, db *sql.DB) (*sql.DB, error) { return db, nil })
}

func readV(t *testing.T, h *Handle[*sql.DB]) string {
	t.Helper()
	var v string
	if err := h.Q.QueryRow("SELECT v FROM t").Scan(&v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestAcquireBeforePublish(t *testing.T) {
	r := dbReader(t.TempDir(), 1)
	t.Cleanup(func() { _ = r.Close() })
	if _, err := r.Acquire(context.Background()); !errors.Is(err, ErrNotPublished) {
		t.Fatalf("Acquire error = %v, want ErrNotPublished", err)
	}
	if err := r.Check(context.Background()); err != nil {
		t.Fatalf("Check = %v, want nil", err)
	}
}

func TestAcquireFollowsCurrent(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })

	publishValue(t, root, "a", 1)
	h1, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer h1.Release()
	publishValue(t, root, "b", 1)
	h2, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer h2.Release()

	if got := readV(t, h1); got != "a" {
		t.Errorf("first handle reads %q, want a", got)
	}
	if got := readV(t, h2); got != "b" {
		t.Errorf("second handle reads %q, want b", got)
	}
	if h1.Meta.Generation == h2.Meta.Generation {
		t.Errorf("both handles name generation %s", h1.Meta.Generation)
	}
}

// Phase 3 final review, finding 1 (e): two publishes in one second whose
// names sort the wrong way round. Handle.Installed follows the order the
// Reader installed them in, which is CURRENT's order, not the names'; a
// handle on the open generation repeats its number.
func TestHandleInstalledFollowsInstallOrder(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	oldNow, oldRand := generationNow, generationRand
	t.Cleanup(func() { generationNow, generationRand = oldNow, oldRand })
	second := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	generationNow = func() time.Time { return second }
	generationRand = bytes.NewReader([]byte{0xff, 0xff, 0xff, 0xff, 0, 0, 0, 0})

	first := publishValue(t, root, "a", 1)
	h1, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer h1.Release()
	again, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	again.Release()
	next := publishValue(t, root, "b", 1)
	if next >= first {
		t.Fatalf("setup: generation names %s then %s do not sort backwards", first, next)
	}
	h2, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer h2.Release()

	if h1.Installed == 0 || again.Installed != h1.Installed {
		t.Errorf("Installed = %d, then %d on the same generation; want one non-zero number", h1.Installed, again.Installed)
	}
	if h2.Installed <= h1.Installed {
		t.Errorf("Installed of %s (published second) = %d, of %s = %d; want the later install higher",
			next, h2.Installed, first, h1.Installed)
	}
}

func TestAcquireReusesOpenGeneration(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	var prepares atomic.Int32
	r := NewReader(root, "msrc", "msrc", 1, func(_ context.Context, db *sql.DB) (*sql.DB, error) {
		prepares.Add(1)
		return db, nil
	})
	t.Cleanup(func() { _ = r.Close() })
	publishValue(t, root, "a", 1)
	for range 3 {
		h, err := r.Acquire(ctx)
		if err != nil {
			t.Fatal(err)
		}
		h.Release()
	}
	if n := prepares.Load(); n != 1 {
		t.Errorf("prepare ran %d times for one generation, want 1", n)
	}
}

func TestReleaseClosesReplaced(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })

	publishValue(t, root, "a", 1)
	h1, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	old := h1.Q
	publishValue(t, root, "b", 1)
	h2, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer h2.Release()

	// h1 still holds the replaced generation, so it must stay open.
	if err := old.Ping(); err != nil {
		t.Fatalf("replaced generation closed while a handle holds it: %v", err)
	}
	h1.Release()
	if err := old.Ping(); err == nil {
		t.Error("replaced generation still open after its last Release")
	}
	h1.Release() // a second Release must not drop another reference
	if err := h2.Q.Ping(); err != nil {
		t.Errorf("current generation closed by a repeated Release: %v", err)
	}
}

func TestCloseClosesGenerationAfterLastRelease(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	publishValue(t, root, "a", 1)
	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	db := h.Q
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("Close shut a generation that a handle still holds: %v", err)
	}
	h.Release()
	if err := db.Ping(); err == nil {
		t.Error("generation still open after Close and the last Release")
	}
	if _, err := r.Acquire(ctx); err == nil {
		t.Error("Acquire succeeded on a closed Reader")
	}
}

func TestAcquireSchemaMismatch(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	publishValue(t, root, "a", 1)
	r := dbReader(root, 2)
	t.Cleanup(func() { _ = r.Close() })

	check := func(err error) {
		t.Helper()
		var se *SchemaError
		if !errors.As(err, &se) {
			t.Fatalf("error = %v, want *SchemaError", err)
		}
		if se.Have != 1 || se.Want != 2 || se.Item != "msrc" {
			t.Errorf("SchemaError = %+v, want item msrc have 1 want 2", *se)
		}
		const want = "msrc: data schema version 1, this vulnfeed reads 2: run vulnfeed ingest"
		if err.Error() != want {
			t.Errorf("message = %q, want %q", err.Error(), want)
		}
	}
	_, err := r.Acquire(ctx)
	check(err)
	check(r.Check(ctx))
}

func TestAcquireMissingGeneration(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	publishValue(t, root, "a", 1)
	// A hand-deleted generation: CURRENT names a file that is not there.
	cur := filepath.Join(ItemDir(root, "msrc", "msrc"), "CURRENT")
	if err := os.WriteFile(cur, []byte("20000101T000000Z-00000000.sqlite\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })

	_, err := r.Acquire(ctx)
	if err == nil || errors.Is(err, ErrNotPublished) {
		t.Fatalf("Acquire error = %v, want a non-ErrNotPublished error", err)
	}
	if err := r.Check(ctx); err == nil {
		t.Error("Check = nil for a missing generation")
	}

	publishValue(t, root, "b", 1)
	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire after a new publish: %v", err)
	}
	defer h.Release()
	if got := readV(t, h); got != "b" {
		t.Errorf("reads %q, want b", got)
	}
}

func TestHandleSurvivesGC(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })

	g1 := publishValue(t, root, "one", 1)
	h1, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	publishValue(t, root, "two", 1)
	publishValue(t, root, "three", 1)
	if _, err := os.Stat(filepath.Join(ItemDir(root, "msrc", "msrc"), g1)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("generation %s survived garbage collection: %v", g1, err)
	}

	// All four read connections must work although the file is unlinked, so
	// none may be opened lazily.
	const conns = 4
	var wg sync.WaitGroup
	ready := make(chan struct{})
	var holding sync.WaitGroup
	holding.Add(conns)
	errs := make(chan error, conns)
	got := make(chan string, conns)
	for range conns {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c, err := h1.Q.Conn(ctx)
			holding.Done()
			if err != nil {
				errs <- err
				return
			}
			defer func() { _ = c.Close() }()
			<-ready
			var v string
			if err := c.QueryRowContext(ctx, "SELECT v FROM t").Scan(&v); err != nil {
				errs <- err
				return
			}
			got <- v
		}()
	}
	holding.Wait()
	close(ready)
	wg.Wait()
	close(errs)
	close(got)
	for err := range errs {
		t.Errorf("read through a garbage-collected generation: %v", err)
	}
	for v := range got {
		if v != "one" {
			t.Errorf("read %q, want one", v)
		}
	}
	h1.Release()
}

func TestReadsDuringRepublish(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	publishValue(t, root, "", 1)

	done := make(chan struct{})
	var reads, failures atomic.Int64
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				default:
				}
				h, err := r.Acquire(ctx)
				if err != nil {
					failures.Add(1)
					t.Errorf("Acquire: %v", err)
					return
				}
				var v string
				err = h.Q.QueryRow("SELECT v FROM t").Scan(&v)
				// Each generation stores its own name, so a mixed read shows.
				if err != nil || v != h.Meta.Generation {
					failures.Add(1)
					t.Errorf("read %q, %v; handle generation %s", v, err, h.Meta.Generation)
				}
				h.Release()
				reads.Add(1)
			}
		}()
	}

	start := time.Now()
	for range 20 {
		publishValue(t, root, "", 1)
		time.Sleep(100 * time.Millisecond)
	}
	if d := time.Since(start); d < 2*time.Second {
		time.Sleep(2*time.Second - d)
	}
	close(done)
	wg.Wait()
	if failures.Load() != 0 {
		t.Fatalf("%d failed or mismatched reads out of %d", failures.Load(), reads.Load())
	}
	if reads.Load() == 0 {
		t.Fatal("no reads ran")
	}
}

// setHook installs testHook for one test.
func setHook(t *testing.T, f func(point string)) {
	t.Helper()
	testHook = f
	t.Cleanup(func() { testHook = nil })
}

// onceAt returns a hook that runs f the first time point is reached. It is not
// a sync.Once because f may re-enter the hook through a nested Acquire.
func onceAt(point string, f func()) func(string) {
	var fired atomic.Bool
	return func(p string) {
		if p == point && fired.CompareAndSwap(false, true) {
			f()
		}
	}
}

// capturingReader returns a Reader whose prepare also records every database
// it was given, in order, and runs onPrepare (which may be nil) with the
// 1-based call number.
func capturingReader(root string, onPrepare func(call int)) (*Reader[*sql.DB], func() []*sql.DB) {
	var (
		mu  sync.Mutex
		dbs []*sql.DB
	)
	r := NewReader(root, "msrc", "msrc", 1, func(_ context.Context, db *sql.DB) (*sql.DB, error) {
		mu.Lock()
		dbs = append(dbs, db)
		call := len(dbs)
		mu.Unlock()
		if onPrepare != nil {
			onPrepare(call)
		}
		return db, nil
	})
	return r, func() []*sql.DB {
		mu.Lock()
		defer mu.Unlock()
		return append([]*sql.DB(nil), dbs...)
	}
}

func TestAcquireSupersededWhileOpening(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	publishValue(t, root, "one", 1)
	// A newer generation is published while the first is being prepared, so
	// CURRENT has moved by the time the first would be installed.
	r, opened := capturingReader(root, func(call int) {
		if call == 1 {
			publishValue(t, root, "two", 1)
		}
	})
	t.Cleanup(func() { _ = r.Close() })

	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer h.Release()
	if got := readV(t, h); got != "two" {
		t.Errorf("reads %q, want two", got)
	}
	dbs := opened()
	if len(dbs) != 2 {
		t.Fatalf("prepare ran %d times, want 2", len(dbs))
	}
	if err := dbs[0].Ping(); err == nil {
		t.Error("superseded generation's database was left open")
	}
}

func TestAcquireRetriesToNewerGeneration(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	publishValue(t, root, "one", 1)
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	// Two publishes after CURRENT was read garbage-collect the generation it
	// named.
	setHook(t, onceAt("current-read", func() {
		publishValue(t, root, "two", 1)
		publishValue(t, root, "three", 1)
	}))

	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	defer h.Release()
	if got := readV(t, h); got != "three" {
		t.Errorf("reads %q, want three", got)
	}
}

func TestAcquireRetriesWhenUnlinkedWhileOpening(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	g1 := publishValue(t, root, "one", 1)
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	// The file is found, then removed and replaced by a newer generation
	// before it can be opened: the driver reports only a generic open error.
	setHook(t, onceAt("stat", func() {
		if err := os.Remove(filepath.Join(ItemDir(root, "msrc", "msrc"), g1)); err != nil {
			t.Error(err)
		}
		publishValue(t, root, "two", 1)
	}))

	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	defer h.Release()
	if got := readV(t, h); got != "two" {
		t.Errorf("reads %q, want two", got)
	}
}

func TestAcquireReplacedBeforeReferenced(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	publishValue(t, root, "one", 1)
	r, opened := capturingReader(root, nil)
	t.Cleanup(func() { _ = r.Close() })
	// Another request replaces the generation just opened, and releases it, in
	// the gap before this caller takes its reference.
	setHook(t, onceAt("joined", func() {
		publishValue(t, root, "two", 1)
		h, err := r.Acquire(t.Context())
		if err != nil {
			t.Error(err)
			return
		}
		h.Release()
	}))

	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire: %v", err)
	}
	defer h.Release()
	if got := readV(t, h); got != "two" {
		t.Errorf("reads %q, want two", got)
	}
	dbs := opened()
	if len(dbs) < 2 {
		t.Fatalf("prepare ran %d times, want at least 2", len(dbs))
	}
	if err := dbs[0].Ping(); err == nil {
		t.Error("replaced generation's database was left open")
	}
}

// countingHook counts how many times each hook point is reached, and runs
// next (which may be nil) after counting. It returns the counter.
func countingHook(t *testing.T, next func(point string, n int)) func(point string) int {
	t.Helper()
	var mu sync.Mutex
	counts := map[string]int{}
	setHook(t, func(p string) {
		mu.Lock()
		counts[p]++
		n := counts[p]
		mu.Unlock()
		if next != nil {
			next(p, n)
		}
	})
	return func(p string) int {
		mu.Lock()
		defer mu.Unlock()
		return counts[p]
	}
}

func isSchemaError(err error) bool {
	var se *SchemaError
	return errors.As(err, &se)
}

func TestReaderReleasesOrphanOnUnpublish(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	publishValue(t, root, "a", 1)
	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	g1 := h.Q
	h.Release()

	if err := os.Remove(filepath.Join(ItemDir(root, "msrc", "msrc"), "CURRENT")); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Acquire(ctx); !errors.Is(err, ErrNotPublished) {
		t.Fatalf("Acquire error = %v, want ErrNotPublished", err)
	}
	if err := g1.Ping(); err == nil {
		t.Error("generation still open after CURRENT was removed")
	}
}

func TestReaderReleasesOrphanOnFailedOpen(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	publishValue(t, root, "a", 1)
	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	g1 := h.Q
	h.Release()

	publishValue(t, root, "b", 2)
	if _, err := r.Acquire(ctx); !isSchemaError(err) {
		t.Fatalf("Acquire error = %v, want *SchemaError", err)
	}
	if err := g1.Ping(); err == nil {
		t.Error("orphaned generation still open after a failed open of its successor")
	}
}

func TestReaderOrphanWaitsForLastHandle(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	publishValue(t, root, "a", 1)
	h1, err := r.Acquire(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer h1.Release()

	publishValue(t, root, "b", 2)
	if _, err := r.Acquire(ctx); !isSchemaError(err) {
		t.Fatalf("Acquire error = %v, want *SchemaError", err)
	}
	if got := readV(t, h1); got != "a" {
		t.Errorf("held handle reads %q, want a", got)
	}
	h1.Release()
	if err := h1.Q.Ping(); err == nil {
		t.Error("orphaned generation still open after its last Release")
	}
}

func TestReaderCachesFailedOpen(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	publishValue(t, root, "b", 2)
	count := countingHook(t, nil)

	for i := range 10 {
		if _, err := r.Acquire(ctx); !isSchemaError(err) {
			t.Fatalf("Acquire %d error = %v, want *SchemaError", i, err)
		}
	}
	if n := count("open"); n != 1 {
		t.Errorf("generation opened %d times, want 1", n)
	}
}

func TestReaderRetriesAfterCurrentChanges(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	publishValue(t, root, "b", 2)
	count := countingHook(t, nil)
	for range 3 {
		if _, err := r.Acquire(ctx); !isSchemaError(err) {
			t.Fatalf("Acquire error = %v, want *SchemaError", err)
		}
	}

	publishValue(t, root, "c", 1)
	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire after a new publish: %v", err)
	}
	defer h.Release()
	if got := readV(t, h); got != "c" {
		t.Errorf("reads %q, want c", got)
	}
	if n := count("open"); n != 2 {
		t.Errorf("generation opened %d times, want 2", n)
	}
}

func TestReaderCachesFailedPrepare(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	errPrepare := errors.New("prepare broke")
	r := NewReader(root, "msrc", "msrc", 1, func(context.Context, *sql.DB) (*sql.DB, error) {
		return nil, errPrepare
	})
	t.Cleanup(func() { _ = r.Close() })
	publishValue(t, root, "a", 1)
	count := countingHook(t, nil)

	for i := range 2 {
		if _, err := r.Acquire(ctx); !errors.Is(err, errPrepare) {
			t.Fatalf("Acquire %d error = %v, want the prepare error", i, err)
		}
	}
	if n := count("open"); n != 1 {
		t.Errorf("generation opened %d times, want 1", n)
	}
}

func TestReaderDoesNotCacheFailureOfInstalledGeneration(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	errPrepare := errors.New("prepare broke")
	// The first open of the generation fails and the second succeeds, as when
	// prepare fails on a condition that has passed by the next attempt.
	var calls atomic.Int32
	r := NewReader(root, "msrc", "msrc", 1, func(_ context.Context, db *sql.DB) (*sql.DB, error) {
		if calls.Add(1) == 1 {
			return nil, errPrepare
		}
		return db, nil
	})
	t.Cleanup(func() { _ = r.Close() })
	publishValue(t, root, "a", 1)
	// Between the failed open and the moment Acquire records it, another
	// request opens the same generation and installs it.
	inner := onceAt("open-failed", func() {
		h, err := r.Acquire(ctx)
		if err != nil {
			t.Error(err)
			return
		}
		h.Release()
	})
	count := countingHook(t, func(p string, _ int) { inner(p) })

	if _, err := r.Acquire(ctx); !errors.Is(err, errPrepare) {
		t.Fatalf("first Acquire error = %v, want the prepare error", err)
	}
	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatalf("Acquire of the installed generation: %v", err)
	}
	defer h.Release()
	if got := readV(t, h); got != "a" {
		t.Errorf("reads %q, want a", got)
	}
	if n := count("open"); n != 2 {
		t.Errorf("generation opened %d times, want 2", n)
	}
}

func TestReaderDoesNotCacheTransientOpen(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads a mode 0 file, so the open would not fail")
	}
	root := t.TempDir()
	ctx := context.Background()
	r := dbReader(root, 1)
	t.Cleanup(func() { _ = r.Close() })
	g := publishValue(t, root, "a", 1)
	path := filepath.Join(ItemDir(root, "msrc", "msrc"), g)
	// The first open finds the file, which is then made unreadable so that the
	// pre-connect fails with an error that is not about the generation itself.
	// The second open restores it.
	count := countingHook(t, func(p string, n int) {
		if p != "stat" {
			return
		}
		mode := os.FileMode(0o644)
		if n == 1 {
			mode = 0
		}
		if err := os.Chmod(path, mode); err != nil {
			t.Error(err)
		}
	})

	if _, err := r.Acquire(ctx); err == nil {
		t.Fatal("first Acquire succeeded on an unreadable file")
	}
	h, err := r.Acquire(ctx)
	if err != nil {
		t.Fatalf("second Acquire: %v", err)
	}
	defer h.Release()
	if got := readV(t, h); got != "a" {
		t.Errorf("reads %q, want a", got)
	}
	if n := count("open"); n != 2 {
		t.Errorf("generation opened %d times, want 2", n)
	}
}
