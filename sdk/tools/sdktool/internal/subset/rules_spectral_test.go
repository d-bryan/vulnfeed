//go:build spectral

// These tests run the real Spectral CLI (via pnpm dlx) on spec/rules/testdata.
// They need Node; run them with `make rules-check`.
package subset

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

func repoRoot() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "..")
}

func spectralVersion(t *testing.T) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(repoRoot(), "tools", "versions.env"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(line, "SPECTRAL_VERSION="); ok {
			return v
		}
	}
	t.Fatal("SPECTRAL_VERSION missing from tools/versions.env")
	return ""
}

func lint(t *testing.T, file string) Result {
	t.Helper()
	res, err := Check(run.Exec{Dir: repoRoot()}, spectralVersion(t), file)
	if err != nil {
		t.Fatalf("Check(%s): %v", file, err)
	}
	return res
}

func TestValidDocumentsHaveNoErrors(t *testing.T) {
	for _, f := range []string{"base.yaml", "acronym-operation-id.yaml"} {
		if res := lint(t, filepath.Join("spec/rules/testdata", f)); len(res.Errors) != 0 {
			t.Errorf("%s: unexpected errors:\n%s", f, strings.Join(res.Errors, "\n"))
		}
	}
}

func TestEachFixtureBreaksExactlyOneRule(t *testing.T) {
	cases := []struct {
		fixture string
		rule    string
		want    []string
	}{
		{"untagged-operation", "vf-one-tag", []string{"/paths/~1v1~1cves~1{cveId}/get"}},
		{"unknown-tag", "vf-one-tag", []string{"/paths/~1v1~1cves~1{cveId}/get", "misc"}},
		{"missing-operation-id", "vf-operation-id", []string{"/paths/~1v1~1cves~1{cveId}/get"}},
		{"duplicate-operation-id", "vf-operation-id", []string{"/paths/~1v1~1cves~1{cveId}/get", "/paths/~1v1~1cpes~1{cpeName}/get"}},
		{"snake-case-operation-id", "vf-operation-id", []string{"get_cve"}},
		{"inline-response-object", "vf-named-schemas", []string{"/responses/200/content/application~1json/schema"}},
		{"inline-enum-parameter", "vf-named-enums", []string{"feed"}},
		{"upper-case-path-parameter", "vf-camel-path-params", []string{"cveID", "cveId"}},
		{"plain-json-error", "vf-problem-responses", []string{"/responses/404"}},
		{"null-in-one-of", "vf-nullable-type-lists", []string{"/components/schemas/Cve/properties/previous", "type list"}},
		{"conditional-schema", "vf-supported-keywords", []string{"/components/schemas/Cve", "if"}},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			res := lint(t, filepath.Join("spec/rules/testdata", c.fixture+".yaml"))
			if len(res.Errors) != 1 {
				t.Fatalf("got %d errors, want 1:\n%s", len(res.Errors), strings.Join(res.Errors, "\n"))
			}
			line := res.Errors[0]
			if !strings.HasPrefix(line, c.rule+": ") {
				t.Fatalf("error %q is not from rule %s", line, c.rule)
			}
			for _, w := range c.want {
				if !strings.Contains(line, w) {
					t.Fatalf("error %q does not contain %q", line, w)
				}
			}
		})
	}
}

func TestPinnedServerSpecPasses(t *testing.T) {
	spec := filepath.Join(repoRoot(), "spec", "upstream", "openapi.yaml")
	if _, err := os.Stat(spec); err != nil {
		t.Skip("no pinned spec yet; make pin creates it")
	}
	if res := lint(t, "spec/upstream/openapi.yaml"); len(res.Errors) != 0 {
		t.Fatalf("pinned spec breaks the subset rules:\n%s", strings.Join(res.Errors, "\n"))
	}
}
