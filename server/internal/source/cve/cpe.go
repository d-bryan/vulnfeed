package cve

import (
	"context"
	"strings"

	"github.com/knqyf263/go-cpe/naming"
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

// cpeList returns, in numeric order, the CVEs of v's feeds matching cpe,
// from the list cache (add-cursor-pagination design D1, D4). The list is
// built from the CPE rows (view.cpeIDs; speed-up-cpe-matching design D3).
//
// The cache may answer from an entry built on a newer view than v. That is
// fine for a list answered alone, but when ownView is set the caller reads
// details on v next, so such a list is computed again, uncached, on v, and
// one response never mixes generations (owned-sqlite-storage carry e).
func (s *Store) cpeList(ctx context.Context, v *view, cpe string, ownView bool) ([]string, error) {
	at := v.stamp()
	ids, built, err := s.lists.GetAt(ctx, at, cpeKey(cpe), func(ctx context.Context) (any, int, error) {
		ids, err := v.cpeIDs(ctx, cpe)
		if err != nil {
			return nil, 0, err
		}
		return ids, len(ids), nil
	})
	if err != nil {
		return nil, err
	}
	if ownView && !built.Equal(at) {
		return v.cpeIDs(ctx, cpe)
	}
	return ids.([]string), nil
}
