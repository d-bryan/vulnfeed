package source

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

var names = []string{"openapi.yaml", "openapi-3.0.yaml"}

// monorepo makes a repository shaped like the monorepo: the server's legacy tag
// v0.1.3 on the old layout (api/ at the top), then a commit that moves the
// server into server/, then an SDK-only commit on top. It returns the SDK
// directory and the full SHA of the move commit.
func monorepo(t *testing.T) (string, string) {
	t.Helper()
	top := t.TempDir()
	gitIn(t, top, "init", "-q")
	writeFile(t, filepath.Join(top, "api/openapi.yaml"), "spec 3.1\n")
	writeFile(t, filepath.Join(top, "api/openapi-3.0.yaml"), "spec 3.0\n")
	commitAll(t, top, "server v0.1.3")
	gitIn(t, top, "tag", "v0.1.3")
	writeFile(t, filepath.Join(top, "server/README.md"), "server\n")
	gitIn(t, top, "mv", "api", "server/api")
	writeFile(t, filepath.Join(top, "sdk/README.md"), "sdk\n")
	commitAll(t, top, "server into server/")
	move := revParse(t, top, "HEAD")
	writeFile(t, filepath.Join(top, "sdk/notes.md"), "sdk only\n")
	commitAll(t, top, "sdk change")
	gitIn(t, top, "tag", "sdk/v0.1.4")
	return filepath.Join(top, "sdk"), move
}

func commitAll(t *testing.T, dir, msg string) {
	t.Helper()
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", msg)
}

func revParse(t *testing.T, dir, rev string) string {
	t.Helper()
	out, err := exec.Command("git", "-C", dir, "rev-parse", rev).Output()
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(out))
}

func workspace(sdk string) Workspace {
	return Workspace{R: run.Exec{}, Root: sdk, Dir: "../server/api"}
}

// Scenario: Workspace intake records the last commit that changed the spec
func TestWorkspaceReadsTheServerFilesBesideTheSDK(t *testing.T) {
	sdk, move := monorepo(t)
	s, err := workspace(sdk).Read(names...)
	if err != nil {
		t.Fatal(err)
	}
	if s.Commit != move {
		t.Errorf("Commit = %s, want the last commit that changed the spec %s (not HEAD)", s.Commit, move)
	}
	if s.Dirty || s.Released || s.Version != "v0.1.3" {
		t.Errorf("Dirty %v, Released %v, Version %q; want a clean, unreleased v0.1.3", s.Dirty, s.Released, s.Version)
	}
	if want := "v0.1.3+" + move[:7]; s.Label() != want {
		t.Errorf("Label = %q, want %q", s.Label(), want)
	}
	if string(s.Files["openapi.yaml"]) != "spec 3.1\n" || string(s.Files["openapi-3.0.yaml"]) != "spec 3.0\n" {
		t.Errorf("Files = %q", s.Files)
	}
	if len(s.Date) != len("2026-12-13") {
		t.Errorf("Date = %q", s.Date)
	}
}

// Scenario: Uncommitted server edits are marked dirty
func TestWorkspaceMarksAnUncommittedEditDirty(t *testing.T) {
	sdk, move := monorepo(t)
	writeFile(t, filepath.Join(sdk, "../server/api/openapi-3.0.yaml"), "edited\n")
	s, err := workspace(sdk).Read(names...)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Dirty || string(s.Files["openapi-3.0.yaml"]) != "edited\n" || s.Commit != move {
		t.Fatalf("Dirty %v, file %q, commit %s; want the dirty working copy on %s", s.Dirty, s.Files["openapi-3.0.yaml"], s.Commit, move)
	}
	if want := "v0.1.3+" + move[:7] + "-dirty"; s.Label() != want {
		t.Errorf("Label = %q, want %q", s.Label(), want)
	}
}

// Scenario: Intake from HEAD ignores uncommitted edits
func TestWorkspaceFromHeadIgnoresTheWorkingTree(t *testing.T) {
	sdk, _ := monorepo(t)
	writeFile(t, filepath.Join(sdk, "../server/api/openapi-3.0.yaml"), "edited\n")
	w := workspace(sdk)
	w.FromHead = true
	s, err := w.Read(names...)
	if err != nil {
		t.Fatal(err)
	}
	if s.Dirty || string(s.Files["openapi-3.0.yaml"]) != "spec 3.0\n" {
		t.Fatalf("Dirty %v, file %q; want the committed file", s.Dirty, s.Files["openapi-3.0.yaml"])
	}
}

// Scenario: Released server spec
func TestWorkspaceReportsAPrefixedReleaseOfTheSameSpec(t *testing.T) {
	sdk, _ := monorepo(t)
	top := filepath.Dir(sdk)
	writeFile(t, filepath.Join(top, "server/CHANGELOG.md"), "0.2.0\n")
	commitAll(t, top, "release")
	// The same version under both tag forms: the prefixed tag is the one reported.
	gitIn(t, top, "tag", "v0.2.0")
	gitIn(t, top, "tag", "server/v0.2.0")
	gitIn(t, top, "tag", "server/v0.1.10")
	s, err := workspace(sdk).Read(names...)
	if err != nil {
		t.Fatal(err)
	}
	if s.Version != "v0.2.0" || !s.Released || s.Label() != "v0.2.0" {
		t.Fatalf("Version %q, Released %v, Label %q; want the release v0.2.0", s.Version, s.Released, s.Label())
	}

	// A spec change after the release is that release plus the commit.
	writeFile(t, filepath.Join(top, "server/api/openapi.yaml"), "spec 3.1 changed\n")
	commitAll(t, top, "spec change")
	head := revParse(t, top, "HEAD")
	if s, err = workspace(sdk).Read(names...); err != nil {
		t.Fatal(err)
	}
	if s.Released || s.Label() != "v0.2.0+"+head[:7] {
		t.Fatalf("Released %v, Label %q; want v0.2.0+%s", s.Released, s.Label(), head[:7])
	}
}

func TestWorkspaceWithoutAServerTagSaysToFetchTags(t *testing.T) {
	sdk, _ := monorepo(t)
	top := filepath.Dir(sdk)
	gitIn(t, top, "tag", "-d", "v0.1.3")
	_, err := workspace(sdk).Read(names...)
	if err == nil || !strings.Contains(err.Error(), "no server release tag") || !strings.Contains(err.Error(), "fetch the tags") {
		t.Fatalf("Read = %v, want a failure that asks for the tags", err)
	}
}

func TestWorkspaceMissingFileIsNamed(t *testing.T) {
	sdk, _ := monorepo(t)
	_, err := workspace(sdk).Read("openapi.yaml", "missing.yaml")
	if err == nil || !strings.Contains(err.Error(), "../server/api/missing.yaml") {
		t.Fatalf("Read = %v, want a failure naming the file", err)
	}
}

func TestWorkspaceRefusesAnAbsoluteDirectory(t *testing.T) {
	sdk, _ := monorepo(t)
	w := workspace(sdk)
	w.Dir = "/srv/server/api"
	if _, err := w.Read(names...); err == nil || !strings.Contains(err.Error(), "relative") {
		t.Fatalf("Read = %v, want a failure", err)
	}
}

func TestWorkspaceOutsideAGitRepositoryIsNamed(t *testing.T) {
	dir := t.TempDir()
	if _, err := workspace(dir).Read(names...); err == nil || !strings.Contains(err.Error(), "not a git repository") {
		t.Fatalf("Read = %v", err)
	}
}
