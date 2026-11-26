package oval

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
	ovaldb "github.com/vulsio/goval-dictionary/db"
	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
)

// ErrUnavailable means the oval database cannot be reached. The API answers
// it with 503, and its text names no host, role or password (spec
// oval-source, "OVAL answers before the first load and while the database is
// away").
var ErrUnavailable = errors.New("the OVAL database is unavailable")

// NotConfiguredError is a family or release that is not configured: the
// API answers it with 404 without reading (BR-003; design D8). Its text
// names what is configured.
type NotConfiguredError struct{ msg string }

func (e *NotConfiguredError) Error() string { return e.msg }

// Store is serve's read side of the oval schema. It opens goval's driver
// through the read-only role with OpenDB only, never NewDB or MigrateDB
// (ADR-001; spike S4 decision D1; design D7), and reads Debian's advisories
// through a read-only pool (design D9).
type Store struct {
	dsn    string
	cfg    config.OVALSource
	logger *slog.Logger
	open   func(dsn string) (ovaldb.DB, error)

	mu   sync.Mutex
	drv  ovaldb.DB
	pool *pgxpool.Pool // the narrow Debian read, opened on first use

	advisories *advisoryCache // the sorted lists listOvalAdvisories pages (lists.go)
}

// NewStore returns a store reading the oval schema through serveDSN, the
// read-only role's connection string. It opens nothing: the driver and the
// pool open on the first request that needs them, so serve starts while
// PostgreSQL is down (design D7). cfg is the sources.oval snapshot taken
// when serve starts (design D8).
func NewStore(serveDSN string, cfg config.OVALSource, logger *slog.Logger) (*Store, error) {
	dsn, err := db.SourceDSN(serveDSN, schema)
	if err != nil {
		return nil, err
	}
	return newStore(dsn, cfg, logger, openReadOnly), nil
}

func newStore(dsn string, cfg config.OVALSource, logger *slog.Logger, open func(string) (ovaldb.DB, error)) *Store {
	s := &Store{dsn: dsn, cfg: cfg, logger: logger.With("source", Name), open: open}
	s.advisories = newAdvisoryCache(s.logger)
	return s
}

// openReadOnly builds the driver with goval's own newDB and opens it.
// goval's gorm.Open pings, so this fails while PostgreSQL is down.
func openReadOnly(dsn string) (ovaldb.DB, error) {
	drv, err := newDB(dialect)
	if err != nil {
		return nil, err
	}
	if err := drv.OpenDB(dialect, dsn, false, ovaldb.Option{}); err != nil {
		return nil, err
	}
	return drv, nil
}

// resolve checks family and release against the sources.oval snapshot and
// returns goval's family string and the release to read (design D8; owner
// decision O1 a). family must be one of our family names with a configured
// release; release must be configured for it, or, for a SUSE family whose
// configured release has no dot, be one of its service packs
// (<release>.<n>). Anything else is a NotConfiguredError; nothing is read.
func (s *Store) resolve(family, release string) (gfam, rel string, err error) {
	f := familyByName(family)
	if f == nil {
		var names []string
		for i := range families {
			names = append(names, families[i].name)
		}
		return "", "", &NotConfiguredError{fmt.Sprintf("%q is not an OVAL family; the families are %s", family, strings.Join(names, ", "))}
	}
	configured := f.releases(s.cfg)
	if len(configured) == 0 {
		return "", "", &NotConfiguredError{fmt.Sprintf("%s has no configured release (%s)", f.name, f.switchKey())}
	}
	if slices.Contains(configured, release) {
		return f.goval, release, nil
	}
	if f.servicePacks && slices.ContainsFunc(configured, func(base string) bool { return isServicePackOf(release, base) }) {
		return f.goval, release, nil
	}
	return "", "", &NotConfiguredError{fmt.Sprintf("release %q of %s is not configured; configured: %s", release, f.name, strings.Join(configured, ", "))}
}

// driver returns the open driver, opening it first if needed. A failed
// open returns ErrUnavailable and is retried on the next call; a successful
// one is kept (design D7).
func (s *Store) driver() (ovaldb.DB, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.drv != nil {
		return s.drv, nil
	}
	drv, err := s.open(s.dsn)
	if err != nil {
		s.logger.Error("cannot open the oval database; OVAL requests answer 503 until it opens", "error", openCause(err))
		return nil, ErrUnavailable
	}
	s.drv = drv
	return drv, nil
}

// readPool returns the pool for the narrow read, opening it first if
// needed. pgxpool connects lazily, so opening never fails on an unreachable
// database; the first query does.
func (s *Store) readPool(ctx context.Context) (*pgxpool.Pool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pool != nil {
		return s.pool, nil
	}
	pool, err := pgxpool.New(ctx, s.dsn)
	if err != nil {
		// The DSN parsed when the store was built; this is not expected.
		return nil, fmt.Errorf("open the oval read pool: %w", err)
	}
	s.pool = pool
	return pool, nil
}

