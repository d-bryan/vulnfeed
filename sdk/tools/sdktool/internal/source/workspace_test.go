package source

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

var names = []string{"openapi.yaml", "openapi-3.0.yaml"}

// monorepo makes a repository shaped like the monorepo: the root VERSION
// (0.5.0) and the server's spec in one commit, then an SDK-only commit on top.
// It returns the SDK directory and the full SHA of the commit that holds the
// spec.
func monorepo(t *testing.T) (string, string) {
	t.Helper()
	top := t.TempDir()
	gitIn(t, top, "init", "-q")
	writeFile(t, filepath.Join(top, "VERSION"), "0.5.0\n")
	writeFile(t, filepath.Join(top, "server/api/openapi.yaml"), "spec 3.1\n")
	writeFile(t, filepath.Join(top, "server/api/openapi-3.0.yaml"), "spec 3.0\n")
	writeFile(t, filepath.Join(top, "sdk/README.md"), "sdk\n")
	commitAll(t, top, "monorepo")
	spec := revParse(t, top, "HEAD")
	writeFile(t, filepath.Join(top, "sdk/notes.md"), "sdk only\n")
	commitAll(t, top, "sdk change")
	return filepath.Join(top, "sdk"), spec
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
	return Workspace{R: run.Exec{}, Root: sdk, Dir: "../server/api", VersionFile: "../VERSION"}
}

// Scenario: Workspace intake records the last commit that changed the spec
func TestWorkspaceReadsTheServerFilesBesideTheSDK(t *testing.T) {
	sdk, spec := monorepo(t)
	s, err := workspace(sdk).Read(names...)
	if err != nil {
		t.Fatal(err)
	}
	if s.Commit != spec {
		t.Errorf("Commit = %s, want the last commit that changed the spec %s (not HEAD)", s.Commit, spec)
	}
	if s.Dirty || s.Diverged || s.Version != "v0.5.0" {
		t.Errorf("Dirty %v, Diverged %v, Version %q; want a clean v0.5.0 with no tag to diverge from", s.Dirty, s.Diverged, s.Version)
	}
	if string(s.Files["openapi.yaml"]) != "spec 3.1\n" || string(s.Files["openapi-3.0.yaml"]) != "spec 3.0\n" {
		t.Errorf("Files = %q", s.Files)
	}
	if len(s.Date) != len("2026-12-13") {
		t.Errorf("Date = %q", s.Date)
	}
}

// The label is v<VERSION>, plus the spec's short commit once the tag v<VERSION>
// exists and its spec differs, plus -dirty for uncommitted edits. The release's
// own CI runs on the tagged commit, so the same spec files must give the same
// label before and after the tag is pushed.
func TestLabel(t *testing.T) {
	tests := []struct {
		name string
		// setup changes the repository top and returns the label to expect; short
		// is the short SHA of the commit that holds the spec files.
		setup func(t *testing.T, top, short string) string
	}{
		{"tag absent", func(t *testing.T, top, short string) string { return "v0.5.0" }},
		{"tag present, same spec files", func(t *testing.T, top, short string) string {
			gitIn(t, top, "tag", "v0.5.0")
			return "v0.5.0"
		}},
		{"tag present, spec changed since", func(t *testing.T, top, short string) string {
			gitIn(t, top, "tag", "v0.5.0")
			writeFile(t, filepath.Join(top, "server/api/openapi.yaml"), "spec 3.1 changed\n")
			commitAll(t, top, "spec change")
			return "v0.5.0+" + revParse(t, top, "HEAD")[:7]
		}},
		{"uncommitted edit, tag absent", func(t *testing.T, top, short string) string {
			writeFile(t, filepath.Join(top, "server/api/openapi-3.0.yaml"), "edited\n")
			return "v0.5.0+" + short + "-dirty"
		}},
		{"uncommitted edit, tag present, same spec files", func(t *testing.T, top, short string) string {
			gitIn(t, top, "tag", "v0.5.0")
			writeFile(t, filepath.Join(top, "server/api/openapi-3.0.yaml"), "edited\n")
			return "v0.5.0+" + short + "-dirty"
		}},
		{"uncommitted edit, tag present, spec changed since", func(t *testing.T, top, short string) string {
			gitIn(t, top, "tag", "v0.5.0")
			writeFile(t, filepath.Join(top, "server/api/openapi.yaml"), "spec 3.1 changed\n")
			commitAll(t, top, "spec change")
			head := revParse(t, top, "HEAD")[:7]
			writeFile(t, filepath.Join(top, "server/api/openapi-3.0.yaml"), "edited\n")
			return "v0.5.0+" + head + "-dirty"
		}},
		{"a tag of another version does not count", func(t *testing.T, top, short string) string {
			gitIn(t, top, "tag", "v0.4.0")
			writeFile(t, filepath.Join(top, "server/api/openapi.yaml"), "spec 3.1 changed\n")
			commitAll(t, top, "spec change")
			return "v0.5.0"
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sdk, spec := monorepo(t)
			want := tt.setup(t, filepath.Dir(sdk), spec[:7])
			s, err := workspace(sdk).Read(names...)
			if err != nil {
				t.Fatal(err)
			}
			if got := s.Label(); got != want {
				t.Errorf("Label() = %q, want %q", got, want)
			}
		})
	}
}

