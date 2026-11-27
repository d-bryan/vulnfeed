package oval

import (
	"testing"

	"github.com/vulsio/goval-dictionary/models"
)

func roots(rels ...string) []models.Root {
	out := make([]models.Root, len(rels))
	for i, r := range rels {
		out[i] = models.Root{OSVersion: r, Definitions: []models.Definition{{DefinitionID: r}}}
	}
	return out
}

// Design D6: the definitions a load holds for its release, counting a SUSE
// release's service packs.
func TestDefinitionsFor(t *testing.T) {
	sles, oracle := familyByName("suse-enterprise-server"), familyByName("oracle")
	for _, tc := range []struct {
		f    *family
		rel  string
		in   []models.Root
		want int
	}{
		{oracle, "9", roots("9"), 1},
		{oracle, "8.9", roots("9"), 0},
		{oracle, "8.9", nil, 0},
		{oracle, "9", roots("9.1"), 0}, // no service packs outside SUSE
		{sles, "15", roots("15", "15.1", "15.7"), 3},
		{sles, "15", roots("15.7"), 1}, // a file holding only service packs
		{sles, "15", roots("15.x", "150", "16.1"), 0},
		{sles, "15.6", roots("15", "15.6", "15.6.1"), 1},
	} {
		if got := definitionsFor(tc.f, tc.rel, tc.in); got != tc.want {
			t.Errorf("definitionsFor(%s, %s, %d roots) = %d, want %d", tc.f.name, tc.rel, len(tc.in), got, tc.want)
		}
	}
}

// packRoots is a root per release, each with one definition holding n[i]
// affected packages.
func packRoots(rels []string, n []int) []models.Root {
	out := make([]models.Root, len(rels))
	for i, r := range rels {
		out[i] = models.Root{OSVersion: r, Definitions: []models.Definition{{
			DefinitionID: r, AffectedPacks: make([]models.Package, n[i]),
		}}}
	}
	return out
}

// Design D7: the affected packages a load holds for its release, over the
// same roots definitionsFor selects.
func TestPackagesFor(t *testing.T) {
	sles, ubuntu := familyByName("suse-enterprise-server"), familyByName("ubuntu")
	for _, tc := range []struct {
		name string
		f    *family
		rel  string
		rels []string
		n    []int
		want int
	}{
		{"one root", ubuntu, "24.04", []string{"24.04"}, []int{3}, 3},
		{"definitions without packages", ubuntu, "24.04", []string{"24.04"}, []int{0}, 0},
		{"other releases are ignored", ubuntu, "24.04", []string{"22.04"}, []int{5}, 0},
		{"no roots", ubuntu, "24.04", nil, nil, 0},
		{"service packs are summed", sles, "15", []string{"15", "15.1", "15.7"}, []int{1, 2, 4}, 7},
		{"only service packs", sles, "15", []string{"15.7"}, []int{2}, 2},
		{"service packs of other releases", sles, "15", []string{"15.x", "150", "16.1"}, []int{1, 1, 1}, 0},
		{"no service packs outside SUSE", ubuntu, "24", []string{"24.04"}, []int{4}, 0},
	} {
		in := packRoots(tc.rels, tc.n)
		if got := packagesFor(tc.f, tc.rel, in); got != tc.want {
			t.Errorf("%s: packagesFor(%s, %s) = %d, want %d", tc.name, tc.f.name, tc.rel, got, tc.want)
		}
	}
}
