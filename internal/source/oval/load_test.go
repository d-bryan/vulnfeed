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
