package cpe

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
	s.at, s.migrated, s.err = at, true, nil
}

func (s *stamps) fail(err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.err = err
}

func (s *stamps) stamp(context.Context) (time.Time, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.at, s.migrated, s.err
}

// counter is a build that counts its calls and returns value.
func counter(n *atomic.Int64, value string) func(context.Context) (any, int, error) {
	return func(context.Context) (any, int, error) {
		n.Add(1)
		return value, 1, nil
	}
}

func newTestLists(s *stamps) *lists { return newLists(slog.New(slog.DiscardHandler), s.stamp) }

var t0 = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

// Design D6; spec cpe-source, "CPE lists page with cursors": scenario "New
// pair after a load". The same LastFetchedAt reuses an entry; a changed one
// drops every entry, fixed and per pair.
func TestListsRebuildOnNewStamp(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s)
	ctx := context.Background()
	var pairs, entries atomic.Int64
	for range 3 {
		if v, err := l.get(ctx, pairsKey, counter(&pairs, "p")); err != nil || v != "p" {
			t.Fatalf("get = %v, %v", v, err)
		}
		_, _ = l.get(ctx, pairKey("golang", "go"), counter(&entries, "e"))
	}
	if pairs.Load() != 1 || entries.Load() != 1 {
		t.Fatalf("builds under one stamp: pairs %d, entries %d; want 1 each", pairs.Load(), entries.Load())
	}

	s.set(t0.Add(time.Minute))
	_, _ = l.get(ctx, pairsKey, counter(&pairs, "p"))
	_, _ = l.get(ctx, pairKey("golang", "go"), counter(&entries, "e"))
	if pairs.Load() != 2 || entries.Load() != 2 {
		t.Errorf("builds after a new load: pairs %d, entries %d; want 2 each", pairs.Load(), entries.Load())
	}
}

// Design D6: concurrent first requests share one build.
func TestListsSingleflight(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s)
	release := make(chan struct{})
	var n atomic.Int64
	build := func(context.Context) (any, int, error) {
		n.Add(1)
		<-release
		return "p", 1, nil
	}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			if v, err := l.get(context.Background(), pairsKey, build); err != nil || v != "p" {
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

// Spec cpe-source, "CPE operations before the first load"; design D6: a
// missing fetch_meta is an empty source, and nothing is built or cached.
func TestListsNeverLoaded(t *testing.T) {
	l := newTestLists(&stamps{})
	var n atomic.Int64
	for _, key := range []string{pairsKey, titlesKey, pairKey("golang", "go")} {
		v, err := l.get(context.Background(), key, counter(&n, "x"))
		if err != nil || v != nil {
			t.Fatalf("get %q on a never-loaded schema = %v, %v; want nil, nil", key, v, err)
		}
	}
	if n.Load() != 0 {
		t.Errorf("built %d times, want 0", n.Load())
	}
}

// Design D6, D9: an unreachable database is ErrUnavailable, and a failed
// build is not cached.
func TestListsErrorsNotCached(t *testing.T) {
	s := &stamps{}
	s.fail(ErrUnavailable)
	l := newTestLists(s)
	var n atomic.Int64
	if _, err := l.get(context.Background(), pairsKey, counter(&n, "p")); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}

	s.set(t0)
	fail := true
	build := func(context.Context) (any, int, error) {
		n.Add(1)
		if fail {
			return nil, 0, ErrUnavailable
		}
		return "p", 1, nil
	}
	if _, err := l.get(context.Background(), pairsKey, build); !errors.Is(err, ErrUnavailable) {
		t.Fatalf("err = %v, want ErrUnavailable", err)
	}
	fail = false
	if v, err := l.get(context.Background(), pairsKey, build); err != nil || v != "p" {
		t.Fatalf("get after a failed build = %v, %v; want a rebuild", v, err)
	}
	if n.Load() != 2 {
		t.Errorf("built %d times, want 2", n.Load())
	}
}

// Design D6: per-pair lists are bounded at pairListsMax (128); the least
// recently used one goes first. Fixed entries are never evicted.
func TestPairListsLRU(t *testing.T) {
	if pairListsMax != 128 {
		t.Errorf("pairListsMax = %d, want 128", pairListsMax)
	}
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s)
	ctx := context.Background()
	var n, fixed atomic.Int64
	_, _ = l.get(ctx, pairsKey, counter(&fixed, "p"))
	for i := range pairListsMax {
		_, _ = l.get(ctx, pairKey("v", fmt.Sprint(i)), counter(&n, "x"))
	}
	_, _ = l.get(ctx, pairKey("v", "0"), counter(&n, "x"))     // 0 is now the most recent
	_, _ = l.get(ctx, pairKey("v", "extra"), counter(&n, "x")) // evicts 1
	built := n.Load()

	_, _ = l.get(ctx, pairKey("v", "0"), counter(&n, "x"))
	if n.Load() != built {
		t.Error("recently used pair list was evicted")
	}
	_, _ = l.get(ctx, pairKey("v", "1"), counter(&n, "x"))
	if n.Load() != built+1 {
		t.Error("least recently used pair list was not evicted")
	}
	_, _ = l.get(ctx, pairsKey, counter(&fixed, "p"))
	if fixed.Load() != 1 {
		t.Error("the fixed pair set was evicted with the per-pair lists")
	}
}
