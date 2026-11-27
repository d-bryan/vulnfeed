package oval

import (
	"container/list"
	"context"
	"errors"
	"log/slog"
	"sync"
	"time"

	ovalconfig "github.com/vulsio/goval-dictionary/config"
	ovaldb "github.com/vulsio/goval-dictionary/db"
	"golang.org/x/sync/singleflight"
)

// advisoryListsMax bounds the releases whose advisory lists are kept at
// once; the least recently used goes first (design D9). SUSE service packs
// make the key count open-ended.
const advisoryListsMax = 64

// neverLoadedBefore separates a root's load time from goval's answer for a
// missing root, "now minus 100 years", which changes on every call.
var neverLoadedBefore = time.Date(1970, time.January, 1, 0, 0, 0, 0, time.UTC)

// advisoryCache is serve's in-memory cache of each release's sorted
// advisory list (ADR-005; design D9), copied in kind from the cpe module's.
// Each entry belongs to its root's load time: when a release is reloaded,
// its entry is rebuilt; other entries stay. Entries are built on first use,
// one build per key at a time; failed builds are not kept. Nothing
// refreshes on a timer (NFR-008).
type advisoryCache struct {
	logger *slog.Logger
	group  singleflight.Group

	mu      sync.Mutex
	entries map[string]*list.Element // values *advisoryEntry
	order   *list.List               // most recently used first
	total   int                      // the entries' advisoryListBytes, summed
}

type advisoryEntry struct {
	key   string
	stamp time.Time
	items []OvalAdvisoryCves
	size  int // advisoryListBytes(items)
}

// advisoryListBytes estimates the live size of a cached list from its
// entries: 40 bytes per OvalAdvisoryCves (a 16-byte string header and a
// 24-byte slice header), a 16-byte header per CVE ID string, and every
// string's bytes; Go's allocation rounding is not counted. TEST-019 gates
// the caches on it (design D13, owner decision O10): about 111 MB for every
// default release.
func advisoryListBytes(items []OvalAdvisoryCves) int {
	n := 0
	for _, a := range items {
		n += 40 + len(a.AdvisoryID)
		for _, c := range a.CveIDs {
			n += 16 + len(c)
		}
	}
	return n
}

func newAdvisoryCache(logger *slog.Logger) *advisoryCache {
	return &advisoryCache{logger: logger, entries: map[string]*list.Element{}, order: list.New()}
}

// get returns key's list for stamp, building it when the cache holds none
// for that stamp. build runs without the request's cancellation, because
// requests waiting on the same build share its result.
func (c *advisoryCache) get(ctx context.Context, key string, stamp time.Time, build func(context.Context) ([]OvalAdvisoryCves, error)) ([]OvalAdvisoryCves, error) {
	if items, ok := c.lookup(key, stamp); ok {
		return items, nil
	}
	v, err, _ := c.group.Do(key+"@"+stamp.Format(time.RFC3339Nano), func() (any, error) {
		if items, ok := c.lookup(key, stamp); ok {
			return items, nil
		}
		start := time.Now()
		items, err := build(context.WithoutCancel(ctx))
		if err != nil {
			return nil, err
		}
		total := c.keep(key, stamp, items)
		c.logger.InfoContext(ctx, "built an OVAL advisory list", "release", key, "count", len(items),
			"bytes", advisoryListBytes(items), "cacheBytes", total, "duration", time.Since(start))
		return items, nil
	})
	if err != nil {
		return nil, err
	}
	return v.([]OvalAdvisoryCves), nil
}

// lookup returns key's list if it was built for stamp.
func (c *advisoryCache) lookup(key string, stamp time.Time) ([]OvalAdvisoryCves, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	entry := e.Value.(*advisoryEntry)
	if !entry.stamp.Equal(stamp) {
		return nil, false
	}
	c.order.MoveToFront(e)
	return entry.items, true
}

// keep stores key's list for stamp, replacing an older one, evicts the
// least recently used entries beyond advisoryListsMax, and returns the
// cache's estimated size.
func (c *advisoryCache) keep(key string, stamp time.Time, items []OvalAdvisoryCves) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry := &advisoryEntry{key: key, stamp: stamp, items: items, size: advisoryListBytes(items)}
	if e, ok := c.entries[key]; ok {
		c.total -= e.Value.(*advisoryEntry).size
		e.Value = entry
		c.order.MoveToFront(e)
	} else {
		c.entries[key] = c.order.PushFront(entry)
	}
	c.total += entry.size
	for c.order.Len() > advisoryListsMax {
		oldest := c.order.Back()
		c.order.Remove(oldest)
		gone := oldest.Value.(*advisoryEntry)
		delete(c.entries, gone.key)
		c.total -= gone.size
	}
	return c.total
}

