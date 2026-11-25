package cve

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/knqyf263/go-cpe/naming"
	cvedb "github.com/vulsio/go-cve-dictionary/db"
	"github.com/vulsio/go-cve-dictionary/models"
	"golang.org/x/sync/errgroup"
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
// matching cpe, from the list cache (design D1, D4).
func (s *Store) cpeIDs(ctx context.Context, cpe string) ([]string, error) {
	v, err := s.lists.get(ctx, cpeKey(cpe), func(ctx context.Context) (any, int, error) {
		ids, err := s.matchCpe(ctx, cpe)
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

// matchCpe runs upstream's GetByCpeURI rule at v0.16.2 with the reads made
// concurrently: upstream's candidate query, then for each candidate a Get,
// the disabled feeds masked, upstream's filter, and the candidate kept when
// a CPE-bearing feed still has a record (design D4).
func (s *Store) matchCpe(ctx context.Context, cpe string) ([]string, error) {
	drv, err := s.driver()
	if err != nil {
		return nil, err
	}
	rdb, ok := drv.(*cvedb.RDBDriver)
	if !ok {
		return nil, fmt.Errorf("the cve driver is a %T, not upstream's RDB driver", drv)
	}
	ids, err := candidates(rdb, cpe)
	if err != nil {
		return nil, s.classify(ctx, fmt.Errorf("find CVE candidates for %s: %w", cpe, err))
	}
	// Only a yes or no per candidate is kept: each detail is dropped as
	// soon as it is matched, so a large CPE does not hold thousands of full
	// CVE records at once (task 11.1 measured 5.2 GB when it did).
	keep := make([]bool, len(ids))
	if err := s.eachMatch(ctx, drv, cpe, ids, func(i int, _ *models.CveDetail) { keep[i] = true }); err != nil {
		return nil, err
	}
	out := make([]string, 0, len(ids))
	for i, id := range ids {
		if keep[i] {
			out = append(out, id)
		}
	}
	sortCveIDs(out)
	return out, nil
}

// CpeDetails returns the details of ids, in the given order, keeping only
// the enabled-feed records that match cpe (spec cve-source, "List CVEs by
// CPE"). An ID that no longer matches, because a load changed it since its
// list was built, is left out.
func (s *Store) CpeDetails(ctx context.Context, cpe string, ids []string) ([]CveDetail, error) {
	drv, err := s.driver()
	if err != nil {
		return nil, err
	}
	mapped := make([]*CveDetail, len(ids))
	if err := s.eachMatch(ctx, drv, cpe, ids, func(i int, d *models.CveDetail) {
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
// when a CPE-bearing feed still has a matching record. keep runs
// concurrently, once per position, and must not retain d.
func (s *Store) eachMatch(ctx context.Context, drv cvedb.DB, cpe string, ids []string, keep func(i int, d *models.CveDetail)) error {
	g, gctx := errgroup.WithContext(ctx)
	g.SetLimit(batchConcurrency)
	for i, id := range ids {
		g.Go(func() error {
			if err := gctx.Err(); err != nil {
				return err
			}
			d, err := drv.Get(id)
			if isUndefinedTable(err) {
				return nil
			}
			if err != nil {
				return s.classify(gctx, fmt.Errorf("read %s: %w", id, err))
			}
			s.mask(d)
			if err := filterByCpe(cpe, d); err != nil {
				return fmt.Errorf("filter %s by %s: %w", id, cpe, err)
			}
			if len(d.Nvds)+len(d.Vulnchecks)+len(d.Jvns)+len(d.Fortinets)+len(d.Paloaltos)+len(d.Ciscos) > 0 {
				keep(i, d)
			}
			return nil
		})
	}
	return g.Wait()
}

// classify turns an unreachable database into ErrUnavailable (503), as
// Get does, and leaves other errors as they are.
func (s *Store) classify(ctx context.Context, err error) error {
	if isUnreachable(err) && !errors.Is(err, ErrUnavailable) {
		s.logger.ErrorContext(ctx, "the cve database cannot be reached; CVE requests answer 503", "error", err)
		return ErrUnavailable
	}
	return err
}
