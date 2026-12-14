package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"

	"gopkg.in/yaml.v3"
)

type ciWorkflow struct {
	On          map[string]yaml.Node `yaml:"on"`
	Env         map[string]string    `yaml:"env"`
	Concurrency *yaml.Node           `yaml:"concurrency"`
	Defaults    struct {
		Run struct {
			WorkingDirectory string `yaml:"working-directory"`
		} `yaml:"run"`
	} `yaml:"defaults"`
}

func readCI(t *testing.T) ciWorkflow {
	t.Helper()
	data, err := os.ReadFile(ciWorkflowPath())
	if err != nil {
		t.Fatal(err)
	}
	var wf ciWorkflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	return wf
}

// Scenarios: Pull request that touches the SDK; Pull request that does not
// touch the SDK; Manual run. The root ci.yml decides when the SDK's jobs run
// (paths from the propagation table) and calls sdk.yml; sdk.yml has no
// trigger of its own and no path filter that could disagree with ci.yml's.
// A manual run is one of ci.yml, which checks everything and so calls sdk.yml.
func TestCIIsCalledByTheRootWorkflow(t *testing.T) {
	wf := readCI(t)
	got := keys(wf.On)
	slices.Sort(got)
	if !slices.Equal(got, []string{"workflow_call"}) {
		t.Fatalf("%s has triggers %v, want exactly workflow_call", ciWorkflowFile, got)
	}
	for event, n := range wf.On {
		if n.Kind == yaml.MappingNode && len(n.Content) > 0 {
			t.Errorf("%s %s has settings; ci.yml alone decides when the SDK's jobs run", ciWorkflowFile, event)
		}
	}
	// A called workflow shares the caller's concurrency; its own group would
	// cancel or queue the caller's other jobs.
	if wf.Concurrency != nil {
		t.Errorf("%s sets a workflow-level concurrency group; set one per job, prefixed sdk-, if ever needed", ciWorkflowFile)
	}
	if wf.Defaults.Run.WorkingDirectory != "sdk" {
		t.Errorf("%s defaults.run.working-directory = %q, want sdk", ciWorkflowFile, wf.Defaults.Run.WorkingDirectory)
	}
}

// Scenario: Local default (and CI uses docker)
func TestContainerEngineDefaults(t *testing.T) {
	if got := readCI(t).Env["ENGINE"]; got != "docker" {
		t.Fatalf("%s env ENGINE = %q, want docker", ciWorkflowFile, got)
	}
	makefile, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^ENGINE \?= podman$`).Match(makefile) {
		t.Fatal("Makefile does not default ENGINE to podman with ?=")
	}
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
