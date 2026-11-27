package cache

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

var errTestUnavailable = errors.New("the TEST database is unavailable")

// stamps is a fake LastFetchedAt source.
type stamps struct {
	mu       sync.Mutex
	at       time.Time
	seq      int64
	migrated bool
	err      error
}

func (s *stamps) set(at time.Time) { s.setSeq(at, 0) }

// setSeq sets the stamp's At and Seq together.
func (s *stamps) setSeq(at time.Time, seq int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.at, s.seq, s.migrated, s.err = at, seq, true, nil
}

func (s *stamps) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

func (s *stamps) stamp(context.Context) (Stamp, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return Stamp{At: s.at, Seq: s.seq}, s.migrated, s.err
}

// counter is a build that counts its calls and returns value.
func counter(n *atomic.Int64, value string) func(context.Context) (any, int, error) {
	return func(context.Context) (any, int, error) {
		n.Add(1)
		return value, 1, nil
	}
}

const testPrefix = "k:"

func newTestLists(s *stamps, max int) *Lists {
	return NewLists(Config{Logger: slog.New(slog.DiscardHandler), Stamp: s.stamp, LRUPrefix: testPrefix, LRUMax: max, Label: "TEST"})
}

var t0 = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

// lift-shared-module-code design D4 (add-cve-module D1, add-cpe-module D6):
// the same LastFetchedAt reuses an entry; a changed one drops every entry,
// fixed and LRU alike (spec pagination, "Lists follow the latest load").
func TestListsReuseThenDropOnNewStamp(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s, 8)
	ctx := context.Background()
	var fixed, lru atomic.Int64
	for range 3 {
		if v, err := l.Get(ctx, "ids", counter(&fixed, "a")); err != nil || v != "a" {
			t.Fatalf("Get = %v, %v", v, err)
		}
		_, _ = l.Get(ctx, testPrefix+"x", counter(&lru, "b"))
	}
	if fixed.Load() != 1 || lru.Load() != 1 {
		t.Fatalf("builds under one stamp: fixed %d, lru %d; want 1 each", fixed.Load(), lru.Load())
	}

	s.set(t0.Add(time.Minute))
	_, _ = l.Get(ctx, "ids", counter(&fixed, "a"))
	_, _ = l.Get(ctx, testPrefix+"x", counter(&lru, "b"))
	if fixed.Load() != 2 || lru.Load() != 2 {
		t.Errorf("builds after a new load: fixed %d, lru %d; want 2 each", fixed.Load(), lru.Load())
	}
}

// Concurrent first requests share one build.
func TestListsBuildOnce(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s, 8)
	release := make(chan struct{})
	var n atomic.Int64
	build := func(context.Context) (any, int, error) {
		n.Add(1)
		<-release
		return "a", 1, nil
	}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if v, err := l.Get(context.Background(), "ids", build); err != nil || v != "a" {
				t.Errorf("Get = %v, %v", v, err)
			}
		})
	}
	time.Sleep(50 * time.Millisecond)
	close(release)
	wg.Wait()
	if n.Load() != 1 {
		t.Errorf("built %d times for 10 concurrent requests, want 1", n.Load())
	}
}

// A never-migrated schema is an empty source: nothing is built or cached.
func TestListsNeverMigrated(t *testing.T) {
	l := newTestLists(&stamps{}, 8)
	var n atomic.Int64
	for _, key := range []string{"ids", testPrefix + "x"} {
		v, err := l.Get(context.Background(), key, counter(&n, "a"))
		if err != nil || v != nil {
			t.Fatalf("Get %q on a never-migrated schema = %v, %v; want nil, nil", key, v, err)
		}
	}
	if n.Load() != 0 {
		t.Errorf("built %d times, want 0", n.Load())
	}
}

// A stamp error is returned as it is, and a failed build is not kept.
func TestListsErrorsNotCached(t *testing.T) {
	s := &stamps{}
	s.fail(errTestUnavailable)
	l := newTestLists(s, 8)
	var n atomic.Int64
	if _, err := l.Get(context.Background(), "ids", counter(&n, "a")); !errors.Is(err, errTestUnavailable) {
		t.Fatalf("err = %v, want the stamp error", err)
	}

	s.set(t0)
	fail := true
	build := func(context.Context) (any, int, error) {
		n.Add(1)
		if fail {
			return nil, 0, errTestUnavailable
		}
		return "a", 1, nil
	}
	if _, err := l.Get(context.Background(), "ids", build); !errors.Is(err, errTestUnavailable) {
		t.Fatalf("err = %v, want the build error", err)
	}
	fail = false
	if v, err := l.Get(context.Background(), "ids", build); err != nil || v != "a" {
		t.Fatalf("Get after a failed build = %v, %v; want a rebuild", v, err)
	}
	if n.Load() != 2 {
		t.Errorf("built %d times, want 2", n.Load())
	}
}

