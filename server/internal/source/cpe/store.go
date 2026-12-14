package cpe

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"slices"
	"strconv"
	"strings"

	"github.com/d-bryan/vulnfeed/server/internal/cache"
	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/source/cpe/sqlitedb"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// ErrUnavailable means the cpe data cannot be read. The API answers it with
// 503, and its text names no path, host, role or password (spec cpe-source,
// "CPE operations need the database"). The text still says "database": the
// API must answer byte for byte as it did before the data moved to
// storage.dir (owned-sqlite-storage O2).
var ErrUnavailable = errors.New("the CPE database is unavailable")

// Store is serve's read side of cpe: one store.Reader per enabled feed, each
// following its feed's published generation under storage.dir
// (owned-sqlite-storage spec section 5). It opens generations read-only and
// never writes to storage.dir. A disabled feed has no reader, so its file is
// never opened, whatever it holds (BR-002).
type Store struct {
	logger *slog.Logger

	feeds   []string                           // the enabled feeds, in feed order
	readers []*store.Reader[*sqlitedb.Queries] // one per feed in feeds

	lists *cache.Lists // the sorted sets the operations read (lists.go)

	// betweenReads, when set, runs in Search between the ranking and the
	// read of the ranked titles' CPEs, with the request's view held. Only
	// this package's tests set it, to publish a generation mid-search.
	betweenReads func()
}

// NewStore returns a store reading cpe's published generations under
// storageDir. It opens nothing, so serve starts before the first ingest and
// with storageDir not yet created. feeds is the sources.cpe snapshot taken
// when serve starts.
func NewStore(storageDir string, feeds config.CPESource, logger *slog.Logger) *Store {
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
		"the cpe data cannot be read; CPE requests answer 503 until the next ingest cpe", "feed", feed)
	return err
}

// empty reports whether no enabled feed is published: the source reads as
// never loaded.
func (v *view) empty() bool { return len(v.handles) == 0 }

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
