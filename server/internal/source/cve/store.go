package cve

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"golang.org/x/sync/errgroup"

	"github.com/d-bryan/vulnfeed/server/internal/api"
	"github.com/d-bryan/vulnfeed/server/internal/cache"
	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/source/cve/sqlitedb"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// ErrUnavailable means the cve data cannot be read. The API answers it with
// 503, and its text names no path, host, role or password (spec cve-source,
// "CVE endpoints need the database"). The text still says "database": the
// API must answer byte for byte as it did before the data moved to
// storage.dir (owned-sqlite-storage O2).
var ErrUnavailable = errors.New("the CVE database is unavailable")

// Store is serve's read side of cve: one store.Reader per enabled feed, each
// following its feed's published generation under storage.dir
// (owned-sqlite-storage spec section 5). It opens generations read-only and
// never writes to storage.dir. A disabled feed has no reader, so its file is
// never opened, whatever it holds (BR-002; design D6).
type Store struct {
	logger *slog.Logger

	feeds   []string                           // the enabled feeds, in feed order
	readers []*store.Reader[*sqlitedb.Queries] // one per feed in feeds

	lists *cache.Lists // the sorted sets the list operations page (lists.go)

	// betweenReads, when set, runs in CpePage between the read of the CPE's
	// ID list and the reads of the picked IDs' details, with the request's
	// view held. Only this package's tests set it, to publish mid-request.
	betweenReads func()
	// beforeDetail, when set, runs at the start of every detail read and
	// fails it with its error. Only this package's tests set it, to watch
	// the batch fan-out and to make a read fail or panic.
	beforeDetail func(id string) error
}

// NewStore returns a store reading cve's published generations under
// storageDir. It opens nothing, so serve starts before the first ingest and
// with storageDir not yet created. feeds is the sources.cve snapshot taken
// when serve starts (design D6).
func NewStore(storageDir string, feeds config.CVESource, logger *slog.Logger) *Store {
	s := &Store{logger: logger.With("source", Name)}
	s.lists = newLists(s.logger)
	prepare := func(ctx context.Context, conn *sql.DB) (*sqlitedb.Queries, error) { return sqlitedb.Prepare(ctx, conn) }
	for _, it := range NewSource(feeds).Items() {
		if !it.Enabled {
			continue
		}
		s.feeds = append(s.feeds, it.Feed)
		s.readers = append(s.readers, store.NewReader[*sqlitedb.Queries](storageDir, Name, storeItem(it.Feed), storeSchemaVersion, prepare))
	}
	return s
}

// enabled reports whether feed is on in the sources.cve snapshot.
func (s *Store) enabled(feed string) bool { return slices.Contains(s.feeds, feed) }

// view is what one request reads: a handle on the current generation of
// each enabled feed that has one, in feed order. Every read of the request
// goes through it, so the request sees one generation of each feed, whole,
// whatever is published meanwhile.
type view struct {
	s       *Store
	feeds   []string
	handles []*store.Handle[*sqlitedb.Queries]
}

// acquire takes a view of the current generations. A feed with nothing
// published is left out. Any other failure releases what was taken and
// becomes the request's error (readFailure).
func (s *Store) acquire(ctx context.Context) (*view, error) {
	v := &view{s: s}
	for i, r := range s.readers {
		h, err := r.Acquire(ctx)
		if errors.Is(err, store.ErrNotPublished) {
			continue
		}
		if err != nil {
			v.release()
			return nil, s.readFailure(ctx, s.feeds[i], err)
		}
		v.feeds = append(v.feeds, s.feeds[i])
		v.handles = append(v.handles, h)
	}
	return v, nil
}

// readFailure maps a failure to read feed's generation: a client that left
// keeps its context error (499); anything else is logged and becomes
// ErrUnavailable (503) until the next ingest (store.ReadOutcome).
func (s *Store) readFailure(ctx context.Context, feed string, err error) error {
	_, err = store.ReadOutcome(ctx, s.logger, ErrUnavailable, err,
		"the cve data cannot be read; CVE requests answer 503 until the next ingest cve", "feed", feed)
	return err
}

// empty reports whether no enabled feed is published: the source reads as
// never loaded.
func (v *view) empty() bool { return len(v.handles) == 0 }

// handle returns the view's handle on feed, if feed is published.
func (v *view) handle(feed string) (*store.Handle[*sqlitedb.Queries], bool) {
	i := slices.Index(v.feeds, feed)
	if i < 0 {
		return nil, false
	}
	return v.handles[i], true
}

// stamp names the generations the view reads, the list cache's stamp
// (spec section 5, "List caches"). Each generation name is quoted, so no
// name can run into the next whatever it holds. Its Order holds each enabled
// feed's install number, at the feed's index in Store.feeds, 0 for a feed
// with nothing published: what cache.OlderByOrder orders views by.
func (v *view) stamp() cache.Stamp {
	parts := make([]string, len(v.handles))
	order := make([]uint64, len(v.s.feeds))
	for i, h := range v.handles {
		parts[i] = v.feeds[i] + "=" + strconv.Quote(h.Meta.Generation)
		order[slices.Index(v.s.feeds, v.feeds[i])] = h.Installed
	}
	return cache.Stamp{Gen: strings.Join(parts, ";"), Order: order}
}

