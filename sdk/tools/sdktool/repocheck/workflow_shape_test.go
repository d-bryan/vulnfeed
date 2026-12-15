package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// ciNeeds is a job's needs: one name or a list of them.
type ciNeeds []string

func (n *ciNeeds) UnmarshalYAML(v *yaml.Node) error {
	if v.Kind == yaml.ScalarNode {
		*n = ciNeeds{v.Value}
		return nil
	}
	return v.Decode((*[]string)(n))
}

type ciShapeJob struct {
	Needs       ciNeeds           `yaml:"needs"`
	If          string            `yaml:"if"`
	Uses        string            `yaml:"uses"`
	With        map[string]string `yaml:"with"`
	Env         map[string]string `yaml:"env"`
	Concurrency *yaml.Node        `yaml:"concurrency"`
	Defaults    struct {
		Run struct {
			WorkingDirectory string `yaml:"working-directory"`
		} `yaml:"run"`
	} `yaml:"defaults"`
	Steps []struct {
		Run string `yaml:"run"`
	} `yaml:"steps"`
}

type ciWorkflow struct {
	On          map[string]yaml.Node `yaml:"on"`
	Concurrency struct {
		Group            string `yaml:"group"`
		CancelInProgress string `yaml:"cancel-in-progress"`
	} `yaml:"concurrency"`
	Jobs map[string]ciShapeJob `yaml:"jobs"`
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

// ciJobNamed returns a job of ci.yml, failing the test when there is none.
func ciJobNamed(t *testing.T, name string) ciShapeJob {
	t.Helper()
	job, ok := readCI(t).Jobs[name]
	if !ok {
		t.Fatalf("%s has no job %s", ciWorkflowFile, name)
	}
	return job
}

// Scenarios: Any pull request; Push to master; Manual run; Release. The root
// ci.yml holds the SDK's jobs, and nothing filters them by path.
func TestCITriggers(t *testing.T) {
	wf := readCI(t)
	got := keys(wf.On)
	slices.Sort(got)
	if want := []string{"pull_request", "push", "workflow_call", "workflow_dispatch"}; !slices.Equal(got, want) {
		t.Fatalf("%s has triggers %v, want exactly %v", ciWorkflowFile, got, want)
	}
	for _, event := range []string{"push", "pull_request"} {
		n := wf.On[event]
		var filters map[string][]string
		if err := n.Decode(&filters); err != nil {
			t.Fatalf("%s: %v", event, err)
		}
		if len(filters) != 1 || !slices.Equal(filters["branches"], []string{"master"}) {
			t.Errorf("%s runs on %s with %v, want only branches: [master]", ciWorkflowFile, event, filters)
		}
	}
	if wf.Concurrency.Group != "ci-${{ github.event.pull_request.number || github.run_id }}" {
		t.Errorf("%s concurrency group = %q: a pull request's runs share one, every other run has its own", ciWorkflowFile, wf.Concurrency.Group)
	}
	if wf.Concurrency.CancelInProgress != "${{ github.event_name == 'pull_request' }}" {
		t.Errorf("%s cancel-in-progress = %q, want only pull request runs cancelled", ciWorkflowFile, wf.Concurrency.CancelInProgress)
	}
}

// ci-ok is the one required check: a job it does not need could fail unseen.
// The docs site is last, and is the one job a failure of which blocks nothing.
func TestCIOkNeedsEveryJobButDocs(t *testing.T) {
	wf := readCI(t)
	var want []string
	for name, job := range wf.Jobs {
		if name == "ci-ok" || name == "docs" {
			continue
		}
		want = append(want, name)
		if len(job.Needs) != 0 {
			t.Errorf("job %s needs %v; every check starts at once", name, job.Needs)
		}
		if job.If != "" {
			t.Errorf("job %s has if: %s; every check always runs, and ci-ok fails on a skipped one", name, job.If)
		}
	}
	got := slices.Clone(ciJobNamed(t, "ci-ok").Needs)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("ci-ok needs %v, want every job but docs: %v", got, want)
	}
	if got := ciJobNamed(t, "ci-ok").If; got != "always()" {
		t.Errorf("ci-ok if = %q, want always(): a skipped required check counts as passed", got)
	}
}

func TestDocsSiteComesLast(t *testing.T) {
	docs := ciJobNamed(t, "docs")
	if !slices.Equal(docs.Needs, []string{"ci-ok"}) {
		t.Errorf("docs needs %v, want exactly ci-ok", docs.Needs)
	}
	if docs.If != "${{ !startsWith(github.ref, 'refs/tags/') }}" {
		t.Errorf("docs if = %q, want it skipped on a tag only", docs.If)
	}
	if docs.Uses != "./.github/workflows/docs.yml" {
		t.Errorf("docs uses %q, want docs.yml", docs.Uses)
	}
	if docs.With["deploy"] != "${{ github.ref == 'refs/heads/master' }}" {
		t.Errorf("docs deploy = %q, want it true on master only", docs.With["deploy"])
	}
}

func TestSDKJobs(t *testing.T) {
	for _, name := range []string{"sdk-checks", "sdk-languages", "sdk-docs"} {
		job := ciJobNamed(t, name)
		if job.Defaults.Run.WorkingDirectory != "sdk" {
			t.Errorf("%s defaults.run.working-directory = %q, want sdk", name, job.Defaults.Run.WorkingDirectory)
		}
		if job.Concurrency != nil {
			t.Errorf("%s sets a concurrency group; the workflow's covers it", name)
		}
	}
}

// Scenario: Local default (and CI uses docker)
func TestContainerEngineDefaults(t *testing.T) {
	for _, name := range []string{"sdk-checks", "sdk-languages", "sdk-docs"} {
		if got := ciJobNamed(t, name).Env["ENGINE"]; got != "docker" {
			t.Errorf("%s env ENGINE = %q, want docker", name, got)
		}
	}
	makefile, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^ENGINE \?= podman$`).Match(makefile) {
		t.Fatal("Makefile does not default ENGINE to podman with ?=")
	}
}

// runs returns the commands of a job's steps, one per line.
func (j ciShapeJob) runs() []string {
	var out []string
	for _, s := range j.Steps {
		for _, line := range strings.Split(s.Run, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				out = append(out, line)
			}
		}
	}
	return out
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
