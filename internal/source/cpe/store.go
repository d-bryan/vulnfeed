package cpe

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	cpedb "github.com/vulsio/go-cpe-dictionary/db"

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
	dsn    string
	feeds  config.CPESource
	logger *slog.Logger
	open   func(dsn string) (cpedb.DB, error)

	mu   sync.Mutex
	drv  cpedb.DB
	pool *pgxpool.Pool // the narrow reads (rows.go), opened on first use

	lists *lists // the sorted sets the operations read (lists.go)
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
	s := &Store{dsn: dsn, feeds: feeds, logger: logger.With("source", Name), open: open}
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

// driver returns the open driver, opening it first if needed. A failed
// open returns ErrUnavailable and is retried on the next call; a
// successful one is kept (design D4).
func (s *Store) driver() (cpedb.DB, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.drv != nil {
		return s.drv, nil
	}
	drv, err := s.open(s.dsn)
	if err != nil {
		s.logger.Error("cannot open the cpe database; CPE requests answer 503 until it opens", "error", openCause(err))
		return nil, ErrUnavailable
	}
	s.drv = drv
	return drv, nil
}

// readPool returns the pool for the narrow reads, opening it first if
// needed. pgxpool connects lazily, so opening never fails on an
// unreachable database; the first query does.
func (s *Store) readPool(ctx context.Context) (*pgxpool.Pool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pool != nil {
		return s.pool, nil
	}
	pool, err := pgxpool.New(ctx, s.dsn)
	if err != nil {
		// The DSN parsed when the store was built; this is not expected.
		return nil, fmt.Errorf("open the cpe read pool: %w", err)
	}
	s.pool = pool
	return pool, nil
}

// openCause drops upstream's outer message, which repeats the DSN with its
// password ("Failed to open DB. dbtype: %s, dbpath: %s, err: %w" at
// v0.10.0, db/rdb.go:115), and keeps the driver's cause, which names
// neither.
func openCause(err error) string {
	if cause := errors.Unwrap(err); cause != nil {
		return cause.Error()
	}
	return fmt.Sprintf("%T", err)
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

// readFailure classifies a failed read: an unreachable database is
// ErrUnavailable (503); anything else is a read error (500), whose cause
// the API logs but does not show. what names what was read, such as
// "vendor/product pairs".
func (s *Store) readFailure(ctx context.Context, what string, err error) error {
	if isUnreachable(err) {
		// pgx's messages name host and user, never a password.
		s.logger.ErrorContext(ctx, "the cpe database cannot be reached; CPE requests answer 503", "error", err)
		return ErrUnavailable
	}
	return fmt.Errorf("read the %s: %w", what, err)
}

// undefinedTable is PostgreSQL's SQLSTATE for a missing relation.
const undefinedTable = "42P01"

// isUndefinedTable reports whether err comes from a missing table. Upstream
// migrates the cpe schema on the first load, so before it the tables do not
// exist: an empty source, never a 5xx (design D9).
func isUndefinedTable(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == undefinedTable
}

// isUnreachable reports whether err means PostgreSQL cannot be reached, as
// opposed to a failed query: a failed connection attempt, a network error,
// a connection that ended mid-read, or a server that is shutting down or
// refusing connections (SQLSTATE class 08, and 57P01 to 57P03).
func isUnreachable(err error) bool {
	if err == nil {
		return false
	}
	var connErr *pgconn.ConnectError
	if errors.As(err, &connErr) {
		return true
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch {
		case strings.HasPrefix(pgErr.Code, "08"),
			pgErr.Code == "57P01", pgErr.Code == "57P02", pgErr.Code == "57P03":
			return true
		}
		return false
	}
	var netErr net.Error
	return errors.As(err, &netErr) || errors.Is(err, io.ErrUnexpectedEOF) || errors.Is(err, driver.ErrBadConn)
}

// Close closes the driver and the pool if they were opened.
func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.drv != nil {
		if err := s.drv.CloseDB(); err != nil {
			s.logger.Warn("close the cpe database", "error", openCause(err))
		}
		s.drv = nil
	}
	if s.pool != nil {
		s.pool.Close()
		s.pool = nil
	}
}
