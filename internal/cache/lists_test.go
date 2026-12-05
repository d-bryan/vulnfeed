package cache

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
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

// Concurrent first requests share one build. The test runs in a
// testing/synctest bubble: synctest.Wait returns only once every request
// is durably blocked, one in the build waiting for release and the others
// in singleflight's wait for it, so the ten requests are known to overlap
// before the build finishes (CR-049; strengthen-test-suite O2).
func TestListsBuildOnce(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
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
		synctest.Wait()
		if got := n.Load(); got != 1 {
			t.Errorf("%d builds started for 10 overlapping requests, want 1", got)
		}
		close(release)
		wg.Wait()
		if got := n.Load(); got != 1 {
			t.Errorf("built %d times for 10 concurrent requests, want 1", got)
		}
	})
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
		_, _, _, _ = l.lookupStamped(Stamp{At: t0.Add(time.Minute)}, "other")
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

// fix-api-data-edge-cases D4: a request that read a stamp before a load,
// and reaches the cache after a newer build, must not discard that build.
// "Older" means "already replaced", not "smaller".
func TestListsReplacedStampKeepsNewer(t *testing.T) {
	s := &stamps{}
	l := newTestLists(s, 8)
	ctx := context.Background()
	var a, b atomic.Int64
	s1, s2 := t0, t0.Add(time.Minute)

	s.set(s1)
	_, _ = l.Get(ctx, "a", counter(&a, "from-s1"))
	s.set(s2)
	if v, _ := l.Get(ctx, "a", counter(&a, "from-s2")); v != "from-s2" {
		t.Fatalf("Get under S2 = %v, want from-s2", v)
	}
	if a.Load() != 2 {
		t.Fatalf("builds of a = %d, want 2", a.Load())
	}

	// A late request still holding S1, which S2 replaced, is answered from
	// S2's entry without a build, and does not reset the cache.
	s.set(s1)
	if v, err := l.Get(ctx, "a", counter(&a, "late")); err != nil || v != "from-s2" {
		t.Fatalf("Get holding S1 = %v, %v; want S2's entry", v, err)
	}
	if a.Load() != 2 {
		t.Errorf("builds of a after the late Get = %d, want 2", a.Load())
	}

	// A key S2 lacks is built for the late request and not kept.
	if v, _ := l.Get(ctx, "b", counter(&b, "late-b")); v != "late-b" {
		t.Errorf("Get of b holding S1 = %v, want a build", v)
	}
	s.set(s2)
	if v, _ := l.Get(ctx, "b", counter(&b, "s2-b")); v != "s2-b" {
		t.Errorf("Get of b under S2 = %v, want a fresh build: the late build was kept", v)
	}
	// S2's own entries survived all of it.
	if v, _ := l.Get(ctx, "a", counter(&a, "again")); v != "from-s2" || a.Load() != 2 {
		t.Errorf("Get of a under S2 = %v after %d builds, want S2's entry, 2 builds", v, a.Load())
	}
}

// A stamp the cache has never seen resets it, even when its At is earlier:
// the cache does not depend on the ingest host's clock (D4).
func TestListsUnseenEarlierStampResets(t *testing.T) {
	s := &stamps{}
	l := newTestLists(s, 8)
	ctx := context.Background()
	var n atomic.Int64
	s.set(t0)
	_, _ = l.Get(ctx, "a", counter(&n, "x"))
	s.set(t0.Add(-time.Hour))
	if v, _ := l.Get(ctx, "a", counter(&n, "y")); v != "y" || n.Load() != 2 {
		t.Errorf("Get under an unseen earlier stamp = %v after %d builds, want a rebuild", v, n.Load())
	}
	// A fall of Seq, as when a feed is emptied, resets the same way.
	s.setSeq(t0, 9)
	_, _ = l.Get(ctx, "a", counter(&n, "z"))
	s.setSeq(t0, 3)
	if v, _ := l.Get(ctx, "a", counter(&n, "w")); v != "w" {
		t.Errorf("Get under a lower unseen Seq = %v, want a rebuild", v)
	}
}

