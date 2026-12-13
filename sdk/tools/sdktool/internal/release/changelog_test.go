package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

const envOld = `GO_VERSION=1.27.4
OPENAPI_GENERATOR_IMAGE=docker.io/openapitools/openapi-generator-cli:v7.25.0
OPENAPI_GENERATOR_DIGEST=sha256:7e9378b58c055ad0efb6d93e364ddbf1584c2eb91bdfe1ac3f1b08362a76002e
`

const lockOld = `server: {repo: d-bryan/vulnfeed, source: workspace, tag: v0.1.0, commit: "efc6"}
images:
  serve: {name: ghcr.io/d-bryan/vulnfeed, digest: "sha256:dd9f0c305c1ee38096edd6d47c875cb7dd5d65f515b76d652f4a295d4295cd24"}
  ingest: {name: ghcr.io/d-bryan/vulnfeed-ingest, digest: "sha256:3d6d0292d06119492b2a40ba5ae8b5829d36cf2a9de8d6a153a7cbe0fd6b58d9"}
`

// toolRepo has the current files; at tag (when set) the fake gives the old ones.
func toolRepo(t *testing.T, env, lockText, changelog, version, tag string) Repo {
	t.Helper()
	root := t.TempDir()
	write(t, root, "VERSION", version+"\n")
	write(t, root, "tools/versions.env", env)
	write(t, root, "spec/spec.lock", lockText)
	if changelog != "" {
		write(t, root, Changelog, changelog)
	}
	f := run.NewFake()
	tags := ""
	if tag != "" {
		tags = tag + "\n"
		f.On("git -C "+root+" show "+tag+":./tools/versions.env", []byte(envOld), nil)
		f.On("git -C "+root+" show "+tag+":./spec/spec.lock", []byte(lockOld), nil)
		// No requirement files at the tag unless a test says otherwise.
		f.On("git -C "+root+" ls-tree --name-only "+tag+" docs/requirements/", nil, nil)
	}
	f.On("git -C "+root+" tag --merged HEAD --list sdk/v* --sort=-v:refname", []byte(tags), nil)
	return Repo{Root: root, R: f}
}

func read(t *testing.T, root string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root, Changelog))
	if err != nil {
		return ""
	}
	return string(b)
}

// Scenario: Generator upgrade
func TestGeneratorUpgradeIsListed(t *testing.T) {
	env := strings.Replace(envOld, "v7.25.0", "v7.26.0", 1)
	r := toolRepo(t, env, lockOld, "# Changelog\n\n## Unreleased\n\n### API changes (server v0.2.0, from v0.1.0)\n\n- added a field\n\n## 0.1.0 - 2026-12-01\n", "0.1.0", "sdk/v0.1.0")
	if err := ChangelogTooling(r); err != nil {
		t.Fatal(err)
	}
	got := read(t, r.Root)
	want := "# Changelog\n\n## Unreleased\n\n### API changes (server v0.2.0, from v0.1.0)\n\n- added a field\n\n### Tooling\n\n- openapi-generator 7.25.0 to 7.26.0\n\n## 0.1.0 - 2026-12-01\n"
	if got != want {
		t.Fatalf("CHANGELOG.md =\n%s\nwant\n%s", got, want)
	}
	// A second run changes nothing.
	if err := ChangelogTooling(r); err != nil || read(t, r.Root) != want {
		t.Fatalf("second run changed the file:\n%s", read(t, r.Root))
	}
}

// Scenario: No tooling change
func TestNoToolingChangeWritesNoSection(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "# Changelog\n\n## Unreleased\n\n### Tooling\n\n- Go 1.27.3 to 1.27.4\n\n## 0.1.0 - 2026-12-01\n", "0.1.0", "sdk/v0.1.0")
	if err := ChangelogTooling(r); err != nil {
		t.Fatal(err)
	}
	if got := read(t, r.Root); strings.Contains(got, "### Tooling") || strings.Contains(got, "## Unreleased") {
		t.Fatalf("CHANGELOG.md =\n%s", got)
	}
}

// A tool pinned by image and digest keys is one tool: removing it is one line.
func TestRemovedImageToolIsListedOnce(t *testing.T) {
	env := "GO_VERSION=1.27.4\n"
	r := toolRepo(t, env, lockOld, "# Changelog\n\n## 0.1.0 - 2026-12-01\n", "0.1.0", "sdk/v0.1.0")
	if err := ChangelogTooling(r); err != nil {
		t.Fatal(err)
	}
	want := "# Changelog\n\n## Unreleased\n\n### Tooling\n\n- openapi-generator removed\n\n## 0.1.0 - 2026-12-01\n"
	if got := read(t, r.Root); got != want {
		t.Fatalf("CHANGELOG.md =\n%s\nwant\n%s", got, want)
	}
}

func TestNoTagAndNoFileWritesNothing(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "", "0.1.0", "")
	if err := ChangelogTooling(r); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(r.Root, Changelog)); err == nil {
		t.Fatal("CHANGELOG.md was written")
	}
}

func TestDigestChangesAreListedAndUnreleasedIsCreated(t *testing.T) {
	env := strings.Replace(envOld, "7e9378b58c055ad0efb6d93e364ddbf1584c2eb91bdfe1ac3f1b08362a76002e", "1111111111112222222222223333333333334444444444445555555555556666", 1)
	lockNew := strings.Replace(lockOld, "dd9f0c305c1ee38096edd6d47c875cb7dd5d65f515b76d652f4a295d4295cd24", "abcdefabcdef0000000000000000000000000000000000000000000000000000", 1)
	r := toolRepo(t, env, lockNew, "# Changelog\n\n## 0.1.0 - 2026-12-01\n", "0.1.0", "sdk/v0.1.0")
	if err := ChangelogTooling(r); err != nil {
		t.Fatal(err)
	}
	want := "# Changelog\n\n## Unreleased\n\n### Tooling\n\n" +
		"- openapi-generator image digest 7e9378b58c05 to 111111111111\n" +
		"- vulnfeed serve image digest dd9f0c305c1e to abcdefabcdef\n\n" +
		"## 0.1.0 - 2026-12-01\n"
	if got := read(t, r.Root); got != want {
		t.Fatalf("CHANGELOG.md =\n%s\nwant\n%s", got, want)
	}
}

// Scenario: Release prepared but not tagged
// A prepared release that is not tagged yet keeps its tooling lines.
func TestPreparedReleaseIsTheTarget(t *testing.T) {
	env := strings.Replace(envOld, "v7.25.0", "v7.26.0", 1)
	text := "# Changelog\n\n## 0.2.0 - 2026-12-10\n\n### Tooling\n\n- openapi-generator 7.25.0 to 7.26.0\n\n## 0.1.0 - 2026-12-01\n"
	r := toolRepo(t, env, lockOld, text, "0.2.0", "sdk/v0.1.0")
	if err := ChangelogTooling(r); err != nil {
		t.Fatal(err)
	}
	if got := read(t, r.Root); got != text {
		t.Fatalf("CHANGELOG.md =\n%s\nwant unchanged", got)
	}
}
