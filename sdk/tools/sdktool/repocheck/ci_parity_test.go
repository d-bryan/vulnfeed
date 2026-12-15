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

// ciMakeTargets returns the make targets the SDK's CI jobs (sdkJobPrefix)
// call, in workflow order. The workflow's other jobs are other components'.
func ciMakeTargets(t *testing.T, workflow []byte) []string {
	t.Helper()
	var doc yaml.Node
	if err := yaml.Unmarshal(workflow, &doc); err != nil {
		t.Fatalf("%s: %v", ciWorkflowFile, err)
	}
	jobs := mappingValue(doc.Content[0], "jobs")
	if jobs == nil {
		t.Fatalf("%s has no jobs", ciWorkflowFile)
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
	for i := 0; i+1 < len(jobs.Content); i += 2 {
		if !strings.HasPrefix(jobs.Content[i].Value, sdkJobPrefix) {
			continue
		}
		steps := mappingValue(jobs.Content[i+1], "steps")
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
	workflow, err := os.ReadFile(ciWorkflowPath())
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
	workflow := []byte("jobs:\n  sdk-b:\n    steps:\n      - run: make build test-unit LANG=${{ matrix.target }}\n")
	if got := ciMakeTargets(t, workflow); strings.Join(got, " ") != "build test-unit" {
		t.Fatalf("targets = %q, want [build test-unit]", got)
	}
}

// Jobs build and contract both call build; make check runs it once.
func TestRepeatedTargetCountsOnceAtFirstAppearance(t *testing.T) {
	workflow := []byte("jobs:\n  sdk-b:\n    steps:\n      - run: make build test-unit LANG=${{ matrix.target }}\n  sdk-c:\n    steps:\n      - run: make build test-contract LANG=${{ matrix.target }}\n")
	if got := ciMakeTargets(t, workflow); strings.Join(got, " ") != "build test-unit test-contract" {
		t.Fatalf("targets = %q, want [build test-unit test-contract]", got)
	}
}

// The root ci.yml also holds the other components' jobs; integration-sdk is
// not one of make check's either (ADR-0028).
func TestOtherJobsAreNotTheSDKs(t *testing.T) {
	workflow := []byte("jobs:\n  deploy:\n    steps:\n      - run: make tools check\n  sdk-b:\n    steps:\n      - run: make build\n  integration-sdk:\n    steps:\n      - run: make -C sdk build test-integration\n  docs:\n    uses: ./.github/workflows/docs.yml\n")
	if got := ciMakeTargets(t, workflow); strings.Join(got, " ") != "build" {
		t.Fatalf("targets = %q, want [build]", got)
	}
}

func TestParityDetectsAMissingTarget(t *testing.T) {
	workflow := []byte("jobs:\n  sdk-a:\n    steps:\n      - run: make one\n  sdk-b:\n    steps:\n      - run: make two\n")
	makefile := []byte("CHECK_TARGETS := one\n")
	if reflect.DeepEqual(ciMakeTargets(t, workflow), checkTargets(t, makefile)) {
		t.Fatal("a CI target missing from CHECK_TARGETS went unnoticed")
	}
}
