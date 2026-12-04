package oval

import (
	"container/list"
	"context"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// advisoryListsMax bounds the releases whose advisory lists are kept at
// once; the least recently used goes first (design D9). SUSE service packs
// make the key count open-ended.
const advisoryListsMax = 64

// advisoryCache is serve's in-memory cache of each release's sorted
// advisory list (ADR-005; design D9), copied in kind from the cpe module's.
// Each entry belongs to the generation it was built from, its stamp (spec
// section 5, "List caches"): when the release's item publishes another, its
// entry is rebuilt; other entries stay. A generation never changes once
// published, so a stamp cannot lag a load. Entries are built on first use,
// one build per key and stamp at a time; failed builds are not kept.
// Nothing refreshes on a timer (NFR-008).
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
	stamp string // the generation's file name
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
func (c *advisoryCache) get(ctx context.Context, key, stamp string, build func(context.Context) ([]OvalAdvisoryCves, error)) ([]OvalAdvisoryCves, error) {
	if items, ok := c.lookup(key, stamp); ok {
		return items, nil
	}
	v, err, _ := c.group.Do(key+"@"+stamp, func() (any, error) {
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
func (c *advisoryCache) lookup(key, stamp string) ([]OvalAdvisoryCves, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	entry := e.Value.(*advisoryEntry)
	if entry.stamp != stamp {
		return nil, false
	}
	c.order.MoveToFront(e)
	return entry.items, true
}

// keep stores key's list for stamp, replacing an older one, evicts the
// least recently used entries beyond advisoryListsMax, and returns the
// cache's estimated size.
func (c *advisoryCache) keep(key, stamp string, items []OvalAdvisoryCves) int {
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
