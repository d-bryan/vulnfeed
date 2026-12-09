package scenarios

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const mainSpec = `# sdk-scenarios

## Purpose

Client scenarios.

## Requirements

### Requirement: Single CVE
Text.

#### Scenario: Known CVE ID is found
- **WHEN** x

#### Scenario: Unknown CVE ID is not found
- **WHEN** y

### Requirement: Sources
Text.

#### Scenario: Sources are listed
- **WHEN** z
`

var targets = []string{"typescript-fetch", "typescript-angular", "go", "java", "python"}

func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// marked gives every target one test file marking the titles.
func marked(files map[string]string, titles ...string) map[string]string {
	var b strings.Builder
	for _, title := range titles {
		b.WriteString("// scenario: " + title + "\n")
	}
	for _, target := range targets {
		files["tests/"+target+"/s.go"] = b.String()
	}
	return files
}

var three = []string{"Known CVE ID is found", "Unknown CVE ID is not found", "Sources are listed"}

func TestMainSpecScenarios(t *testing.T) {
	got, err := Scenarios(tree(t, map[string]string{"docs/requirements/sdk-scenarios.md": mainSpec}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, three) {
		t.Fatalf("Scenarios = %v, want %v", got, three)
	}
}

// Scenario: Scenario list missing
func TestMissingScenarioListFails(t *testing.T) {
	_, err := Check(tree(t, map[string]string{}))
	if err == nil || !strings.Contains(err.Error(), "docs/requirements/sdk-scenarios.md") {
		t.Fatalf("Check error = %v, want one naming docs/requirements/sdk-scenarios.md", err)
	}
}

// Scenario: Scenario list empty
func TestEmptyScenarioListFails(t *testing.T) {
	files := map[string]string{"docs/requirements/sdk-scenarios.md": "# sdk-scenarios\n\n## Requirements\n\n### Requirement: Sources\nText.\n"}
	_, err := Check(tree(t, files))
	if err == nil || !strings.Contains(err.Error(), "docs/requirements/sdk-scenarios.md") {
		t.Fatalf("Check error = %v, want one naming docs/requirements/sdk-scenarios.md", err)
	}
}

// Only the "## Requirements" section counts: headings elsewhere, such as an
// example in the Purpose, are not scenarios.
func TestOnlyTheRequirementsSectionCounts(t *testing.T) {
	spec := "# sdk-scenarios\n\n## Purpose\n\n### Requirement: Example\n\n#### Scenario: Not real\n\n" + mainSpec[strings.Index(mainSpec, "## Requirements"):]
	got, err := Scenarios(tree(t, map[string]string{"docs/requirements/sdk-scenarios.md": spec}))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, three) {
		t.Fatalf("Scenarios = %v, want %v", got, three)
	}
}

// Scenario: Full coverage
func TestFullCoverage(t *testing.T) {
	files := marked(map[string]string{"docs/requirements/sdk-scenarios.md": mainSpec}, three...)
	r, err := Check(tree(t, files))
	if err != nil || len(r.Problems) != 0 {
		t.Fatalf("Check problems = %v, %v", r.Problems, err)
	}
}

// Scenario: Missing implementation
func TestMissingImplementationInJava(t *testing.T) {
	files := marked(map[string]string{"docs/requirements/sdk-scenarios.md": mainSpec}, three...)
	files["tests/java/s.go"] = "// scenario: Known CVE ID is found\n// scenario: Sources are listed\n"
	r, err := Check(tree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"Unknown CVE ID is not found: no test in java"}; !reflect.DeepEqual(r.Problems, want) {
		t.Fatalf("Problems = %v, want %v", r.Problems, want)
	}
}

// Scenario: Renamed scenario
func TestUnknownMarkerNamesFileAndLine(t *testing.T) {
	files := marked(map[string]string{"docs/requirements/sdk-scenarios.md": mainSpec}, three...)
	files["tests/go/s.go"] += "\n// scenario: Unknown CVE is not found\n"
	r, err := Check(tree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{`tests/go/s.go:5: scenario "Unknown CVE is not found" is not in sdk-scenarios`}
	if !reflect.DeepEqual(r.Problems, want) {
		t.Fatalf("Problems = %v, want %v", r.Problems, want)
	}
}

const expectedYAML = `snapshot:
  fixtures: 0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef
cve:
  known: CVE-2017-7529
cpe:
  known: cpe:/o:paloaltonetworks:pan-os
oval:
  release: "12"
kb:
  known: "5034441"
  supersededBy: ["5042320"]
`

// Scenario: Hardcoded CVE identifier
func TestHardcodedFixtureValuesAreFlagged(t *testing.T) {
	files := marked(map[string]string{
		"docs/requirements/sdk-scenarios.md": mainSpec,
		"test/fixtures/expected.yaml":        expectedYAML,
	}, three...)
	files["tests/go/integration/i_test.go"] = "package i\n\nconst id = \"CVE-2017-7529\"\nconst longer = \"CVE-2017-75290\"\nvar kb = 5042320\nvar release = \"12\"\n"
	files["tests/python/integration/test_i.py"] = "CPE = 'cpe:/o:paloaltonetworks:pan-os'\n"
	r, err := Check(tree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`tests/go/integration/i_test.go:3: "CVE-2017-7529" is a value of test/fixtures/expected.yaml; read it from there`,
		`tests/go/integration/i_test.go:5: "5042320" is a value of test/fixtures/expected.yaml; read it from there`,
		`tests/python/integration/test_i.py:1: "cpe:/o:paloaltonetworks:pan-os" is a value of test/fixtures/expected.yaml; read it from there`,
	}
	if !reflect.DeepEqual(r.Problems, want) {
		t.Fatalf("Problems =\n%s\nwant\n%s", strings.Join(r.Problems, "\n"), strings.Join(want, "\n"))
	}
}

func TestNoExpectedFileChecksNoLiterals(t *testing.T) {
	files := marked(map[string]string{"docs/requirements/sdk-scenarios.md": mainSpec}, three...)
	files["tests/go/integration/i_test.go"] = "const id = \"CVE-2017-7529\"\n"
	r, err := Check(tree(t, files))
	if err != nil || len(r.Problems) != 0 {
		t.Fatalf("Check = %v, %v", r.Problems, err)
	}
}

// Scenario: Table output
func TestTableHasARowPerScenarioAndAColumnPerTarget(t *testing.T) {
	files := marked(map[string]string{"docs/requirements/sdk-scenarios.md": mainSpec}, three...)
	files["tests/java/s.go"] = "// scenario: Known CVE ID is found\n"
	r, err := Check(tree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(r.Table(), "\n"), "\n")
	if len(lines) != 4 {
		t.Fatalf("table has %d lines, want a header and 3 rows:\n%s", len(lines), r.Table())
	}
	for _, target := range targets {
		if !strings.Contains(lines[0], target) {
			t.Errorf("header %q lacks %s", lines[0], target)
		}
	}
	if f := strings.Fields(lines[2]); f[len(f)-2] != "-" || f[len(f)-1] != "yes" {
		t.Errorf("row %q: want java '-' and python 'yes'", lines[2])
	}
}