// Scenario: Released server spec
func TestLabelDoesNotChangeWhenTheTagIsCreated(t *testing.T) {
	sdk, _ := monorepo(t)
	before, err := workspace(sdk).Read(names...)
	if err != nil {
		t.Fatal(err)
	}
	gitIn(t, filepath.Dir(sdk), "tag", "v0.5.0")
	after, err := workspace(sdk).Read(names...)
	if err != nil {
		t.Fatal(err)
	}
	if before.Label() != after.Label() || before.Version != after.Version || before.Commit != after.Commit {
		t.Fatalf("before the tag %q (%s), after %q (%s); want the same", before.Label(), before.Commit, after.Label(), after.Commit)
	}
}

func TestWorkspaceRejectsAVersionFileThatIsNotAVersion(t *testing.T) {
	tests := []struct {
		name    string
		content *string // nil removes the file
	}{
		{"missing", nil},
		{"empty", ptr("")},
		{"v prefix", ptr("v0.5.0\n")},
		{"two parts", ptr("0.5\n")},
		{"pre-release", ptr("0.5.0-rc1\n")},
		{"leading zero", ptr("0.05.0\n")},
		{"two lines", ptr("0.5.0\n0.6.0\n")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			sdk, _ := monorepo(t)
			file := filepath.Join(filepath.Dir(sdk), "VERSION")
			if tt.content == nil {
				if err := os.Remove(file); err != nil {
					t.Fatal(err)
				}
			} else {
				writeFile(t, file, *tt.content)
			}
			_, err := workspace(sdk).Read(names...)
			if err == nil || !strings.Contains(err.Error(), "../VERSION") {
				t.Fatalf("Read = %v, want a failure naming ../VERSION", err)
			}
		})
	}
}

func TestWorkspaceWithoutAVersionFileSettingIsRefused(t *testing.T) {
	sdk, _ := monorepo(t)
	w := workspace(sdk)
	w.VersionFile = ""
	if _, err := w.Read(names...); err == nil || !strings.Contains(err.Error(), "version file") {
		t.Fatalf("Read = %v, want a failure about the version file", err)
	}
}

// The version of a committed lock must not depend on an uncommitted VERSION edit.
func TestWorkspaceFromHeadReadsTheCommittedVersion(t *testing.T) {
	sdk, _ := monorepo(t)
	writeFile(t, filepath.Join(filepath.Dir(sdk), "VERSION"), "0.6.0\n")
	w := workspace(sdk)
	if s, err := w.Read(names...); err != nil || s.Version != "v0.6.0" {
		t.Fatalf("Read = %q, %v; want the working tree's v0.6.0", s.Version, err)
	}
	w.FromHead = true
	if s, err := w.Read(names...); err != nil || s.Version != "v0.5.0" {
		t.Fatalf("Read(FromHead) = %q, %v; want the committed v0.5.0", s.Version, err)
	}
}

func ptr(s string) *string { return &s }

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
	if want := "v0.5.0+" + move[:7] + "-dirty"; s.Label() != want {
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
