package release

import (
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

func commitAll(t *testing.T, dir, msg string) {
	t.Helper()
	gitIn(t, dir, "add", ".")
	gitIn(t, dir, "-c", "user.email=test@example.invalid", "-c", "user.name=test", "commit", "-q", "-m", msg)
}

// monorepo is a real git repository laid out like the monorepo: the SDK under
// sdk/ with its release tag sdk/v0.1.4, then the server's legacy unprefixed tag
// v0.1.3 and a Go module tag sdk/go/v1.0.0, both on later commits so that a
// lookup by the wrong pattern would pick them. It returns the SDK directory.
func monorepo(t *testing.T, version string) string {
	t.Helper()
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	write(t, dir, "sdk/VERSION", "0.1.4\n")
	write(t, dir, "sdk/"+Spec, "spec at sdk/v0.1.4\n")
	commitAll(t, dir, "sdk 0.1.4")
	gitIn(t, dir, "tag", "sdk/v0.1.4")
	write(t, dir, "server/api/openapi.yaml", "server spec\n")
	commitAll(t, dir, "server 0.1.3")
	gitIn(t, dir, "tag", "v0.1.3")
	gitIn(t, dir, "tag", "sdk/go/v1.0.0")
	write(t, dir, "sdk/VERSION", version+"\n")
	return filepath.Join(dir, "sdk")
}

// MR-SDK-011: the server's v0.1.3 is not an SDK release; sdk/v0.1.4 is.
func TestLatestTagIgnoresTheServersTagAndFindsTheSDKs(t *testing.T) {
	r := Repo{Root: monorepo(t, "0.1.4"), R: run.Exec{}}
	tag, err := r.latestTag()
	if err != nil || tag != "sdk/v0.1.4" {
		t.Fatalf("latestTag = %q, %v; want sdk/v0.1.4 (not v0.1.3 or sdk/go/v1.0.0)", tag, err)
	}
}

// The SDK is a subdirectory of the repository, so a file at a tag is read
// relative to the SDK, not to the repository's top level.
func TestAtTagReadsTheSDKsCopyFromASubdirectory(t *testing.T) {
	r := Repo{Root: monorepo(t, "0.1.4"), R: run.Exec{}}
	b, err := r.atTag("sdk/v0.1.4", Spec)
	if err != nil || string(b) != "spec at sdk/v0.1.4\n" {
		t.Fatalf("atTag = %q, %v", b, err)
	}
}

func TestBumpCheckComparesWithTheSDKsTagInTheMonorepo(t *testing.T) {
	r := Repo{Root: monorepo(t, "0.1.4"), R: run.Exec{}, Engine: "podman", Oasdiff: oasdiff}
	if msg, err := BumpCheck(r); err != nil || !strings.Contains(msg, "latest tag sdk/v0.1.4: no release in preparation") {
		t.Fatalf("BumpCheck = %q, %v", msg, err)
	}
	// The spec did not change since sdk/v0.1.4, so a patch bump is enough and
	// oasdiff never runs.
	r.Root = monorepo(t, "0.1.5")
	if msg, err := BumpCheck(r); err != nil || !strings.Contains(msg, "0.1.5 after sdk/v0.1.4: a patch bump is enough") {
		t.Fatalf("BumpCheck = %q, %v", msg, err)
	}
}

// tagged is a repository with one commit that every tag points to; it returns the SDK directory.
func tagged(t *testing.T, tags ...string) string {
	t.Helper()
	dir := t.TempDir()
	gitIn(t, dir, "init", "-q")
	write(t, dir, "sdk/VERSION", "0.4.0\n")
	commitAll(t, dir, "release")
	for _, tag := range tags {
		gitIn(t, dir, "tag", tag)
	}
	return filepath.Join(dir, "sdk")
}

func TestLatestTag(t *testing.T) {
	tests := []struct {
		name string
		tags []string
		want string
	}{
		{"no tags", nil, ""},
		{"the SDK's tag and the server's old tag", []string{"sdk/v0.1.4", "v0.1.3"}, "sdk/v0.1.4"},
		{"the monorepo's first tag wins", []string{"sdk/v0.1.4", "v0.1.3", "v0.4.0"}, "v0.4.0"},
		{"a Go module tag changes nothing", []string{"sdk/v0.1.4", "v0.1.3", "v0.4.0", "sdk/go/v0.5.0"}, "v0.4.0"},
		{"the Go module tag alone is no release", []string{"sdk/go/v0.5.0"}, ""},
		{"an unprefixed tag below 0.4.0 is the server's", []string{"v0.3.9"}, ""},
		{"versions compare as numbers", []string{"v0.9.0", "v0.10.0", "v0.4.0"}, "v0.10.0"},
		{"a later tag of the same line", []string{"v0.4.0", "v0.4.1", "sdk/v0.1.4"}, "v0.4.1"},
		{"a pre-release tag is no release", []string{"v0.4.0", "v0.5.0-rc1"}, "v0.4.0"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := Repo{Root: tagged(t, tt.tags...), R: run.Exec{}}
			got, err := r.latestTag()
			if err != nil || got != tt.want {
				t.Fatalf("latestTag = %q, %v; want %q", got, err, tt.want)
			}
		})
	}
}
