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

// The check catches every kind of violation in a fixture tree (a source
// module importing another, and each shared package importing a module), and
// allows a module's own subpackages.
func TestModuleBoundariesCatchesViolation(t *testing.T) {
	v, err := Check("testdata/violation", Module)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"internal/api/api.go imports github.com/d-bryan/vulnfeed/internal/source/a: internal/api imports no source module",
		"internal/ingest/ingest.go imports github.com/d-bryan/vulnfeed/internal/source/a: internal/ingest imports no source module",
		"internal/source/a/a.go imports github.com/d-bryan/vulnfeed/internal/source/b: source modules never import each other",
		"internal/status/status.go imports github.com/d-bryan/vulnfeed/internal/source/b: internal/status imports no source module",
	}
	if !slices.Equal(v, want) {
		t.Errorf("violations:\n got %q\nwant %q", v, want)
	}
}
