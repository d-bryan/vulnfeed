package cve

import (
	"container/list"
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/d-bryan/vulnfeed/internal/db"
)

// cpeListsMax bounds the per-CPE ID lists kept at once; the least recently
// used one goes first (add-cursor-pagination design D1, D4). A list holds
// IDs only.
const cpeListsMax = 128

// cpeKey is the cache key of one CPE's ID list.
func cpeKey(uri string) string { return "cpe:" + uri }

// stampFunc reads the source's fetch_meta.LastFetchedAt. migrated is false
// while no feed has ever loaded, so the schema has no tables.
type stampFunc func(ctx context.Context) (at time.Time, migrated bool, err error)

// lists is serve's in-memory cache of the sorted sets the CVE list
// operations page (ADR-005; design D1). Every entry belongs to one
// LastFetchedAt: when that changes, every entry is dropped. Entries are
// built on first use, one build per key at a time; failed builds are not
// kept. Nothing refreshes on a timer (NFR-008).
type lists struct {
	logger *slog.Logger
	stamp  stampFunc
	group  singleflight.Group

	mu    sync.Mutex
	built time.Time                // the LastFetchedAt the entries belong to
	fixed map[string]any           // ids and advisories:<feed>
	cpe   map[string]*list.Element // per-CPE lists, values *cpeEntry
	order *list.List               // per-CPE lists, most recently used first
}

type cpeEntry struct {
	key   string
	value any
}

func newLists(logger *slog.Logger, stamp stampFunc) *lists {
	return &lists{logger: logger, stamp: stamp, fixed: map[string]any{}, cpe: map[string]*list.Element{}, order: list.New()}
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
		l.logger.InfoContext(ctx, "built a CVE list", "entry", key, "count", n, "duration", time.Since(start))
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
		l.cpe = map[string]*list.Element{}
		l.order.Init()
		l.built = at
	}
	if e, ok := l.cpe[key]; ok {
		l.order.MoveToFront(e)
		return e.Value.(*cpeEntry).value, true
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
	if !isCpeKey(key) {
		l.fixed[key] = v
		return
	}
	l.cpe[key] = l.order.PushFront(&cpeEntry{key: key, value: v})
	for l.order.Len() > cpeListsMax {
		oldest := l.order.Back()
		l.order.Remove(oldest)
		delete(l.cpe, oldest.Value.(*cpeEntry).key)
	}
}

func isCpeKey(key string) bool { return len(key) > 4 && key[:4] == "cpe:" }

// listStamp reads LastFetchedAt through upstream's GetFetchMeta, as the
// read-only role. A missing table means no feed has loaded; an unreachable
// database is ErrUnavailable (design D1, D7).
func (s *Store) listStamp(ctx context.Context) (time.Time, bool, error) {
	drv, err := s.driver()
	if err != nil {
		return time.Time{}, false, err
	}
	meta, err := drv.GetFetchMeta()
	switch {
	case db.IsUndefinedTable(err):
		return time.Time{}, false, nil
	case db.IsUnreachable(err):
		s.logger.ErrorContext(ctx, "the cve database cannot be reached; CVE requests answer 503", "error", err)
		return time.Time{}, false, ErrUnavailable
	case err != nil:
		return time.Time{}, false, fmt.Errorf("read fetch_meta: %w", err)
	}
	return meta.LastFetchedAt, true, nil
}
