// Package cache holds the stamp-scoped list cache the cve and cpe modules
// share (ADR-005; lift-shared-module-code design D4). It imports no
// upstream package and no source module. A module stamps its entries either
// from a StampFunc (Get) or from the generation names it read (GetAt;
// the file-backed modules, cve and cpe).
package cache

import (
	"container/list"
	"context"
	"errors"
	"log/slog"
	"strconv"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// Stamp says which state of a source's data a cache entry belongs to: the
// source's fetch_meta.LastFetchedAt, plus a sequence number for a module
// whose data can change without a new fetch time (fix-api-data-edge-cases
// D4; cpe used MAX(categorized_cpes.id) while it was on PostgreSQL). Two
// stamps are equal when every part is. A file-backed module (cve, cpe) sets Gen
// instead: the generation names of the files a request read, so a
// republished file is a new stamp.
//
// Order orders stamps without naming them: only Config.Older reads it, and
// it takes no part in Equal. cve and cpe set one install number per enabled feed
// (store.Handle.Installed, 0 for a feed with nothing published), because
// generation names do not sort in publish order.
type Stamp struct {
	At    time.Time
	Seq   int64
	Gen   string
	Order []uint64
}

// Equal reports whether s and o name the same state of the data.
func (s Stamp) Equal(o Stamp) bool { return s.At.Equal(o.At) && s.Seq == o.Seq && s.Gen == o.Gen }

// OlderByOrder is the Config.Older a file-backed module passes (cve, cpe):
// at is behind built unless it is at least as new on every feed, by each
// feed's install number in Stamp.Order (store.Handle.Installed, at the
// feed's index among the module's enabled feeds). Generation order comes
// from Handle.Installed, not from generation names, since two publishes of
// one feed in one second have names that sort by their random suffix; so a
// list built on an older view never replaces a newer one.
//
// A tuple older on one feed and newer on another is behind too: an ingest
// run publishes its feeds one after another, and a view taken between two
// of them must not reset the cache. Only a tuple that has caught up on
// every feed moves it, so it moves forward only. A number missing from at
// counts as 0, the oldest, as does a feed with nothing published. The
// cost: should a published feed's CURRENT go away (ingest never removes
// one; an operator deleting the item directory would), every later view is
// behind the cache, and each list is built uncached on every request until
// the feed is published again or serve restarts.
func OlderByOrder(at, built Stamp) bool {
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

// StampFunc reads a source's current Stamp. migrated is false while no feed
// has ever loaded, so the schema has no tables.
type StampFunc func(ctx context.Context) (stamp Stamp, migrated bool, err error)

// Config sets up a cache for one module.
type Config struct {
	Logger *slog.Logger
	Stamp  StampFunc
	// LRUPrefix starts the keys kept in the least-recently-used part, such as
	// "cpe:" for one CPE's ID list; every other key is a fixed entry.
	LRUPrefix string
	// LRUMax bounds the LRU entries kept at once.
	LRUMax int
	// Label names the module in the build log, such as "CVE".
	Label string
	// Older, when set, reports whether a stamp the cache has not seen is
	// older than the one its entries belong to. Such a stamp neither resets
	// the cache nor is kept: its value is built for the caller alone. It
	// must answer true for stamps it cannot order (newer on one feed, older
	// on another), so only a stamp at least as new on every feed moves the
	// cache; OlderByOrder is that order for a file-backed module. nil keeps
	// the order-free rule: every unseen stamp resets.
	Older func(at, built Stamp) bool
}

// Lists is serve's in-memory cache of the sorted sets a module's list
// operations page. Every entry belongs to one Stamp: when that
// changes, every entry is dropped. Entries are built on first use, one build
// per key at a time; failed builds are not kept. Nothing refreshes on a
// timer (NFR-008).
type Lists struct {
	cfg   Config
	group singleflight.Group

	mu    sync.Mutex
	built Stamp                    // the Stamp the entries belong to
	seen  bool                     // built has been set
	old   []Stamp                  // the last replacedMax stamps built replaced, oldest first
	fixed map[string]any           // keys without LRUPrefix
	lru   map[string]*list.Element // keys with LRUPrefix, values *lruEntry
	order *list.List               // LRU keys, most recently used first
}

// replacedMax is how many replaced stamps the cache remembers.
const replacedMax = 8

type lruEntry struct {
	key   string
	value any
}

// NewLists returns an empty cache.
func NewLists(cfg Config) *Lists {
	return &Lists{cfg: cfg, fixed: map[string]any{}, lru: map[string]*list.Element{}, order: list.New()}
}

// Get returns the entry key, building it with build when this Stamp
// has none. A never-migrated schema gives nil and builds nothing; a stamp
// error (the module's unavailable sentinel included) is returned as it is.
// build runs without the request's cancellation, because requests waiting on
// the same build share its result. A cache made without Config.Stamp, for use
// through GetAt only, returns errNoStamp.
func (l *Lists) Get(ctx context.Context, key string, build func(context.Context) (any, int, error)) (any, error) {
	if l.cfg.Stamp == nil {
		return nil, errNoStamp
	}
	at, migrated, err := l.cfg.Stamp(ctx)
	if err != nil {
		return nil, err
	}
	if !migrated {
		return nil, nil
	}
	v, _, err := l.GetAt(ctx, at, key, build)
	return v, err
}

var errNoStamp = errors.New("list cache has no stamp function; use GetAt")

// GetAt is Get with the stamp supplied by the caller, who already knows the
// data is loaded (a file-backed module takes it from the generations it
// opened). built is the stamp the returned value was built under.
//
// built can differ from at: a caller holding a stamp the cache has already
// replaced is answered from the current entry (see lookupStamped), which
// belongs to a newer generation. A caller that combines the value with other
// data it read under at must compare built with at and, on a mismatch, drop
// the value and compute it uncached, so one response never mixes
// generations. A caller holding an unseen stamp that Config.Older places
// behind the cache's gets a value built for it alone, at its own stamp: it
// is never kept and never resets the cache.
func (l *Lists) GetAt(ctx context.Context, at Stamp, key string, build func(context.Context) (any, int, error)) (v any, built Stamp, err error) {
	if v, b, ok, _ := l.lookupStamped(at, key); ok {
		return v, b, nil
	}
	r, err, _ := l.group.Do(key+"@"+at.At.Format(time.RFC3339Nano)+"#"+strconv.FormatInt(at.Seq, 10)+"#"+at.Gen, func() (any, error) {
		v, b, ok, behind := l.lookupStamped(at, key)
		if ok {
			return stamped{v, b}, nil
		}
		start := time.Now()
		v, n, err := build(context.WithoutCancel(ctx))
		if err != nil {
			return nil, err
		}
		l.cfg.Logger.InfoContext(ctx, "built a "+l.cfg.Label+" list", "entry", key, "count", n, "duration", time.Since(start))
		if !behind {
			l.keep(at, key, v)
		}
		return stamped{v, at}, nil
	})
	if err != nil {
		return nil, Stamp{}, err
	}
	s := r.(stamped)
	return s.v, s.at, nil
}

// stamped is a value with the stamp it was built under.
type stamped struct {
	v  any
	at Stamp
}

// lookupStamped returns the entry for key under Stamp at, and the stamp the
// entries belong to (at itself unless at is behind them). behind reports
// that at is not the entries' stamp and must not reset them, so a value
// built for it must not be kept.
//
// A stamp the cache has already replaced belongs to a request that read it
// before a newer build: it is answered from the current entries and never
// resets them, so the cache only moves forward. Without Config.Older,
// "replaced" is the only test, not "smaller", so neither a clock that steps
// back nor a falling sequence number can freeze the cache
// (fix-api-data-edge-cases D4); every other unseen stamp drops every entry
// first. The current entry is at least as new as one the request would
// build, since both come after the load that replaced its stamp.
//
// With Config.Older, an unseen stamp it places behind the entries' (one
// read before the cache's stamp, but never looked up until now, such as
// the tuple a view takes between two feeds' publishes in one ingest cpe
// run) is behind too, with no entry: deciding it here, under mu, leaves no
// window for a reset between the check and the lookup. Resetting to it
// would push the newer stamp into the replaced list, and every request on
// the newer stamp would then be answered from the older entries until the
// next ingest.
func (l *Lists) lookupStamped(at Stamp, key string) (v any, built Stamp, ok, behind bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.seen || !at.Equal(l.built) {
		if l.seen && l.replaced(at) {
			v, ok = l.current(key)
			return v, l.built, ok, true
		}
		if l.seen && l.cfg.Older != nil && l.cfg.Older(at, l.built) {
			return nil, l.built, false, true
		}
		if l.seen {
			l.old = append(l.old, l.built)
			if len(l.old) > replacedMax {
				l.old = l.old[len(l.old)-replacedMax:]
			}
		}
		l.fixed = map[string]any{}
		l.lru = map[string]*list.Element{}
		l.order.Init()
		l.built, l.seen = at, true
	}
	v, ok = l.current(key)
	return v, l.built, ok, false
}

// replaced reports whether the cache has moved past at. Callers hold mu.
func (l *Lists) replaced(at Stamp) bool {
	for _, o := range l.old {
		if o.Equal(at) {
			return true
		}
	}
	return false
}

// current returns the entry for key under the entries' own stamp. Callers
// hold mu.
func (l *Lists) current(key string) (any, bool) {
	if e, ok := l.lru[key]; ok {
		l.order.MoveToFront(e)
		return e.Value.(*lruEntry).value, true
	}
	v, ok := l.fixed[key]
	return v, ok
}

// keep stores a built entry, unless the entries have moved on to another
// Stamp while it was built.
func (l *Lists) keep(at Stamp, key string, v any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.seen || !at.Equal(l.built) {
		return
	}
	if !strings.HasPrefix(key, l.cfg.LRUPrefix) {
		l.fixed[key] = v
		return
	}
	l.lru[key] = l.order.PushFront(&lruEntry{key: key, value: v})
	for l.order.Len() > l.cfg.LRUMax {
		oldest := l.order.Back()
		l.order.Remove(oldest)
		delete(l.lru, oldest.Value.(*lruEntry).key)
	}
}
