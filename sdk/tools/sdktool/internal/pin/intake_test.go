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

// workspaceRepo makes a monorepo-shaped repository: the root VERSION (0.4.0)
// and the server's spec under server/api/ (its info.version, 0.1.1, behind the
// version, as in the real repository) beside an SDK directory. It returns the
// SDK directory and the short SHA of the commit that holds the spec.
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
	git(t, top, "init", "-q")
	put("VERSION", []byte("0.4.0\n"))
	put("server/api/openapi.yaml", spec("0.1.1", ""))
	put("server/api/openapi-3.0.yaml", []byte("openapi: 3.0.3\n"))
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
	return source.Workspace{R: run.Exec{}, Root: sdk, Dir: "../server/api", VersionFile: "../VERSION"}
}

func oasdiffAnswers(f *run.Fake, root, breaking string) {
	mount := "podman run --rm -v " + root + ":/repo:ro -w /repo " + oasdiff + " "
	// After a workspace intake the base is the spec at the old lock's commit.
	f.On(mount+"breaking "+baseSpec+" build/pin/spec/upstream/openapi.yaml", []byte(breaking), nil)
}

// firstIntake runs an intake into an SDK directory with no pin yet.
func firstIntake(t *testing.T) (string, string) {
	t.Helper()
	sdk, short := workspaceRepo(t)
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake = %v", err)
	}
	noRegistry(t, f)
	return sdk, short
}

// noRegistry fails when a run touched a container registry or the server's images.
func noRegistry(t *testing.T, f *run.Fake) {
	t.Helper()
	for _, c := range f.Calls() {
		if strings.Contains(c, " pull ") || strings.Contains(c, "manifest") || strings.Contains(c, "image inspect") {
			t.Errorf("ran %q; a workspace intake calls no registry", c)
		}
	}
}

// Scenarios: Workspace intake records its source; Workspace intake records the last commit that changed the spec
func TestIntakeRecordsTheWorkspaceSource(t *testing.T) {
	sdk, _ := firstIntake(t)
	l, err := lock.Read(filepath.Join(sdk, lock.Path))
	if err != nil {
		t.Fatal(err)
	}
	commit := strings.TrimSpace(git(t, sdk, "rev-parse", "HEAD"))
	date := strings.TrimSpace(git(t, sdk, "show", "-s", "--format=%cs", "HEAD"))
	if l.Server.Source != "workspace" || l.Server.Tag != "v0.4.0" || l.Server.Version != "v0.4.0" ||
		string(l.Server.Commit) != commit || l.Server.Dirty || string(l.PinnedAt) != date {
		t.Fatalf("lock server = %+v, pinned_at %s", l.Server, l.PinnedAt)
	}
	if string(l.OpenAPI.InfoVersion) != "0.1.1" {
		t.Fatalf("info_version = %s; the intake must not compare it with the server version", l.OpenAPI.InfoVersion)
	}
	if l.Images != nil {
		t.Fatalf("lock images = %+v, want none", l.Images)
	}
	if b, _ := os.ReadFile(filepath.Join(sdk, lock.Path)); strings.Contains(string(b), "images") {
		t.Fatalf("spec/spec.lock mentions images:\n%s", b)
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
	oasdiffAnswers(f, sdk, "No changes detected\n")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake = %v", err)
	}
	unchanged(t, sdk, before)
	noRegistry(t, f)
}

// Scenario: Released server spec. The release's own CI runs on the tagged
// commit, so creating the tag must not change what the intake writes.
func TestIntakeWritesTheSameBytesBeforeAndAfterTheTag(t *testing.T) {
	sdk, _ := firstIntake(t)
	read := func() []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(sdk, lock.Path))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	before := read()
	commitTree(t, filepath.Dir(sdk), "first intake")
	git(t, sdk, "tag", "v0.4.0")
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "No changes detected\n")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake after the tag = %v", err)
	}
	noRegistry(t, f)
	if after := read(); !bytes.Equal(before, after) {
		t.Fatalf("spec/spec.lock changed when the tag was created:\n%s\nvs\n%s", before, after)
	}
}

