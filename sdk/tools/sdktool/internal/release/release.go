// Package release holds the release tooling of ADR-0010 (add-release-tooling):
// the version bump check and the README compatibility table.
package release

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

const (
	// Spec is the pinned 3.1 contract the version rules compare.
	Spec = "spec/upstream/openapi.yaml"
	// VersionFile holds the SDK's version, which the root VERSION file derives.
	VersionFile = "VERSION"
	baseSpec    = "build/release/base-openapi.yaml"
)

// firstSharedVersion is the first version of the monorepo's one version line
// (ADR-0028). The unprefixed v* tags below it are the server's old releases.
var firstSharedVersion = semver{0, 4, 0}

// Repo is the repository the tools work on.
type Repo struct {
	Root    string
	R       run.Runner // git and the container engine
	Engine  string
	Oasdiff string // oasdiff image by digest
}

// latestTag returns the highest release tag reachable from HEAD, or "": a
// vX.Y.Z tag from 0.4.0 on, or an sdk/vX.Y.Z tag of the time before one
// version, which counts until the first v* tag exists. The patterns do not
// match the Go module's sdk/go/v* tags.
func (r Repo) latestTag() (string, error) {
	out, err := r.R.Run("git", []string{"-C", r.Root, "tag", "--merged", "HEAD", "--list", "sdk/v*", "v*"})
	if err != nil {
		return "", fmt.Errorf("cannot list tags: %v", err)
	}
	best, bestVersion := "", semver{}
	for _, tag := range strings.Fields(string(out)) {
		if v, ok := releaseTag(tag); ok && (best == "" || bestVersion.less(v)) {
			best, bestVersion = tag, v
		}
	}
	return best, nil
}

// releaseTag parses vX.Y.Z and sdk/vX.Y.Z; an unprefixed tag below 0.4.0 is
// not a release of this repository.
func releaseTag(tag string) (semver, bool) {
	rest, legacy := strings.CutPrefix(tag, "sdk/")
	if !strings.HasPrefix(rest, "v") {
		return semver{}, false
	}
	v, err := parse(rest)
	if err != nil || (!legacy && v.less(firstSharedVersion)) {
		return semver{}, false
	}
	return v, true
}

// tagVersion returns the version a release tag names: v0.4.0 and sdk/v0.4.0 name 0.4.0.
func tagVersion(tag string) string {
	return strings.TrimPrefix(strings.TrimPrefix(tag, "sdk/"), "v")
}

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
