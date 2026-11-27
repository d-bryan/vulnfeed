package cve

import (
	"context"
	"fmt"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/knqyf263/go-cpe/common"
	"github.com/knqyf263/go-cpe/naming"
	"github.com/vulsio/go-cve-dictionary/models"
	gormschema "gorm.io/gorm/schema"

	"github.com/d-bryan/vulnfeed/internal/cveid"
	"github.com/d-bryan/vulnfeed/internal/db"
)

// cpeRowKind is how upstream's CPE filter treats a feed's CPE rows at
// v0.16.2 (speed-up-cpe-matching design D3).
type cpeRowKind int

const (
	// verifiedRow: NVD, Fortinet, Palo Alto and Cisco. A matching row keeps
	// the record, and any row hides the CVE's VulnCheck and JVN rows for
	// the same part, vendor and product.
	verifiedRow cpeRowKind = iota
	// vulncheckRow: kept on a match when the CVE has no verified row.
	vulncheckRow
	// jvnRow: kept on the same part, vendor and product when the CVE has
	// no verified row.
	jvnRow
)

// cpeTable is one feed's CPE rows: a child table joined to its parent for
// the CVE ID, and the query that reads the rows of one part, vendor and
// product.
type cpeTable struct {
	feed  string
	kind  cpeRowKind
	query string
}

// cpeTables builds, from upstream's model types with GORM's default naming
// (as idColumns does), the query for each CPE-bearing feed, verified feeds
// first (speed-up-cpe-matching design D2). Each query returns the CVE ID
// and the CpeBase columns upstream's match reads: the URI and the four
// version bounds. NULL reads as "", upstream's zero value.
var cpeTables = sync.OnceValues(func() ([]cpeTable, error) {
	feeds := []struct {
		feed   string
		kind   cpeRowKind
		parent any
		child  any
		fk     string
	}{
		{FeedNVD, verifiedRow, &models.Nvd{}, &models.NvdCpe{}, "NvdID"},
		{FeedFortinet, verifiedRow, &models.Fortinet{}, &models.FortinetCpe{}, "FortinetID"},
		{FeedPaloAlto, verifiedRow, &models.Paloalto{}, &models.PaloaltoProduct{}, "PaloaltoID"},
		{FeedCisco, verifiedRow, &models.Cisco{}, &models.CiscoProduct{}, "CiscoID"},
		{FeedVulnCheck, vulncheckRow, &models.Vulncheck{}, &models.VulncheckCpe{}, "VulncheckID"},
		{FeedJVN, jvnRow, &models.Jvn{}, &models.JvnCpe{}, "JvnID"},
	}
	cache := &sync.Map{}
	out := make([]cpeTable, 0, len(feeds))
	for _, f := range feeds {
		parent, err := gormschema.Parse(f.parent, cache, gormschema.NamingStrategy{})
		if err != nil {
			return nil, fmt.Errorf("name the %s table: %w", f.feed, err)
		}
		child, err := gormschema.Parse(f.child, cache, gormschema.NamingStrategy{})
		if err != nil {
			return nil, fmt.Errorf("name the %s CPE table: %w", f.feed, err)
		}
		// col names a field's column, qualified by the query's alias for
		// its table: p for the parent, c for the child.
		col := func(field string) (string, error) {
			s, alias := child, "c."
			if field == "CveID" || field == "ID" {
				s, alias = parent, "p."
			}
			c := s.LookUpField(field)
			if c == nil || c.DBName == "" {
				return "", fmt.Errorf("upstream's %s model %s has no column for %s", f.feed, s.Name, field)
			}
			return alias + pgx.Identifier{c.DBName}.Sanitize(), nil
		}
		fields := []string{
			"CveID", "URI", "VersionStartExcluding", "VersionStartIncluding", "VersionEndExcluding", "VersionEndIncluding",
			f.fk, "ID", "Part", "Vendor", "Product",
		}
		cols := make([]string, len(fields))
		for i, field := range fields {
			if cols[i], err = col(field); err != nil {
				return nil, err
			}
		}
		selected := make([]string, 6)
		for i, c := range cols[:6] {
			selected[i] = "COALESCE(" + c + ", '')"
		}
		q := fmt.Sprintf("SELECT %s FROM %s c JOIN %s p ON %s = %s WHERE %s = $1 AND %s = $2 AND %s = $3",
			strings.Join(selected, ", "),
			pgx.Identifier{child.Table}.Sanitize(), pgx.Identifier{parent.Table}.Sanitize(),
			cols[6], cols[7], cols[8], cols[9], cols[10])
		out = append(out, cpeTable{feed: f.feed, kind: f.kind, query: q})
	}
	return out, nil
})

