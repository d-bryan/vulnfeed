package workflowlint

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/testutil"
)

func fixture(name string) string {
	return filepath.Join("..", "..", "testdata", "workflowlint", name)
}

func TestCleanWorkflowPasses(t *testing.T) {
	var out bytes.Buffer
	if err := Run([]string{"-dir", fixture("clean")}, &out); err != nil {
		t.Fatalf("Run = %v, stdout %q", err, out.String())
	}
}

// Each fixture breaks exactly one rule; the finding names the file, the job and the step.
func TestEachRuleFiresOnce(t *testing.T) {
	cases := []struct {
		fixture string
		want    []string
	}{
		// Scenario: Action referenced by tag
		{"action-by-tag", []string{"ci.yml: build: checkout:", "actions/checkout@v4", "full commit SHA"}},
		// Scenario: Publish step added
		{"npm-publish", []string{"ci.yml: build: release:", "npm publish"}},
		{"git-tag", []string{"ci.yml: build: tag:", "git tag"}},
		{"gh-release", []string{"ci.yml: build: release:", "gh release create"}},
		{"publish-action", []string{"ci.yml: build: release:", "softprops/action-gh-release"}},
		{"write-permission", []string{"ci.yml: -: -:", "contents: write"}},
		{"latest-runner", []string{"ci.yml: build: -:", "ubuntu-latest"}},
		// Scenario: Release outside a tag workflow
		{"release-no-verify", []string{"release.yml: release: create the release:", "--verify-tag"}},
		{"release-top-write", []string{"release.yml: -: -:", "contents: write"}},
		{"job-write-pr", []string{"ci.yml: build: -:", "contents: write"}},
		{"release-git-tag", []string{"release.yml: release: create the release:", "git tag"}},
	}
	for _, c := range cases {
		t.Run(c.fixture, func(t *testing.T) {
			var out bytes.Buffer
			err := Run([]string{"-dir", fixture(c.fixture)}, &out)
			if err == nil {
				t.Fatal("Run = nil, want a failure")
			}
			lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
			if len(lines) != 1 {
				t.Fatalf("got %d findings, want 1:\n%s", len(lines), out.String())
			}
			for _, w := range c.want {
				if !strings.Contains(lines[0], w) {
					t.Fatalf("finding %q does not contain %q", lines[0], w)
				}
			}
		})
	}
}

// Scenario: Release of a pushed tag
func TestReleaseWorkflowOfAPushedTagPasses(t *testing.T) {
	var out bytes.Buffer
	if err := Run([]string{"-dir", fixture("release-ok")}, &out); err != nil {
		t.Fatalf("Run = %v, stdout %q", err, out.String())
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
		err := Run([]string{"-dir", fixture("npm-publish")}, &out)
		return append(out.Bytes(), []byte(err.Error())...), nil
	})
}
