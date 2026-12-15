package repocheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scenario: Check without a container engine
// The integration suite runs in CI as a job of its own, not in make check: it
// needs a container engine to build the server image and start the stack.
func TestIntegrationSuiteStaysOutOfCheck(t *testing.T) {
	makefile, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	local := []string{"dataset", "server-image", "test-integration"}
	for _, target := range checkTargets(t, makefile) {
		for _, l := range local {
			if target == l || strings.HasPrefix(target, l+"-") {
				t.Errorf("CHECK_TARGETS includes %s", target)
			}
		}
	}
}
