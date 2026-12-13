package drift

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/testutil"
)

// repo makes a git repository with gen/a.txt committed and enters it.
func repo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	t.Chdir(dir)
	git(t, "init", "-q")
	write(t, "gen/a.txt", "one\n")
	git(t, "add", ".")
	git(t, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", "init")
	return dir
}

func git(t *testing.T, args ...string) {
	t.Helper()
	if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Scenario: Generated files are current
func TestCleanTreePasses(t *testing.T) {
	repo(t)
	var out bytes.Buffer
	if err := Run([]string{"gen"}, &out); err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout = %q, want nothing", out.String())
	}
}

// Scenario: Hand edit to a generated file
func TestEditedTrackedFileFailsWithDiff(t *testing.T) {
	repo(t)
	write(t, "gen/a.txt", "two\n")
	var out bytes.Buffer
	err := Run([]string{"gen"}, &out)
	if err == nil {
		t.Fatal("Run = nil, want a failure")
	}
	if !strings.Contains(err.Error(), "gen/a.txt") {
		t.Fatalf("error %q does not name gen/a.txt", err)
	}
	if !strings.Contains(out.String(), "-one") || !strings.Contains(out.String(), "+two") {
		t.Fatalf("stdout does not show the diff:\n%s", out.String())
	}
}

func TestNewUntrackedFileFails(t *testing.T) {
	repo(t)
	write(t, "gen/b.txt", "new\n")
	var out bytes.Buffer
	err := Run([]string{"gen"}, &out)
	if err == nil || !strings.Contains(err.Error(), "gen/b.txt") {
		t.Fatalf("Run = %v, want a failure naming gen/b.txt", err)
	}
	if !strings.Contains(out.String(), "untracked: gen/b.txt") {
		t.Fatalf("stdout does not list the untracked file:\n%s", out.String())
	}
}

func TestChangesOutsideThePathsAreIgnored(t *testing.T) {
	repo(t)
	write(t, "other/c.txt", "elsewhere\n")
	if err := Run([]string{"gen"}, &bytes.Buffer{}); err != nil {
		t.Fatalf("Run = %v, want nil", err)
	}
}

func TestOutputIsReproducible(t *testing.T) {
	repo(t)
	write(t, "gen/a.txt", "two\n")
	write(t, "gen/b.txt", "new\n")
	testutil.Twice(t, func() ([]byte, error) {
		var out bytes.Buffer
		err := Run([]string{"gen"}, &out)
		return append(out.Bytes(), []byte(err.Error())...), nil
	})
}
