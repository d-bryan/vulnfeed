package cve

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/knqyf263/go-cpe/common"
	"github.com/knqyf263/go-cpe/naming"
	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/server/internal/cveid"
	"github.com/d-bryan/vulnfeed/server/internal/source/cve/sqlitedb"
	"github.com/d-bryan/vulnfeed/server/internal/store"
)

// The reads behind the CVE operations, each over the feeds of one view.
// Errors from a generation go through readFailure.

// detail returns what the view's feeds hold for id: each feed's records,
// decoded from its record row into that feed's slice of the detail, as
// upstream's Get fills them. found is false when no feed has a record.
// Disabled feeds have no handle, so they are never read (BR-002).
func (v *view) detail(ctx context.Context, id string) (models.CveDetail, bool, error) {
	if hook := v.s.beforeDetail; hook != nil {
		if err := hook(id); err != nil {
			return models.CveDetail{}, false, err
		}
	}
	d := models.CveDetail{CveID: id}
	found := false
	for i, h := range v.handles {
		model, err := h.Q.GetRecord(ctx, id)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err == nil {
			err = decodeRecords(&d, v.feeds[i], model)
		}
		if err != nil {
			return models.CveDetail{}, false, v.s.readFailure(ctx, v.feeds[i], err)
		}
		found = true
	}
	return d, found, nil
}

// decodeRecords decodes model, a record row's zstd-compressed JSON array of
// feed's upstream models (writer.go), into feed's slice of d. Times decode
// from their RFC 3339 text; the mappers report them in UTC.
func decodeRecords(d *models.CveDetail, feed string, model []byte) error {
	raw, err := store.Decompress(model)
	if err != nil {
		return fmt.Errorf("decompress the %s records of %s: %w", feed, d.CveID, err)
	}
	var into any
	switch feed {
	case FeedNVD:
		into = &d.Nvds
	case FeedVulnCheck:
		into = &d.Vulnchecks
	case FeedEUVD:
		into = &d.Euvds
	case FeedCisco:
		into = &d.Ciscos
	case FeedPaloAlto:
		into = &d.Paloaltos
	case FeedMitre:
		into = &d.Mitres
	case FeedFortinet:
		into = &d.Fortinets
	case FeedJVN:
		into = &d.Jvns
	default:
		return fmt.Errorf("%q is not a CVE feed", feed)
	}
	if err := json.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("decode the %s records of %s: %w", feed, d.CveID, err)
	}
	return nil
}

// cpeDetail is detail filtered by cpe as upstream's GetByCpeURI does at
// v0.16.2: filterByCpeURI keeps the matching records of each CPE-bearing
// feed, and the CVE is kept only when one of them still has a record.
func (v *view) cpeDetail(ctx context.Context, cpe, id string) (models.CveDetail, bool, error) {
	d, found, err := v.detail(ctx, id)
	if err != nil || !found {
		return models.CveDetail{}, false, err
	}
	if err := filterByCpeURI(cpe, &d); err != nil {
		return models.CveDetail{}, false, fmt.Errorf("filter %s by %s: %w", id, cpe, err)
	}
	if len(d.Nvds)+len(d.Vulnchecks)+len(d.Jvns)+len(d.Fortinets)+len(d.Paloaltos)+len(d.Ciscos) == 0 {
		return models.CveDetail{}, false, nil
	}
	return d, true, nil
}

// ids returns, in numeric order, the IDs of every CVE a feed of the view
// has: the union of each feed's record keys. Only IDs in the API's CVE form
// are listed, the rule the cursors use (cveid.Valid), so every listed ID is
// a valid cursor key (fix-api-data-edge-cases D1); the writer already
// stores no other key. Never nil, so an empty list answers [].
func (v *view) ids(ctx context.Context) ([]string, error) {
	seen := map[string]struct{}{}
	for i, h := range v.handles {
		rows, err := h.Q.ListRecordIDs(ctx)
		if err != nil {
			return nil, v.s.readFailure(ctx, v.feeds[i], err)
		}
		for _, id := range rows {
			if cveid.Valid(id) {
				seen[id] = struct{}{}
			}
		}
	}
	out := make([]string, 0, len(seen))
	for id := range seen {
		out = append(out, id)
	}
	cveid.Sort(out)
	return out, nil
}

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

