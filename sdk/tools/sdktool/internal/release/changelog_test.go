package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

// The tests in this file cover capability changelog: the SDK's lines for its
// release pull request (ADR-0027).

const envOld = `GO_VERSION=1.27.4
OPENAPI_GENERATOR_IMAGE=docker.io/openapitools/openapi-generator-cli:v7.25.0
OPENAPI_GENERATOR_DIGEST=sha256:7e9378b58c055ad0efb6d93e364ddbf1584c2eb91bdfe1ac3f1b08362a76002e
`

const lockOld = `server: {repo: d-bryan/vulnfeed, source: workspace, tag: v0.1.0, commit: "efc6"}
images:
  serve: {name: ghcr.io/d-bryan/vulnfeed, digest: "sha256:dd9f0c305c1ee38096edd6d47c875cb7dd5d65f515b76d652f4a295d4295cd24"}
  ingest: {name: ghcr.io/d-bryan/vulnfeed-ingest, digest: "sha256:3d6d0292d06119492b2a40ba5ae8b5829d36cf2a9de8d6a153a7cbe0fd6b58d9"}
`

const specOld = "openapi: 3.1.0\ninfo: {title: vulnfeed, version: 0.1.0}\n"

// releaseChangelog is a CHANGELOG.md as release-please writes it; Changes must
// leave it alone.
const releaseChangelog = "# Changelog\n\n## [0.1.0](https://example.invalid/compare) (2026-12-01)\n\n### Features\n\n* a feature\n"

// toolRepo has the current files; at tag (when set) the fake gives the old ones:
// envOld, lockOld and specOld. The current spec is specOld unless a test
// writes another.
func toolRepo(t *testing.T, env, lockText, version, tag string) Repo {
	t.Helper()
	root := t.TempDir()
	write(t, root, "VERSION", version+"\n")
	write(t, root, "tools/versions.env", env)
	write(t, root, "spec/spec.lock", lockText)
	write(t, root, Spec, specOld)
	write(t, root, "CHANGELOG.md", releaseChangelog)
	f := run.NewFake()
	tags := ""
	if tag != "" {
		tags = tag + "\n"
		f.On("git -C "+root+" show "+tag+":./tools/versions.env", []byte(envOld), nil)
		f.On("git -C "+root+" show "+tag+":./spec/spec.lock", []byte(lockOld), nil)
		f.On("git -C "+root+" show "+tag+":./"+Spec, []byte(specOld), nil)
		// No requirement files at the tag unless a test says otherwise.
		f.On("git -C "+root+" ls-tree --name-only "+tag+" docs/requirements/", nil, nil)
	}
	f.On("git -C "+root+" tag --merged HEAD --list sdk/v* --sort=-v:refname", []byte(tags), nil)
	return Repo{Root: root, R: f, Engine: "podman", Oasdiff: oasdiff}
}

// changes runs Changes and checks that it wrote nothing: CHANGELOG.md and
// VERSION belong to release-please.
func changes(t *testing.T, r Repo) string {
	t.Helper()
	got, err := Changes(r)
	if err != nil {
		t.Fatal(err)
	}
	for rel, want := range map[string]string{"CHANGELOG.md": releaseChangelog} {
		if b, _ := os.ReadFile(filepath.Join(r.Root, rel)); string(b) != want {
			t.Fatalf("Changes changed %s:\n%s", rel, b)
		}
	}
	if !strings.HasSuffix(got, "\n"+integrationReminder+"\n") {
		t.Fatalf("notes do not end with the integration reminder:\n%s", got)
	}
	return got
}

// Scenario: Generator upgrade
func TestGeneratorUpgradeIsListed(t *testing.T) {
	env := strings.Replace(envOld, "v7.25.0", "v7.26.0", 1)
	got := changes(t, toolRepo(t, env, lockOld, "0.1.1", "sdk/v0.1.0"))
	want := "SDK changes since `sdk/v0.1.0` that the commit messages do not show (ADR-0027).\n\n" +
		"### Tooling\n\n- openapi-generator 7.25.0 to 7.26.0\n\n" + integrationReminder + "\n"
	if got != want {
		t.Fatalf("Changes =\n%s\nwant\n%s", got, want)
	}
}

