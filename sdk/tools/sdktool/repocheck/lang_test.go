package repocheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func makeIn(t *testing.T, env []string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("make", append([]string{"--no-print-directory", "-C", root()}, args...)...)
	cmd.Env = append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Scenario: Unknown target
func TestUnknownLangIsRejected(t *testing.T) {
	out, err := makeIn(t, nil, "check-lang", "LANG=rust")
	if err == nil || !strings.Contains(out, `unknown target "rust"`) || !strings.Contains(out, "typescript-fetch typescript-angular go java python") {
		t.Fatalf("make check-lang LANG=rust: err %v, output %q", err, out)
	}
}

// Scenario: Only Go (and every other target is accepted on its own)
func TestEachTargetIsSelectedAlone(t *testing.T) {
	for _, target := range sdkTargets {
		if out, err := makeIn(t, nil, "check-lang", "LANG="+target); err != nil {
			t.Fatalf("make check-lang LANG=%s: %v %s", target, err, out)
		}
		out, err := makeIn(t, nil, "print-SELECTED", "LANG="+target)
		if err != nil || strings.TrimSpace(out) != target {
			t.Fatalf("LANG=%s selects %q", target, strings.TrimSpace(out))
		}
	}
}

// Scenario (integration-testing): Single target. Checked from the Makefile text
// and print-SELECTED, never by running test-integration: make -n still executes
// recipe lines that call $(MAKE), and that line starts the real stack.
func TestIntegrationSelectsOnlyTheGivenTarget(t *testing.T) {
	makefile, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Join(recipe(string(makefile), "test-integration"), "\n")
	if !strings.Contains(lines, "for t in $(SELECTED);") || !strings.Contains(lines, "test-integration-$$t") {
		t.Fatalf("test-integration does not run test-integration-<target> for each selected target:\n%s", lines)
	}
	if out, err := makeIn(t, nil, "print-SELECTED", "LANG=python"); err != nil || strings.TrimSpace(out) != "python" {
		t.Fatalf("LANG=python selects %q (%v)", strings.TrimSpace(out), err)
	}
}

// LANG is also the locale variable: from the environment it must not select a target.
func TestLocaleLangSelectsEveryTarget(t *testing.T) {
	out, err := makeIn(t, []string{"LANG=en_US.UTF-8"}, "print-SELECTED")
	if err != nil || strings.TrimSpace(out) != strings.Join(sdkTargets, " ") {
		t.Fatalf("environment LANG selects %q", strings.TrimSpace(out))
	}
}
