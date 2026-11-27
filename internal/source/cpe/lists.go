package cpe

import (
	"context"
	"errors"
	"fmt"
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

// listStamp reads the cache's stamp as the read-only role: LastFetchedAt
// through upstream's GetFetchMeta, and the highest categorized_cpes id
// through the pool (fix-api-data-edge-cases D4, O4). Every insert that
// commits rows takes new sequence IDs, so the id changes at the insert's own
// commit, even when the load then fails before it records LastFetchedAt: the
// lists never answer from CPEs a committed insert has replaced. "Older"
// means "already replaced" (internal/cache), so a falling id, as when a feed
// is emptied, is still a new stamp.
//
// A missing fetch_meta table means no feed has loaded, which upstream's
// migration makes true of both tables at once. A missing CPE table beside
// existing fetch metadata is a read failure, as in every build of this
// module. An unreachable database is ErrUnavailable (design D6, D9).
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
	// The fetch metadata is there, so a feed has loaded: a missing CPE table
	// now is damage, a read failure and not an empty source
	// (bound-serve-database-access design D7, CR-032).
	seq, err := s.maxID(ctx)
	if err != nil {
		return cache.Stamp{}, false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, "cpe row stamp")
	}
	return cache.Stamp{At: meta.LastFetchedAt, Seq: seq}, true, nil
}

// maxID reads the highest id of the CPE table, 0 when it is empty: a
// primary-key index lookup. Table and column come from upstream's model
// (table.go; TestCpeTableName).
func (s *Store) maxID(ctx context.Context) (int64, error) {
	n, err := tableNames()
	if err != nil {
		return 0, err
	}
	pool, err := s.pool.Get(ctx)
	if err != nil {
		return 0, err
	}
	var maxID int64
	q := fmt.Sprintf("SELECT COALESCE(MAX(%s), 0) FROM %s", id(n.id), id(n.table))
	if err := pool.QueryRow(ctx, q).Scan(&maxID); err != nil {
		return 0, err
	}
	return maxID, nil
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
	return listEntries(ctx, s.lists, vendor, product, func(ctx context.Context) ([]cpeRow, error) {
		return s.entries(ctx, vendor, product)
	})
}

// errNoEntries is the build's answer for a pair with no CPE. The cache keeps
// no failed build, so an unknown pair leaves nothing behind: a client that
// asks for many made-up pairs cannot fill the LRU with empty lists
// (spec cpe-source, "Pair path value limits"; harden-serve-http design D4).
var errNoEntries = errors.New("no CPE for the pair")

// listEntries is ListEntries' cached read: read supplies the rows of the
// pair when the cache has no list for it, and an empty list is not kept.
func listEntries(ctx context.Context, lists *cache.Lists, vendor, product string,
	read func(context.Context) ([]cpeRow, error),
) ([]CpeEntry, error) {
	v, err := lists.Get(ctx, pairKey(vendor, product), func(ctx context.Context) (any, int, error) {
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
