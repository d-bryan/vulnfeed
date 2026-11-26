package cpe

import (
	"container/list"
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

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

// stampFunc reads the source's fetch_meta.LastFetchedAt. migrated is false
// while no feed has ever loaded, so the schema has no tables.
type stampFunc func(ctx context.Context) (at time.Time, migrated bool, err error)

// lists is serve's in-memory cache of the sorted sets the CPE operations
// read (ADR-005; design D6), copied in kind from the cve module's (design
// D16). Every entry belongs to one LastFetchedAt: when that changes, every
// entry is dropped. Entries are built on first use, one build per key at a
// time; failed builds are not kept. Nothing refreshes on a timer (NFR-008).
type lists struct {
	logger *slog.Logger
	stamp  stampFunc
	group  singleflight.Group

	mu    sync.Mutex
	built time.Time                // the LastFetchedAt the entries belong to
	fixed map[string]any           // pairs and titles
	pair  map[string]*list.Element // per-pair lists, values *pairEntry
	order *list.List               // per-pair lists, most recently used first
}

type pairEntry struct {
	key   string
	value any
}

func newLists(logger *slog.Logger, stamp stampFunc) *lists {
	return &lists{logger: logger, stamp: stamp, fixed: map[string]any{}, pair: map[string]*list.Element{}, order: list.New()}
}

// get returns the entry key, building it with build when this
// LastFetchedAt has none. A never-migrated schema gives nil and builds
// nothing; a stamp error (ErrUnavailable included) is returned as it is.
// build runs without the request's cancellation, because requests waiting
// on the same build share its result.
func (l *lists) get(ctx context.Context, key string, build func(context.Context) (any, int, error)) (any, error) {
	at, migrated, err := l.stamp(ctx)
	if err != nil {
		return nil, err
	}
	if !migrated {
		return nil, nil
	}
	if v, ok := l.lookup(at, key); ok {
		return v, nil
	}
	v, err, _ := l.group.Do(key+"@"+at.Format(time.RFC3339Nano), func() (any, error) {
		if v, ok := l.lookup(at, key); ok {
			return v, nil
		}
		start := time.Now()
		v, n, err := build(context.WithoutCancel(ctx))
		if err != nil {
			return nil, err
		}
		l.logger.InfoContext(ctx, "built a CPE list", "entry", key, "count", n, "duration", time.Since(start))
		l.keep(at, key, v)
		return v, nil
	})
	return v, err
}

// lookup returns the entry for key under LastFetchedAt at. A stamp other
// than the entries' own drops them all first.
func (l *lists) lookup(at time.Time, key string) (any, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !at.Equal(l.built) {
		l.fixed = map[string]any{}
		l.pair = map[string]*list.Element{}
		l.order.Init()
		l.built = at
	}
	if e, ok := l.pair[key]; ok {
		l.order.MoveToFront(e)
		return e.Value.(*pairEntry).value, true
	}
	v, ok := l.fixed[key]
	return v, ok
}

// keep stores a built entry, unless the entries have moved on to another
// LastFetchedAt while it was built.
func (l *lists) keep(at time.Time, key string, v any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !at.Equal(l.built) {
		return
	}
	if !strings.HasPrefix(key, pairPrefix) {
		l.fixed[key] = v
		return
	}
	l.pair[key] = l.order.PushFront(&pairEntry{key: key, value: v})
	for l.order.Len() > pairListsMax {
		oldest := l.order.Back()
		l.order.Remove(oldest)
		delete(l.pair, oldest.Value.(*pairEntry).key)
	}
}

// listStamp reads LastFetchedAt through upstream's GetFetchMeta, as the
// read-only role. A missing table means no feed has loaded; an unreachable
// database is ErrUnavailable (design D6, D9).
func (s *Store) listStamp(ctx context.Context) (time.Time, bool, error) {
	drv, err := s.drv.Get()
	if err != nil {
		return time.Time{}, false, err
	}
	meta, err := drv.GetFetchMeta()
	switch {
	case db.IsUndefinedTable(err):
		return time.Time{}, false, nil
	case err != nil:
		return time.Time{}, false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, "cpe fetch metadata")
	}
	return meta.LastFetchedAt, true, nil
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
	v, err := s.lists.get(ctx, pairsKey, func(ctx context.Context) (any, int, error) {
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
	v, err := s.lists.get(ctx, pairKey(vendor, product), func(ctx context.Context) (any, int, error) {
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
