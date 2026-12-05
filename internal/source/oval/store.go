package oval

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/source/oval/sqlitedb"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// ErrUnavailable means the oval data cannot be read. The API answers it with
// 503, and its text names no path, host, role or password (spec oval-source,
// "OVAL answers before the first load and while the database is away"). The
// text still says "database": the API must answer byte for byte as it did
// before the data moved to storage.dir (owned-sqlite-storage O2).
var ErrUnavailable = errors.New("the OVAL database is unavailable")

// NotConfiguredError is a family or release that is not configured: the
// API answers it with 404 without reading (BR-003; design D8). Its text
// names what is configured.
type NotConfiguredError struct{ msg string }

func (e *NotConfiguredError) Error() string { return e.msg }

// Store is serve's read side of oval: one store.Reader per configured family
// and release, each following its item's published generation under
// storage.dir (owned-sqlite-storage spec section 5). It opens generations
// read-only and never writes to storage.dir. Each request reads through one
// handle, so it sees one generation of its item, whole.
type Store struct {
	cfg    config.OVALSource
	logger *slog.Logger

	readers map[string]*store.Reader[*sqlitedb.Queries] // by store item
	items   []string                                    // the configured items, in item order

	advisories *advisoryCache // the sorted lists listOvalAdvisories pages (lists.go)

	// betweenReads, when set, runs after a read's ID query and before it
	// loads the definitions (PackagePage, ByCve), with the request's handle
	// held. Only this package's tests set it, to publish a generation while
	// a read is in progress.
	betweenReads func()
}

// target is what a request reads: goval's family string, the store item that
// answers for the release, and the release as the item's rows store it.
type target struct{ gfam, item, osVersion string }

// NewStore returns a store reading oval's published generations under
// storageDir. It opens nothing, so serve starts before the first ingest and
// with storageDir not yet created. cfg is the sources.oval snapshot taken
// when serve starts (design D8).
func NewStore(storageDir string, cfg config.OVALSource, logger *slog.Logger) *Store {
	s := &Store{
		cfg:     cfg,
		logger:  logger.With("source", Name),
		readers: map[string]*store.Reader[*sqlitedb.Queries]{},
	}
	s.advisories = newAdvisoryCache(s.logger)
	prepare := func(ctx context.Context, conn *sql.DB) (*sqlitedb.Queries, error) { return sqlitedb.Prepare(ctx, conn) }
	for _, it := range NewSource(cfg).Items() {
		item := storeItem(it.Family, it.Release)
		if _, ok := s.readers[item]; ok {
			continue
		}
		s.readers[item] = store.NewReader[*sqlitedb.Queries](storageDir, Name, item, storeSchemaVersion, prepare)
		s.items = append(s.items, item)
	}
	return s
}

// resolve checks family and release against the sources.oval snapshot and
// returns what to read (design D8; owner decision O1 a). family must be one
// of our family names with a configured release. A configured release reads
// its own item. Otherwise, for a SUSE family, a service pack (<base>.<n>) of
// a configured base with no dot reads the base's item, so a service pack
// configured on its own answers from its own item only, and the broader item
// answers for the others (spec section 5, "Overlapping OVAL releases").
// Anything else is a NotConfiguredError; nothing is read.
func (s *Store) resolve(family, release string) (target, error) {
	f := familyByName(family)
	if f == nil {
		var names []string
		for i := range families {
			names = append(names, families[i].name)
		}
		return target{}, &NotConfiguredError{fmt.Sprintf("%q is not an OVAL family; the families are %s", family, strings.Join(names, ", "))}
	}
	configured := f.releases(s.cfg)
	if len(configured) == 0 {
		return target{}, &NotConfiguredError{fmt.Sprintf("%s has no configured release (%s)", f.name, f.switchKey())}
	}
	// osVersion is computed only after a match: normalizeRelease assumes a
	// well-formed release (Amazon's takes the first field, which a blank
	// request value lacks), and a configured release or a SUSE service pack
	// of one always is.
	if slices.Contains(configured, release) {
		return target{gfam: f.goval, item: storeItem(f.name, release), osVersion: normalizeRelease(f.goval, release)}, nil
	}
	if f.servicePacks {
		if i := slices.IndexFunc(configured, func(base string) bool { return isServicePackOf(release, base) }); i >= 0 {
			return target{gfam: f.goval, item: storeItem(f.name, configured[i]), osVersion: normalizeRelease(f.goval, release)}, nil
		}
	}
	return target{}, &NotConfiguredError{fmt.Sprintf("release %q of %s is not configured; configured: %s", release, f.name, strings.Join(configured, ", "))}
}

// read runs fn on the current generation of t's item and releases it before
// returning, so the caller maps the result without holding a generation a
// publish may be replacing. published is false, with no error, while the
// item has no generation: the release then reads as empty, as a never-loaded
// schema did.
//
// Every other failure (a schema version this binary cannot read, a
// generation deleted or damaged by hand) means the item cannot be read until
// its next publish, so it is logged and becomes ErrUnavailable, a 503. A
// client that left keeps its context error, which the API answers 499; the
// driver may report the interrupted query in its own words, so the context
// is checked rather than err.
func (s *Store) read(ctx context.Context, t target, what string, fn func(q *sqlitedb.Queries, m store.Meta) error) (published bool, err error) {
	h, err := s.readers[t.item].Acquire(ctx)
	if err == nil {
		// The deferred release also runs if fn panics.
		err = func() error {
			defer h.Release()
			return fn(h.Q, h.Meta)
		}()
	}
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, store.ErrNotPublished):
		return false, nil
	case ctx.Err() != nil:
		if !errors.Is(err, ctx.Err()) {
			err = fmt.Errorf("%w: %w", ctx.Err(), err)
		}
	default:
		s.logger.ErrorContext(ctx, "the oval data cannot be read; its OVAL requests answer 503 until the next ingest oval",
			"item", t.item, "error", err)
		err = fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, Name, what)
}

// Ready reports why a configured item's published generation cannot be
// read, for /readyz: the first failing item, in item order. An item not
// published yet is ready, since its reads answer empty.
func (s *Store) Ready(ctx context.Context) error {
	for _, item := range s.items {
		if err := s.readers[item].Check(ctx); err != nil {
			return err
		}
	}
	return nil
}

// Close releases every open generation. Reader.Close reports no error a
// caller could act on.
func (s *Store) Close() {
	for _, item := range s.items {
		_ = s.readers[item].Close()
	}
}