// Only the last 8 replaced stamps are remembered (D4): the cache's memory is
// bounded.
func TestListsRemembersEightReplacedStamps(t *testing.T) {
	s := &stamps{}
	l := newTestLists(s, 8)
	ctx := context.Background()
	var n atomic.Int64
	for i := range 10 {
		s.setSeq(t0, int64(i))
		_, _ = l.Get(ctx, "a", counter(&n, fmt.Sprint(i)))
	}
	// Stamps 1 to 8 are the 8 replaced most recently; 0 has been forgotten.
	s.setSeq(t0, 8)
	if v, _ := l.Get(ctx, "a", counter(&n, "late")); v != "9" {
		t.Errorf("Get holding replaced stamp 8 = %v, want the current entry 9", v)
	}
	s.setSeq(t0, 0)
	if v, _ := l.Get(ctx, "a", counter(&n, "reset")); v != "reset" {
		t.Errorf("Get holding forgotten stamp 0 = %v, want a reset and rebuild", v)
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

// newGenLists is a cache for a file-backed module: no StampFunc, the caller
// passes the stamp it derived from the generations it read.
func newGenLists() *Lists {
	return NewLists(Config{Logger: slog.New(slog.DiscardHandler), LRUPrefix: testPrefix, LRUMax: 8, Label: "TEST"})
}

func TestListsGetAtUsesGivenStamp(t *testing.T) {
	l := newGenLists()
	ctx := context.Background()
	var n atomic.Int64
	a, b := Stamp{Gen: "a"}, Stamp{Gen: "b"}

	for range 2 {
		v, built, err := l.GetAt(ctx, a, "k", counter(&n, "from-a"))
		if err != nil || v != "from-a" || !built.Equal(a) {
			t.Fatalf("GetAt(a) = %v, %v, %v; want from-a built at a", v, built, err)
		}
	}
	if n.Load() != 1 {
		t.Fatalf("builds under a = %d, want 1", n.Load())
	}

	v, built, _ := l.GetAt(ctx, b, "k", counter(&n, "from-b"))
	if v != "from-b" || !built.Equal(b) || n.Load() != 2 {
		t.Fatalf("GetAt(b) = %v at %v after %d builds, want a rebuild at b", v, built, n.Load())
	}

	// F2: a late caller still holding a is handed b's entry (the replaced
	// rule), and the returned stamp says so, so the caller can see the value
	// is not a's and must not mix it with data it read under a.
	v, built, err := l.GetAt(ctx, a, "k", counter(&n, "late"))
	if err != nil || v != "from-b" || n.Load() != 2 {
		t.Fatalf("late GetAt(a) = %v, %v after %d builds; want b's entry, no build", v, err, n.Load())
	}
	if built.Equal(a) || !built.Equal(b) {
		t.Errorf("late GetAt(a) reports stamp %v, want b: the entry was not built at a", built)
	}
}

// A value built for a caller whose stamp the cache has replaced is returned
// at that caller's stamp, and is not kept for anyone else.
func TestListsGetAtReportsBuildStamp(t *testing.T) {
	l := newGenLists()
	ctx := context.Background()
	var n atomic.Int64
	a, b := Stamp{Gen: "a"}, Stamp{Gen: "b"}

	_, _, _ = l.GetAt(ctx, a, "x", counter(&n, "x-a"))
	_, _, _ = l.GetAt(ctx, b, "x", counter(&n, "x-b"))
	// b has no "y": the late a caller builds it, at a.
	v, built, _ := l.GetAt(ctx, a, "y", counter(&n, "y-a"))
	if v != "y-a" || !built.Equal(a) {
		t.Errorf("late GetAt(a, y) = %v at %v, want y-a at a", v, built)
	}
	v, built, _ = l.GetAt(ctx, b, "y", counter(&n, "y-b"))
	if v != "y-b" || !built.Equal(b) {
		t.Errorf("GetAt(b, y) = %v at %v, want a fresh y-b at b", v, built)
	}
}

func TestListsStampGen(t *testing.T) {
	x := Stamp{At: t0, Gen: "x"}
	if x.Equal(Stamp{At: t0, Gen: "y"}) {
		t.Error("stamps with different Gen are Equal")
	}
	if !x.Equal(Stamp{At: t0, Gen: "x"}) {
		t.Error("stamps with the same At and Gen are not Equal")
	}
	if x.Equal(Stamp{At: t0}) {
		t.Error("a stamp with a Gen equals one without")
	}

	// The singleflight key includes Gen: concurrent builds for two
	// generations are separate builds, not one shared result.
	l := newGenLists()
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		var builds atomic.Int64
		build := func(v string) func(context.Context) (any, int, error) {
			return func(context.Context) (any, int, error) {
				builds.Add(1)
				<-release
				return v, 1, nil
			}
		}
		got := make(chan any, 2)
		for _, g := range []string{"x", "y"} {
			go func() {
				v, _, _ := l.GetAt(context.Background(), Stamp{At: t0, Gen: g}, "k", build("from-"+g))
				got <- v
			}()
		}
		synctest.Wait()
		close(release)
		<-got
		<-got
		if builds.Load() != 2 {
			t.Errorf("builds = %d, want 2: Gen is not in the singleflight key", builds.Load())
		}
	})
}

