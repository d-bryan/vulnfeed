package repocheck

import (
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"testing"

	"gopkg.in/yaml.v3"
)

type ciWorkflow struct {
	On  map[string]struct{ Branches []string } `yaml:"on"`
	Env map[string]string                      `yaml:"env"`
}

func readCI(t *testing.T) ciWorkflow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root(), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	var wf ciWorkflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	return wf
}

// Scenarios: Pull request to staging; Pull request to master; Push to staging;
// Push to another branch without a pull request
func TestCIRunsForStagingAndMaster(t *testing.T) {
	wf := readCI(t)
	if len(wf.On) != 2 {
		t.Fatalf("ci.yml has triggers %v, want exactly push and pull_request", keys(wf.On))
	}
	for _, event := range []string{"push", "pull_request"} {
		trigger, ok := wf.On[event]
		if !ok {
			t.Fatalf("ci.yml has no %s trigger", event)
		}
		if !reflect.DeepEqual(trigger.Branches, []string{"staging", "master"}) {
			t.Fatalf("ci.yml %s branches = %v, want [staging master]", event, trigger.Branches)
		}
	}
}

// Scenario: Local default (and CI uses docker)
func TestContainerEngineDefaults(t *testing.T) {
	if got := readCI(t).Env["ENGINE"]; got != "docker" {
		t.Fatalf("ci.yml env ENGINE = %q, want docker", got)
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
