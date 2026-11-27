package cve

import (
	"context"
	"log/slog"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/cache"
	"github.com/d-bryan/vulnfeed/internal/db"
)

// cpeListsMax bounds the per-CPE ID lists kept at once; the least recently
// used one goes first (add-cursor-pagination design D1, D4). A list holds
// IDs only.
const cpeListsMax = 128

// cpePrefix starts the cache key of one CPE's ID list.
const cpePrefix = "cpe:"

// cpeKey is the cache key of one CPE's ID list.
func cpeKey(uri string) string { return cpePrefix + uri }

// newLists returns the cve module's list cache: per-CPE ID lists in the
// bounded LRU, the ID set and the advisory lists fixed (add-cve-module D1;
// the shared cache, lift-shared-module-code design D4).
func newLists(logger *slog.Logger, stamp cache.StampFunc) *cache.Lists {
	return cache.NewLists(cache.Config{Logger: logger, Stamp: stamp, LRUPrefix: cpePrefix, LRUMax: cpeListsMax, Label: "CVE"})
}

// listStamp reads LastFetchedAt through upstream's GetFetchMeta, as the
// read-only role. A missing table means no feed has loaded; an unreachable
// database is ErrUnavailable (design D1, D7).
func (s *Store) listStamp(ctx context.Context) (cache.Stamp, bool, error) {
	var meta *models.FetchMeta
	err := s.drv.Do(ctx, func(drv cvedb.DB) error {
		var err error
		meta, err = drv.GetFetchMeta()
		return err
	})
	switch {
	case db.IsUndefinedTable(err):
		return cache.Stamp{}, false, nil
	case err != nil:
		return cache.Stamp{}, false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, "cve fetch metadata")
	}
	return cache.Stamp{At: meta.LastFetchedAt}, true, nil
}