func TestListsGetWithoutStampFunc(t *testing.T) {
	l := NewLists(Config{Logger: slog.New(slog.DiscardHandler), Label: "TEST"})
	var n atomic.Int64
	v, err := l.Get(context.Background(), "k", counter(&n, "v"))
	if err == nil || v != nil || n.Load() != 0 {
		t.Errorf("Get = %v, %v after %d builds; want an error and no build", v, err, n.Load())
	}
}

// newOrderedLists is a GetAt cache that orders stamps with OlderByOrder.
func newOrderedLists() *Lists {
	return NewLists(Config{Logger: slog.New(slog.DiscardHandler), LRUPrefix: testPrefix, LRUMax: 8, Label: "TEST", Older: OlderByOrder})
}

// ordered is a stamp named gen with one install number per feed.
func ordered(gen string, order ...uint64) Stamp { return Stamp{Gen: gen, Order: order} }

// Phase 3 final review, finding 1 (phase 4 review, Important 1: one copy,
// shared by cve and cpe): the order the list cache moves in. A tuple is
// behind unless it is at least as new on every feed; a feed with nothing
// published, or a number missing, counts as oldest. Generation names play
// no part, so two publishes in one second order by install, however their
// names sort.
func TestOlderByOrder(t *testing.T) {
	tests := []struct {
		name      string
		at, built Stamp
		want      bool
	}{
		{"older on every feed", ordered("a", 1, 1, 1), ordered("b", 2, 2, 2), true},
		{"older on one feed", ordered("a", 2, 1, 0), ordered("b", 2, 2, 0), true},
		{"incomparable", ordered("a", 3, 1, 0), ordered("b", 2, 2, 0), true},
		{"unpublished in at, published in built", ordered("a", 2, 0, 0), ordered("b", 2, 1, 0), true},
		{"shorter at, built published beyond it", ordered("a", 2), ordered("b", 2, 1), true},
		{"equal", ordered("a", 2, 2, 0), ordered("b", 2, 2, 0), false},
		{"newer on one feed", ordered("a", 2, 3, 0), ordered("b", 2, 2, 0), false},
		{"newer on every feed", ordered("a", 3, 3, 3), ordered("b", 2, 2, 2), false},
		{"published in at, unpublished in built", ordered("a", 2, 2, 1), ordered("b", 2, 2, 0), false},
		{"no order in built", ordered("a", 1), Stamp{Gen: "b"}, false},
		{
			"same second, names sorting backwards",
			ordered(`nvd="20261205T120000Z-00000000.sqlite"`, 2), ordered(`nvd="20261205T120000Z-ffffffff.sqlite"`, 1), false,
		},
		{
			"same second, names sorting forwards",
			ordered(`nvd="20261205T120000Z-ffffffff.sqlite"`, 1), ordered(`nvd="20261205T120000Z-00000000.sqlite"`, 2), true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := OlderByOrder(tt.at, tt.built); got != tt.want {
				t.Errorf("OlderByOrder(%v, %v) = %v, want %v", tt.at.Order, tt.built.Order, got, tt.want)
			}
		})
	}
}

