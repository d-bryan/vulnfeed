package msrc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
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
	dsn     string
	enabled bool
	logger  *slog.Logger

	mu   sync.Mutex
	pool *pgxpool.Pool // opened on first use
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
	return &Store{dsn: dsn, enabled: cfg.Enabled, logger: logger.With("source", Name)}, nil
}

// readPool returns the pool, opening it first if needed. pgxpool connects
// lazily, so opening never fails on an unreachable database; the first
// query does, and a later one succeeds once PostgreSQL answers.
func (s *Store) readPool(ctx context.Context) (*pgxpool.Pool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pool != nil {
		return s.pool, nil
	}
	pool, err := pgxpool.New(ctx, s.dsn)
	if err != nil {
		// The DSN parsed when the store was built; this is not expected.
		return nil, fmt.Errorf("open the msrc read pool: %w", err)
	}
	s.pool = pool
	return pool, nil
}

// lookup runs a single-row query. found is false for no row, and for a
// schema ingest never migrated (42P01): an empty source, never a 5xx.
func (s *Store) lookup(ctx context.Context, what, query, key string, dest any) (bool, error) {
	if !s.enabled {
		return false, nil
	}
	pool, err := s.readPool(ctx)
	if err != nil {
		return false, err
	}
	err = pool.QueryRow(ctx, query, key).Scan(dest)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, pgx.ErrNoRows), db.IsUndefinedTable(err):
		return false, nil
	case db.IsUnreachable(err):
		// pgx's messages name host and user, never a password.
		s.logger.ErrorContext(ctx, "the msrc database cannot be reached; MSRC requests answer 503", "error", err)
		return false, ErrUnavailable
	default:
		return false, fmt.Errorf("read the %s %s: %w", what, key, err)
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
	return mapSupersedence(kbID, successors), true, nil
}

// Close closes the pool if it was opened.
func (s *Store) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.pool != nil {
		s.pool.Close()
		s.pool = nil
	}
}