// A build under a stamp the cache has moved past is returned but not kept.
func TestListsOlderStampNotKept(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s, 8)
	ctx := context.Background()
	var n atomic.Int64
	build := func(context.Context) (any, int, error) {
		n.Add(1)
		s.set(t0.Add(time.Minute)) // a load lands while the entry builds
		_, _ = l.lookup(Stamp{At: t0.Add(time.Minute)}, "other")
		return "old", 1, nil
	}
	if v, err := l.Get(ctx, "ids", build); err != nil || v != "old" {
		t.Fatalf("Get = %v, %v", v, err)
	}
	if v, err := l.Get(ctx, "ids", counter(&n, "new")); err != nil || v != "new" {
		t.Errorf("Get after the load = %v, %v; want a build under the new stamp", v, err)
	}
	if n.Load() != 2 {
		t.Errorf("built %d times, want 2", n.Load())
	}
}

// fix-api-data-edge-cases D4: the stamp is (At, Seq). The same At with a new
// Seq drops the entries (a CPE insert that committed without a new fetch
// time), and an equal stamp reuses them.
func TestListsStampSeq(t *testing.T) {
	s := &stamps{}
	s.setSeq(t0, 7)
	l := newTestLists(s, 8)
	ctx := context.Background()
	var fixed, lru atomic.Int64
	get := func() {
		_, _ = l.Get(ctx, "ids", counter(&fixed, "a"))
		_, _ = l.Get(ctx, testPrefix+"x", counter(&lru, "b"))
	}
	get()
	get()
	if fixed.Load() != 1 || lru.Load() != 1 {
		t.Fatalf("builds under an equal stamp: fixed %d, lru %d; want 1 each", fixed.Load(), lru.Load())
	}
	s.setSeq(t0, 8)
	get()
	if fixed.Load() != 2 || lru.Load() != 2 {
		t.Errorf("builds under a new Seq: fixed %d, lru %d; want 2 each", fixed.Load(), lru.Load())
	}
	get()
	if fixed.Load() != 2 || lru.Load() != 2 {
		t.Errorf("builds under the same new Seq again: fixed %d, lru %d; want still 2 each", fixed.Load(), lru.Load())
	}
}

// LRU keys are bounded at LRUMax, least recently used first; keys without
// the prefix are fixed and never evicted.
func TestListsLRU(t *testing.T) {
	const lruMax = 4
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s, lruMax)
	ctx := context.Background()
	var n, fixed atomic.Int64
	_, _ = l.Get(ctx, "ids", counter(&fixed, "f"))
	for i := range lruMax {
		_, _ = l.Get(ctx, testPrefix+fmt.Sprint(i), counter(&n, "x"))
	}
	_, _ = l.Get(ctx, testPrefix+"0", counter(&n, "x"))     // 0 is now the most recent
	_, _ = l.Get(ctx, testPrefix+"extra", counter(&n, "x")) // evicts 1
	built := n.Load()

	_, _ = l.Get(ctx, testPrefix+"0", counter(&n, "x"))
	if n.Load() != built {
		t.Error("the recently used LRU entry was evicted")
	}
	_, _ = l.Get(ctx, testPrefix+"1", counter(&n, "x"))
	if n.Load() != built+1 {
		t.Error("the least recently used LRU entry was not evicted")
	}
	_, _ = l.Get(ctx, "ids", counter(&fixed, "f"))
	if fixed.Load() != 1 {
		t.Error("a fixed entry was evicted with the LRU entries")
	}
}

// records captures log records.
type records struct {
	mu  sync.Mutex
	all []slog.Record
}

func (r *records) Enabled(context.Context, slog.Level) bool { return true }
func (r *records) Handle(_ context.Context, rec slog.Record) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.all = append(r.all, rec)
	return nil
}
func (r *records) WithAttrs([]slog.Attr) slog.Handler { return r }
func (r *records) WithGroup(string) slog.Handler      { return r }

// Each build logs one info line with the label, entry, count and duration
// (add-cve-module D8).
func TestListsLogBuild(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	rec := &records{}
	l := NewLists(Config{Logger: slog.New(rec), Stamp: s.stamp, LRUPrefix: testPrefix, LRUMax: 8, Label: "TEST"})
	build := func(context.Context) (any, int, error) { return []string{"a", "b"}, 2, nil }
	_, _ = l.Get(context.Background(), "ids", build)
	_, _ = l.Get(context.Background(), "ids", build)

	if len(rec.all) != 1 {
		t.Fatalf("%d log records for one build, want 1", len(rec.all))
	}
	r := rec.all[0]
	attrs := map[string]slog.Value{}
	r.Attrs(func(a slog.Attr) bool { attrs[a.Key] = a.Value; return true })
	if r.Level != slog.LevelInfo || r.Message != "built a TEST list" || attrs["entry"].String() != "ids" || attrs["count"].Int64() != 2 {
		t.Errorf("log = %v %q %v, want info \"built a TEST list\" with entry ids and count 2", r.Level, r.Message, attrs)
	}
	if _, ok := attrs["duration"]; !ok {
		t.Error("log has no duration")
	}
}