// A lock written before the version moved to VERSION still holds the server's
// images; the next intake drops them, because nothing reads them any more.
func TestIntakeDropsTheImagesOfAnOlderLock(t *testing.T) {
	sdk, _ := firstIntake(t)
	old, err := lock.Read(filepath.Join(sdk, lock.Path))
	if err != nil {
		t.Fatal(err)
	}
	old.Images = &lock.Images{
		Serve:  &lock.Image{Name: "ghcr.io/d-bryan/vulnfeed", Digest: "sha256:11"},
		Ingest: &lock.Image{Name: "ghcr.io/d-bryan/vulnfeed-ingest", Digest: "sha256:22"},
	}
	if err := os.WriteFile(filepath.Join(sdk, lock.Path), lock.Marshal(old), 0o644); err != nil {
		t.Fatal(err)
	}
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "No changes detected\n")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake = %v", err)
	}
	noRegistry(t, f)
	if l, _ := lock.Read(filepath.Join(sdk, lock.Path)); l.Images != nil {
		t.Fatalf("lock images = %+v, want none", l.Images)
	}
}

func TestIntakeWithABadVersionFileChangesNothing(t *testing.T) {
	sdk, _ := firstIntake(t)
	before := snapshot(t, sdk)
	if err := os.WriteFile(filepath.Join(sdk, "../VERSION"), []byte("v0.4.0\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := run.NewFake()
	err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "../VERSION") {
		t.Fatalf("Intake = %v, want a failure naming ../VERSION", err)
	}
	unchanged(t, sdk, before)
}

// Scenario: Changed server spec. The lock moves to the spec's new commit;
// CHANGELOG.md is not the intake's and stays as it was.
func TestIntakeOfAChangedSpecMovesTheLockAndLeavesTheChangelog(t *testing.T) {
	sdk, _ := firstIntake(t)
	top := filepath.Dir(sdk)
	const text = "# Changelog\n\n## [0.1.4](https://example.invalid) (2026-12-11)\n"
	if err := os.WriteFile(filepath.Join(sdk, "CHANGELOG.md"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(top, "server/api/openapi.yaml"), spec("0.1.1", "x-new: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commitTree(t, top, "spec change")
	next := strings.TrimSpace(git(t, top, "rev-parse", "--short=7", "HEAD"))
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake = %v", err)
	}
	if l, _ := lock.Read(filepath.Join(sdk, lock.Path)); l.Server.Commit != lock.Quoted(strings.TrimSpace(git(t, top, "rev-parse", "HEAD"))) {
		t.Fatalf("lock server = %+v, want the commit of %s", l.Server, next)
	}
	if b, _ := os.ReadFile(filepath.Join(sdk, "CHANGELOG.md")); string(b) != text {
		t.Fatalf("CHANGELOG.md =\n%s\nwant it unchanged", b)
	}
	for _, c := range f.Calls() {
		if strings.Contains(c, " changelog ") {
			t.Errorf("ran %q; the intake lists no API changes", c)
		}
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
	oasdiffAnswers(f, sdk, "")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake = %v", err)
	}
	l, _ := lock.Read(filepath.Join(sdk, lock.Path))
	if !l.Server.Dirty || l.Server.Tag != "v0.4.0+"+short+"-dirty" {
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

// baseRecorder answers like f and keeps the diff base oasdiff was given.
type baseRecorder struct {
	*run.Fake
	root string
	base []byte
}

func (b *baseRecorder) Run(name string, args []string) ([]byte, error) {
	if strings.Contains(strings.Join(args, " "), " breaking "+baseSpec+" ") {
		b.base, _ = os.ReadFile(filepath.Join(b.root, baseSpec))
	}
	return b.Fake.Run(name, args)
}

// Scenario: Dirty intake, then the committed spec. The clean intake after the
// edit is committed takes the breaking changes against the spec of the old
// lock's commit, not the dirty spec/upstream, and records a lock without
// -dirty.
func TestCleanIntakeAfterADirtyOneComparesWithTheOldLocksCommit(t *testing.T) {
	sdk, _ := firstIntake(t)
	top := filepath.Dir(sdk)
	commitTree(t, top, "first intake")
	edited := spec("0.1.1", "x-new: 1\n")
	if err := os.WriteFile(filepath.Join(top, "server/api/openapi.yaml"), edited, 0o644); err != nil {
		t.Fatal(err)
	}

	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("dirty Intake = %v", err)
	}

	commitTree(t, top, "spec change and the dirty intake")
	next := strings.TrimSpace(git(t, top, "rev-parse", "--short=7", "HEAD"))
	rec := &baseRecorder{Fake: run.NewFake(), root: sdk}
	rec.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(rec.Fake, sdk, "")
	if err := Intake(rec, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("clean Intake = %v", err)
	}
	if !bytes.Equal(rec.base, spec("0.1.1", "")) {
		t.Fatalf("diff base = %q, want the spec at the old lock's commit, not the dirty spec/upstream", rec.base)
	}
	if l, _ := lock.Read(filepath.Join(sdk, lock.Path)); l.Server.Dirty || l.Server.Tag != "v0.4.0" {
		t.Fatalf("lock server = %+v, want a clean intake of %s", l.Server, next)
	}
}

// A dirty intake whose edit is then reverted leaves spec/upstream back at the
// committed spec once a clean intake runs, and CHANGELOG.md untouched.
func TestRevertedDirtyIntakeRestoresTheCommittedSpec(t *testing.T) {
	sdk, _ := firstIntake(t)
	top := filepath.Dir(sdk)
	changelogPath := filepath.Join(sdk, "CHANGELOG.md")
	if err := os.WriteFile(changelogPath, []byte("# Changelog\n\n## Unreleased\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commitTree(t, top, "first intake")
	apiFile := filepath.Join(top, "server/api/openapi.yaml")
	if err := os.WriteFile(apiFile, spec("0.1.1", "x-new: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("dirty Intake = %v", err)
	}
	git(t, top, "checkout", "--", "server/api/openapi.yaml")
	f = run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "No changes detected\n")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("clean Intake = %v", err)
	}
	if b, _ := os.ReadFile(changelogPath); string(b) != "# Changelog\n\n## Unreleased\n" {
		t.Fatalf("CHANGELOG.md =\n%s\nwant it unchanged", b)
	}
	if b, _ := os.ReadFile(filepath.Join(sdk, "spec/upstream/openapi.yaml")); !bytes.Equal(b, spec("0.1.1", "")) {
		t.Fatalf("spec/upstream/openapi.yaml = %q, want the committed spec", b)
	}
}

// Scenario: Spec change merged without fast-forward. A spec change on a branch
// merged with --no-ff onto a line that did not touch
// the spec: the lock names the branch commit, and an intake after the merge
// rewrites nothing the branch's intake committed.
func TestIntakeAfterANoFastForwardMergeIsUnchanged(t *testing.T) {
	sdk, _ := firstIntake(t)
	top := filepath.Dir(sdk)
	commitTree(t, top, "first intake")
	trunk := strings.TrimSpace(git(t, top, "rev-parse", "--abbrev-ref", "HEAD"))

	git(t, top, "checkout", "-q", "-b", "feature/spec")
	if err := os.WriteFile(filepath.Join(top, "server/api/openapi.yaml"), spec("0.1.1", "x-new: 1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commitTree(t, top, "spec change")
	branch := strings.TrimSpace(git(t, top, "rev-parse", "HEAD"))
	f := run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("branch Intake = %v", err)
	}
	commitTree(t, top, "intake on the branch")

	git(t, top, "checkout", "-q", trunk)
	if err := os.WriteFile(filepath.Join(sdk, "notes.md"), []byte("trunk only\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commitTree(t, top, "trunk change")
	git(t, top, "-c", "user.email=t@example.invalid", "-c", "user.name=t", "merge", "-q", "--no-ff", "-m", "merge", "feature/spec")

	s, err := ws(sdk).Read("openapi.yaml", "openapi-3.0.yaml")
	if err != nil || s.Commit != branch {
		t.Fatalf("Read commit = %s, %v; want the branch commit %s", s.Commit, err, branch)
	}
	before := snapshot(t, sdk)
	f = run.NewFake()
	f.On(spectral, []byte("[]"), nil)
	oasdiffAnswers(f, sdk, "No changes detected\n")
	if err := Intake(f, ws(sdk), opts(sdk, ""), &bytes.Buffer{}); err != nil {
		t.Fatalf("Intake after the merge = %v", err)
	}
	unchanged(t, sdk, before)
}