// bytes is the cache's estimated size, advisoryListBytes over its lists.
func (c *advisoryCache) bytes() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.total
}

// len is the number of cached lists.
func (c *advisoryCache) len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.order.Len()
}

// Advisories returns the advisories of family's release with their CVE IDs,
// sorted for paging (spec oval-source, "List OVAL advisories"; design D9),
// from the cache. A never-loaded schema or release, and alpine, give an
// empty list; an unconfigured family or release is a NotConfiguredError; an
// unreachable database is ErrUnavailable. The slice is shared: callers must
// not change it.
//
// A list is kept only under a stamp read both before and after its build
// (fix-oval-read-consistency design D3): goval replaces a root in one
// transaction and stamps every load anew, and loads never overlap, so two
// equal readings bracket no commit of that root. A stamp that moved keeps
// nothing and builds once more under the new stamp; a second move answers
// ErrUnavailable (503) and logs a warning naming the release.
func (s *Store) Advisories(ctx context.Context, family, release string) ([]OvalAdvisoryCves, error) {
	gfam, rel, err := s.resolve(family, release)
	if err != nil {
		return nil, err
	}
	stamp, loaded, err := s.stamp(ctx, gfam, rel)
	if err != nil {
		return nil, err
	}
	if !loaded {
		return []OvalAdvisoryCves{}, nil
	}
	key := gfam + "/" + rel
	for range 2 {
		items, err := s.advisories.get(ctx, key, stamp, func(ctx context.Context) ([]OvalAdvisoryCves, error) {
			items, err := s.buildAdvisories(ctx, gfam, rel)
			if err != nil {
				return nil, err
			}
			if s.afterAdvisoryBuild != nil {
				s.afterAdvisoryBuild()
			}
			now, loaded, err := s.stamp(ctx, gfam, rel)
			if err != nil {
				return nil, err
			}
			if !loaded || !now.Equal(stamp) {
				return nil, &stampMovedError{stamp: now, loaded: loaded}
			}
			return items, nil
		})
		var moved *stampMovedError
		if !errors.As(err, &moved) {
			return items, err
		}
		if !moved.loaded {
			return []OvalAdvisoryCves{}, nil
		}
		stamp = moved.stamp
	}
	s.logger.WarnContext(ctx, "an OVAL advisory list changed twice while it was built; the request answers 503", "release", key)
	return nil, ErrUnavailable
}

// stampMovedError is a build whose release stamp changed while it ran: its
// list is not kept. stamp is the new one; loaded is false when the release
// no longer has a root.
type stampMovedError struct {
	stamp  time.Time
	loaded bool
}

func (e *stampMovedError) Error() string { return "the OVAL release was reloaded during the build" }

// stamp returns the release's load time from goval's GetLastModified;
// loaded is false when the schema or the release was never loaded.
func (s *Store) stamp(ctx context.Context, gfam, rel string) (stamp time.Time, loaded bool, err error) {
	loaded, err = s.query(ctx, "advisory list stamp", func(d ovaldb.DB) (err error) {
		stamp, err = d.GetLastModified(gfam, rel)
		return err
	})
	if err != nil || !loaded || stamp.Before(neverLoadedBefore) {
		return time.Time{}, false, err
	}
	return stamp, true, nil
}

// buildAdvisories reads the release's advisory map, Debian's through our
// own read (debian_advisories.go) and the others' through goval's
// GetAdvisories, and sorts it.
func (s *Store) buildAdvisories(ctx context.Context, gfam, rel string) ([]OvalAdvisoryCves, error) {
	var m map[string][]string
	var err error
	if gfam == ovalconfig.Debian {
		m, _, err = s.debianAdvisories(ctx, rel)
	} else {
		_, err = s.query(ctx, "advisories", func(d ovaldb.DB) (err error) {
			m, err = d.GetAdvisories(gfam, rel)
			return err
		})
	}
	if err != nil {
		return nil, err
	}
	return sortAdvisories(m), nil
}
