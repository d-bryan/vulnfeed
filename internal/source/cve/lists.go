package cve

import (
	"context"
	"log/slog"

	"github.com/d-bryan/vulnfeed/internal/cache"
)

// cpeListsMax bounds the per-CPE ID lists kept at once; the least recently
// used one goes first (add-cursor-pagination design D1, D4). A list holds
// IDs only.
const cpeListsMax = 128

// The cache keys: the ID set, one per advisory feed, and one per CPE.
const (
	idsKey = "ids"
	// advisoriesPrefix starts the key of one advisory feed's list.
	advisoriesPrefix = "advisories:"
	// cpePrefix starts the key of one CPE's ID list.
	cpePrefix = "cpe:"
)

// cpeKey is the cache key of one CPE's ID list.
func cpeKey(uri string) string { return cpePrefix + uri }

// newLists returns the cve module's list cache: per-CPE ID lists in the
// bounded LRU, the ID set and the advisory lists fixed (add-cve-module D1;
// the shared cache, lift-shared-module-code design D4). Every entry is
// stamped by the generations of the view it was read through (view.stamp),
// so a republished feed is a new stamp and no list outlives the files it
// was read from (spec section 5, "List caches").
func newLists(logger *slog.Logger) *cache.Lists {
	return cache.NewLists(cache.Config{Logger: logger, LRUPrefix: cpePrefix, LRUMax: cpeListsMax, Label: "CVE", Older: olderStamp})
}

// olderStamp is the list cache's order on view stamps (cache.Config.Older):
// at is behind built unless it is at least as new on every feed, by each
// feed's install number (store.Handle.Installed). A tuple older on one feed
// and newer on another is behind too: only a tuple that has caught up on
// every feed moves the cache, so it moves forward only. ingest cve publishes
// its eight feeds one after another, so a view taken between two of them is
// such an intermediate tuple. Install numbers, not generation names, give
// the order, since two publishes of one feed in one second have names that
// sort by their random suffix.
//
// A feed with nothing published has 0, the oldest. The cost: should a
// published feed's CURRENT go away (ingest never removes one; an operator
// deleting the item directory would), every later view is behind the
// cache, and each list is built uncached on every request until the feed is
// published again or serve restarts.
func olderStamp(at, built cache.Stamp) bool {
	for i, b := range built.Order {
		var a uint64
		if i < len(at.Order) {
			a = at.Order[i]
		}
		if a < b {
			return true
		}
	}
	return false
}

// ListIDs returns, in numeric order, the IDs of every CVE an enabled feed
// has (spec cve-source, "List CVE IDs"), from the list cache (design D1,
// D3). With cpe set it returns the CVEs matching that CPE instead (design
// D4). Nothing published gives an empty list; a generation that cannot be
// read gives ErrUnavailable. The slice is shared: callers must not change
// it.
func (s *Store) ListIDs(ctx context.Context, cpe string) ([]string, error) {
	v, err := s.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer v.release()
	// An empty list, not nil, so the page answers items [] as it did
	// before the data moved (the parity goldens).
	if v.empty() {
		return []string{}, nil
	}
	if cpe != "" {
		return s.cpeList(ctx, v, cpe, false)
	}
	// The cache answers a view whose stamp it has replaced from the current,
	// newer entry, and builds for an unseen older view uncached: either way
	// the response is one generation tuple's.
	ids, _, err := s.lists.GetAt(ctx, v.stamp(), idsKey, func(ctx context.Context) (any, int, error) {
		ids, err := v.ids(ctx)
		if err != nil {
			return nil, 0, err
		}
		return ids, len(ids), nil
	})
	if err != nil {
		return nil, err
	}
	return ids.([]string), nil
}
