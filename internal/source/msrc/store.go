package msrc

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	vulnmodel "github.com/vulsio/windows-vuln-feed/pkg/vulnerability/model"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/source/msrc/sqlitedb"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// ErrUnavailable means the msrc data cannot be read. The API answers 503
// with this text, which names no path, host, role or password (spec
// msrc-source, "MSRC endpoints need the database"; design D8). The text
// still says "database": the API must answer byte for byte as it did before
// the data moved to storage.dir (owned-sqlite-storage O2).
var ErrUnavailable = errors.New("the MSRC database is unavailable")

// Store is serve's read side of msrc: two single-key lookups in the
// generation ingest last published under storage.dir. It opens the
// generation read-only and never writes to storage.dir.
type Store struct {
	enabled bool
	logger  *slog.Logger
	reader  *store.Reader[*sqlitedb.Queries]
}

// NewStore returns a store reading msrc's published generation under
// storageDir. It opens nothing, so serve starts before the first ingest and
// with storageDir not yet created. cfg is the sources.msrc snapshot taken
// when serve starts: while the source is disabled, every lookup answers not
// found without reading (BR-002).
func NewStore(storageDir string, cfg config.MSRCSource, logger *slog.Logger) *Store {
	return &Store{
		enabled: cfg.Enabled,
		logger:  logger.With("source", Name),
		reader: store.NewReader[*sqlitedb.Queries](storageDir, Name, storeItem, storeSchemaVersion,
			func(ctx context.Context, conn *sql.DB) (*sqlitedb.Queries, error) { return sqlitedb.Prepare(ctx, conn) }),
	}
}

// lookup runs read on the current generation and releases it before
// returning, so the caller maps the result without holding a generation a
// publish may be replacing. found is false while nothing is published, as
// for an empty source, and when the key has no row.
//
// Every other failure (a schema version this binary cannot read, a
// generation deleted or damaged by hand) means the data cannot be read
// until the next publish, so it is logged and becomes ErrUnavailable, a
// 503, as an unreachable database did. A client that left keeps its context
// error, which the API answers 499; the driver may report the interrupted
// query in its own words, so the context is checked rather than err.
func (s *Store) lookup(ctx context.Context, what, key string, read func(*sqlitedb.Queries) error) (bool, error) {
	if !s.enabled {
		return false, nil
	}
	h, err := s.reader.Acquire(ctx)
	if err == nil {
		// The deferred release also runs if read panics.
		err = func() error {
			defer h.Release()
			return read(h.Q)
		}()
	}
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, store.ErrNotPublished), errors.Is(err, sql.ErrNoRows):
		return false, nil
	case ctx.Err() != nil:
		if !errors.Is(err, ctx.Err()) {
			err = fmt.Errorf("%w: %w", ctx.Err(), err)
		}
	default:
		s.logger.ErrorContext(ctx, "the msrc data cannot be read; MSRC requests answer 503 until the next ingest msrc", "error", err)
		err = fmt.Errorf("%w: %w", ErrUnavailable, err)
	}
	return false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, Name, what+" "+key)
}

// Vulnerability returns the MSRC record of cveID, mapped at read time from
// upstream's stored JSON (design D4).
func (s *Store) Vulnerability(ctx context.Context, cveID string) (MsrcVulnerability, bool, error) {
	var rec []byte
	found, err := s.lookup(ctx, "MSRC vulnerability", cveID, func(q *sqlitedb.Queries) error {
		var err error
		rec, err = q.GetVulnerability(ctx, cveID)
		return err
	})
	if err != nil || !found {
		return MsrcVulnerability{}, false, err
	}
	raw, err := store.Decompress(rec)
	if err != nil {
		return MsrcVulnerability{}, false, fmt.Errorf("decompress the stored MSRC record %s: %w", cveID, err)
	}
	var v vulnmodel.Vulnerability
	if err := json.Unmarshal(raw, &v); err != nil {
		return MsrcVulnerability{}, false, fmt.Errorf("decode the stored MSRC record %s: %w", cveID, err)
	}
	return mapVulnerability(&v), true, nil
}

// Supersedence returns the KBs that supersede kbID.
func (s *Store) Supersedence(ctx context.Context, kbID string) (KbSupersedence, bool, error) {
	var by string
	found, err := s.lookup(ctx, "KB supersedence", kbID, func(q *sqlitedb.Queries) error {
		var err error
		by, err = q.GetSupersedence(ctx, kbID)
		return err
	})
	if err != nil || !found {
		return KbSupersedence{}, false, err
	}
	var successors []string
	if err := json.Unmarshal([]byte(by), &successors); err != nil {
		return KbSupersedence{}, false, fmt.Errorf("decode the stored successors of KB %s: %w", kbID, err)
	}
	k := mapSupersedence(kbID, successors)
	if len(k.SupersededBy.KbIDs) == 0 {
		// The entry names only the KB itself (a cycle in upstream's graph):
		// nothing supersedes it (fix-api-data-edge-cases D6).
		return KbSupersedence{}, false, nil
	}
	return k, true, nil
}

// Ready reports why the published generation cannot be read, for /readyz.
// Nothing published yet is ready: lookups then answer 404, as for an empty
// source (review focus 1). A disabled source is always ready and opens
// nothing: /readyz fails as a whole on any module, and a feed the operator
// turned off must not hold back the others (BR-002).
func (s *Store) Ready(ctx context.Context) error {
	if !s.enabled {
		return nil
	}
	return s.reader.Check(ctx)
}

// Close releases the open generation. Reader.Close reports no error a caller
// could act on.
func (s *Store) Close() { _ = s.reader.Close() }
