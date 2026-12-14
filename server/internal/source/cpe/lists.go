package cpe

import (
	"context"
	"errors"
	"log/slog"

	"github.com/d-bryan/vulnfeed/server/internal/cache"
)

// The cache keys: two fixed entries, and one per pair.
const (
	pairsKey  = "pairs"
	titlesKey = "titles"
	// pairPrefix starts the key of one pair's CPE list.
	pairPrefix = "pair:"
)

// pairListsMax bounds the per-pair CPE lists kept at once; the least
// recently used one goes first (design D6).
const pairListsMax = 128

// pairKey is the cache key of one pair's CPE list.
func pairKey(vendor, product string) string { return pairPrefix + vendor + "\x00" + product }

// newLists returns the cpe module's list cache: per-pair CPE lists in the
// bounded LRU, the pair and title sets fixed (add-cpe-module D6; the shared
// cache, lift-shared-module-code design D4). Every entry is stamped by the
// generations of the view it was read through (view.stamp), so a republished
// feed is a new stamp and no list outlives the files it was read from (spec
// section 5, "List caches").
func newLists(logger *slog.Logger) *cache.Lists {
	// The view stamps order by install number (cache.OlderByOrder), so a
	// view taken between two feeds' publishes in one ingest cpe run never
	// resets the cache (TestListsIgnoreIntermediateView).
	return cache.NewLists(cache.Config{Logger: logger, LRUPrefix: pairPrefix, LRUMax: pairListsMax, Label: "CPE", Older: cache.OlderByOrder})
}

// ListPairs returns, in pairOrder, every vendor/product pair with a CPE in
// an enabled feed (spec cpe-source, "List CPE vendor/product pairs"), from
// the cache. No enabled feed, or none published, gives none; an unreadable
// generation gives ErrUnavailable. The slice is shared: callers must not
// change it.
func (s *Store) ListPairs(ctx context.Context) ([]CpeVendorProduct, error) {
	if len(s.readers) == 0 {
		return nil, nil
	}
	v, err := s.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer v.release()
	if v.empty() {
		return nil, nil
	}
	// The cache answers a view whose stamp it has replaced from the current,
	// newer entry, and builds for an unseen older view uncached: either way
	// the response is one generation tuple's.
	out, _, err := s.lists.GetAt(ctx, v.stamp(), pairsKey, func(ctx context.Context) (any, int, error) {
		rows, err := v.pairs(ctx)
		if err != nil {
			return nil, 0, err
		}
		out := buildPairs(rows)
		return out, len(out), nil
	})
	if out == nil || err != nil {
		return nil, err
	}
	return out.([]CpeVendorProduct), nil
}

// ListEntries returns, in entryOrder, the CPEs of enabled feeds for one
// exact vendor/product pair (spec cpe-source, "List the CPEs of a pair"),
// from the cache. An unknown pair gives none. The slice is shared: callers
// must not change it.
func (s *Store) ListEntries(ctx context.Context, vendor, product string) ([]CpeEntry, error) {
	if len(s.readers) == 0 {
		return nil, nil
	}
	v, err := s.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer v.release()
	if v.empty() {
		return nil, nil
	}
	return listEntries(ctx, s.lists, v.stamp(), vendor, product, func(ctx context.Context) ([]cpeRow, error) {
		return v.entries(ctx, vendor, product)
	})
}

// errNoEntries is the build's answer for a pair with no CPE. The cache keeps
// no failed build, so an unknown pair leaves nothing behind: a client that
// asks for many made-up pairs cannot fill the LRU with empty lists
// (spec cpe-source, "Pair path value limits"; harden-serve-http design D4).
var errNoEntries = errors.New("no CPE for the pair")

// listEntries is ListEntries' cached read under stamp at: read supplies the
// rows of the pair when the cache has no list for it, and an empty list is
// not kept.
func listEntries(ctx context.Context, lists *cache.Lists, at cache.Stamp, vendor, product string,
	read func(context.Context) ([]cpeRow, error),
) ([]CpeEntry, error) {
	v, _, err := lists.GetAt(ctx, at, pairKey(vendor, product), func(ctx context.Context) (any, int, error) {
		rows, err := read(ctx)
		if err != nil {
			return nil, 0, err
		}
		out := buildEntries(rows)
		if len(out) == 0 {
			return nil, 0, errNoEntries
		}
		return out, len(out), nil
	})
	if errors.Is(err, errNoEntries) {
		return nil, nil
	}
	if v == nil || err != nil {
		return nil, err
	}
	return v.([]CpeEntry), nil
}
