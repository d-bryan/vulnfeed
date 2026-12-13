package repocheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario: Check without a snapshot
// The integration suite is local only (ADR-0017): neither make check nor CI may
// build the snapshot, check it, or start the stack.
func TestIntegrationSuiteStaysOutOfCheckAndCI(t *testing.T) {
	makefile, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	workflow, err := os.ReadFile(filepath.Join(root(), ".github", "workflows", "ci.yml"))
	if err != nil {
		t.Fatal(err)
	}
	local := []string{"fixtures", "test-integration", "snapshot-check"}
	for _, target := range checkTargets(t, makefile) {
		for _, l := range local {
			if target == l || strings.HasPrefix(target, l+"-") {
				t.Errorf("CHECK_TARGETS includes %s", target)
			}
		}
	}
	for _, target := range ciMakeTargets(t, workflow) {
		for _, l := range local {
			if target == l || strings.HasPrefix(target, l+"-") {
				t.Errorf("a CI job calls make %s", target)
			}
		}
	}
	for _, l := range []string{"stack.sh", "compose.yaml", "sdktool fixtures"} {
		if strings.Contains(string(workflow), l) {
			t.Errorf("ci.yml mentions %s", l)
		}
	}
}
