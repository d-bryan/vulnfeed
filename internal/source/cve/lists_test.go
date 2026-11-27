package cve

import (
	"context"
	"fmt"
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
	s.at, s.migrated = at, true
}

func (s *stamps) stamp(context.Context) (cache.Stamp, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return cache.Stamp{At: s.at}, s.migrated, s.err
}

// counter is a build that counts its calls and returns its key.
func counter(n *atomic.Int64, value string) func(context.Context) (any, int, error) {
	return func(context.Context) (any, int, error) {
		n.Add(1)
		return value, 1, nil
	}
}

func newTestLists(s *stamps) *cache.Lists { return newLists(slogDiscard(), s.stamp) }

var t0 = time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)

// Design D1, D4: per-CPE lists are bounded; the least recently used one is
// evicted past cpeListsMax.
func TestListsCpeLRU(t *testing.T) {
	s := &stamps{}
	s.set(t0)
	l := newTestLists(s)
	ctx := context.Background()
	var n atomic.Int64
	for i := range cpeListsMax {
		_, _ = l.Get(ctx, cpeKey(fmt.Sprint(i)), counter(&n, "x"))
	}
	_, _ = l.Get(ctx, cpeKey("0"), counter(&n, "x"))     // 0 is now the most recent
	_, _ = l.Get(ctx, cpeKey("extra"), counter(&n, "x")) // evicts 1
	built := n.Load()

	_, _ = l.Get(ctx, cpeKey("0"), counter(&n, "x"))
	if n.Load() != built {
		t.Error("recently used CPE list was evicted")
	}
	_, _ = l.Get(ctx, cpeKey("1"), counter(&n, "x"))
	if n.Load() != built+1 {
		t.Error("least recently used CPE list was not evicted")
	}
}
