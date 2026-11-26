package cve

import (
	"context"
	"errors"
	"log/slog"

	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"
	"golang.org/x/sync/errgroup"

	"github.com/d-bryan/vulnfeed/internal/cache"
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
	feeds  config.CVESource
	logger *slog.Logger

	// drv and pool open on first use and retry after a failure
	// (lift-shared-module-code design D3).
	drv  *db.LazyDriver[cvedb.DB]
	pool *db.LazyPool // the narrow ID reads (ids.go)

	lists *cache.Lists // the sorted sets the list operations page (lists.go)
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
	s := &Store{feeds: feeds, logger: logger.With("source", Name)}
	s.drv = db.NewLazyDriver(dsn, open, schema, ErrUnavailable, s.logger)
	s.pool = db.NewLazyPool(dsn, schema)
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

// Get returns what the enabled CVE feeds say about id. found is false when
// no enabled feed has a record for it, including when its only records are
// in disabled feeds (spec cve-source, "Get a CVE" and "Disabled CVE feeds
// look empty"; design D6). A database that cannot be reached gives
// ErrUnavailable.
func (s *Store) Get(ctx context.Context, id string) (detail CveDetail, found bool, err error) {
	return s.get(ctx, id)
}

// get reads id through the driver's bound (bound-serve-database-access
// design D4); masking and mapping run after the slot is released.
func (s *Store) get(ctx context.Context, id string) (CveDetail, bool, error) {
	var d *models.CveDetail
	err := s.drv.Do(ctx, func(drv cvedb.DB) error {
		var err error
		d, err = drv.Get(id)
		return err
	})
	if db.IsUndefinedTable(err) {
		// No CVE feed has ever loaded, so upstream never migrated the cve
		// schema: an empty source (design D5).
		return CveDetail{}, false, nil
	}
	if err != nil {
		// An unreachable database, after an earlier open, is the same 503 as
		// a failed open (spec cve-source, "CVE endpoints need the database").
		return CveDetail{}, false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, id)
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
		g.Go(s.recovered(func() error {
			d, found, err := s.get(gctx, id)
			results[i] = result{d, found}
			return err
		}))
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

// hasRecords reports whether any feed has a record. Upstream's Get returns
// an empty detail, not an error, for an unknown ID.
func hasRecords(d *models.CveDetail) bool {
	return d.HasNvd() || d.HasVulncheck() || d.HasEuvd() || d.HasCisco() ||
		d.HasPaloalto() || d.HasMitre() || d.HasFortinet() || d.HasJvn()
}

// Close closes the driver and the pool if they were opened.
func (s *Store) Close() {
	s.drv.Close()
	s.pool.Close()
}
