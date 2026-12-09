// Package scenarios proves that every scenario of capability sdk-scenarios has a
// test in every SDK target (capability scenario-coverage; add-contract-testing
// design D7, ADR-0021).
package scenarios

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/genconfig"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/markers"
	"gopkg.in/yaml.v3"
)

// Capability is the capability whose scenarios every SDK implements.
const Capability = "sdk-scenarios"

// ListFile is the requirement document that holds those scenarios.
const ListFile = "docs/requirements/" + Capability + ".md"

var (
	scenHeading = regexp.MustCompile(`^####\s+Scenario:\s*(.+?)\s*$`)
	section     = regexp.MustCompile(`^##\s+(.+?)\s*$`)
)

// Scenarios returns the scenario titles under "## Requirements" in ListFile, in
// file order. A missing file, or one without a scenario, is an error: either
// would otherwise pass as full coverage.
func Scenarios(root string) ([]string, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(ListFile)))
	if err != nil {
		return nil, fmt.Errorf("%s: %w", ListFile, err)
	}
	var titles []string
	inRequirements := false
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		line := s.Text()
		if m := section.FindStringSubmatch(line); m != nil && !strings.HasPrefix(line, "###") {
			inRequirements = m[1] == "Requirements"
			continue
		}
		if m := scenHeading.FindStringSubmatch(line); m != nil && inRequirements {
			titles = append(titles, m[1])
		}
	}
	if err := s.Err(); err != nil {
		return nil, fmt.Errorf("%s: %w", ListFile, err)
	}
	if len(titles) == 0 {
		return nil, fmt.Errorf("%s: no scenario under ## Requirements", ListFile)
	}
	return titles, nil
}

// Result is the coverage of every scenario title in every target.
type Result struct {
	Titles   []string
	Targets  []string
	Have     map[string]map[string]bool // title, target
	Problems []string
}

// Check scans tests/ for scenario markers and compares them with Scenarios.
func Check(root string) (Result, error) {
	titles, err := Scenarios(root)
	if err != nil {
		return Result{}, err
	}
	found, err := markers.Scan(root, "tests")
	if err != nil {
		return Result{}, err
	}
	r := Result{Titles: titles, Targets: genconfig.SDKs, Have: map[string]map[string]bool{}}
	known := map[string]bool{}
	for _, title := range titles {
		known[title] = true
		r.Have[title] = map[string]bool{}
	}
	var unknown []string
	for _, m := range found {
		if m.Kind != "scenario" {
			continue
		}
		if !known[m.Value] {
			unknown = append(unknown, fmt.Sprintf("%s:%d: scenario %q is not in %s", m.File, m.Line, m.Value, Capability))
			continue
		}
		r.Have[m.Value][m.Target()] = true
	}
	for _, title := range titles {
		for _, target := range r.Targets {
			if !r.Have[title][target] {
				r.Problems = append(r.Problems, title+": no test in "+target)
			}
		}
	}
	r.Problems = append(r.Problems, unknown...)
	values, err := fixtureValues(root)
	if err != nil {
		return Result{}, err
	}
	hits, err := markers.Literals(root, "tests", values)
	if err != nil {
		return Result{}, err
	}
	for _, h := range hits {
		r.Problems = append(r.Problems, fmt.Sprintf("%s:%d: %q is a value of %s; read it from there", h.File, h.Line, h.Value, expectedFile))
	}
	return r, nil
}

// expectedFile holds the integration tests' identifiers and values (SPEC-003 4.5).
const expectedFile = "test/fixtures/expected.yaml"

var (
	cveID    = regexp.MustCompile(`^CVE-\d{4}-\d{4,}$`)
	kbNumber = regexp.MustCompile(`^\d{5,8}$`)
)

// fixtureValues returns the CVE IDs, CPE URIs and KB numbers in expected.yaml,
// which no test may write out (capability integration-testing, "Shared
// expected values"); without the file there are none.
func fixtureValues(root string) ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(root, expectedFile))
	if err != nil {
		return nil, nil
	}
	var doc any
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %v", expectedFile, err)
	}
	seen := map[string]bool{}
	var out []string
	var visit func(v any)
	visit = func(v any) {
		switch t := v.(type) {
		case map[string]any:
			keys := make([]string, 0, len(t))
			for k := range t {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				if k != "snapshot" {
					visit(t[k])
				}
			}
		case []any:
			for _, e := range t {
				visit(e)
			}
		default:
			s := fmt.Sprint(t)
			if (cveID.MatchString(s) || strings.HasPrefix(s, "cpe:") || kbNumber.MatchString(s)) && !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
	}
	visit(doc)
	return out, nil
}

// Table renders one row per scenario and one column per target, "yes" or "-".
func (r Result) Table() string {
	var b strings.Builder
	w := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	// Writes to a strings.Builder cannot fail.
	_, _ = fmt.Fprintln(w, "scenario\t"+strings.Join(r.Targets, "\t"))
	for _, title := range r.Titles {
		cells := []string{title}
		for _, target := range r.Targets {
			if r.Have[title][target] {
				cells = append(cells, "yes")
			} else {
				cells = append(cells, "-")
			}
		}
		_, _ = fmt.Fprintln(w, strings.Join(cells, "\t"))
	}
	_ = w.Flush()
	return b.String()
}
