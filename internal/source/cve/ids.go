package cve

import (
	"context"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/vulsio/go-cve-dictionary/models"
	gormschema "gorm.io/gorm/schema"

	"github.com/d-bryan/vulnfeed/internal/cveid"
	"github.com/d-bryan/vulnfeed/internal/db"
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

// enabledIDs returns, unsorted, the IDs of every CVE that an enabled feed
// has: one SELECT DISTINCT per enabled feed, as the read-only role. It runs
// only inside a list build, once the stamp said a feed loaded, so a missing
// table is a read failure (a 500), never an empty source; an unreachable
// database gives ErrUnavailable (design D3, D7; bound-serve-database-access
// design D7).
func (s *Store) enabledIDs(ctx context.Context) ([]string, error) {
	cols, err := idColumns()
	if err != nil {
		return nil, err
	}
	pool, err := s.pool.Get(ctx)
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
		// A missing table is a read failure too: this runs only inside a list
		// build, after the stamp said a feed loaded, so never migrated is
		// already decided (bound-serve-database-access design D7, CR-032).
		if err != nil {
			return nil, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, c.feed+" CVE IDs")
		}
		// Only IDs in the API's CVE form count, the rule the cursors use
		// (cveid.Valid), so every listed ID is a valid cursor key. Upstream
		// keeps a looser rule for EUVD aliases alone, and the other feeds'
		// columns can hold an advisory's own ID or a malformed one
		// (fix-api-data-edge-cases D1).
		for _, id := range ids {
			if cveid.Valid(id) {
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

// ListIDs returns, in numeric order, the IDs of every CVE an enabled feed
// has (spec cve-source, "List CVE IDs"), from the list cache (design D1,
// D3). A never-loaded source gives none; an unreachable database gives
// ErrUnavailable. With cpe set it returns the CVEs matching that CPE
// instead (design D4). The slice is shared: callers must not change it.
func (s *Store) ListIDs(ctx context.Context, cpe string) ([]string, error) {
	if cpe != "" {
		return s.cpeIDs(ctx, cpe)
	}
	v, err := s.lists.Get(ctx, "ids", func(ctx context.Context) (any, int, error) {
		ids, err := s.enabledIDs(ctx)
		if err != nil {
			return nil, 0, err
		}
		cveid.Sort(ids)
		return ids, len(ids), nil
	})
	if v == nil || err != nil {
		return nil, err
	}
	return v.([]string), nil
}
