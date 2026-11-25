package cve

import (
	"errors"
	"fmt"
	"log/slog"
	"sync"

	cvedb "github.com/vulsio/go-cve-dictionary/db"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
)

// ErrUnavailable means the cve database cannot be reached. The API answers
// it with 503, and its text names no host, role or password (spec
// cve-source, "CVE endpoints need the database").
var ErrUnavailable = errors.New("the CVE database is unavailable")

// Store is serve's read side of the cve schema: it opens upstream's driver
// through the read-only role with OpenDB only, never NewDB or MigrateDB
// (ADR-001; spike S4 decision D1; design D4).
type Store struct {
	dsn    string
	feeds  config.CVESource
	logger *slog.Logger
	open   func(dsn string) (cvedb.DB, error)

	mu  sync.Mutex
	drv cvedb.DB
}

// NewStore returns a store reading the cve schema through serveDSN, the
// read-only role's connection string. It opens nothing: the driver opens on
// the first request that needs it, so serve starts while PostgreSQL is down
// (design D4). feeds is the sources.cve snapshot taken when serve starts
// (design D6).
func NewStore(serveDSN string, feeds config.CVESource, logger *slog.Logger) (*Store, error) {
	dsn, err := db.SourceDSN(serveDSN, schema)
	if err != nil {
		return nil, err
	}
	return newStore(dsn, feeds, logger, openReadOnly), nil
}

func newStore(dsn string, feeds config.CVESource, logger *slog.Logger, open func(string) (cvedb.DB, error)) *Store {
	return &Store{dsn: dsn, feeds: feeds, logger: logger.With("source", Name), open: open}
}

// openReadOnly builds the driver with upstream's own newDB and opens it.
// Upstream's gorm.Open pings, so this fails while PostgreSQL is down.
func openReadOnly(dsn string) (cvedb.DB, error) {
	drv, err := newDB(dialect)
	if err != nil {
		return nil, err
	}
	if err := drv.OpenDB(dialect, dsn, false, cvedb.Option{}); err != nil {
		return nil, err
	}
	return drv, nil
}

// driver returns the open driver, opening it first if needed. A failed
// open returns ErrUnavailable and is retried on the next call; a
// successful one is kept (design D4).
func (s *Store) driver() (cvedb.DB, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.drv != nil {
		return s.drv, nil
	}
	drv, err := s.open(s.dsn)
	if err != nil {
		s.logger.Error("cannot open the cve database; CVE requests answer 503 until it opens", "error", openCause(err))
		return nil, ErrUnavailable
	}
	s.drv = drv
	return drv, nil
}

// openCause drops upstream's outer message, which repeats the DSN with its
// password ("Failed to open DB. dbtype: %s, dbpath: %s, err: %w" at
// v0.16.2), and keeps the driver's cause, which names neither.
func openCause(err error) string {
	if cause := errors.Unwrap(err); cause != nil {
		return cause.Error()
	}
	return fmt.Sprintf("%T", err)
}

// Close closes the driver if it was opened.
func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.drv != nil {
		if err := s.drv.CloseDB(); err != nil {
			s.logger.Warn("close the cve database", "error", openCause(err))
		}
		s.drv = nil
	}
}
