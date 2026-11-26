package oval

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	ovalconfig "github.com/vulsio/goval-dictionary/config"

	"github.com/d-bryan/vulnfeed/internal/db"
)

// debianAdvisories maps each DSA of Debian release rel to its CVE IDs, as
// goval's GetAdvisories does for Debian, read through the read-only pool
// (design D9, owner decision O4 a). goval's own Debian rule fails on
// PostgreSQL: it preloads with `dsa != ""`, and "" there is an empty
// identifier, not a string (db/rdb.go at v0.15.3).
//
// Upstream's rule: the definitions of the release's root that have a CVE
// and a non-empty DSA give DSA -> their CVE IDs, each once. The release is
// reduced to its major version, as goval's formatFamilyAndOSVer does for
// Debian. loaded is false, with no error, when the schema was never loaded.
// TestDebianAdvisoriesMatchUpstream holds this to upstream's rule on SQLite.
func (s *Store) debianAdvisories(ctx context.Context, rel string) (m map[string][]string, loaded bool, err error) {
	n, err := tableNames()
	if err != nil {
		return nil, false, err
	}
	pool, err := s.pool.Get(ctx)
	if err != nil {
		return nil, false, err
	}
	id := func(table, column string) string { return pgx.Identifier{table, column}.Sanitize() }
	q := fmt.Sprintf(`SELECT DISTINCT %s, %s
		FROM %s
		JOIN %s ON %s = %s
		JOIN %s ON %s = %s
		JOIN %s ON %s = %s
		JOIN %s ON %s = %s
		WHERE %s = $1 AND %s = $2 AND %s <> ''`,
		id(n.debians, n.dsa), id(n.cves, n.cveID),
		pgx.Identifier{n.roots}.Sanitize(),
		pgx.Identifier{n.definitions}.Sanitize(), id(n.definitions, n.definitionRoot), id(n.roots, n.rootID),
		pgx.Identifier{n.debians}.Sanitize(), id(n.debians, n.debianDefinition), id(n.definitions, n.definitionRowID),
		pgx.Identifier{n.advisories}.Sanitize(), id(n.advisories, n.advisoryDefinition), id(n.definitions, n.definitionRowID),
		pgx.Identifier{n.cves}.Sanitize(), id(n.cves, n.cveAdvisory), id(n.advisories, n.advisoryID),
		id(n.roots, n.family), id(n.roots, n.osVersion), id(n.debians, n.dsa))

	major, _, _ := strings.Cut(rel, ".")
	rows, err := pool.Query(ctx, q, ovalconfig.Debian, major)
	if err != nil {
		if neverLoaded(err) {
			return nil, false, nil
		}
		return nil, false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, "Debian advisories")
	}
	defer rows.Close()
	m = map[string][]string{}
	for rows.Next() {
		var dsa, cve string
		if err := rows.Scan(&dsa, &cve); err != nil {
			return nil, false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, "Debian advisories")
		}
		m[dsa] = append(m[dsa], cve)
	}
	if err := rows.Err(); err != nil {
		if neverLoaded(err) {
			return nil, false, nil
		}
		return nil, false, db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, "Debian advisories")
	}
	return m, true, nil
}
