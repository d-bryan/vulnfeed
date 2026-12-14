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

// The check catches every kind of violation in a fixture tree:
//   - a source module importing another;
//   - each shared package importing a module;
//   - a file outside internal/source importing an upstream package
//     (lift-shared-module-code design D7).
//
// It allows a module's own subpackages, a command importing a source module,
// and a test file importing upstream.
func TestModuleBoundariesCatchesViolation(t *testing.T) {
	v, err := Check("testdata/violation", Module)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"cmd/tool/main.go imports github.com/vulsio/go-cve-dictionary/db: only source modules import upstream packages (ADR-003)",
		"internal/api/api.go imports github.com/d-bryan/vulnfeed/server/internal/source/a: internal/api imports no source module",
		"internal/cache/cache.go imports gorm.io/gorm: only source modules import upstream packages (ADR-003)",
		"internal/ingest/ingest.go imports github.com/d-bryan/vulnfeed/server/internal/source/a: internal/ingest imports no source module",
		"internal/source/a/a.go imports github.com/d-bryan/vulnfeed/server/internal/source/b: source modules never import each other",
		"internal/status/status.go imports github.com/d-bryan/vulnfeed/server/internal/source/b: internal/status imports no source module",
	}
	if !slices.Equal(v, want) {
		t.Errorf("violations:\n got %q\nwant %q", v, want)
	}
}

// lift-shared-module-code design D7: the shared set is every directory under
// internal/ except internal/source, so a new shared package is checked
// without anyone listing it.
func TestSharedPackagesDerived(t *testing.T) {
	got, err := SharedPackages("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"internal/api", "internal/buildinfo", "internal/cache", "internal/cveid",
		"internal/durable", "internal/ingest", "internal/status", "internal/store",
	} {
		if !slices.Contains(got, want) {
			t.Errorf("shared packages %v lack %s", got, want)
		}
	}
	if slices.Contains(got, "internal/source") {
		t.Errorf("shared packages %v include internal/source", got)
	}
}
