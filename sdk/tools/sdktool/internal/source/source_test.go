package source

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func releaseFake() *run.Fake {
	f := run.NewFake()
	f.On("gh release view v0.1.0 -R d-bryan/vulnfeed --json tagName", []byte(`{"tagName":"v0.1.0"}`), nil)
	f.On("gh api repos/d-bryan/vulnfeed/commits/v0.1.0 --jq .sha", []byte("efc64b598de8c5bff0836d06195494d6bfb46018\n"), nil)
	f.On("gh api -H Accept: application/vnd.github.raw repos/d-bryan/vulnfeed/contents/api/openapi.yaml?ref=v0.1.0", []byte("spec\n"), nil)
	f.On("gh release view v9.9.9 -R d-bryan/vulnfeed --json tagName", nil, errors.New("release not found"))
	f.On("gh api repos/d-bryan/vulnfeed/git/ref/tags/v9.9.9", nil, errors.New("HTTP 404"))
	f.On("gh release view v0.1.1 -R d-bryan/vulnfeed --json tagName", nil, errors.New("release not found"))
	f.On("gh api repos/d-bryan/vulnfeed/git/ref/tags/v0.1.1", []byte(`{"ref":"refs/tags/v0.1.1"}`), nil)
	f.On("gh api -H Accept: application/vnd.github.raw repos/d-bryan/vulnfeed/contents/deploy/sql/roles.sql?ref=v0.1.0", nil, errors.New("HTTP 404"))
	return f
}

// Scenario: Existing release tag
func TestReleaseReadsCommitAndFiles(t *testing.T) {
	s := Release(releaseFake(), "d-bryan/vulnfeed")
	commit, err := s.Commit("v0.1.0")
	if err != nil || commit != "efc64b598de8c5bff0836d06195494d6bfb46018" {
		t.Fatalf("Commit = %q, %v", commit, err)
	}
	if b, err := s.File("v0.1.0", "api/openapi.yaml"); err != nil || string(b) != "spec\n" {
		t.Fatalf("File = %q, %v", b, err)
	}
}

// Scenario: Unknown release tag
func TestReleaseUnknownTagIsNamed(t *testing.T) {
	_, err := Release(releaseFake(), "d-bryan/vulnfeed").Commit("v9.9.9")
	if err == nil || !strings.Contains(err.Error(), "v9.9.9") || strings.Contains(err.Error(), "has no release") {
		t.Fatalf("Commit = %v", err)
	}
}

// Scenario: Tag without a release
func TestReleaseTagWithoutAReleaseIsNamed(t *testing.T) {
	_, err := Release(releaseFake(), "d-bryan/vulnfeed").Commit("v0.1.1")
	if err == nil || !strings.Contains(err.Error(), "tag v0.1.1 has no release") {
		t.Fatalf("Commit = %v", err)
	}
}

// Scenario: Role file missing at the tag
func TestReleaseMissingFileIsNamed(t *testing.T) {
	_, err := Release(releaseFake(), "d-bryan/vulnfeed").File("v0.1.0", "deploy/sql/roles.sql")
	if err == nil || !strings.Contains(err.Error(), "deploy/sql/roles.sql") {
		t.Fatalf("File = %v", err)
	}
}
