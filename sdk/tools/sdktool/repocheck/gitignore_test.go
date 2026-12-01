package repocheck

import (
	"os/exec"
	"strings"
	"testing"
)

// Scenarios: Committed bytecode; Clean index (capability repo-tooling,
// "No ignored file is tracked").
func TestNoIgnoredFileIsTracked(t *testing.T) {
	cmd := exec.Command("git", "ls-files", "--cached", "--ignored", "--exclude-standard")
	cmd.Dir = root()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	if files := strings.Fields(string(out)); len(files) > 0 {
		t.Fatalf("tracked files that .gitignore ignores (git rm --cached them, or narrow .gitignore):\n%s", strings.Join(files, "\n"))
	}
}
