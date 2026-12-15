package repocheck

import (
	"slices"
	"strings"
	"testing"
)

// Scenarios: Any pull request; Integration suite fails. The root ci.yml runs
// each suite as a job of its own, in this order of commands, and ci-ok needs
// both: it passes only when every job it needs succeeded.
func TestIntegrationSuitesAreJobsOfTheRootWorkflow(t *testing.T) {
	needs := ciJobNamed(t, "ci-ok").Needs
	for _, c := range []struct {
		job  string
		want []string
	}{
		{"integration-sdk", []string{
			"make -C server image ENGINE=docker",
			"docker run --rm localhost/vulnfeed:local version",
			"docker run --rm --entrypoint /usr/local/bin/vulnfeed localhost/vulnfeed-ingest:local version",
			"make -C sdk build test-integration ENGINE=docker",
		}},
		{"integration-web", []string{
			"make -C web nginx-test PODMAN=docker",
			"make -C web test-integration PODMAN=docker",
		}},
	} {
		runs := ciJobNamed(t, c.job).runs()
		last := -1
		for _, want := range c.want {
			at := slices.Index(runs, want)
			switch {
			case at < 0:
				t.Errorf("%s does not run %s", c.job, want)
			case at < last:
				t.Errorf("%s runs %s too early; the order is %v", c.job, want, c.want)
			default:
				last = at
			}
		}
		if !slices.Contains(needs, c.job) {
			t.Errorf("ci-ok needs %v, want it to include %s", needs, c.job)
		}
	}
}

// The SDK's own jobs run no integration suite: make check stands for them,
// and it needs no server (ADR-0028).
func TestSDKJobsRunNoIntegrationSuite(t *testing.T) {
	for name, job := range readCI(t).Jobs {
		if !strings.HasPrefix(name, sdkJobPrefix) {
			continue
		}
		if strings.Contains(strings.Join(job.runs(), "\n"), "test-integration") {
			t.Errorf("job %s runs test-integration; it belongs to integration-sdk", name)
		}
	}
}
