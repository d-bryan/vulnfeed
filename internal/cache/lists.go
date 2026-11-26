// Package cache holds the stamp-scoped list cache the cve and cpe modules
// share (ADR-005; lift-shared-module-code design D4). It imports no
// upstream package and no source module.
package cache

import (
	"container/list"
	"context"
	"log/slog"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// StampFunc reads a source's fetch_meta.LastFetchedAt. migrated is false
// while no feed has ever loaded, so the schema has no tables.
type StampFunc func(ctx context.Context) (at time.Time, migrated bool, err error)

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
// operations page. Every entry belongs to one LastFetchedAt: when that
// changes, every entry is dropped. Entries are built on first use, one build
// per key at a time; failed builds are not kept. Nothing refreshes on a
// timer (NFR-008).
type Lists struct {
	cfg   Config
	group singleflight.Group

	mu    sync.Mutex
	built time.Time                // the LastFetchedAt the entries belong to
	fixed map[string]any           // keys without LRUPrefix
	lru   map[string]*list.Element // keys with LRUPrefix, values *lruEntry
	order *list.List               // LRU keys, most recently used first
}

type lruEntry struct {
	key   string
	value any
}

// NewLists returns an empty cache.
func NewLists(cfg Config) *Lists {
	return &Lists{cfg: cfg, fixed: map[string]any{}, lru: map[string]*list.Element{}, order: list.New()}
}

// Get returns the entry key, building it with build when this LastFetchedAt
// has none. A never-migrated schema gives nil and builds nothing; a stamp
// error (the module's unavailable sentinel included) is returned as it is.
// build runs without the request's cancellation, because requests waiting on
// the same build share its result.
func (l *Lists) Get(ctx context.Context, key string, build func(context.Context) (any, int, error)) (any, error) {
	at, migrated, err := l.cfg.Stamp(ctx)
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
		l.cfg.Logger.InfoContext(ctx, "built a "+l.cfg.Label+" list", "entry", key, "count", n, "duration", time.Since(start))
		l.keep(at, key, v)
		return v, nil
	})
	return v, err
}

// lookup returns the entry for key under LastFetchedAt at. A stamp other
// than the entries' own drops them all first.
func (l *Lists) lookup(at time.Time, key string) (any, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !at.Equal(l.built) {
		l.fixed = map[string]any{}
		l.lru = map[string]*list.Element{}
		l.order.Init()
		l.built = at
	}
	if e, ok := l.lru[key]; ok {
		l.order.MoveToFront(e)
		return e.Value.(*lruEntry).value, true
	}
	v, ok := l.fixed[key]
	return v, ok
}

// keep stores a built entry, unless the entries have moved on to another
// LastFetchedAt while it was built.
func (l *Lists) keep(at time.Time, key string, v any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if !at.Equal(l.built) {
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
