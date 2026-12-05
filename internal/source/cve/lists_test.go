package cve

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/cache"
)

// counter is a build that counts its calls and returns value.
func counter(n *atomic.Int64, value string) func(context.Context) (any, int, error) {
	return func(context.Context) (any, int, error) {
		n.Add(1)
		return value, 1, nil
	}
}

// g1 is a fixed generation stamp.
var g1 = cache.Stamp{Gen: `nvd="g1"`, Order: []uint64{1}}

// get1 is GetAt under g1. The builds never fail, so the result is dropped.
func get1(ctx context.Context, l *cache.Lists, key string, build func(context.Context) (any, int, error)) {
	_, _, _ = l.GetAt(ctx, g1, key, build)
}

// Design D1, D4: per-CPE lists are bounded; the least recently used one is
// evicted past cpeListsMax. Fixed entries are never evicted.
func TestListsCpeLRU(t *testing.T) {
	if cpeListsMax != 128 {
		t.Errorf("cpeListsMax = %d, want 128", cpeListsMax)
	}
	l := newLists(slogDiscard())
	ctx := context.Background()
	var n, fixed atomic.Int64
	get1(ctx, l, idsKey, counter(&fixed, "ids"))
	for i := range cpeListsMax {
		get1(ctx, l, cpeKey(fmt.Sprint(i)), counter(&n, "x"))
	}
	get1(ctx, l, cpeKey("0"), counter(&n, "x"))     // 0 is now the most recent
	get1(ctx, l, cpeKey("extra"), counter(&n, "x")) // evicts 1
	built := n.Load()

	get1(ctx, l, cpeKey("0"), counter(&n, "x"))
	if n.Load() != built {
		t.Error("recently used CPE list was evicted")
	}
	get1(ctx, l, cpeKey("1"), counter(&n, "x"))
	if n.Load() != built+1 {
		t.Error("least recently used CPE list was not evicted")
	}
	get1(ctx, l, idsKey, counter(&fixed, "ids"))
	if fixed.Load() != 1 {
		t.Errorf("the ID set was built %d times, want 1: fixed entries stay", fixed.Load())
	}
}

// A new generation stamp drops every entry; the same stamp reuses them.
func TestListsFollowStamp(t *testing.T) {
	l := newLists(slogDiscard())
	ctx := context.Background()
	var n atomic.Int64
	g2 := cache.Stamp{Gen: `nvd="g2"`, Order: []uint64{2}}
	for range 2 {
		get1(ctx, l, idsKey, counter(&n, "a"))
	}
	if n.Load() != 1 {
		t.Fatalf("builds under one stamp = %d, want 1", n.Load())
	}
	if v, _, err := l.GetAt(ctx, g2, idsKey, counter(&n, "b")); err != nil || v != "b" || n.Load() != 2 {
		t.Errorf("GetAt under a newer stamp = %v, %v after %d builds; want a rebuild", v, err, n.Load())
	}
}

// Phase 3 final review, finding 1 (ruling F5): the order the list cache
// moves in. A tuple is behind unless it is at least as new on every feed;
// a feed with nothing published counts as oldest. Generation names play no
// part, so two publishes in one second order by install, however their
// names sort.
func TestOlderStamp(t *testing.T) {
	st := func(gen string, order ...uint64) cache.Stamp { return cache.Stamp{Gen: gen, Order: order} }
	tests := []struct {
		name      string
		at, built cache.Stamp
		want      bool
	}{
		{"older on every feed", st("a", 1, 1, 1), st("b", 2, 2, 2), true},
		{"older on one feed", st("a", 2, 1, 0), st("b", 2, 2, 0), true},
		{"incomparable", st("a", 3, 1, 0), st("b", 2, 2, 0), true},
		{"unpublished in at, published in built", st("a", 2, 0, 0), st("b", 2, 1, 0), true},
		{"newer on one feed", st("a", 2, 3, 0), st("b", 2, 2, 0), false},
		{"newer on every feed", st("a", 3, 3, 3), st("b", 2, 2, 2), false},
		{"published in at, unpublished in built", st("a", 2, 2, 1), st("b", 2, 2, 0), false},
		{
			"same second, names sorting backwards",
			st(`nvd="20261205T120000Z-00000000.sqlite"`, 2), st(`nvd="20261205T120000Z-ffffffff.sqlite"`, 1), false,
		},
		{
			"same second, names sorting forwards",
			st(`nvd="20261205T120000Z-ffffffff.sqlite"`, 1), st(`nvd="20261205T120000Z-00000000.sqlite"`, 2), true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := olderStamp(tt.at, tt.built); got != tt.want {
				t.Errorf("olderStamp(%v, %v) = %v, want %v", tt.at.Order, tt.built.Order, got, tt.want)
			}
		})
	}
}
