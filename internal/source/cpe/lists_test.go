package cpe

import (
	"context"
	"fmt"
	"log/slog"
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

func newTestLists() *cache.Lists { return newLists(slog.New(slog.DiscardHandler)) }

// g1 is a fixed generation stamp.
var g1 = cache.Stamp{Gen: `nvd="g1"`}

// get1 is GetAt under g1. The tests watch the builds through counters, and
// the builds never fail, so the result is dropped.
func get1(ctx context.Context, l *cache.Lists, key string, build func(context.Context) (any, int, error)) {
	_, _, _ = l.GetAt(ctx, g1, key, build)
}

// Phase 3 final review, finding 1: the order the list cache moves in. A
// tuple is behind unless it is at least as new on every feed; a feed with
// nothing published counts as oldest. Generation names play no part, so two
// publishes in one second order by install, however their names sort.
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

// Design D6: per-pair lists are bounded at pairListsMax (128); the least
// recently used one goes first. Fixed entries are never evicted.
func TestPairListsLRU(t *testing.T) {
	if pairListsMax != 128 {
		t.Errorf("pairListsMax = %d, want 128", pairListsMax)
	}
	l := newTestLists()
	ctx := context.Background()
	var n, fixed atomic.Int64
	get1(ctx, l, pairsKey, counter(&fixed, "p"))
	for i := range pairListsMax {
		get1(ctx, l, pairKey("v", fmt.Sprint(i)), counter(&n, "x"))
	}
	get1(ctx, l, pairKey("v", "0"), counter(&n, "x"))     // 0 is now the most recent
	get1(ctx, l, pairKey("v", "extra"), counter(&n, "x")) // evicts 1
	built := n.Load()

	get1(ctx, l, pairKey("v", "0"), counter(&n, "x"))
	if n.Load() != built {
		t.Error("recently used pair list was evicted")
	}
	get1(ctx, l, pairKey("v", "1"), counter(&n, "x"))
	if n.Load() != built+1 {
		t.Error("least recently used pair list was not evicted")
	}
	get1(ctx, l, pairsKey, counter(&fixed, "p"))
	if fixed.Load() != 1 {
		t.Error("the fixed pair set was evicted with the per-pair lists")
	}
}

// Spec cpe-source, "Pair path value limits": scenario "Unknown pairs are not
// cached" (harden-serve-http design D4). An empty result answers nothing and
// is built again on the next call; a non-empty one is built once.
func TestEmptyPairListNotCached(t *testing.T) {
	l := newTestLists()
	ctx := context.Background()

	var reads atomic.Int64
	read := func(rows []cpeRow) func(context.Context) ([]cpeRow, error) {
		return func(context.Context) ([]cpeRow, error) {
			reads.Add(1)
			return rows, nil
		}
	}

	for range 2 {
		got, err := listEntries(ctx, l, g1, "nobody", "nothing", read(nil))
		if err != nil || got != nil {
			t.Fatalf("an unknown pair gave %v, %v; want nil, nil", got, err)
		}
	}
	if n := reads.Load(); n != 2 {
		t.Errorf("an unknown pair was read %d times for 2 calls, want 2 (nothing cached)", n)
	}
	// Nothing was kept: a build that would now find rows runs and is used.
	got, err := listEntries(ctx, l, g1, "nobody", "nothing", read([]cpeRow{{uri: "cpe:/a:nobody:nothing:1"}}))
	if err != nil || len(got) != 1 {
		t.Fatalf("after the pair gained a CPE: %v, %v; want one entry", got, err)
	}

	reads.Store(0)
	for range 3 {
		got, err := listEntries(ctx, l, g1, "golang", "go", read([]cpeRow{{uri: "cpe:/a:golang:go:1.3"}}))
		if err != nil || len(got) != 1 {
			t.Fatalf("a known pair gave %v, %v; want one entry", got, err)
		}
	}
	if n := reads.Load(); n != 1 {
		t.Errorf("a known pair was read %d times for 3 calls, want 1", n)
	}
}
