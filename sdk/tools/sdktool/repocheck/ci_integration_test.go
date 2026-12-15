package repocheck

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// rootWorkflowJobs returns the jobs mapping of a root workflow, by file name.
func rootWorkflowJobs(t *testing.T, name string) *yaml.Node {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root(), "..", ".github", "workflows", name))
	if err != nil {
		t.Fatal(err)
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	jobs := mappingValue(doc.Content[0], "jobs")
	if jobs == nil {
		t.Fatalf("%s has no jobs", name)
	}
	return jobs
}

// Scenarios: Pull request that changes the SDK; Pull request that changes only
// the docs site. The root ci.yml runs the suite as the job integration-sdk,
// only when its path table says server or sdk, and ci-ok needs it: ci-ok fails
// when a needed job fails and passes when it was skipped.
func TestIntegrationSuiteIsAJobOfTheRootWorkflow(t *testing.T) {
	jobs := rootWorkflowJobs(t, "ci.yml")
	job := mappingValue(jobs, "integration-sdk")
	if job == nil {
		t.Fatal("ci.yml has no job integration-sdk")
	}
	if got := mappingValue(job, "if"); got == nil || !strings.Contains(got.Value, "outputs.server == 'true'") || !strings.Contains(got.Value, "outputs.sdk == 'true'") {
		t.Errorf("integration-sdk if = %v, want it to run when server or sdk is true", got)
	}
	ran := false
	for _, step := range mappingValue(job, "steps").Content {
		if run := mappingValue(step, "run"); run != nil && strings.Contains(run.Value, "make -C sdk build test-integration ENGINE=docker") {
			ran = true
		}
	}
	if !ran {
		t.Error("integration-sdk does not run make -C sdk build test-integration ENGINE=docker")
	}
	var needs []string
	for _, n := range mappingValue(mappingValue(jobs, "ci-ok"), "needs").Content {
		needs = append(needs, n.Value)
	}
	if !slices.Contains(needs, "integration-sdk") {
		t.Errorf("ci-ok needs %v, want it to include integration-sdk", needs)
	}
}

// The SDK's own workflow has no integration job (ADR-0028).
func TestSDKWorkflowHasNoIntegrationJob(t *testing.T) {
	jobs := rootWorkflowJobs(t, "sdk.yml")
	for i := 0; i+1 < len(jobs.Content); i += 2 {
		if strings.Contains(jobs.Content[i].Value, "integration") {
			t.Errorf("sdk.yml has the job %s", jobs.Content[i].Value)
		}
		var raw strings.Builder
		for _, step := range mappingValue(jobs.Content[i+1], "steps").Content {
			if run := mappingValue(step, "run"); run != nil {
				raw.WriteString(run.Value + "\n")
			}
		}
		if strings.Contains(raw.String(), "test-integration") {
			t.Errorf("job %s of sdk.yml runs test-integration", jobs.Content[i].Value)
		}
	}
}
