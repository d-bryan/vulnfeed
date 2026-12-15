package release

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

const oasdiff = "docker.io/tufin/oasdiff:v1.41.0@sha256:ea90"

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// bumpRepo has VERSION, the current spec and versions.env; the fake answers
// the tag lookup with tag (none when empty) and git show with the tag's files.
func bumpRepo(t *testing.T, version, tag, oldSpec, newSpec string) (Repo, *run.Fake) {
	t.Helper()
	root := t.TempDir()
	write(t, root, "VERSION", version+"\n")
	write(t, root, Spec, newSpec)
	f := run.NewFake()
	tags := ""
	if tag != "" {
		tags = tag + "\nsdk/v0.0.1\n"
	}
	f.On("git -C "+root+" tag --merged HEAD --list sdk/v* v*", []byte(tags), nil)
	if tag != "" {
		f.On("git -C "+root+" show "+tag+":./"+Spec, []byte(oldSpec), nil)
	}
	return Repo{Root: root, R: f, Engine: "podman", Oasdiff: oasdiff}, f
}

func breakingLine(root string) string {
	return "podman run --rm -v " + root + ":/repo:ro -w /repo " + oasdiff + " breaking " + baseSpec + " " + Spec + " --fail-on ERR"
}

func TestNoTagIsAFirstRelease(t *testing.T) {
	r, _ := bumpRepo(t, "0.1.0", "", "", "spec")
	if msg, err := BumpCheck(r); err != nil || !strings.Contains(msg, "first release") {
		t.Fatalf("BumpCheck = %q, %v", msg, err)
	}
}

func TestVersionEqualToTheTagIsNoRelease(t *testing.T) {
	r, _ := bumpRepo(t, "1.2.0", "sdk/v1.2.0", "old", "new")
	if msg, err := BumpCheck(r); err != nil || !strings.Contains(msg, "no release in preparation") {
		t.Fatalf("BumpCheck = %q, %v", msg, err)
	}
}

func TestVersionBelowTheTagFails(t *testing.T) {
	r, _ := bumpRepo(t, "1.1.0", "sdk/v1.2.0", "spec", "spec")
	if _, err := BumpCheck(r); err == nil {
		t.Fatal("BumpCheck passed a version below the latest tag")
	}
}

// Scenario: Breaking change after 1.0
func TestBreakingChangeAfterOneNeedsMajor(t *testing.T) {
	r, f := bumpRepo(t, "1.3.0", "sdk/v1.2.0", "old", "new")
	f.On(breakingLine(r.Root), []byte("1 breaking change: removed endpoint GET /v1/sources\n"), errors.New("exit status 1"))
	_, err := BumpCheck(r)
	if err == nil || !strings.Contains(err.Error(), "major bump is required") {
		t.Fatalf("BumpCheck = %v", err)
	}
}

// Scenario: Breaking change before 1.0
func TestBreakingChangeBeforeOneNeedsMinor(t *testing.T) {
	r, f := bumpRepo(t, "0.2.1", "sdk/v0.2.0", "old", "new")
	f.On(breakingLine(r.Root), []byte("removed endpoint\n"), errors.New("exit status 1"))
	_, err := BumpCheck(r)
	if err == nil || !strings.Contains(err.Error(), "minor bump is required") {
		t.Fatalf("BumpCheck = %v", err)
	}
	r, f = bumpRepo(t, "0.3.0", "sdk/v0.2.0", "old", "new")
	f.On(breakingLine(r.Root), []byte("removed endpoint\n"), errors.New("exit status 1"))
	if _, err := BumpCheck(r); err != nil {
		t.Fatalf("BumpCheck(0.3.0) = %v", err)
	}
}

// Scenario: Compatible spec change
func TestCompatibleSpecChangeNeedsMinor(t *testing.T) {
	r, f := bumpRepo(t, "1.2.1", "sdk/v1.2.0", "old", "new")
	f.On(breakingLine(r.Root), nil, nil)
	_, err := BumpCheck(r)
	if err == nil || !strings.Contains(err.Error(), "minor bump is required") {
		t.Fatalf("BumpCheck = %v", err)
	}
}

// Scenario: Version bumped too little. The message names the command that sets
// the version, not the release tool this repository no longer uses.
func TestTooSmallABumpNamesTheCommandThatFixesIt(t *testing.T) {
	r, f := bumpRepo(t, "1.2.1", "v1.2.0", "old", "new")
	f.On(breakingLine(r.Root), nil, nil)
	_, err := BumpCheck(r)
	if err == nil || !strings.Contains(err.Error(), "minor bump is required") {
		t.Fatalf("BumpCheck = %v", err)
	}
	if !strings.Contains(err.Error(), "make version VERSION=1.3.0") || strings.Contains(err.Error(), "release-please") {
		t.Fatalf("BumpCheck = %v; want the make version command and no release-please", err)
	}
}

// The monorepo's own tags (v0.4.0 on) are the releases bump-check compares with.
func TestBumpCheckComparesWithAnUnprefixedTag(t *testing.T) {
	r, _ := bumpRepo(t, "0.4.1", "v0.4.0", "same", "same")
	if msg, err := BumpCheck(r); err != nil || !strings.Contains(msg, "0.4.1 after v0.4.0: a patch bump is enough") {
		t.Fatalf("BumpCheck = %q, %v", msg, err)
	}
	r, _ = bumpRepo(t, "0.4.0", "v0.4.0", "old", "new")
	if msg, err := BumpCheck(r); err != nil || !strings.Contains(msg, "latest tag v0.4.0: no release in preparation") {
		t.Fatalf("BumpCheck = %q, %v", msg, err)
	}
}

// Scenario: Tooling only change
func TestToolingOnlyChangeTakesAPatch(t *testing.T) {
	r, f := bumpRepo(t, "1.2.1", "sdk/v1.2.0", "same", "same")
	f.On(breakingLine(r.Root), nil, nil)
	if _, err := BumpCheck(r); err != nil {
		t.Fatalf("BumpCheck = %v", err)
	}
}
