package release

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
)

// releaseTag is the only tag shape an SDK release has, the same pattern the
// release workflow triggers on; an unprefixed vX.Y.Z is a server tag.
var releaseTag = regexp.MustCompile(`^sdk/v[0-9]+\.[0-9]+\.[0-9]+$`)

// Notes returns the release notes of tag: the body of its version's section of
// CHANGELOG.md. It refuses a tag whose commit (HEAD) is not on origin/master, a
// VERSION that is not the tag's, and a missing or empty section (capability
// release-versioning, "Release workflow"; SDK-08). Tag sdk/v0.1.1 was cut before
// release-prep ran and reports 0.1.0; this check stops that from happening again.
func Notes(r Repo, tag string) (string, error) {
	const sub = "release-notes"
	if !releaseTag.MatchString(tag) {
		return "", cli.Fail(sub, tag, "is not a release tag sdk/vX.Y.Z")
	}
	want := tagVersion(tag)
	got, err := r.version()
	if err != nil {
		return "", cli.Fail(sub, VersionFile, err.Error())
	}
	if got != want {
		return "", cli.Fail(sub, VersionFile, fmt.Sprintf("is %s, but the tag is %s; tag the commit that `make release-prep VERSION=%s` prepared, and never move a pushed tag", got, tag, want))
	}
	if _, err := r.R.Run("git", []string{"-C", r.Root, "merge-base", "--is-ancestor", "HEAD", "origin/master"}); err != nil {
		return "", cli.Fail(sub, tag, "its commit is not on master (origin/master); push master first, then the tag")
	}
	raw, err := os.ReadFile(filepath.Join(r.Root, Changelog))
	if err != nil {
		return "", cli.Fail(sub, Changelog, "file is missing")
	}
	prefix := "## " + want + " - "
	for _, s := range parseChangelog(string(raw)).sections {
		if !strings.HasPrefix(s.heading, prefix) {
			continue
		}
		if s.body == "" {
			return "", cli.Fail(sub, Changelog, fmt.Sprintf("section %q is empty", s.heading))
		}
		return s.body + "\n", nil
	}
	return "", cli.Fail(sub, Changelog, fmt.Sprintf("has no %q section; run `make release-prep VERSION=%s` before tagging", prefix, want))
}
