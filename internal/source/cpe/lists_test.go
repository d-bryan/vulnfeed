package cpe

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/internal/cache"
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

func (s *stamps) stamp(context.Context) (cache.Stamp, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cache.Stamp{At: s.at}, s.migrated, s.err
}

// counter is a build that counts its calls and returns value.
func counter(n *atomic.Int64, value string) func(context.Context) (any, int, error) {
	return func(context.Context) (any, int, error) {
		n.Add(1)
		return value, 1, nil
	}
}

func newTestLists(s *stamps) *cache.Lists { return newLists(slog.New(slog.DiscardHandler), s.stamp) }

var t0 = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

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
	_, _ = l.Get(ctx, pairsKey, counter(&fixed, "p"))
	for i := range pairListsMax {
		_, _ = l.Get(ctx, pairKey("v", fmt.Sprint(i)), counter(&n, "x"))
	}
	_, _ = l.Get(ctx, pairKey("v", "0"), counter(&n, "x"))     // 0 is now the most recent
	_, _ = l.Get(ctx, pairKey("v", "extra"), counter(&n, "x")) // evicts 1
	built := n.Load()

	_, _ = l.Get(ctx, pairKey("v", "0"), counter(&n, "x"))
	if n.Load() != built {
		t.Error("recently used pair list was evicted")
	}
	_, _ = l.Get(ctx, pairKey("v", "1"), counter(&n, "x"))
	if n.Load() != built+1 {
		t.Error("least recently used pair list was not evicted")
	}
	_, _ = l.Get(ctx, pairsKey, counter(&fixed, "p"))
	if fixed.Load() != 1 {
		t.Error("the fixed pair set was evicted with the per-pair lists")
	}
}