// Phase 3 final review, finding 1 (a, d): a request holding a tuple the
// cache never saw, older than the one it holds (the intermediate tuple of
// one ingest cpe run), is built for uncached at its own stamp. The cache
// keeps the newer tuple's entries, and later requests on it are answered
// from them with no build.
func TestListsUnseenOlderStampDoesNotReset(t *testing.T) {
	l := newOrderedLists()
	ctx := context.Background()
	var n atomic.Int64
	t1, t2, mid := ordered("t1", 1, 1), ordered("t2", 2, 2), ordered("mid", 2, 1)
	_, _, _ = l.GetAt(ctx, t1, "k", counter(&n, "from-t1"))
	_, _, _ = l.GetAt(ctx, t1, testPrefix+"p", counter(&n, "p-t1"))
	_, _, _ = l.GetAt(ctx, t2, "k", counter(&n, "from-t2"))
	_, _, _ = l.GetAt(ctx, t2, testPrefix+"p", counter(&n, "p-t2"))

	v, built, err := l.GetAt(ctx, mid, "k", counter(&n, "from-mid"))
	if err != nil || v != "from-mid" || !built.Equal(mid) || n.Load() != 5 {
		t.Fatalf("GetAt(mid) = %v at %v, %v after %d builds; want a build of from-mid at mid, 5 builds", v, built, err, n.Load())
	}
	for range 3 {
		if v, built, err := l.GetAt(ctx, t2, "k", counter(&n, "rebuilt")); err != nil || v != "from-t2" || !built.Equal(t2) {
			t.Errorf("GetAt(t2) after mid = %v at %v, %v; want t2's cached entry", v, built, err)
		}
		if v, built, _ := l.GetAt(ctx, t2, testPrefix+"p", counter(&n, "rebuilt")); v != "p-t2" || !built.Equal(t2) {
			t.Errorf("GetAt(t2, LRU key) after mid = %v at %v; want t2's cached entry", v, built)
		}
	}
	if n.Load() != 5 {
		t.Errorf("builds after mid = %d, want 5: t2's entries were dropped", n.Load())
	}
	// mid's build was not kept: it builds again, and t2 still holds.
	if v, _, _ := l.GetAt(ctx, mid, "k", counter(&n, "mid-again")); v != "mid-again" || n.Load() != 6 {
		t.Errorf("second GetAt(mid) = %v after %d builds, want a fresh build", v, n.Load())
	}
	if v, _, _ := l.GetAt(ctx, t2, "k", counter(&n, "rebuilt")); v != "from-t2" || n.Load() != 6 {
		t.Errorf("GetAt(t2) after the second mid = %v after %d builds, want t2's entry", v, n.Load())
	}
}

