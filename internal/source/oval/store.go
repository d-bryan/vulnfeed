package oval

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"

	ovaldb "github.com/vulsio/goval-dictionary/db"
	"github.com/vulsio/goval-dictionary/models"
	"gorm.io/gorm"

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
// (ADR-001; spike S4 decision D1; design D7), for the advisory lists'
// stamps and goval's GetAdvisories. It reads goval's tables itself through
// a read-only pool: Debian's advisories (design D9), and, in one snapshot
// each, the package pages and the CVE lookup (pages.go; design D16;
// fix-oval-read-consistency design D1, D2).
type Store struct {
	cfg    config.OVALSource
	logger *slog.Logger

	// drv and pool open on first use and retry after a failure
	// (lift-shared-module-code design D3).
	drv  *db.LazyDriver[ovaldb.DB]
	pool *db.LazyPool // our own reads (Debian's advisories, package pages, CVE lookup)

	gormMu sync.Mutex // guards sqlDB and gorm
	sqlDB  *sql.DB    // database/sql over pool, for GORM (pages.go)
	gorm   *gorm.DB   // the snapshot reads, with goval's models (pages.go)

	advisories *advisoryCache // the sorted lists listOvalAdvisories pages (lists.go)

	// betweenReads, when set, runs after a read's ID query and before it
	// loads the definitions (PackagePage, ByCve). Only this package's tests set it, to
	// commit a reload while a read is in progress (fix-oval-read-consistency
	// design D5).
	betweenReads func()
	// afterAdvisoryBuild, when set, runs after an advisory list is built and
	// before it is kept (lists.go). Only this package's tests set it, to
	// commit a reload while a build is in progress (design D5).
	afterAdvisoryBuild func()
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
	s := &Store{cfg: cfg, logger: logger.With("source", Name)}
	s.drv = db.NewLazyDriver(dsn, open, schema, ErrUnavailable, s.logger)
	s.pool = db.NewLazyPool(dsn, schema)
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

// query runs read through the driver, the way every store read reaches
// goval (design D7, D11). It reports loaded false, and no error, when the
// oval schema has no tables yet (never loaded: the answer is empty); an
// unreachable database is ErrUnavailable; any other failure is a read error
// naming what.
func (s *Store) query(ctx context.Context, what string, read func(ovaldb.DB) error) (loaded bool, err error) {
	// read runs inside the driver's bound (bound-serve-database-access design
	// D4); no read calls query, so a request never waits for a second slot.
	if err := s.drv.Do(ctx, read); err != nil {
		if neverLoaded(err) {
			return false, nil
		}
		return false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, what)
	}
	return true, nil
}

// neverLoaded reports whether err means the oval schema has no tables yet:
// no ingest has migrated it, so the answer is empty (design D11).
func neverLoaded(err error) bool {
	return db.IsUndefinedTable(err)
}

// ByCve returns the definitions of family's release whose advisory names
// cveID, each once, in definitionId order (spec oval-source, "OVAL
// definitions by CVE"; design D7). arch narrows the packages for amazon,
// oracle and fedora, as goval applies it; other families ignore it. An
// unconfigured family or release is a NotConfiguredError, a never-loaded
// schema an empty list. It reads goval's tables itself, the matching IDs
// and then the definitions, in one snapshot (pages.go;
// fix-oval-read-consistency design D2, owner decision O1 a), so a reload
// that commits meanwhile is wholly outside the answer.
// TestCveLookupMatchesUpstream holds it to goval's GetByCveID.
func (s *Store) ByCve(ctx context.Context, family, release, cveID, arch string) ([]OvalDefinition, error) {
	gfam, rel, err := s.resolve(family, release)
	if err != nil {
		return nil, err
	}
	rel = normalizeRelease(gfam, rel)
	if !slices.Contains(archFamilies, gfam) {
		arch = ""
	}
	var defs []models.Definition
	err = s.snapshot(ctx, func(tx *gorm.DB) error {
		keys, err := s.cveDefinitions(ctx, tx, gfam, rel, cveID)
		if err != nil {
			return err
		}
		if s.betweenReads != nil {
			s.betweenReads()
		}
		defs, err = s.loadModels(ctx, tx, gfam, rel, arch, "definitions by CVE", keys)
		return err
	})
	if err != nil {
		return nil, err
	}
	return definitions(defs), nil
}

// definitions deduplicates definition rows by their row ID (goval's joins
// repeat a definition once per matching package or CVE row for non-SUSE
// families), orders them by definitionId, then row ID, in byte order, and
// maps them (design D7). The result is never nil. ByCve maps its snapshot
// read through it, and it gives the upstream answers
// TestPackagePagesMatchUpstream and TestCveLookupMatchesUpstream compare
// with.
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

// Close closes the driver, GORM's handle and the pool if they were opened,
// in that order.
func (s *Store) Close() {
	s.drv.Close()
	s.gormMu.Lock()
	s.closeGorm()
	s.gormMu.Unlock()
	s.pool.Close()
}
