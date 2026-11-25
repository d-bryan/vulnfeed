package cve

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vulsio/go-cve-dictionary/models"
	gormschema "gorm.io/gorm/schema"
)

// idColumn is where one feed keeps the CVE IDs it has: a table and column
// of the cve schema, as upstream's models name them.
type idColumn struct {
	feed   string
	table  string
	column string
}

// idColumns names each feed's CVE-ID column from upstream's own model
// types, with GORM's default naming strategy, the one upstream's OpenDB
// uses at v0.16.2. These are the eight columns upstream's GetCveIDs plucks;
// EUVD's are aliases, of which only CVE- ones count (add-cursor-pagination
// design D3). TestFeedIDReadsMatchUpstream ties them to GetCveIDs.
var idColumns = sync.OnceValues(func() ([]idColumn, error) {
	models := []struct {
		feed  string
		model any
		field string
	}{
		{FeedNVD, &models.Nvd{}, "CveID"},
		{FeedVulnCheck, &models.Vulncheck{}, "CveID"},
		{FeedJVN, &models.Jvn{}, "CveID"},
		{FeedEUVD, &models.EuvdAlias{}, "Alias"},
		{FeedFortinet, &models.Fortinet{}, "CveID"},
		{FeedMitre, &models.MitreCVEMetadata{}, "CVEID"},
		{FeedPaloAlto, &models.Paloalto{}, "CveID"},
		{FeedCisco, &models.Cisco{}, "CveID"},
	}
	cache := &sync.Map{}
	out := make([]idColumn, 0, len(models))
	for _, m := range models {
		s, err := gormschema.Parse(m.model, cache, gormschema.NamingStrategy{})
		if err != nil {
			return nil, fmt.Errorf("name the %s table: %w", m.feed, err)
		}
		f := s.LookUpField(m.field)
		if f == nil || f.DBName == "" {
			return nil, fmt.Errorf("upstream's %s model has no column for %s", m.feed, m.field)
		}
		out = append(out, idColumn{feed: m.feed, table: s.Table, column: f.DBName})
	}
	return out, nil
})

// enabled reports whether a CVE feed is on in the sources.cve snapshot.
func (s *Store) enabled(feed string) bool {
	switch feed {
	case FeedNVD:
		return s.feeds.NVD
	case FeedVulnCheck:
		return s.feeds.VulnCheck
	case FeedEUVD:
		return s.feeds.EUVD
	case FeedCisco:
		return s.feeds.Cisco
	case FeedPaloAlto:
		return s.feeds.PaloAlto
	case FeedMitre:
		return s.feeds.Mitre
	case FeedFortinet:
		return s.feeds.Fortinet
	case FeedJVN:
		return s.feeds.JVN
	}
	return false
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
		return nil, fmt.Errorf("open the cve read pool: %w", err)
	}
	s.pool = pool
	return pool, nil
}

// enabledIDs returns, unsorted, the IDs of every CVE that an enabled feed
// has: one SELECT DISTINCT per enabled feed, as the read-only role. A
// never-migrated schema gives no IDs; an unreachable database gives
// ErrUnavailable (design D3, D7).
func (s *Store) enabledIDs(ctx context.Context) ([]string, error) {
	cols, err := idColumns()
	if err != nil {
		return nil, err
	}
	pool, err := s.readPool(ctx)
	if err != nil {
		return nil, err
	}
	seen := map[string]struct{}{}
	for _, c := range cols {
		if !s.enabled(c.feed) {
			continue
		}
		q := fmt.Sprintf("SELECT DISTINCT %s FROM %s",
			pgx.Identifier{c.column}.Sanitize(), pgx.Identifier{c.table}.Sanitize())
		rows, err := pool.Query(ctx, q)
		var ids []string
		if err == nil {
			ids, err = pgx.CollectRows(rows, pgx.RowTo[string])
		}
		if isUndefinedTable(err) {
			// No feed has loaded, so upstream never migrated the schema:
			// an empty source, as for Get (design D7).
			return nil, nil
		}
		if err != nil {
			return nil, s.readFailure(ctx, c.feed, err)
		}
		// Only CVE IDs count. Upstream keeps this rule for EUVD aliases
		// alone; the other feeds' columns hold CVE IDs only.
		for _, id := range ids {
			if strings.HasPrefix(id, "CVE-") {
				seen[id] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	return out, nil
}

// readFailure classifies a failed narrow read as Get does: an unreachable
// database is ErrUnavailable (503); anything else is a read error (500).
func (s *Store) readFailure(ctx context.Context, feed string, err error) error {
	if isUnreachable(err) {
		s.logger.ErrorContext(ctx, "the cve database cannot be reached; CVE requests answer 503", "error", err)
		return ErrUnavailable
	}
	return fmt.Errorf("read the %s CVE IDs: %w", feed, err)
}

// ListIDs returns, in numeric order, the IDs of every CVE an enabled feed
// has (spec cve-source, "List CVE IDs"), from the list cache (design D1,
// D3). A never-loaded source gives none; an unreachable database gives
// ErrUnavailable. With cpe set it returns the CVEs matching that CPE
// instead (design D4). The slice is shared: callers must not change it.
func (s *Store) ListIDs(ctx context.Context, cpe string) ([]string, error) {
	if cpe != "" {
		return s.cpeIDs(ctx, cpe)
	}
	v, err := s.lists.get(ctx, "ids", func(ctx context.Context) (any, int, error) {
		ids, err := s.enabledIDs(ctx)
		if err != nil {
			return nil, 0, err
		}
		sortCveIDs(ids)
		return ids, len(ids), nil
	})
	if v == nil || err != nil {
		return nil, err
	}
	return v.([]string), nil
}

// cpeIDs returns the CVEs matching cpe. Task 6.2 replaces this stub; no
// operation passes a cpe before then.
func (s *Store) cpeIDs(context.Context, string) ([]string, error) {
	return nil, fmt.Errorf("CPE lists are not built yet")
}
