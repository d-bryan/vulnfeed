package archtest

import (
	"slices"
	"testing"
)

// TEST-010: the real tree has no module-boundary violation.
func TestModuleBoundaries(t *testing.T) {
	v, err := Check("../..", Module)
	if err != nil {
		t.Fatal(err)
	}
	for _, x := range v {
		t.Error(x)
	}
}

// The check catches both kinds of violation in a fixture tree, and allows a
// module's own subpackages.
func TestModuleBoundariesCatchesViolation(t *testing.T) {
	v, err := Check("testdata/violation", Module)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"internal/api/api.go imports github.com/d-bryan/vulnfeed/internal/source/a: internal/api imports no source module",
		"internal/source/a/a.go imports github.com/d-bryan/vulnfeed/internal/source/b: source modules never import each other",
	}
	if !slices.Equal(v, want) {
		t.Errorf("violations:\n got %q\nwant %q", v, want)
	}
}
