package cve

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

// stamps is a fake LastFetchedAt source for the list cache.
type stamps struct {
	mu       sync.Mutex
	at       time.Time
	migrated bool
	err      error
}

func (s *stamps) set(at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.at, s.migrated = at, true
}

func (s *stamps) stamp(context.Context) (time.Time, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.at, s.migrated, s.err
}

// counter is a build that counts its calls and returns its key.
func counter(n *atomic.Int64, value string) func(context.Context) (any, int, error) {
	return func(context.Context) (any, int, error) {
		n.Add(1)
		return value, 1, nil
	}
}

func newTestLists(s *stamps) *lists { return newLists(slogDiscard(), s.stamp) }

var t0 = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

// Design D1: a second request with the same LastFetchedAt reuses the entry.
func TestListsReuseSameStamp(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s)
	var n atomic.Int64
	for range 3 {
		v, err := l.get(context.Background(), "ids", counter(&n, "a"))
		if err != nil || v != "a" {
			t.Fatalf("get = %v, %v", v, err)
		}
	}
	if n.Load() != 1 {
		t.Errorf("built %d times, want 1", n.Load())
	}
}

// Design D1; spec pagination, "Lists follow the latest load": a changed
// LastFetchedAt drops every entry.
func TestListsDropOnNewStamp(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s)
	var ids, adv atomic.Int64
	ctx := context.Background()
	_, _ = l.get(ctx, "ids", counter(&ids, "a"))
	_, _ = l.get(ctx, "advisories:cisco", counter(&adv, "b"))

	s.set(t0.Add(time.Minute))
	_, _ = l.get(ctx, "ids", counter(&ids, "a"))
	_, _ = l.get(ctx, "advisories:cisco", counter(&adv, "b"))
	if ids.Load() != 2 || adv.Load() != 2 {
		t.Errorf("builds after a new load: ids %d, advisories %d; want 2 each", ids.Load(), adv.Load())
	}
}

// Design D1: concurrent first requests share one build.
func TestListsBuildOnce(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s)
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
			if v, err := l.get(context.Background(), "ids", build); err != nil || v != "a" {
				t.Errorf("get = %v, %v", v, err)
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

// Design D7: a never-migrated schema is an empty source; nothing is built
// or cached.
func TestListsNeverMigrated(t *testing.T) {
	l := newTestLists(&stamps{})
	var n atomic.Int64
	v, err := l.get(context.Background(), "ids", counter(&n, "a"))
	if err != nil || v != nil {
		t.Fatalf("get on a never-migrated schema = %v, %v; want nil, nil", v, err)
	}
	if n.Load() != 0 {
		t.Errorf("built %d times, want 0", n.Load())
	}
}

// Design D1, D7: an unreachable database is ErrUnavailable, and a failed
// build is not cached.
func TestListsErrorsNotCached(t *testing.T) {
	s := &stamps{err: ErrUnavailable}
	l := newTestLists(s)
	var n atomic.Int64
	if _, err := l.get(context.Background(), "ids", counter(&n, "a")); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}

	s.err = nil
	s.set(t0)
	fail := true
	build := func(context.Context) (any, int, error) {
		n.Add(1)
		if fail {
			return nil, 0, ErrUnavailable
		}
		return "a", 1, nil
	}
	if _, err := l.get(context.Background(), "ids", build); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	fail = false
	if v, err := l.get(context.Background(), "ids", build); err != nil || v != "a" {
		t.Fatalf("get after a failed build = %v, %v; want a rebuild", v, err)
	}
	if n.Load() != 2 {
		t.Errorf("built %d times, want 2", n.Load())
	}
}

// Design D1, D4: per-CPE lists are bounded; the least recently used one is
// evicted past cpeListsMax.
func TestListsCpeLRU(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s)
	ctx := context.Background()
	var n atomic.Int64
	for i := range cpeListsMax {
		_, _ = l.get(ctx, cpeKey(fmt.Sprint(i)), counter(&n, "x"))
	}
	_, _ = l.get(ctx, cpeKey("0"), counter(&n, "x"))     // 0 is now the most recent
	_, _ = l.get(ctx, cpeKey("extra"), counter(&n, "x")) // evicts 1
	built := n.Load()

	_, _ = l.get(ctx, cpeKey("0"), counter(&n, "x"))
	if n.Load() != built {
		t.Error("recently used CPE list was evicted")
	}
	_, _ = l.get(ctx, cpeKey("1"), counter(&n, "x"))
	if n.Load() != built+1 {
		t.Error("least recently used CPE list was not evicted")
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

// Design D8: each build logs one info line with entry, count and duration.
func TestListsLogBuild(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	rec := &records{}
	l := newLists(slog.New(rec), s.stamp)
	build := func(context.Context) (any, int, error) { return []string{"a", "b"}, 2, nil }
	_, _ = l.get(context.Background(), "ids", build)
	_, _ = l.get(context.Background(), "ids", build)

	if len(rec.all) != 1 {
		t.Fatalf("%d log records for one build, want 1", len(rec.all))
	}
	r := rec.all[0]
	attrs := map[string]slog.Value{}
	r.Attrs(func(a slog.Attr) bool { attrs[a.Key] = a.Value; return true })
	if r.Level != slog.LevelInfo || attrs["entry"].String() != "ids" || attrs["count"].Int64() != 2 {
		t.Errorf("log = %v %q %v, want info with entry ids and count 2", r.Level, r.Message, attrs)
	}
	if _, ok := attrs["duration"]; !ok {
		t.Error("log has no duration")
	}
}
