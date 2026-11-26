package cve

import (
	"context"
	"fmt"
	"strings"

	"github.com/knqyf263/go-cpe/naming"
	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"
	"golang.org/x/sync/errgroup"

	"github.com/d-bryan/vulnfeed/internal/db"
)

// validCpe reports whether uri is a CPE 2.2 URI (cpe:/<part>:<vendor>:…),
// parsed with the go-cpe binding upstream's matching uses (spec cve-source,
// "List CVE IDs by CPE"; design D4). CPE 2.3 formatted strings are not
// accepted.
func validCpe(uri string) bool {
	if !strings.HasPrefix(uri, "cpe:/") {
		return false
	}
	_, err := naming.UnbindURI(uri)
	return err == nil
}

// cpeIDs returns, in numeric order, the CVEs with an enabled-feed record
// matching cpe, from the list cache (add-cursor-pagination design D1, D4).
// The list is built from the CPE rows (speed-up-cpe-matching design D3).
func (s *Store) cpeIDs(ctx context.Context, cpe string) ([]string, error) {
	v, err := s.lists.Get(ctx, cpeKey(cpe), func(ctx context.Context) (any, int, error) {
		ids, err := s.cpeRowIDs(ctx, cpe)
		if err != nil {
			return nil, 0, err
		}
		return ids, len(ids), nil
	})
	if v == nil || err != nil {
		return nil, err
	}
	return v.([]string), nil
}

// CpeDetails returns the details of ids, in the given order, keeping only
// the enabled-feed records that match cpe (spec cve-source, "List CVEs by
// CPE"). An ID that no longer matches, because a load changed it since its
// list was built, is left out.
func (s *Store) CpeDetails(ctx context.Context, cpe string, ids []string) ([]CveDetail, error) {
	mapped := make([]*CveDetail, len(ids))
	if err := s.eachMatch(ctx, cpe, ids, func(i int, d *models.CveDetail) {
		m := mapDetail(*d)
		mapped[i] = &m
	}); err != nil {
		return nil, err
	}
	out := make([]CveDetail, 0, len(ids))
	for _, d := range mapped {
		if d != nil {
			out = append(out, *d)
		}
	}
	return out, nil
}

// eachMatch reads ids at batchConcurrency, masks and CPE-filters each
// detail, and calls keep with the ID's position and its filtered detail
// when a CPE-bearing feed still has a matching record: upstream's
// GetByCpeURI rule at v0.16.2, made concurrent. keep runs concurrently,
// once per position, and must not retain d. It is also the reference that
// TestCpeRowsMatchPerCVEPath holds cpeRowIDs to (speed-up-cpe-matching
// design D4). Each read goes through the driver's bound; masking and
// filtering run after its slot is released (bound-serve-database-access
// design D4).
func (s *Store) eachMatch(ctx context.Context, cpe string, ids []string, keep func(i int, d *models.CveDetail)) error {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(batchConcurrency)
	for i, id := range ids {
		g.Go(s.recovered(func() error {
			var d *models.CveDetail
			err := s.drv.Do(gctx, func(drv cvedb.DB) error {
				var err error
				d, err = drv.Get(id)
				return err
			})
			// ids come from a list built after the stamp said a feed loaded,
			// so a missing table is a read failure, not "never loaded"
			// (bound-serve-database-access design D7, CR-032).
			if err != nil {
				return db.ReadFailure(gctx, s.logger, err, ErrUnavailable, schema, id)
			}
			s.mask(d)
			if err := filterByCpe(cpe, d); err != nil {
				return fmt.Errorf("filter %s by %s: %w", id, cpe, err)
			}
			if len(d.Nvds)+len(d.Vulnchecks)+len(d.Jvns)+len(d.Fortinets)+len(d.Paloaltos)+len(d.Ciscos) > 0 {
				keep(i, d)
			}
			return nil
		}))
	}
	return g.Wait()
}
