package pin

import (
	"bytes"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/source"
)

// workspaceRepo makes a monorepo-shaped repository: the server's legacy tag
// v0.1.3, then the server's spec moved under server/api/ (its info.version,
// 0.1.1, behind the tag, as in the real repository) beside an SDK directory. It returns the SDK
// directory and the short SHA of the commit that holds the spec.
func workspaceRepo(t *testing.T) (string, string) {
	t.Helper()
	top := t.TempDir()
	put := func(p string, b []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(top, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(top, p), b, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// The legacy tag is on the server's own layout (api/ at the top), so the
	// monorepo's server/api/ files are not that release's files.
	put("api/openapi.yaml", spec("0.1.1", ""))
	put("api/openapi-3.0.yaml", []byte("openapi: 3.0.3\n"))
	git(t, top, "init", "-q")
	commitTree(t, top, "server")
	git(t, top, "tag", "v0.1.3")
	put("server/README.md", []byte("server\n"))
	git(t, top, "mv", "api", "server/api")
	put("sdk/VERSION", []byte("0.1.4\n"))
	commitTree(t, top, "monorepo")
	return filepath.Join(top, "sdk"), strings.TrimSpace(git(t, top, "rev-parse", "--short=7", "HEAD"))
}

func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v %s", args, err, out)
	}
	return string(out)
}

func commitTree(t *testing.T, dir, msg string) {
	t.Helper()
	git(t, dir, "add", "-A")
	git(t, dir, "-c", "user.email=t@example.invalid", "-c", "user.name=t", "commit", "-q", "-m", msg)
}

func ws(sdk string) source.Workspace {
	return source.Workspace{R: run.Exec{}, Root: sdk, Dir: "../server/api"}
}

func oasdiffAnswers(f *run.Fake, root, breaking, changelog string) {
	mount := "podman run --rm -v " + root + ":/repo:ro -w /repo " + oasdiff + " "
	f.On(mount+"breaking spec/upstream/openapi.yaml build/pin/spec/upstream/openapi.yaml", []byte(breaking), nil)
	f.On(mount+"changelog spec/upstream/openapi.yaml build/pin/spec/upstream/openapi.yaml --format markdown", []byte(changelog), nil)
}

// firstIntake runs an intake into an SDK directory with no pin yet.
func firstIntake(t *testing.T) (string, string) {
	t.Helper()
	sdk, short := workspaceRepo(t)
	f := run.NewFake()
	registryImages(f, "0.1.3")
	f.On(spectral, []byte("[]"), nil)
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake = %v", err)
	}
	return sdk, short
}

// Scenarios: Workspace intake records its source; Workspace intake records the last commit that changed the spec
func TestIntakeRecordsTheWorkspaceSource(t *testing.T) {
	sdk, short := firstIntake(t)
	l, err := lock.Read(filepath.Join(sdk, lock.Path))
	if err != nil {
		t.Fatal(err)
	}
	commit := strings.TrimSpace(git(t, sdk, "rev-parse", "HEAD"))
	date := strings.TrimSpace(git(t, sdk, "show", "-s", "--format=%cs", "HEAD"))
	if l.Server.Source != "workspace" || l.Server.Tag != "v0.1.3+"+short || l.Server.Version != "v0.1.3" ||
		string(l.Server.Commit) != commit || l.Server.Dirty || string(l.PinnedAt) != date {
		t.Fatalf("lock server = %+v, pinned_at %s", l.Server, l.PinnedAt)
	}
	if string(l.OpenAPI.InfoVersion) != "0.1.1" {
		t.Fatalf("info_version = %s; the intake must not compare it with the server version", l.OpenAPI.InfoVersion)
	}
	if l.Images == nil || string(l.Images.Serve.Digest) != "sha256:0.1.3" || string(l.Images.Ingest.Digest) != "sha256:0.1.3" {
		t.Fatalf("lock images = %+v, want the published images of v0.1.3", l.Images)
	}
	if err := lock.Verify(sdk); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(sdk, "spec/upstream/openapi.yaml"))
	if !bytes.Equal(b, spec("0.1.1", "")) {
		t.Fatalf("spec/upstream/openapi.yaml = %q", b)
	}
}

// Scenario: Repeated intake of an unchanged spec
func TestRepeatedIntakeChangesNothingAndPullsNothing(t *testing.T) {
	sdk, _ := firstIntake(t)
	if err := os.WriteFile(filepath.Join(sdk, "CHANGELOG.md"), []byte("# Changelog\n\n## Unreleased\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	before := snapshot(t, sdk)
	// An SDK-only commit moves HEAD, not the spec's commit.
	commitTree(t, filepath.Dir(sdk), "sdk change")
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "No changes detected\n", "# API Changelog 0.1.1 vs. 0.1.1\n\nNo changes detected\n\n\n")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake = %v", err)
	}
	unchanged(t, sdk, before)
	for _, c := range f.Calls() {
		if strings.Contains(c, " pull ") {
			t.Errorf("ran %q; the images of an unchanged server version come from the lock", c)
		}
	}
}

// Scenario: Changed server spec
func TestIntakeOfAChangedSpecAddsTheChangelogBlock(t *testing.T) {
	sdk, short := firstIntake(t)
	top := filepath.Dir(sdk)
	if err := os.WriteFile(filepath.Join(top, "server/api/openapi.yaml"), spec("0.1.1", "x-new: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commitTree(t, top, "spec change")
	next := strings.TrimSpace(git(t, top, "rev-parse", "--short=7", "HEAD"))
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "", "# API Changelog 0.1.1 vs. 0.1.1\n\n- added GET /v1/new\n")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake = %v", err)
	}
	b, _ := os.ReadFile(filepath.Join(sdk, "CHANGELOG.md"))
	want := "### API changes (server v0.1.3+" + next + ", from v0.1.3+" + short + ")\n\n- added GET /v1/new\n"
	if !strings.Contains(string(b), want) {
		t.Fatalf("CHANGELOG.md =\n%s\nwant it to hold\n%s", b, want)
	}
}

// Scenario: Uncommitted server edits are marked dirty
func TestIntakeOfAnUncommittedEditIsDirty(t *testing.T) {
	sdk, short := firstIntake(t)
	if err := os.WriteFile(filepath.Join(sdk, "../server/api/openapi-3.0.yaml"), []byte("openapi: 3.0.3\nx: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "", "# API Changelog\n\nNo changes detected\n")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake = %v", err)
	}
	l, _ := lock.Read(filepath.Join(sdk, lock.Path))
	if !l.Server.Dirty || l.Server.Tag != "v0.1.3+"+short+"-dirty" {
		t.Fatalf("lock server = %+v, want a dirty intake", l.Server)
	}
}

// Scenario: Operation without a tag (a workspace spec goes through the same subset rules)
func TestRejectedWorkspaceSpecChangesNothing(t *testing.T) {
	sdk, _ := firstIntake(t)
	before := snapshot(t, sdk)
	f := run.NewFake()
	f.On(spectral, []byte(`[{"code":"vf-one-tag","message":"operation has 0 tags","path":["paths","/x","get"],"severity":0}]`), errors.New("exit status 1"))
	var out bytes.Buffer
	if err := Intake(f, ws(sdk), opts(sdk, ""), &out); err == nil {
		t.Fatal("Intake = nil, want a rejection")
	}
	if !strings.Contains(out.String(), "vf-one-tag: /paths/~1x/get") {
		t.Fatalf("output does not print the rule and pointer:\n%s", out.String())
	}
	unchanged(t, sdk, before)
}
