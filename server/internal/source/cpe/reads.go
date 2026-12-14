package cpe

import (
	"context"

	"github.com/d-bryan/vulnfeed/server/internal/source/cpe/sqlitedb"
)

// pairRow is one distinct vendor/product pair, as upstream stores the
// values (WFN attribute values, escaped).
type pairRow struct{ vendor, product string }

// cpeRow is one distinct CPE of a feed: its 2.2 URI, its 2.3 formatted
// string and whether that feed marks it deprecated.
type cpeRow struct {
	uri, fs    string
	deprecated bool
}

// titleCpe is one CPE of a title.
type titleCpe struct {
	title string
	cpeRow
}

// The four reads behind the CPE operations, each over every feed of the
// view: the enabled feeds' files unioned, with vendor, product and title
// matched with =, never LIKE (spec section 6). Rows come in feed order, then
// in each query's SQL order, so the first row of a repeated (uri,
// deprecated) is the first feed's smallest formatted string, the one
// sortUnique and flatten keep (Global constraints, Order).
// TestReadsMatchRecorded holds the results equal to upstream's own reads,
// as recorded from go-cpe's SQLite driver.

// pairs returns the distinct vendor/product pairs of each feed, current or
// deprecated. Unsorted.
func (v *view) pairs(ctx context.Context) ([]pairRow, error) {
	var out []pairRow
	for i, h := range v.handles {
		rows, err := h.Q.ListPairs(ctx)
		if err != nil {
			return nil, v.s.readFailure(ctx, v.feeds[i], err)
		}
		for _, r := range rows {
			out = append(out, pairRow{vendor: r.Vendor, product: r.Product})
		}
	}
	return out, nil
}

// entries returns the distinct CPEs of each feed whose vendor and product
// equal the given values exactly.
func (v *view) entries(ctx context.Context, vendor, product string) ([]cpeRow, error) {
	var out []cpeRow
	for i, h := range v.handles {
		rows, err := h.Q.ListEntries(ctx, sqlitedb.ListEntriesParams{Vendor: vendor, Product: product})
		if err != nil {
			return nil, v.s.readFailure(ctx, v.feeds[i], err)
		}
		for _, r := range rows {
			out = append(out, cpeRow{uri: r.CpeUri, fs: r.CpeFs, deprecated: r.Deprecated == 1})
		}
	}
	return out, nil
}

// titles returns the distinct non-empty titles of each feed. Unsorted.
func (v *view) titles(ctx context.Context) ([]string, error) {
	var out []string
	for i, h := range v.handles {
		rows, err := h.Q.ListTitles(ctx)
		if err != nil {
			return nil, v.s.readFailure(ctx, v.feeds[i], err)
		}
		out = append(out, rows...)
	}
	return out, nil
}

// titleCPEs returns the distinct CPEs of each feed whose title is one of
// titles: one indexed query per title and feed, since a prepared statement
// cannot take a list.
func (v *view) titleCPEs(ctx context.Context, titles []string) ([]titleCpe, error) {
	var out []titleCpe
	for i, h := range v.handles {
		for _, title := range titles {
			rows, err := h.Q.ListTitleCpes(ctx, title)
			if err != nil {
				return nil, v.s.readFailure(ctx, v.feeds[i], err)
			}
			for _, r := range rows {
				out = append(out, titleCpe{title: title, cpeRow: cpeRow{uri: r.CpeUri, fs: r.CpeFs, deprecated: r.Deprecated == 1}})
			}
		}
	}
	return out, nil
}
