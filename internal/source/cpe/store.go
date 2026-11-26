package cpe

import (
	"errors"
	"log/slog"

	cpedb "github.com/vulsio/go-cpe-dictionary/db"

	"github.com/d-bryan/vulnfeed/internal/cache"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
)

// ErrUnavailable means the cpe database cannot be reached. The API answers
// it with 503, and its text names no host, role or password (spec
// cpe-source, "CPE operations need the database").
var ErrUnavailable = errors.New("the CPE database is unavailable")

// Store is serve's read side of the cpe schema. It opens upstream's driver
// through the read-only role with OpenDB only, never NewDB or MigrateDB
// (ADR-001; spike S4 decision D1; design D4), and reads the CPE rows through
// a read-only pool (design D5).
type Store struct {
	feeds  config.CPESource
	logger *slog.Logger

	// drv and pool open on first use and retry after a failure
	// (lift-shared-module-code design D3).
	drv  *db.LazyDriver[cpedb.DB]
	pool *db.LazyPool // the narrow reads (rows.go)

	lists *cache.Lists // the sorted sets the operations read (lists.go)
}

// NewStore returns a store reading the cpe schema through serveDSN, the
// read-only role's connection string. It opens nothing: the driver and the
// pool open on the first request that needs them, so serve starts while
// PostgreSQL is down (design D4). feeds is the sources.cpe snapshot taken
// when serve starts (design D9).
func NewStore(serveDSN string, feeds config.CPESource, logger *slog.Logger) (*Store, error) {
	dsn, err := db.SourceDSN(serveDSN, schema)
	if err != nil {
		return nil, err
	}
	return newStore(dsn, feeds, logger, openReadOnly), nil
}

func newStore(dsn string, feeds config.CPESource, logger *slog.Logger, open func(string) (cpedb.DB, error)) *Store {
	s := &Store{feeds: feeds, logger: logger.With("source", Name)}
	s.drv = db.NewLazyDriver(dsn, open, schema, ErrUnavailable, s.logger)
	s.pool = db.NewLazyPool(dsn, schema)
	s.lists = newLists(s.logger, s.listStamp)
	return s
}

// openReadOnly builds the driver with upstream's own newDB and opens it.
// Upstream's gorm.Open pings, so this fails while PostgreSQL is down.
func openReadOnly(dsn string) (cpedb.DB, error) {
	drv, err := newDB(dialect)
	if err != nil {
		return nil, err
	}
	if err := drv.OpenDB(dialect, dsn, false, cpedb.Option{}); err != nil {
		return nil, err
	}
	return drv, nil
}

// enabledTypes lists the fetch types of the feeds enabled in the
// sources.cpe snapshot, in feed order. The reads keep only rows of these
// types, whatever rows remain from earlier loads (BR-002; design D9).
func (s *Store) enabledTypes() []string {
	var out []string
	for _, f := range []struct {
		feed string
		on   bool
	}{
		{FeedNVD, s.feeds.NVD},
		{FeedVuls, s.feeds.Vuls},
		{FeedJVN, s.feeds.JVN},
	} {
		if f.on {
			out = append(out, string(fetchTypes[f.feed]))
		}
	}
	return out
}

// Close closes the driver and the pool if they were opened.
func (s *Store) Close() {
	s.drv.Close()
	s.pool.Close()
}
