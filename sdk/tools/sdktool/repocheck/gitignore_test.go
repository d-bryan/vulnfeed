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

// The PostgreSQL dumps of v0.1.0 snapshots stay on developers' machines after
// ADR-0022; they must never become committable.
func TestOldSnapshotDumpsStayIgnored(t *testing.T) {
	for _, f := range []string{"test/fixtures/fixtures.dump", "test/fixtures/fixtures-partial.dump", "test/fixtures/data/full/cve/nvd/CURRENT"} {
		cmd := exec.Command("git", "check-ignore", "-q", "--no-index", f)
		cmd.Dir = root()
		if err := cmd.Run(); err != nil {
			t.Errorf("%s is not ignored: %v", f, err)
		}
	}
}
