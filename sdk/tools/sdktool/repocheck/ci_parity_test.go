package repocheck

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// ciMakeTargets returns the make targets the CI jobs call, in workflow order.
func ciMakeTargets(t *testing.T, workflow []byte) []string {
	t.Helper()
	var doc yaml.Node
	if err := yaml.Unmarshal(workflow, &doc); err != nil {
		t.Fatalf("ci.yml: %v", err)
	}
	jobs := mappingValue(doc.Content[0], "jobs")
	if jobs == nil {
		t.Fatal("ci.yml has no jobs")
	}
	makeCall := regexp.MustCompile(`^make\s+(.+)$`)
	// NAME=value arguments (such as LANG=${{ matrix.target }}) select, they are not targets.
	variable := regexp.MustCompile(`\S+=(\$\{\{[^}]*\}\}|\S*)`)
	var targets []string
	// A target two jobs call (build) is one target of make check, at its first appearance.
	seen := map[string]bool{}
	add := func(names []string) {
		for _, n := range names {
			if !seen[n] {
				seen[n] = true
				targets = append(targets, n)
			}
		}
	}
	for i := 1; i < len(jobs.Content); i += 2 {
		steps := mappingValue(jobs.Content[i], "steps")
		if steps == nil {
			continue
		}
		for _, step := range steps.Content {
			run := mappingValue(step, "run")
			if run == nil {
				continue
			}
			for _, line := range strings.Split(run.Value, "\n") {
				if m := makeCall.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
					add(strings.Fields(variable.ReplaceAllString(m[1], "")))
				}
			}
		}
	}
	return targets
}

func mappingValue(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// checkTargets returns CHECK_TARGETS from the Makefile.
func checkTargets(t *testing.T, makefile []byte) []string {
	t.Helper()
	m := regexp.MustCompile(`(?m)^CHECK_TARGETS\s*:=\s*(.*)$`).FindSubmatch(makefile)
	if m == nil {
		t.Fatal("Makefile has no CHECK_TARGETS")
	}
	return strings.Fields(string(m[1]))
}

// Scenario: Local run before a pull request
func TestMakeCheckRunsWhatCIRuns(t *testing.T) {
	workflow, err := os.ReadFile(filepath.Join(root(), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	makefile, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	ci, local := ciMakeTargets(t, workflow), checkTargets(t, makefile)
	if !reflect.DeepEqual(ci, local) {
		t.Fatalf("CI jobs call make %v, but CHECK_TARGETS is %v; keep them equal and in the same order", ci, local)
	}
}

func TestMatrixJobCountsAsItsTargets(t *testing.T) {
	workflow := []byte("jobs:\n  b:\n    steps:\n      - run: make build test-unit LANG=${{ matrix.target }}\n")
	if got := ciMakeTargets(t, workflow); strings.Join(got, " ") != "build test-unit" {
		t.Fatalf("targets = %q, want [build test-unit]", got)
	}
}

// Jobs build and contract both call build; make check runs it once.
func TestRepeatedTargetCountsOnceAtFirstAppearance(t *testing.T) {
	workflow := []byte("jobs:\n  b:\n    steps:\n      - run: make build test-unit LANG=${{ matrix.target }}\n  c:\n    steps:\n      - run: make build test-contract LANG=${{ matrix.target }}\n")
	if got := ciMakeTargets(t, workflow); strings.Join(got, " ") != "build test-unit test-contract" {
		t.Fatalf("targets = %q, want [build test-unit test-contract]", got)
	}
}

func TestParityDetectsAMissingTarget(t *testing.T) {
	workflow := []byte("jobs:\n  a:\n    steps:\n      - run: make one\n  b:\n    steps:\n      - run: make two\n")
	makefile := []byte("CHECK_TARGETS := one\n")
	if reflect.DeepEqual(ciMakeTargets(t, workflow), checkTargets(t, makefile)) {
		t.Fatal("a CI target missing from CHECK_TARGETS went unnoticed")
	}
}