// Finding 1 (b): a tuple newer on one feed and older on another is
// incomparable. It counts as older: built uncached, no reset.
func TestListsIncomparableStampDoesNotReset(t *testing.T) {
	l := newOrderedLists()
	ctx := context.Background()
	var n atomic.Int64
	t2, x := ordered("t2", 2, 2), ordered("x", 3, 1)
	_, _, _ = l.GetAt(ctx, t2, "k", counter(&n, "from-t2"))
	if v, built, _ := l.GetAt(ctx, x, "k", counter(&n, "from-x")); v != "from-x" || !built.Equal(x) {
		t.Fatalf("GetAt(x) = %v at %v, want from-x built at x", v, built)
	}
	if v, built, _ := l.GetAt(ctx, t2, "k", counter(&n, "rebuilt")); v != "from-t2" || !built.Equal(t2) || n.Load() != 2 {
		t.Errorf("GetAt(t2) after x = %v at %v after %d builds; want t2's entry, 2 builds", v, built, n.Load())
	}
	// A tuple missing a feed counts that feed as oldest.
	short := ordered("short", 9)
	if v, _, _ := l.GetAt(ctx, short, "k", counter(&n, "from-short")); v != "from-short" {
		t.Fatalf("GetAt(short) = %v, want from-short", v)
	}
	if v, _, _ := l.GetAt(ctx, t2, "k", counter(&n, "rebuilt")); v != "from-t2" || n.Load() != 3 {
		t.Errorf("GetAt(t2) after a tuple missing a feed = %v after %d builds; want t2's entry", v, n.Load())
	}
}

// Finding 1 (c): a tuple newer on one feed and equal on the others, or
// newer on all, resets the cache; the tuple it replaced is then answered
// from the newer entries, as before.
func TestListsNewerStampResets(t *testing.T) {
	l := newOrderedLists()
	ctx := context.Background()
	var n atomic.Int64
	t2, t3, t4 := ordered("t2", 2, 2), ordered("t3", 3, 2), ordered("t4", 4, 4)
	_, _, _ = l.GetAt(ctx, t2, "k", counter(&n, "from-t2"))
	if v, built, _ := l.GetAt(ctx, t3, "k", counter(&n, "from-t3")); v != "from-t3" || !built.Equal(t3) || n.Load() != 2 {
		t.Fatalf("GetAt(t3) = %v at %v after %d builds, want a rebuild at t3", v, built, n.Load())
	}
	if v, _, _ := l.GetAt(ctx, t4, "k", counter(&n, "from-t4")); v != "from-t4" || n.Load() != 3 {
		t.Fatalf("GetAt(t4) = %v after %d builds, want a rebuild", v, n.Load())
	}
	if v, built, _ := l.GetAt(ctx, t4, "k", counter(&n, "rebuilt")); v != "from-t4" || !built.Equal(t4) || n.Load() != 3 {
		t.Errorf("second GetAt(t4) = %v at %v after %d builds, want t4's cached entry", v, built, n.Load())
	}
	if v, built, _ := l.GetAt(ctx, t2, "k", counter(&n, "late")); v != "from-t4" || !built.Equal(t4) {
		t.Errorf("GetAt(t2) after t4 = %v at %v, want t4's entry (replaced rule)", v, built)
	}
}

// Without Config.Older (cve), an unseen stamp resets the cache whatever
// its Order says: the rule stays clock- and order-independent.
func TestListsWithoutOlderResetsOnUnseen(t *testing.T) {
	l := newGenLists()
	ctx := context.Background()
	var n atomic.Int64
	_, _, _ = l.GetAt(ctx, ordered("t2", 2, 2), "k", counter(&n, "from-t2"))
	_, _, _ = l.GetAt(ctx, ordered("mid", 2, 1), "k", counter(&n, "from-mid"))
	if v, _, _ := l.GetAt(ctx, ordered("mid", 2, 1), "k", counter(&n, "again")); v != "from-mid" || n.Load() != 2 {
		t.Errorf("GetAt(mid) again = %v after %d builds, want mid's kept entry", v, n.Load())
	}
}

// Order does not take part in Equal: it orders stamps, Gen names them.
func TestListsStampOrderNotInEqual(t *testing.T) {
	if !ordered("g", 1).Equal(ordered("g", 2)) {
		t.Error("stamps with one Gen and different Order are not Equal")
	}
}
