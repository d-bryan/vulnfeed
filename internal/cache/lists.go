// Package cache holds the stamp-scoped list cache the cve and cpe modules
// share (ADR-005; lift-shared-module-code design D4). It imports no
// upstream package and no source module. A module stamps its entries either
// from a StampFunc (Get; cve, and cpe until it moves to files) or from the
// generation names it read (GetAt; file-backed modules).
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
// whose data can change without a new fetch time (the cpe module's
// MAX(categorized_cpes.id), fix-api-data-edge-cases D4). Two stamps are
// equal when every part is. A file-backed module (cpe) sets Gen instead: the
// generation names of the files a request read, so a republished file is a
// new stamp.
type Stamp struct {
	At  time.Time
	Seq int64
	Gen string
}

// Equal reports whether s and o name the same state of the data.
func (s Stamp) Equal(o Stamp) bool { return s.At.Equal(o.At) && s.Seq == o.Seq && s.Gen == o.Gen }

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
// replaced is answered from the current entry (see lookupStamped), which belongs to
// a newer generation. A caller that combines the value with other data it
// read under at must compare built with at and, on a mismatch, drop the value
// and compute it uncached, so one response never mixes generations.
func (l *Lists) GetAt(ctx context.Context, at Stamp, key string, build func(context.Context) (any, int, error)) (v any, built Stamp, err error) {
	if v, b, ok := l.lookupStamped(at, key); ok {
		return v, b, nil
	}
	r, err, _ := l.group.Do(key+"@"+at.At.Format(time.RFC3339Nano)+"#"+strconv.FormatInt(at.Seq, 10)+"#"+at.Gen, func() (any, error) {
		if v, b, ok := l.lookupStamped(at, key); ok {
			return stamped{v, b}, nil
		}
		start := time.Now()
		v, n, err := build(context.WithoutCancel(ctx))
		if err != nil {
			return nil, err
		}
		l.cfg.Logger.InfoContext(ctx, "built a "+l.cfg.Label+" list", "entry", key, "count", n, "duration", time.Since(start))
		l.keep(at, key, v)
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

// lookup is lookupStamped without the stamp.
func (l *Lists) lookup(at Stamp, key string) (any, bool) {
	v, _, ok := l.lookupStamped(at, key)
	return v, ok
}

// lookupStamped returns the entry for key under Stamp at, and the stamp the
// entries belong to (at itself unless at was replaced). A stamp the cache has
// not seen drops every entry first. A stamp the cache has already replaced
// belongs to a request that read it before a newer build: it is answered
// from the current entries and never resets them, so the cache only moves
// forward. "Replaced" is the test, not "smaller", so neither a clock that
// steps back nor a falling sequence number can freeze the cache
// (fix-api-data-edge-cases D4). The current entry is at least as new as one
// the request would build, since both come after the load that replaced its
// stamp.
func (l *Lists) lookupStamped(at Stamp, key string) (any, Stamp, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.seen || !at.Equal(l.built) {
		if l.seen && l.replaced(at) {
			v, ok := l.current(key)
			return v, l.built, ok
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
	v, ok := l.current(key)
	return v, l.built, ok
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