// openCause drops goval's outer message, which repeats the DSN with its
// password ("Failed to open DB. dbtype: %s, dbpath: %s, err: %w" at
// v0.15.3, db/rdb.go), and keeps the driver's cause, which names neither.
func openCause(err error) string {
	if cause := errors.Unwrap(err); cause != nil {
		return cause.Error()
	}
	return fmt.Sprintf("%T", err)
}

// query runs read through the driver, the way every store read reaches
// goval (design D7, D11). It reports loaded false, and no error, when the
// oval schema has no tables yet (never loaded: the answer is empty); an
// unreachable database is ErrUnavailable; any other failure is a read error
// naming what.
func (s *Store) query(ctx context.Context, what string, read func(ovaldb.DB) error) (loaded bool, err error) {
	drv, err := s.driver()
	if err != nil {
		return false, err
	}
	if err := read(drv); err != nil {
		if neverLoaded(err) {
			return false, nil
		}
		return false, s.readFailure(ctx, what, err)
	}
	return true, nil
}

// neverLoaded reports whether err means the oval schema has no tables yet:
// no ingest has migrated it, so the answer is empty (design D11).
func neverLoaded(err error) bool {
	return db.IsUndefinedTable(err)
}

// readFailure classifies a failed read: an unreachable database is
// ErrUnavailable (503); anything else is a read error (500), whose cause
// the API logs but does not show. what names what was read.
func (s *Store) readFailure(ctx context.Context, what string, err error) error {
	if db.IsUnreachable(err) {
		// pgx's messages name host and user, never a password.
		s.logger.ErrorContext(ctx, "the oval database cannot be reached; OVAL requests answer 503", "error", err)
		return ErrUnavailable
	}
	return fmt.Errorf("read the %s: %w", what, err)
}

// ByPackage returns the definitions of family's release that affect the
// package called name, each once, in definitionId order (spec oval-source,
// "OVAL definitions by package"; design D7). arch narrows the packages for
// amazon, oracle and fedora, as goval applies it; other families ignore it.
// An unconfigured family or release is a NotConfiguredError, a never-loaded
// schema an empty list.
func (s *Store) ByPackage(ctx context.Context, family, release, name, arch string) ([]OvalDefinition, error) {
	gfam, rel, err := s.resolve(family, release)
	if err != nil {
		return nil, err
	}
	var defs []models.Definition
	if _, err := s.query(ctx, "definitions by package", func(d ovaldb.DB) (err error) {
		defs, err = d.GetByPackName(gfam, rel, name, arch)
		return err
	}); err != nil {
		return nil, err
	}
	return definitions(defs), nil
}

// ByCve returns the definitions of family's release whose advisory names
// cveID, each once, in definitionId order (spec oval-source, "OVAL
// definitions by CVE"; design D7). arch is applied as for ByPackage.
func (s *Store) ByCve(ctx context.Context, family, release, cveID, arch string) ([]OvalDefinition, error) {
	gfam, rel, err := s.resolve(family, release)
	if err != nil {
		return nil, err
	}
	var defs []models.Definition
	if _, err := s.query(ctx, "definitions by CVE", func(d ovaldb.DB) (err error) {
		defs, err = d.GetByCveID(gfam, rel, cveID, arch)
		return err
	}); err != nil {
		return nil, err
	}
	return definitions(defs), nil
}

// definitions deduplicates goval's rows by the definition's row ID (its
// joins repeat a definition once per matching package or CVE row for
// non-SUSE families), orders them by definitionId, then row ID, in byte
// order, and maps them (design D7). The result is never nil.
func definitions(defs []models.Definition) []OvalDefinition {
	seen := make(map[uint]bool, len(defs))
	unique := defs[:0:0]
	for _, d := range defs {
		if !seen[d.ID] {
			seen[d.ID] = true
			unique = append(unique, d)
		}
	}
	slices.SortFunc(unique, func(a, b models.Definition) int {
		if c := strings.Compare(a.DefinitionID, b.DefinitionID); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})
	out := make([]OvalDefinition, len(unique))
	for i := range unique {
		out[i] = mapDefinition(&unique[i])
	}
	return out
}

// Close closes the driver and the pool if they were opened.
func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.drv != nil {
		if err := s.drv.CloseDB(); err != nil {
			s.logger.Warn("close the oval database", "error", openCause(err))
		}
		s.drv = nil
	}
	if s.pool != nil {
		s.pool.Close()
		s.pool = nil
	}
}
