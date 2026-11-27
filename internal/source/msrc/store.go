package msrc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	vulnmodel "github.com/vulsio/windows-vuln-feed/pkg/vulnerability/model"

	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/db"
)

// ErrUnavailable means the msrc database cannot be reached. The API answers
// 503 with this text, which names no host, role or password (spec
// msrc-source, "MSRC endpoints need the database"; design D8).
var ErrUnavailable = errors.New("the MSRC database is unavailable")

// Store is serve's read side of the msrc schema: two single-key lookups
// through a read-only pool. It never creates, migrates or changes anything
// (spec msrc-source, "Serve reads MSRC data without writing"; design D8).
type Store struct {
	enabled bool
	logger  *slog.Logger

	// pool opens on first use (lift-shared-module-code design D3).
	pool *db.LazyPool
}

// NewStore returns a store reading the msrc schema through serveDSN, the
// read-only role's connection string. It opens nothing, so serve starts
// while PostgreSQL is down. cfg is the sources.msrc snapshot taken when
// serve starts: while the source is disabled, every lookup answers not
// found without reading (BR-002).
func NewStore(serveDSN string, cfg config.MSRCSource, logger *slog.Logger) (*Store, error) {
	dsn, err := db.SourceDSN(serveDSN, schema)
	if err != nil {
		return nil, err
	}
	return &Store{enabled: cfg.Enabled, logger: logger.With("source", Name), pool: db.NewLazyPool(dsn, schema)}, nil
}

// lookup runs a single-row query. found is false for no row, and for a
// schema ingest never migrated (42P01): an empty source, never a 5xx.
func (s *Store) lookup(ctx context.Context, what, query, key string, dest any) (bool, error) {
	if !s.enabled {
		return false, nil
	}
	pool, err := s.pool.Get(ctx)
	if err != nil {
		return false, err
	}
	err = pool.QueryRow(ctx, query, key).Scan(dest)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, pgx.ErrNoRows), db.IsUndefinedTable(err):
		return false, nil
	default:
		return false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, what+" "+key)
	}
}

// Vulnerability returns the MSRC record of cveID, mapped at read time from
// upstream's stored JSON (design D4).
func (s *Store) Vulnerability(ctx context.Context, cveID string) (MsrcVulnerability, bool, error) {
	var raw []byte
	found, err := s.lookup(ctx, "MSRC vulnerability", `SELECT record FROM vulnerabilities WHERE cve_id = $1`, cveID, &raw)
	if err != nil || !found {
		return MsrcVulnerability{}, false, err
	}
	var v vulnmodel.Vulnerability
	if err := json.Unmarshal(raw, &v); err != nil {
		return MsrcVulnerability{}, false, fmt.Errorf("decode the stored MSRC record %s: %w", cveID, err)
	}
	return mapVulnerability(&v), true, nil
}

// Supersedence returns the KBs that supersede kbID.
func (s *Store) Supersedence(ctx context.Context, kbID string) (KbSupersedence, bool, error) {
	var successors []string
	found, err := s.lookup(ctx, "KB supersedence", `SELECT superseded_by FROM kb_supersedence WHERE kb_id = $1`, kbID, &successors)
	if err != nil || !found {
		return KbSupersedence{}, false, err
	}
	k := mapSupersedence(kbID, successors)
	if len(k.SupersededBy.KbIDs) == 0 {
		// The entry names only the KB itself (a cycle in upstream's graph):
		// nothing supersedes it (fix-api-data-edge-cases D6).
		return KbSupersedence{}, false, nil
	}
	return k, true, nil
}

// Close closes the pool if it was opened.
func (s *Store) Close() { s.pool.Close() }
