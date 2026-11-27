package cpe

import (
	"context"
	"log/slog"

	cpedb "github.com/vulsio/go-cpe-dictionary/db"
	"github.com/vulsio/go-cpe-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/cache"
	"github.com/d-bryan/vulnfeed/internal/db"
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
// cache, lift-shared-module-code design D4).
func newLists(logger *slog.Logger, stamp cache.StampFunc) *cache.Lists {
	return cache.NewLists(cache.Config{Logger: logger, Stamp: stamp, LRUPrefix: pairPrefix, LRUMax: pairListsMax, Label: "CPE"})
}

// listStamp reads LastFetchedAt through upstream's GetFetchMeta, as the
// read-only role. A missing table means no feed has loaded; an unreachable
// database is ErrUnavailable (design D6, D9).
func (s *Store) listStamp(ctx context.Context) (cache.Stamp, bool, error) {
	var meta *models.FetchMeta
	err := s.drv.Do(ctx, func(drv cpedb.DB) error {
		var err error
		meta, err = drv.GetFetchMeta()
		return err
	})
	switch {
	case db.IsUndefinedTable(err):
		return cache.Stamp{}, false, nil
	case err != nil:
		return cache.Stamp{}, false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, "cpe fetch metadata")
	}
	return cache.Stamp{At: meta.LastFetchedAt}, true, nil
}

// ListPairs returns, in pairOrder, every vendor/product pair with a CPE in
// an enabled feed (spec cpe-source, "List CPE vendor/product pairs"), from
// the cache. A never-loaded source, or no enabled feed, gives none; an
// unreachable database gives ErrUnavailable. The slice is shared: callers
// must not change it.
func (s *Store) ListPairs(ctx context.Context) ([]CpeVendorProduct, error) {
	if len(s.enabledTypes()) == 0 {
		return nil, nil
	}
	v, err := s.lists.Get(ctx, pairsKey, func(ctx context.Context) (any, int, error) {
		rows, err := s.pairs(ctx)
		if err != nil {
			return nil, 0, err
		}
		out := buildPairs(rows)
		return out, len(out), nil
	})
	if v == nil || err != nil {
		return nil, err
	}
	return v.([]CpeVendorProduct), nil
}

// ListEntries returns, in entryOrder, the CPEs of enabled feeds for one
// exact vendor/product pair (spec cpe-source, "List the CPEs of a pair"),
// from the cache. An unknown pair gives none. The slice is shared: callers
// must not change it.
func (s *Store) ListEntries(ctx context.Context, vendor, product string) ([]CpeEntry, error) {
	if len(s.enabledTypes()) == 0 {
		return nil, nil
	}
	v, err := s.lists.Get(ctx, pairKey(vendor, product), func(ctx context.Context) (any, int, error) {
		rows, err := s.entries(ctx, vendor, product)
		if err != nil {
			return nil, 0, err
		}
		out := buildEntries(rows)
		return out, len(out), nil
	})
	if v == nil || err != nil {
		return nil, err
	}
	return v.([]CpeEntry), nil
}
