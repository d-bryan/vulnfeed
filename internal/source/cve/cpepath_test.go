package cve

import (
	"maps"
	"slices"
	"testing"

	"github.com/knqyf263/go-cpe/common"
	"github.com/knqyf263/go-cpe/naming"
	"github.com/vulsio/go-cve-dictionary/fetcher"
	"github.com/vulsio/go-cve-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/cveid"
	"github.com/d-bryan/vulnfeed/internal/source/cve/sqlitedb"
)

// parityStores publishes each parity scenario that loads a feed into its
// own storage.dir and calls fn with its store and view.
func parityStores(t *testing.T, fn func(t *testing.T, s *Store, v *view)) {
	t.Helper()
	for _, sc := range parityScenarios {
		if len(sc.Loaded) == 0 {
			continue
		}
		t.Run(sc.Name, func(t *testing.T) {
			root := t.TempDir()
			publishParity(t, root, sc.Loaded...)
			s := newTestStore(t, root, sc.Feeds)
			v, err := s.acquire(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			defer v.release()
			fn(t, s, v)
		})
	}
}

// gridURIs are the distinct CPE 2.2 URIs matchGrid asks for: the requests
// listCveIds?cpe= accepts.
func gridURIs(t *testing.T) []string {
	t.Helper()
	cases, _ := matchGrid(t)
	var out []string
	for _, c := range cases {
		if validCpe(c.uri) {
			out = append(out, c.uri)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// candidates is upstream's getCveIDsByPartVendorProduct at v0.16.2 over
// the view: the CVEs with a CPE row of an enabled CPE-bearing feed stored
// under uri's part, vendor and product, in cveid order.
func candidates(t *testing.T, v *view, uri string) []string {
	t.Helper()
	wfn, err := naming.UnbindURI(uri)
	if err != nil {
		t.Fatal(err)
	}
	key := sqlitedb.ListCpeRowsParams{
		Part:    wfn.GetString(common.AttributePart),
		Vendor:  wfn.GetString(common.AttributeVendor),
		Product: wfn.GetString(common.AttributeProduct),
	}
	seen := map[string]bool{}
	for _, f := range cpeFeeds {
		h, ok := v.handle(f.feed)
		if !ok {
			continue
		}
		rows, err := h.Q.ListCpeRows(t.Context(), key)
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range rows {
			seen[r.CveID] = true
		}
	}
	out := slices.Collect(maps.Keys(seen))
	cveid.Sort(out)
	return out
}

// Speed-up-cpe-matching design D4, ported onto files (was
// TestCpeRowsMatchPerCVEPath): for every scenario and every grid URI, the
// list built from the CPE rows, decided row by row, equals the per-CVE
// reference, upstream's GetByCpeURI at v0.16.2: each candidate CVE's whole
// detail filtered by filterByCpeURI, kept when a CPE-bearing feed still has
// a record, in cveid order.
//
// The candidates are upstream's (candidates), not every stored CVE: Task
// 1's fixture rows are deliberately not upstream-shaped (some store pan-os
// unescaped while the request's key is pan\-os), so a CVE with no row
// under the key can still match by URI in the filter, and upstream's
// GetByCpeURI does not list it either.
func TestCpePathMatchesPerCVEPath(t *testing.T) {
	uris := gridURIs(t)
	nonEmpty, dropped := 0, 0
	parityStores(t, func(t *testing.T, _ *Store, v *view) {
		for _, uri := range uris {
			got, err := v.cpeIDs(t.Context(), uri)
			if err != nil {
				t.Fatalf("cpeIDs(%s): %v", uri, err)
			}
			want := []string{}
			for _, id := range candidates(t, v, uri) {
				d, found, err := v.detail(t.Context(), id)
				if err != nil || !found {
					t.Fatalf("detail(%s) = found %v, %v", id, found, err)
				}
				dropped += upstreamShaped(&d)
				if err := filterByCpeURI(uri, &d); err != nil {
					t.Fatal(err)
				}
				if len(d.Nvds)+len(d.Vulnchecks)+len(d.Jvns)+len(d.Fortinets)+len(d.Paloaltos)+len(d.Ciscos) > 0 {
					want = append(want, id)
				}
			}
			if !slices.Equal(got, want) {
				t.Errorf("%s: the CPE rows give %v, the per-CVE path %v", uri, got, want)
			}
			if len(want) > 0 {
				nonEmpty++
			}
		}
	})
	if nonEmpty == 0 {
		t.Error("no grid URI matched any CVE; the check compares only empty lists")
	}
	t.Logf("%d grid lists matched a CVE; the reference left out %d CPE rows not upstream-shaped", nonEmpty, dropped)
}

// upstreamShaped drops from d every CPE row whose stored part, vendor and
// product are not what go-cve's fetchers derive from its URI
// (fetcher.ParseCpeURI), and returns how many it dropped. Upstream writes
// no such row; Task 1's fixtures hold some on purpose (pan-os stored
// unescaped), and their URI can match a request whose key they are not
// stored under.
func upstreamShaped(d *models.CveDetail) int {
	dropped := 0
	keep := func(b models.CpeBase) bool {
		p, err := fetcher.ParseCpeURI(b.URI)
		ok := err == nil && p.Part == b.Part && p.Vendor == b.Vendor && p.Product == b.Product
		if !ok {
			dropped++
		}
		return ok
	}
	for i := range d.Nvds {
		d.Nvds[i].Cpes = slices.DeleteFunc(d.Nvds[i].Cpes, func(c models.NvdCpe) bool { return !keep(c.CpeBase) })
	}
	for i := range d.Vulnchecks {
		d.Vulnchecks[i].Cpes = slices.DeleteFunc(d.Vulnchecks[i].Cpes, func(c models.VulncheckCpe) bool { return !keep(c.CpeBase) })
	}
	for i := range d.Fortinets {
		d.Fortinets[i].Cpes = slices.DeleteFunc(d.Fortinets[i].Cpes, func(c models.FortinetCpe) bool { return !keep(c.CpeBase) })
	}
	for i := range d.Paloaltos {
		d.Paloaltos[i].Affected = slices.DeleteFunc(d.Paloaltos[i].Affected, func(c models.PaloaltoProduct) bool { return !keep(c.CpeBase) })
	}
	for i := range d.Ciscos {
		d.Ciscos[i].Affected = slices.DeleteFunc(d.Ciscos[i].Affected, func(c models.CiscoProduct) bool { return !keep(c.CpeBase) })
	}
	for i := range d.Jvns {
		d.Jvns[i].Cpes = slices.DeleteFunc(d.Jvns[i].Cpes, func(c models.JvnCpe) bool { return !keep(c.CpeBase) })
	}
	return dropped
}

// fix-api-data-edge-cases D1, ported onto files: no ID listCveIds lists,
// with or without cpe, fails cveid.Valid, so every one is a cursor key.
func TestCpeListsKeepOnlyCveIDs(t *testing.T) {
	uris := gridURIs(t)
	parityStores(t, func(t *testing.T, s *Store, _ *view) {
		for _, cpe := range append([]string{""}, uris...) {
			got, err := s.ListIDs(t.Context(), cpe)
			if err != nil {
				t.Fatalf("ListIDs(%q): %v", cpe, err)
			}
			for _, id := range got {
				if !cveid.Valid(id) {
					t.Errorf("ListIDs(%q) lists %q, not a CVE ID", cpe, id)
				}
			}
			if !slices.IsSortedFunc(got, cveid.Compare) {
				t.Errorf("ListIDs(%q) = %v, not in cveid order", cpe, got)
			}
		}
	})
}