// cpeFeeds are the CPE-bearing feeds, verified feeds first, so each row is
// decided as it arrives (speed-up-cpe-matching design D2).
var cpeFeeds = []struct {
	feed string
	kind cpeRowKind
}{
	{FeedNVD, verifiedRow},
	{FeedFortinet, verifiedRow},
	{FeedPaloAlto, verifiedRow},
	{FeedCisco, verifiedRow},
	{FeedVulnCheck, vulncheckRow},
	{FeedJVN, jvnRow},
}

// cpeIDs returns, in numeric order, the CVEs that upstream's GetByCpeURI
// would list for cpe at v0.16.2 over the view's feeds: those with a record
// that upstream's filterCveDetailByCpeURI keeps (speed-up-cpe-matching
// design D2, D3, D7). Never nil.
//
// The rows read are those stored under cpe's part, vendor and product
// (cpe_row's key, taken from each row's own CpeBase when it was written),
// so a CVE with any verified row (NVD, Fortinet, Palo Alto, Cisco) is one
// where upstream's isCpeURIAlsoDefinedInVerifiedDataSource holds for its
// VulnCheck and JVN rows, which are then ignored. Otherwise a VulnCheck row
// counts on cpeMatch and a JVN row on samePartVendorProduct. A match error
// is no match, as upstream logs and goes on. TestCpePathMatchesPerCVEPath
// checks this against the per-CVE path (cpeDetail).
func (v *view) cpeIDs(ctx context.Context, cpe string) ([]string, error) {
	wfn, err := naming.UnbindURI(cpe)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", cpe, err)
	}
	key := sqlitedb.ListCpeRowsParams{
		Part:    wfn.GetString(common.AttributePart),
		Vendor:  wfn.GetString(common.AttributeVendor),
		Product: wfn.GetString(common.AttributeProduct),
	}

	// verified holds the CVEs with a verified row, true once one matches;
	// weaker holds those kept on a VulnCheck or JVN row.
	verified := map[string]bool{}
	weaker := map[string]struct{}{}
	for _, f := range cpeFeeds {
		h, ok := v.handle(f.feed)
		if !ok {
			continue
		}
		rows, err := h.Q.ListCpeRows(ctx, key)
		if err != nil {
			return nil, v.s.readFailure(ctx, f.feed, err)
		}
		for _, r := range rows {
			if !cveid.Valid(r.CveID) {
				continue
			}
			row := models.CpeBase{
				URI:                   r.Uri,
				VersionStartExcluding: r.VersionStartExcluding,
				VersionStartIncluding: r.VersionStartIncluding,
				VersionEndExcluding:   r.VersionEndExcluding,
				VersionEndIncluding:   r.VersionEndIncluding,
			}
			if f.kind == verifiedRow {
				if !verified[r.CveID] {
					verified[r.CveID] = rowMatches(cpe, row)
				}
				continue
			}
			if _, ok := verified[r.CveID]; ok {
				continue
			}
			if _, ok := weaker[r.CveID]; ok {
				continue
			}
			var keep bool
			if f.kind == vulncheckRow {
				keep = rowMatches(cpe, row)
			} else {
				same, err := samePartVendorProduct(cpe, row.URI)
				keep = err == nil && same
			}
			if keep {
				weaker[r.CveID] = struct{}{}
			}
		}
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
func rowMatches(cpe string, row models.CpeBase) bool {
	exact, rough, vendorProduct, err := cpeMatch(cpe, row)
	return err == nil && (exact || rough || vendorProduct)
}

// advisories returns the advisories of feed in the view through
// advisoryList's rules: each advisory with the CVEs it covers. A feed the
// view does not hold (enabled, nothing published) has none; the list is
// never nil, so it answers [].
func (v *view) advisories(ctx context.Context, feed string) ([]AdvisoryCves, error) {
	h, ok := v.handle(feed)
	if !ok {
		return []AdvisoryCves{}, nil
	}
	rows, err := h.Q.ListAdvisories(ctx)
	if err != nil {
		return nil, v.s.readFailure(ctx, feed, err)
	}
	m := map[string][]string{}
	for _, r := range rows {
		m[r.AdvisoryID] = append(m[r.AdvisoryID], r.CveID)
	}
	return advisoryList(m), nil
}
