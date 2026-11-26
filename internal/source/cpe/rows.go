package cpe

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/d-bryan/vulnfeed/internal/db"
)

// pairRow is one distinct vendor/product pair, as upstream stores the
// values (WFN attribute values, escaped).
type pairRow struct{ vendor, product string }

// cpeRow is one distinct CPE of an enabled feed: its 2.2 URI, its 2.3
// formatted string and whether that feed marks it deprecated.
type cpeRow struct {
	uri, fs    string
	deprecated bool
}

// titleCpe is one CPE of a title.
type titleCpe struct {
	title string
	cpeRow
}

// The narrow reads of upstream's categorized_cpes (design D5, owner decision
// O1). Each keeps only rows of the enabled feeds' fetch types, matches
// vendor, product and title with = (never LIKE), and runs on serve's
// read-only pool. Names come from upstream's model (table.go);
// TestReadsMatchUpstream holds the results equal to upstream's own reads.
// With no feed enabled they read nothing; a never-migrated schema gives
// nothing; an unreachable database gives ErrUnavailable (design D9).

// pairs returns every distinct vendor/product pair with a CPE, current or
// deprecated, in an enabled feed. Unsorted.
func (s *Store) pairs(ctx context.Context) ([]pairRow, error) {
	n, err := tableNames()
	if err != nil {
		return nil, err
	}
	q := fmt.Sprintf("SELECT DISTINCT %s, %s FROM %s WHERE %s = ANY($1)",
		id(n.vendor), id(n.product), id(n.table), id(n.fetchType))
	return query(ctx, s, "vendor/product pairs", q, func(r pgx.CollectableRow) (pairRow, error) {
		var p pairRow
		err := r.Scan(&p.vendor, &p.product)
		return p, err
	})
}

// entries returns the distinct CPEs of enabled feeds whose vendor and
// product equal the given values exactly. Unsorted.
func (s *Store) entries(ctx context.Context, vendor, product string) ([]cpeRow, error) {
	n, err := tableNames()
	if err != nil {
		return nil, err
	}
	q := fmt.Sprintf("SELECT DISTINCT %s, %s, %s FROM %s WHERE %s = ANY($1) AND %s = $2 AND %s = $3",
		id(n.uri), id(n.fs), id(n.deprecated), id(n.table), id(n.fetchType), id(n.vendor), id(n.product))
	return query(ctx, s, "CPEs of "+vendor+"/"+product, q, scanCpe, vendor, product)
}

// titles returns the distinct non-empty titles of enabled feeds. Unsorted.
func (s *Store) titles(ctx context.Context) ([]string, error) {
	n, err := tableNames()
	if err != nil {
		return nil, err
	}
	q := fmt.Sprintf("SELECT DISTINCT %s FROM %s WHERE %s = ANY($1) AND %s <> ''",
		id(n.title), id(n.table), id(n.fetchType), id(n.title))
	return query(ctx, s, "CPE titles", q, pgx.RowTo[string])
}

// titleCPEs returns the distinct CPEs of enabled feeds whose title is one
// of titles. Unsorted.
func (s *Store) titleCPEs(ctx context.Context, titles []string) ([]titleCpe, error) {
	if len(titles) == 0 {
		return nil, nil
	}
	n, err := tableNames()
	if err != nil {
		return nil, err
	}
	q := fmt.Sprintf("SELECT DISTINCT %s, %s, %s, %s FROM %s WHERE %s = ANY($1) AND %s = ANY($2)",
		id(n.title), id(n.uri), id(n.fs), id(n.deprecated), id(n.table), id(n.fetchType), id(n.title))
	return query(ctx, s, "CPEs of the matching titles", q, func(r pgx.CollectableRow) (titleCpe, error) {
		var c titleCpe
		err := r.Scan(&c.title, &c.uri, &c.fs, &c.deprecated)
		return c, err
	}, titles)
}

func scanCpe(r pgx.CollectableRow) (cpeRow, error) {
	var c cpeRow
	err := r.Scan(&c.uri, &c.fs, &c.deprecated)
	return c, err
}

// query runs q with the enabled fetch types as $1 and args after them, and
// collects its rows. what names what is read, for errors. A missing table is
// a read failure (a 500), not an empty source.
func query[T any](ctx context.Context, s *Store, what, q string, scan pgx.RowToFunc[T], args ...any) ([]T, error) {
	types := s.enabledTypes()
	if len(types) == 0 {
		return nil, nil
	}
	pool, err := s.pool.Get(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := pool.Query(ctx, q, append([]any{types}, args...)...)
	var out []T
	if err == nil {
		out, err = pgx.CollectRows(rows, scan)
	}
	// A missing table is a read failure: every caller runs inside a list
	// build or after one returned, so the stamp has already said a feed
	// loaded, and a failed build is not cached (bound-serve-database-access
	// design D7, CR-032). Never loaded is decided by the stamp alone.
	if err != nil {
		return nil, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, what)
	}
	return out, nil
}

// id quotes a table or column name.
func id(name string) string { return pgx.Identifier{name}.Sanitize() }
