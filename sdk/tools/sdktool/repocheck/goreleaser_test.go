package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// repoFile reads a file of the monorepo by its path from the repository's top.
func repoFile(t *testing.T, rel string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root(), "..", filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// GoReleaser reads --release-notes only in its changelog step, and a disabled
// changelog skips that step: the GitHub Release would then have no description.
// A snapshot never runs the step, so no local run shows it.
func TestGoReleaserKeepsItsChangelogStep(t *testing.T) {
	var cfg struct {
		Changelog struct {
			Disable yaml.Node `yaml:"disable"`
		} `yaml:"changelog"`
	}
	if err := yaml.Unmarshal(repoFile(t, ".goreleaser.yaml"), &cfg); err != nil {
		t.Fatal(err)
	}
	if v := cfg.Changelog.Disable; v.Kind != 0 && v.Value != "false" {
		t.Errorf(".goreleaser.yaml sets changelog.disable to %q; the release notes file is read in the changelog step, so the Release would have no description", v.Value)
	}
}

// skipsChangelog matches --skip=changelog, --skip changelog and a list holding it.
var skipsChangelog = regexp.MustCompile(`--skip[= ]\S*\bchangelog\b`)

// The release command of scripts/package.sh hands GoReleaser the changelog
// section as the description, and does not skip the step that reads it.
func TestPackageScriptPassesTheReleaseNotes(t *testing.T) {
	script := string(repoFile(t, "scripts/package.sh"))
	var commands []string
	for _, line := range strings.Split(script, "\n") {
		if regexp.MustCompile(`\brelease\b.*--clean\b`).MatchString(line) {
			commands = append(commands, line)
		}
	}
	// One command for the release and one for the snapshot.
	if len(commands) != 2 {
		t.Fatalf("scripts/package.sh runs goreleaser release in %d lines, want 2: %q", len(commands), commands)
	}
	for _, line := range commands {
		if !strings.Contains(line, `--release-notes "$stage/release-notes.txt"`) {
			t.Errorf("a goreleaser command lacks --release-notes: %s", strings.TrimSpace(line))
		}
		if skipsChangelog.MatchString(line) {
			t.Errorf("a goreleaser command skips the changelog step: %s", strings.TrimSpace(line))
		}
	}
}
