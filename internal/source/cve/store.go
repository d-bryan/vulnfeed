package cve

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
	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"
	"golang.org/x/sync/errgroup"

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

	mu   sync.Mutex
	drv  cvedb.DB
	pool *pgxpool.Pool // the narrow ID reads (ids.go), opened on first use

	lists *lists // the sorted sets the list operations page (lists.go)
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
	s := &Store{dsn: dsn, feeds: feeds, logger: logger.With("source", Name), open: open}
	s.lists = newLists(s.logger, s.listStamp)
	return s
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

// Get returns what the enabled CVE feeds say about id. found is false when
// no enabled feed has a record for it, including when its only records are
// in disabled feeds (spec cve-source, "Get a CVE" and "Disabled CVE feeds
// look empty"; design D6). A database that cannot be reached gives
// ErrUnavailable.
func (s *Store) Get(ctx context.Context, id string) (detail CveDetail, found bool, err error) {
	drv, err := s.driver()
	if err != nil {
		return CveDetail{}, false, err
	}
	return s.get(ctx, drv, id)
}

func (s *Store) get(ctx context.Context, drv cvedb.DB, id string) (CveDetail, bool, error) {
	if err := ctx.Err(); err != nil {
		return CveDetail{}, false, err
	}
	d, err := drv.Get(id)
	if isUndefinedTable(err) {
		// No CVE feed has ever loaded, so upstream never migrated the cve
		// schema: an empty source (design D5).
		return CveDetail{}, false, nil
	}
	if isUnreachable(err) {
		// The driver opened earlier, but PostgreSQL is gone now: the same
		// 503 as a failed open (spec cve-source, "CVE endpoints need the
		// database"). pgx's messages name host and user, never a password.
		s.logger.ErrorContext(ctx, "the cve database cannot be reached; CVE requests answer 503", "error", err)
		return CveDetail{}, false, ErrUnavailable
	}
	if err != nil {
		return CveDetail{}, false, fmt.Errorf("read %s: %w", id, err)
	}
	s.mask(d)
	if !hasRecords(d) {
		return CveDetail{}, false, nil
	}
	return mapDetail(*d), true, nil
}

// batchConcurrency bounds the upstream reads one batch runs at once. Each
// upstream Get issues about 60 queries in sequence, and GetMulti only loops
// over Get, so a 50-ID batch read one by one would wait on about 3,000
// round trips (design D7). Revisited with TEST-019's batch latency.
const batchConcurrency = 8

// Batch returns the known CVEs among ids, in the order each was first
// given; unknown IDs are left out and repeats appear once (spec cve-source,
// "Get CVEs in a batch"; design D7). Masking and the unknown rule are Get's.
// A read error other than a never-migrated schema fails the whole batch.
func (s *Store) Batch(ctx context.Context, ids []string) ([]CveDetail, error) {
	drv, err := s.driver()
	if err != nil {
		return nil, err
	}
	var unique []string
	seen := map[string]bool{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			unique = append(unique, id)
		}
	}

	type result struct {
		detail CveDetail
		found  bool
	}
	results := make([]result, len(unique))
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(batchConcurrency)
	for i, id := range unique {
		g.Go(func() error {
			d, found, err := s.get(gctx, drv, id)
			results[i] = result{d, found}
			return err
		})
	}
	if err := g.Wait(); err != nil {
		return nil, err
	}

	var out []CveDetail
	for _, r := range results {
		if r.found {
			out = append(out, r.detail)
		}
	}
	return out, nil
}

// mask drops the records of every feed disabled in the sources.cve snapshot
// taken when serve started, whatever rows remain from earlier loads (BR-002;
// design D6).
func (s *Store) mask(d *models.CveDetail) {
	if !s.feeds.NVD {
		d.Nvds = nil
	}
	if !s.feeds.VulnCheck {
		d.Vulnchecks = nil
	}
	if !s.feeds.EUVD {
		d.Euvds = nil
	}
	if !s.feeds.Cisco {
		d.Ciscos = nil
	}
	if !s.feeds.PaloAlto {
		d.Paloaltos = nil
	}
	if !s.feeds.Mitre {
		d.Mitres = nil
	}
	if !s.feeds.Fortinet {
		d.Fortinets = nil
	}
	if !s.feeds.JVN {
		d.Jvns = nil
	}
}

// undefinedTable is PostgreSQL's SQLSTATE for a missing relation.
const undefinedTable = "42P01"

// isUndefinedTable reports whether err comes from a missing table. Upstream
// wraps gorm's error with xerrors %w, and gorm returns pgx's *PgError
// unwrapped (TestNeverLoadedIsUnknown proves the chain at v0.16.2).
// MigrateDB creates every cve table at once, so one missing table means
// the schema was never migrated.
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

// hasRecords reports whether any feed has a record. Upstream's Get returns
// an empty detail, not an error, for an unknown ID.
func hasRecords(d *models.CveDetail) bool {
	return d.HasNvd() || d.HasVulncheck() || d.HasEuvd() || d.HasCisco() ||
		d.HasPaloalto() || d.HasMitre() || d.HasFortinet() || d.HasJvn()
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
	if s.pool != nil {
		s.pool.Close()
		s.pool = nil
	}
}