// release gives back every handle of the view.
func (v *view) release() {
	for _, h := range v.handles {
		h.Release()
	}
}

// Get returns what the enabled CVE feeds say about id. found is false when
// no enabled feed has a record for it, including when its only records are
// in disabled feeds, and while nothing is published (spec cve-source, "Get
// a CVE" and "Disabled CVE feeds look empty"; design D6). A generation that
// cannot be read gives ErrUnavailable.
func (s *Store) Get(ctx context.Context, id string) (detail CveDetail, found bool, err error) {
	v, err := s.acquire(ctx)
	if err != nil {
		return CveDetail{}, false, err
	}
	defer v.release()
	if v.empty() {
		return CveDetail{}, false, nil
	}
	d, found, err := v.detail(ctx, id)
	if err != nil || !found {
		return CveDetail{}, false, err
	}
	return mapDetail(d), true, nil
}

// batchConcurrency bounds the detail reads one batch or one by-CPE page
// runs at once (design D7). Each read is one indexed query per enabled feed
// plus decoding.
const batchConcurrency = 8

// Batch returns the known CVEs among ids, in the order each was first
// given; unknown IDs are left out and repeats appear once (spec cve-source,
// "Get CVEs in a batch"; design D7). Every ID is read on one view, so the
// answer holds one generation of each feed. Any read error fails the whole
// batch.
func (s *Store) Batch(ctx context.Context, ids []string) ([]CveDetail, error) {
	var unique []string
	seen := map[string]bool{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}

	v, err := s.acquire(ctx)
	if err != nil {
		return nil, err
	}
	defer v.release()
	if v.empty() {
		return nil, nil
	}

	results := make([]*CveDetail, len(unique))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(batchConcurrency)
	for i, id := range unique {
		g.Go(s.recovered(func() error {
			d, found, err := v.detail(gctx, id)
			if err != nil || !found {
				return err
			}
			m := mapDetail(d)
			results[i] = &m
			return nil
		}))
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	var out []CveDetail
	for _, r := range results {
		if r != nil {
			out = append(out, *r)
		}
	}
	return out, nil
}

// CpePage returns one page of the CVEs matching cpe, for listCvesByCpe: on
// one view it takes cpe's ID list from the cache, lets pick (the handler's
// api.Paginate) choose the page, and reads the picked IDs' details, each
// keeping only the enabled-feed records that match cpe (spec cve-source,
// "List CVEs by CPE"). A pick error is returned unchanged, so a bad cursor
// stays a 422.
//
// The list and the details come from the same generations: a list the
// cache answers from a newer view than this one is computed again,
// uncached, on this view (owned-sqlite-storage carry e).
func (s *Store) CpePage(ctx context.Context, cpe string, pick func(ids []string) (api.Page[string], error)) (api.Page[CveDetail], error) {
	v, err := s.acquire(ctx)
	if err != nil {
		return api.Page[CveDetail]{}, err
	}
	defer v.release()
	return s.cpePage(ctx, v, cpe, pick)
}

// cpePage is CpePage on view v.
func (s *Store) cpePage(ctx context.Context, v *view, cpe string, pick func(ids []string) (api.Page[string], error)) (api.Page[CveDetail], error) {
	ids := []string{}
	var err error
	if !v.empty() {
		if ids, err = s.cpeList(ctx, v, cpe, true); err != nil {
			return api.Page[CveDetail]{}, err
		}
	}
	page, err := pick(ids)
	if err != nil {
		return api.Page[CveDetail]{}, err
	}
	if s.betweenReads != nil {
		s.betweenReads()
	}

	matched := make([]*CveDetail, len(page.Items))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(batchConcurrency)
	for i, id := range page.Items {
		g.Go(s.recovered(func() error {
			d, found, err := v.cpeDetail(gctx, cpe, id)
			if err != nil || !found {
				return err
			}
			m := mapDetail(d)
			matched[i] = &m
			return nil
		}))
	}
	if err := g.Wait(); err != nil {
		return api.Page[CveDetail]{}, err
	}
	out := make([]CveDetail, 0, len(page.Items))
	for _, d := range matched {
		if d != nil {
			out = append(out, *d)
		}
	}
	return api.Page[CveDetail]{Items: out, NextCursor: page.NextCursor}, nil
}

// Ready reports why an enabled feed's published generation cannot be read,
// for /readyz: the first failing feed, in feed order. A feed not published
// yet is ready, since its reads answer empty; a disabled feed is not read,
// so it is not checked.
func (s *Store) Ready(ctx context.Context) error {
	for _, r := range s.readers {
		if err := r.Check(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Close releases every open generation. Reader.Close reports no error a
// caller could act on.
func (s *Store) Close() {
	for _, r := range s.readers {
		_ = r.Close()
	}
}
