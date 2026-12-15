package workflowlint

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/testutil"
)

func fixture(name string) string {
	return filepath.Join("..", "..", "testdata", "workflowlint", name)
}

// findings runs the lint on a fixture with the given read-only files and
// returns its finding lines and error.
func findings(t *testing.T, dir, readonly string) ([]string, error) {
	t.Helper()
	var out bytes.Buffer
	err := Run([]string{"-dir", fixture(dir), "-readonly", readonly}, &out)
	text := strings.TrimRight(out.String(), "\n")
	if text == "" {
		return nil, err
	}
	return strings.Split(text, "\n"), err
}

func TestCleanWorkflowPasses(t *testing.T) {
	for _, readonly := range []string{"", "ci.yml"} {
		if lines, err := findings(t, "clean", readonly); err != nil {
			t.Fatalf("-readonly %q: Run = %v, findings %q", readonly, err, lines)
		}
	}
}

// Scenario: The docs site's deploy
// The one job of a read-only workflow that may hold contents: write is the
// call of docs.yml, whose deploy job pushes gh-pages.
func TestDocsCallMayWriteContents(t *testing.T) {
	if lines, err := findings(t, "docs-call", "ci.yml"); err != nil {
		t.Fatalf("Run = %v, findings %q", err, lines)
	}
}

// Each fixture breaks exactly one rule; the finding names the file, the job and the step.
func TestEachRuleFiresOnce(t *testing.T) {
	cases := []struct {
		fixture string
		// The read-only workflows; "" lints with the repository rules only.
		readonly string
		want     []string
	}{
		// Repository rules, for every root workflow.
		// Scenario: Action referenced by tag
		{"action-by-tag", "", []string{"ci.yml: build: checkout:", "actions/checkout@v4", "full commit SHA"}},
		{"latest-runner", "", []string{"ci.yml: build: -:", "ubuntu-latest"}},
		// Scenario: Tag pushed from a workflow
		{"tag-push", "", []string{"ci.yml: tag: push the tag:", "git push of tags", "make release"}},
		// Scenario: Tag made through the API
		// Refused in every workflow, release.yml included.
		{"tag-api", "", []string{"release.yml: release: tag the Go module through the API:", "tag through the API", "make release"}},
		{"tag-api", "release.yml", []string{"release.yml: release: tag the Go module through the API:", "tag through the API", "make release"}},
		{"tag-api-method", "", []string{"release.yml: release: move the tag through the API:", "tag through the API", "make release"}},
		// Scenario: Release that would create its tag
		{"release-no-verify", "", []string{"release.yml: release: create the release:", "--verify-tag"}},
		// The read-only rules, for ci.yml.
		{"action-by-tag", "ci.yml", []string{"ci.yml: build: checkout:", "full commit SHA"}},
		{"latest-runner", "ci.yml", []string{"ci.yml: build: -:", "ubuntu-latest"}},
		// Scenario: Publish step added
		{"npm-publish", "ci.yml", []string{"ci.yml: build: release:", "npm publish"}},
		{"git-tag", "ci.yml", []string{"ci.yml: build: tag:", "git tag"}},
		// Scenario: Release in the CI workflow
		{"gh-release", "ci.yml", []string{"ci.yml: build: release:", "gh release create", "ADR-M009"}},
		{"publish-action", "ci.yml", []string{"ci.yml: build: release:", "softprops/action-gh-release"}},
		{"write-permission", "ci.yml", []string{"ci.yml: -: -:", "contents: write"}},
		{"job-write-pr", "ci.yml", []string{"ci.yml: build: -:", "contents: write"}},
		// Scenario: Write permission on another job
		{"write-other-scope", "ci.yml", []string{"ci.yml: build: -:", "pull-requests: write"}},
		{"write-other-call", "ci.yml", []string{"ci.yml: other: -:", "contents: write"}},
		{"docs-call-packages", "ci.yml", []string{"ci.yml: docs: -:", "packages: write"}},
		{"docs-call-write-all", "ci.yml", []string{"ci.yml: docs: -:", "write-all"}},
		// Scenario: CI workflow missing
		{"clean", "gone.yml", []string{"gone.yml: -: -: missing"}},
	}
	for _, c := range cases {
		t.Run(c.fixture+"/"+c.readonly, func(t *testing.T) {
			lines, err := findings(t, c.fixture, c.readonly)
			if err == nil {
				t.Fatal("Run = nil, want a failure")
			}
			if len(lines) != 1 {
				t.Fatalf("got %d findings, want 1:\n%s", len(lines), strings.Join(lines, "\n"))
			}
			for _, w := range c.want {
				if !strings.Contains(lines[0], w) {
					t.Fatalf("finding %q does not contain %q", lines[0], w)
				}
			}
		})
	}
}

// Scenario: The release workflow
// Images, chart pushes, write permissions and the release of an existing tag
// are for release.yml; the repository rules allow them.
func TestOtherComponentsMayPublish(t *testing.T) {
	for _, dir := range []string{"repo-publishes", "release-ok", "write-permission", "npm-publish"} {
		if lines, err := findings(t, dir, ""); err != nil {
			t.Fatalf("%s: Run = %v, findings:\n%s", dir, err, strings.Join(lines, "\n"))
		}
	}
}

// Scenario: Refs read in the release workflow
// Only creating or moving a tag through the API is refused; reading refs is not.
func TestReleaseMayReadRefs(t *testing.T) {
	if lines, err := findings(t, "release-reads-refs", ""); err != nil {
		t.Fatalf("Run = %v, findings:\n%s", err, strings.Join(lines, "\n"))
	}
}

// The same release workflow, held to the read-only rules, is refused on every count.
func TestReadonlyRulesRefuseEveryPublishingStep(t *testing.T) {
	lines, err := findings(t, "repo-publishes", "release.yml")
	if err == nil {
		t.Fatal("Run = nil, want a failure")
	}
	want := []string{
		"release.yml: images: -: permissions packages: write",
		"release.yml: images: build and push: uses docker/build-push-action with push: true",
		"release.yml: images: push the data image: publishes or tags (image push)",
		"release.yml: release: -: permissions contents: write",
		"release.yml: release: release the existing tag: publishes (gh release create)",
	}
	if len(lines) != len(want) {
		t.Fatalf("got %d findings, want %d:\n%s", len(lines), len(want), strings.Join(lines, "\n"))
	}
	for i, w := range want {
		if !strings.HasPrefix(lines[i], w) {
			t.Errorf("finding %d = %q, want prefix %q", i, lines[i], w)
		}
	}
}

func TestMissingDirectoryIsAFailureNamingIt(t *testing.T) {
	err := Run([]string{"-dir", fixture("does-not-exist")}, &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "does-not-exist") {
		t.Fatalf("Run = %v, want a failure naming the directory", err)
	}
}

func TestOutputIsReproducible(t *testing.T) {
	testutil.Twice(t, func() ([]byte, error) {
		var out bytes.Buffer
		err := Run([]string{"-dir", fixture("repo-publishes"), "-readonly", "release.yml"}, &out)
		return append(out.Bytes(), []byte(err.Error())...), nil
	})
}
