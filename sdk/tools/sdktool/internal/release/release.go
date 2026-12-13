// Package release holds the release tooling of ADR-0010 (add-release-tooling):
// the version bump check, the changelog's tooling lines, release preparation
// and the README compatibility table.
package release

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

const (
	// Spec is the pinned 3.1 contract the version rules compare.
	Spec = "spec/upstream/openapi.yaml"
	// Changelog is generated, never edited by hand (SPEC-005 section 4.3).
	Changelog = "CHANGELOG.md"
	// VersionFile holds the one repository version.
	VersionFile = "VERSION"
	baseSpec    = "build/release/base-openapi.yaml"
	// TagPrefix starts every SDK release tag. In the monorepo each component
	// tags its own releases, and the unprefixed v* tags are the server's
	// legacy tags, never the SDK's (MR-SDK-011).
	TagPrefix = "sdk/v"
)

// Repo is the repository the tools work on.
type Repo struct {
	Root    string
	R       run.Runner // git and the container engine
	Engine  string
	Oasdiff string // oasdiff image by digest
}

// latestTag returns the highest SDK release tag (sdk/v*) reachable from HEAD,
// or "". The pattern does not match the Go module's sdk/go/v* tags.
func (r Repo) latestTag() (string, error) {
	out, err := r.R.Run("git", []string{"-C", r.Root, "tag", "--merged", "HEAD", "--list", TagPrefix + "*", "--sort=-v:refname"})
	if err != nil {
		return "", fmt.Errorf("cannot list tags: %v", err)
	}
	for _, line := range strings.Split(string(out), "\n") {
		if line = strings.TrimSpace(line); line != "" {
			return line, nil
		}
	}
	return "", nil
}

// tagVersion returns the version a release tag names: sdk/v0.1.4 names 0.1.4.
func tagVersion(tag string) string { return strings.TrimPrefix(tag, TagPrefix) }

// atTag returns a file as the tag has it. The "./" makes git resolve rel from
// r.Root rather than from the top of the repository, which in the monorepo is
// the parent of the SDK.
func (r Repo) atTag(tag, rel string) ([]byte, error) {
	out, err := r.R.Run("git", []string{"-C", r.Root, "show", tag + ":./" + rel})
	if err != nil {
		return nil, fmt.Errorf("%s at %s: %v", rel, tag, err)
	}
	return out, nil
}

// version reads VERSION.
func (r Repo) version() (string, error) {
	b, err := os.ReadFile(filepath.Join(r.Root, VersionFile))
	if err != nil {
		return "", fmt.Errorf("%s: file is missing", VersionFile)
	}
	return strings.TrimSpace(string(b)), nil
}

// semver is a parsed x.y.z version.
type semver [3]int

func parse(v string) (semver, error) {
	var s semver
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return s, fmt.Errorf("%q is not a version x.y.z", v)
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 || strconv.Itoa(n) != p {
			return s, fmt.Errorf("%q is not a version x.y.z", v)
		}
		s[i] = n
	}
	return s, nil
}

func (s semver) less(o semver) bool {
	for i := range s {
		if s[i] != o[i] {
			return s[i] < o[i]
		}
	}
	return false
}

func (s semver) String() string { return fmt.Sprintf("%d.%d.%d", s[0], s[1], s[2]) }
