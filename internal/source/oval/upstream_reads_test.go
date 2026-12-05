package oval

import (
	"cmp"
	"encoding/json"
	"log/slog"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	ovaldb "github.com/vulsio/goval-dictionary/db"
	"github.com/vulsio/goval-dictionary/models"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/cveid"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// The exhaustive oracle for the package and CVE reads: every fixture root of
// every family, loaded both through LoadFile into our published generations
// and through goval-dictionary's own InsertOval into goval's SQLite driver,
// answers every package (with and without each arch the root carries, every
// page walked at limit 1 and at the default) and every CVE the same through
// our Store as through goval's GetByPackName and GetByCveID mapped by our
// DTO mapper. Only the six arrays whose order goval leaves unspecified
// compare as multisets (parityEqual). This replaces the PostgreSQL-backed
// TestPackagePagesMatchUpstream and TestCveLookupMatchesUpstream. goval's db
// package is linked into this test binary only; `go list -deps
// ./cmd/vulnfeed` shows none. Phase 4 drops goval's database drivers, and
// these comparisons then become recorded goldens.

// upstreamRoot is one fixture root as both sides hold it.
type upstreamRoot struct {
	family, release string   // our family name; the root's release, as a request names it
	gfam            string   // goval's family string
	names           []string // distinct package names, sorted
	arches          []string // distinct non-empty package arches, sorted
	cves            []string // distinct valid CVE IDs, numeric order
}

// upstreamFixture loads every parityLoads release into goval's own SQLite
// driver and into our published generations, and returns goval's driver,
// our store and every root our store reaches through its own item.
func upstreamFixture(t *testing.T) (ovaldb.DB, *Store, []upstreamRoot) {
	t.Helper()
	// goval's InsertOval reads batch-size and log-json from the global viper,
	// which only ingest sets.
	if err := ingest.SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	lite, err := ovaldb.NewDB("sqlite3", filepath.Join(t.TempDir(), "goval.sqlite3"), false, ovaldb.Option{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = lite.CloseDB() })

	s := NewStore(publishParity(t), parityOVAL, slog.New(slog.DiscardHandler))
	t.Cleanup(s.Close)

	var out []upstreamRoot
	for _, l := range parityLoads {
		f := familyByName(l.Family)
		fetched, err := l.Step(t)(l.Release)
		if err != nil {
			t.Fatalf("fetch %s/%s: %v", l.Family, l.Release, err)
		}
		roots, err := f.build(l.Release, fetched)
		if err != nil {
			t.Fatalf("build %s/%s: %v", l.Family, l.Release, err)
		}
		for i := range roots {
			r := &roots[i]
			// A root our store reaches through another item (Oracle's one
			// file holds every release) is compared with that item's load.
			if tg, err := s.resolve(l.Family, r.OSVersion); err == nil && tg.item == storeItem(l.Family, l.Release) {
				out = append(out, newUpstreamRoot(l.Family, r))
			}
			if err := lite.InsertOval(r); err != nil {
				t.Fatalf("goval InsertOval %s/%s: %v", l.Family, r.OSVersion, err)
			}
		}
	}
	return lite, s, out
}

func newUpstreamRoot(family string, r *models.Root) upstreamRoot {
	ur := upstreamRoot{family: family, release: r.OSVersion, gfam: r.Family}
	names, arches, cves := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, d := range r.Definitions {
		for _, p := range d.AffectedPacks {
			names[p.Name] = true
			if p.Arch != "" {
				arches[p.Arch] = true
			}
		}
		for _, c := range d.Advisory.Cves {
			// Our store keeps only CVE IDs of the API's form, the only ones
			// the API accepts (Task 9).
			if cveid.Valid(c.CveID) {
				cves[c.CveID] = true
			}
		}
	}
	ur.names = slices.Sorted(maps.Keys(names))
	ur.arches = slices.Sorted(maps.Keys(arches))
	ur.cves = slices.Collect(maps.Keys(cves))
	cveid.Sort(ur.cves)
	return ur
}

// upstreamDefinitions is goval's answer as the API gave it on PostgreSQL:
// each definition row once (goval's joins repeat one per matching package
// or CVE row), ordered by definitionId, then row ID, and mapped. The result
// is never nil.
func upstreamDefinitions(defs []models.Definition) []OvalDefinition {
	seen := map[uint]bool{}
	var unique []models.Definition
	for _, d := range defs {
		if !seen[d.ID] {
			seen[d.ID] = true
			unique = append(unique, d)
		}
	}
	slices.SortFunc(unique, func(a, b models.Definition) int {
		return cmp.Or(strings.Compare(a.DefinitionID, b.DefinitionID), cmp.Compare(a.ID, b.ID))
	})
	out := make([]OvalDefinition, len(unique))
	for i := range unique {
		out[i] = mapDefinition(&unique[i])
	}
	return out
}

// walkPages returns every page of s.PackagePage at limit, concatenated.
func walkPages(t *testing.T, s *Store, family, release, name, arch string, limit int) []OvalDefinition {
	t.Helper()
	out := []OvalDefinition{}
	cursor := ""
	for range 100_000 {
		p, err := s.PackagePage(t.Context(), family, release, name, arch, cursor, limit)
		if err != nil {
			t.Fatalf("%s/%s %q arch %q limit %d: %v", family, release, name, arch, limit, err)
		}
		if len(p.Items) > limit {
			t.Fatalf("%s/%s %q: a page of %d items at limit %d", family, release, name, len(p.Items), limit)
		}
		out = append(out, p.Items...)
		if cursor = p.NextCursor; cursor == "" {
			return out
		}
	}
	t.Fatal("the walk did not end")
	return nil
}

// sameDefinitions compares got with want as op's 200 body, through
// parityEqual.
func sameDefinitions(t *testing.T, op string, got, want []OvalDefinition) (bool, string, string) {
	t.Helper()
	wrap := func(defs []OvalDefinition) []byte {
		var v any = api.Page[OvalDefinition]{Items: defs}
		if op == "listOvalByCve" {
			v = OvalDefinitions{Definitions: defs}
		}
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	g, w := wrap(got), wrap(want)
	return parityEqual(op, g, w), clip(g), clip(w)
}

// Every package of every fixture root, with no arch and with each arch the
// root carries, walked at limit 1 and at the default page size, equals
// goval's GetByPackName.
func TestPackageReadsMatchUpstream(t *testing.T) {
	lite, s, roots := upstreamFixture(t)
	compared := map[string]int{}
	nonEmpty := map[string]int{}
	for _, r := range roots {
		for _, name := range r.names {
			for _, arch := range append([]string{""}, r.arches...) {
				defs, err := lite.GetByPackName(r.gfam, r.release, name, arch)
				if err != nil {
					t.Fatal(err)
				}
				want := upstreamDefinitions(defs)
				if len(want) > 0 {
					nonEmpty[r.family]++
				}
				for _, limit := range []int{1, api.ObjectPageSize} {
					got := walkPages(t, s, r.family, r.release, name, arch, limit)
					if ok, g, w := sameDefinitions(t, "listOvalByPackage", got, want); !ok {
						t.Errorf("%s/%s %q arch %q at limit %d:\n got %s\nwant %s", r.family, r.release, name, arch, limit, g, w)
					}
				}
				compared[r.family]++
			}
		}
	}
	for i := range families {
		if compared[families[i].name] == 0 {
			t.Errorf("no package of %s was compared", families[i].name)
		}
		// Two empty answers agree, so a family where goval finds nothing
		// would pass without checking a single definition.
		if nonEmpty[families[i].name] == 0 {
			t.Errorf("goval answered every package read of %s with no definitions", families[i].name)
		}
	}
	t.Logf("compared %v package reads per family, %v with definitions", compared, nonEmpty)
}

// Every CVE of every fixture root, with no arch and with each arch the
// root carries, equals goval's GetByCveID.
func TestCveReadsMatchUpstream(t *testing.T) {
	lite, s, roots := upstreamFixture(t)
	compared := map[string]int{}
	for _, r := range roots {
		for _, id := range r.cves {
			for _, arch := range append([]string{""}, r.arches...) {
				defs, err := lite.GetByCveID(r.gfam, r.release, id, arch)
				if err != nil {
					t.Fatal(err)
				}
				want := upstreamDefinitions(defs)
				if len(want) == 0 {
					t.Fatalf("%s/%s %s arch %q: goval finds nothing for a CVE the root names", r.family, r.release, id, arch)
				}
				got, err := s.ByCve(t.Context(), r.family, r.release, id, arch)
				if err != nil {
					t.Fatalf("%s/%s %s arch %q: %v", r.family, r.release, id, arch, err)
				}
				if ok, g, w := sameDefinitions(t, "listOvalByCve", got, want); !ok {
					t.Errorf("%s/%s %s arch %q:\n got %s\nwant %s", r.family, r.release, id, arch, g, w)
				}
				compared[r.family]++
			}
		}
	}
	for i := range families {
		if compared[families[i].name] == 0 {
			t.Errorf("no CVE of %s was compared", families[i].name)
		}
	}
	t.Logf("compared %v CVE reads per family", compared)
}