// Scenario: No change since the latest release
func TestNoChangeSaysSo(t *testing.T) {
	got := changes(t, toolRepo(t, envOld, lockOld, "0.1.1", "sdk/v0.1.0"))
	want := "No API, requirement or tooling change since `sdk/v0.1.0`.\n\n" + integrationReminder + "\n"
	if got != want {
		t.Fatalf("Changes =\n%s\nwant\n%s", got, want)
	}
}

// A tool pinned by image and digest keys is one tool: removing it is one line.
func TestRemovedImageToolIsListedOnce(t *testing.T) {
	got := changes(t, toolRepo(t, "GO_VERSION=1.27.4\n", lockOld, "0.1.1", "sdk/v0.1.0"))
	if !strings.Contains(got, "### Tooling\n\n- openapi-generator removed\n\n") || strings.Count(got, "removed") != 1 {
		t.Fatalf("Changes =\n%s", got)
	}
}

func TestNoTagHasNothingToCompare(t *testing.T) {
	got := changes(t, toolRepo(t, envOld, lockOld, "0.1.0", ""))
	if !strings.HasPrefix(got, "No `sdk/v*` release tag yet") {
		t.Fatalf("Changes =\n%s", got)
	}
}

func TestDigestChangesAreListed(t *testing.T) {
	env := strings.Replace(envOld, "7e9378b58c055ad0efb6d93e364ddbf1584c2eb91bdfe1ac3f1b08362a76002e", "1111111111112222222222223333333333334444444444445555555555556666", 1)
	lockNew := strings.Replace(lockOld, "dd9f0c305c1ee38096edd6d47c875cb7dd5d65f515b76d652f4a295d4295cd24", "abcdefabcdef0000000000000000000000000000000000000000000000000000", 1)
	got := changes(t, toolRepo(t, env, lockNew, "0.1.1", "sdk/v0.1.0"))
	want := "### Tooling\n\n" +
		"- openapi-generator image digest 7e9378b58c05 to 111111111111\n" +
		"- vulnfeed serve image digest dd9f0c305c1e to abcdefabcdef\n\n"
	if !strings.Contains(got, want) {
		t.Fatalf("Changes =\n%s\nwant it to hold\n%s", got, want)
	}
}

// Scenario: API change since the latest release. oasdiff's title goes, and
// its section headings ("## Info") nest under "### API changes", whose
// heading names the server versions of both locks.
func TestAPIChangesComeFirstAndNest(t *testing.T) {
	env := strings.Replace(envOld, "v7.25.0", "v7.26.0", 1)
	lockNew := strings.Replace(lockOld, "tag: v0.1.0", "tag: v0.2.0+abc1234", 1)
	r := toolRepo(t, env, lockNew, "0.2.0", "sdk/v0.1.0")
	write(t, r.Root, Spec, "openapi: 3.1.0\ninfo: {title: vulnfeed, version: 0.2.0}\n")
	r.R.(*run.Fake).On("podman run --rm -v "+r.Root+":/repo:ro -w /repo "+oasdiff+" changelog "+baseSpec+" "+Spec+" --format markdown",
		[]byte("# API Changelog 0.1.0 vs. 0.2.0\n\n## Info\n-  the API version changed from `0.1.0` to `0.2.0`\n\n\n\n"), nil)
	got := changes(t, r)
	want := "SDK changes since `sdk/v0.1.0` that the commit messages do not show (ADR-0027).\n\n" +
		"### API changes (server v0.2.0+abc1234, from v0.1.0)\n\n#### Info\n-  the API version changed from `0.1.0` to `0.2.0`\n\n" +
		"### Tooling\n\n- openapi-generator 7.25.0 to 7.26.0\n\n" + integrationReminder + "\n"
	if got != want {
		t.Fatalf("Changes =\n%s\nwant\n%s", got, want)
	}
	if b, _ := os.ReadFile(filepath.Join(r.Root, baseSpec)); string(b) != specOld {
		t.Fatalf("oasdiff base = %q, want the spec at the tag", b)
	}
}

// An unchanged spec runs no container: the fake refuses any command it was not given.
func TestUnchangedSpecRunsNoOasdiff(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "0.1.1", "sdk/v0.1.0")
	changes(t, r)
	for _, c := range r.R.(*run.Fake).Calls() {
		if strings.HasPrefix(c, "podman ") {
			t.Fatalf("ran %q for an unchanged spec", c)
		}
	}
}
