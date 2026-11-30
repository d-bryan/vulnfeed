// Package scenarios proves that every scenario of capability sdk-scenarios has a
// test in every SDK target (capability scenario-coverage; add-contract-testing
// design D7).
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

type requirement struct {
	name      string
	scenarios []string
}

var (
	reqHeading  = regexp.MustCompile(`^###\s+Requirement:\s*(.+?)\s*$`)
	scenHeading = regexp.MustCompile(`^####\s+Scenario:\s*(.+?)\s*$`)
	section     = regexp.MustCompile(`^##\s+(.+?)\s*$`)
	renameLine  = regexp.MustCompile("^\\s*-\\s*(FROM|TO):\\s*`?(?:###\\s+)?Requirement:\\s*(.+?)`?\\s*$")
)

// parse splits a spec or delta file into its "## " sections, each a list of
// requirements with their scenarios; RENAMED pairs come back as from, to.
func parse(path string) (map[string][]requirement, [][2]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	sections := map[string][]requirement{}
	var renames [][2]string
	current := ""
	var from string
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		line := s.Text()
		if m := section.FindStringSubmatch(line); m != nil && !strings.HasPrefix(line, "###") {
			current = m[1]
			continue
		}
		if strings.HasPrefix(current, "RENAMED") {
			if m := renameLine.FindStringSubmatch(line); m != nil {
				if m[1] == "FROM" {
					from = m[2]
				} else if from != "" {
					renames = append(renames, [2]string{from, m[2]})
					from = ""
				}
			}
			continue
		}
		if m := reqHeading.FindStringSubmatch(line); m != nil {
			sections[current] = append(sections[current], requirement{name: m[1]})
			continue
		}
		if m := scenHeading.FindStringSubmatch(line); m != nil {
			if reqs := sections[current]; len(reqs) > 0 {
				reqs[len(reqs)-1].scenarios = append(reqs[len(reqs)-1].scenarios, m[1])
			}
		}
	}
	return sections, renames, s.Err()
}

func sectionOf(sections map[string][]requirement, prefix string) []requirement {
	for name, reqs := range sections {
		if strings.HasPrefix(name, prefix) {
			return reqs
		}
	}
	return nil
}

// Scenarios returns the scenario titles of capability sdk-scenarios: the main
// spec, with the delta of every active change that has a tasks.md applied in
// change name order (RENAMED, REMOVED, MODIFIED, then ADDED, as OpenSpec does).
func Scenarios(root string) ([]string, error) {
	var reqs []requirement
	mainPath := filepath.Join(root, "openspec", "specs", Capability, "spec.md")
	if _, err := os.Stat(mainPath); err == nil {
		sections, _, err := parse(mainPath)
		if err != nil {
			return nil, err
		}
		reqs = sectionOf(sections, "Requirements")
	}
	changes, _ := filepath.Glob(filepath.Join(root, "openspec", "changes", "*", "tasks.md"))
	sort.Strings(changes)
	for _, tasks := range changes {
		dir := filepath.Dir(tasks)
		if filepath.Base(dir) == "archive" {
			continue
		}
		deltaPath := filepath.Join(dir, "specs", Capability, "spec.md")
		if _, err := os.Stat(deltaPath); err != nil {
			continue
		}
		sections, renames, err := parse(deltaPath)
		if err != nil {
			return nil, err
		}
		for _, r := range renames {
			for i := range reqs {
				if reqs[i].name == r[0] {
					reqs[i].name = r[1]
				}
			}
		}
		for _, removed := range sectionOf(sections, "REMOVED") {
			reqs = slicesDelete(reqs, removed.name)
		}
		for _, modified := range sectionOf(sections, "MODIFIED") {
			replaced := false
			for i := range reqs {
				if reqs[i].name == modified.name {
					reqs[i] = modified
					replaced = true
				}
			}
			if !replaced {
				reqs = append(reqs, modified)
			}
		}
		reqs = append(reqs, sectionOf(sections, "ADDED")...)
	}
	var titles []string
	for _, r := range reqs {
		titles = append(titles, r.scenarios...)
	}
	return titles, nil
}

func slicesDelete(reqs []requirement, name string) []requirement {
	out := reqs[:0]
	for _, r := range reqs {
		if r.name != name {
			out = append(out, r)
		}
	}
	return out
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