// eachCpeRow reads, as the read-only role, the CPE rows of every enabled
// CPE-bearing feed with cpe's part, vendor and product, verified feeds
// first, and calls fn with each row's kind, CVE ID and CpeBase. Rows are
// streamed; fn must not retain row. Disabled feeds are never read. It runs
// only inside a list build, once the stamp said a feed loaded, so a missing
// table is a read failure (a 500), as in enabledIDs
// (bound-serve-database-access design D7). An unreachable database gives
// ErrUnavailable (speed-up-cpe-matching design D2).
func (s *Store) eachCpeRow(ctx context.Context, cpe string, fn func(kind cpeRowKind, cveID string, row *models.CpeBase)) error {
	wfn, err := naming.UnbindURI(cpe)
	if err != nil {
		return fmt.Errorf("parse %s: %w", cpe, err)
	}
	part := wfn.GetString(common.AttributePart)
	vendor := wfn.GetString(common.AttributeVendor)
	product := wfn.GetString(common.AttributeProduct)

	tables, err := cpeTables()
	if err != nil {
		return err
	}
	pool, err := s.pool.Get(ctx)
	if err != nil {
		return err
	}
	for _, t := range tables {
		if !s.enabled(t.feed) {
			continue
		}
		rows, err := pool.Query(ctx, t.query, part, vendor, product)
		if err == nil {
			var cveID string
			var row models.CpeBase
			_, err = pgx.ForEachRow(rows, []any{
				&cveID, &row.URI,
				&row.VersionStartExcluding, &row.VersionStartIncluding,
				&row.VersionEndExcluding, &row.VersionEndIncluding,
			}, func() error {
				fn(t.kind, cveID, &row)
				return nil
			})
		}
		// A missing table is a read failure: this runs only inside a list
		// build, after the stamp said a feed loaded
		// (bound-serve-database-access design D7, CR-032).
		if err != nil {
			return db.ReadFailure(ctx, s.logger, err, ErrUnavailable, schema, t.feed+" CPE rows")
		}
	}
	return nil
}

// cpeRowIDs returns, in numeric order, the CVEs that upstream's
// GetByCpeURI would list for cpe at v0.16.2, with the disabled feeds
// masked and IDs that are not CVE IDs left out: those with an enabled-feed record that
// upstream's filterCveDetailByCpeURI keeps (speed-up-cpe-matching design
// D2, D3, D7).
//
// Every row read has cpe's part, vendor and product, so a CVE with any
// verified row (NVD, Fortinet, Palo Alto, Cisco) is one where upstream's
// isCpeURIAlsoDefinedInVerifiedDataSource holds for its VulnCheck and JVN
// rows, which are then ignored. Otherwise a VulnCheck row counts on
// upstream's match and a JVN row on isSamePartVendorProduct. Verified rows
// come first, so each row is decided as it arrives; a match error is no
// match, as upstream logs and goes on. TestCpeRowsMatchPerCVEPath checks
// this against the per-CVE path.
func (s *Store) cpeRowIDs(ctx context.Context, cpe string) ([]string, error) {
	// verified holds the CVEs with a verified row, true once one matches;
	// weaker holds those kept on a VulnCheck or JVN row.
	verified := map[string]bool{}
	weaker := map[string]struct{}{}
	err := s.eachCpeRow(ctx, cpe, func(kind cpeRowKind, cveID string, row *models.CpeBase) {
		// Only IDs in the API's CVE form count, as in enabledIDs:
		// upstream's Palo Alto and Cisco tables keep an advisory's own ID
		// in cve_id when it has no CVE (speed-up-cpe-matching D7), and any
		// feed can hold a malformed one (fix-api-data-edge-cases D1).
		if !cveid.Valid(cveID) {
			return
		}
		if kind == verifiedRow {
			if !verified[cveID] {
				verified[cveID] = rowMatches(cpe, row)
			}
			return
		}
		if _, ok := verified[cveID]; ok {
			return
		}
		if _, ok := weaker[cveID]; ok {
			return
		}
		var keep bool
		if kind == vulncheckRow {
			keep = rowMatches(cpe, row)
		} else {
			same, err := samePVP(cpe, row.URI)
			keep = err == nil && same
		}
		if keep {
			weaker[cveID] = struct{}{}
		}
	})
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(verified)+len(weaker))
	for id, matched := range verified {
		if matched {
			out = append(out, id)
		}
	}
	for id := range weaker {
		out = append(out, id)
	}
	cveid.Sort(out)
	return out, nil
}

// rowMatches reports whether upstream's match keeps row for cpe: an exact,
// rough or vendor-product match. An error is no match.
func rowMatches(cpe string, row *models.CpeBase) bool {
	exact, rough, vendorProduct, err := matchRow(cpe, *row)
	return err == nil && (exact || rough || vendorProduct)
}
