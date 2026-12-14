package release

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
)

// BumpCheck fails when VERSION grew less than the changes since the latest
// release tag require (capability release-versioning; design D1, D2). It returns
// a line saying what it found.
func BumpCheck(r Repo) (string, error) {
	const sub = "bump-check"
	current, err := r.version()
	if err != nil {
		return "", cli.Fail(sub, VersionFile, err.Error())
	}
	now, err := parse(current)
	if err != nil {
		return "", cli.Fail(sub, VersionFile, err.Error())
	}
	tag, err := r.latestTag()
	if err != nil {
		return "", cli.Fail(sub, "git", err.Error())
	}
	if tag == "" {
		return fmt.Sprintf("no release tag yet; %s is the first release", now), nil
	}
	last, err := parse(tagVersion(tag))
	if err != nil {
		return "", cli.Fail(sub, "git", "latest tag: "+err.Error())
	}
	if now == last {
		return fmt.Sprintf("VERSION %s is the latest tag %s: no release in preparation", now, tag), nil
	}
	if now.less(last) {
		return "", cli.Fail(sub, VersionFile, fmt.Sprintf("%s is lower than the latest tag %s", now, tag))
	}

	need, why, err := r.required(tag, last)
	if err != nil {
		return "", cli.Fail(sub, Spec, err.Error())
	}
	var minimum semver
	switch need {
	case "major":
		minimum = semver{last[0] + 1, 0, 0}
	case "minor":
		minimum = semver{last[0], last[1] + 1, 0}
	default:
		minimum = semver{last[0], last[1], last[2] + 1}
	}
	if now.less(minimum) {
		return "", cli.Fail(sub, VersionFile, fmt.Sprintf("%s after %s: a %s bump is required (%s), to %s or later; release-please takes the bump from the commit types since the tag, so land a commit with the footer \"Release-As: %s\" (ADR-0027)", now, tag, need, why, minimum, minimum))
	}
	return fmt.Sprintf("%s after %s: a %s bump is enough (%s)", now, tag, need, why), nil
}

// required returns the bump the changes since tag need, and why.
func (r Repo) required(tag string, last semver) (string, string, error) {
	old, err := r.atTag(tag, Spec)
	if err != nil {
		return "", "", err
	}
	current, err := os.ReadFile(filepath.Join(r.Root, Spec))
	if err != nil {
		return "", "", fmt.Errorf("file is missing")
	}
	if bytes.Equal(old, current) {
		return "patch", "the contract did not change", nil
	}
	if err := r.stageBase(old); err != nil {
		return "", "", err
	}
	abs, err := filepath.Abs(r.Root)
	if err != nil {
		return "", "", err
	}
	out, err := r.R.Run(r.Engine, []string{"run", "--rm", "-v", abs + ":/repo:ro", "-w", "/repo", r.Oasdiff,
		"breaking", baseSpec, Spec, "--fail-on", "ERR"})
	if err != nil {
		report := firstLine(out)
		if last[0] >= 1 {
			return "major", "breaking change: " + report, nil
		}
		return "minor", "breaking change before 1.0: " + report, nil
	}
	return "minor", "the contract changed without a breaking change", nil
}

func firstLine(b []byte) string {
	line, _, _ := bytes.Cut(bytes.TrimSpace(b), []byte("\n"))
	if len(line) == 0 {
		return "see oasdiff breaking"
	}
	return string(line)
}

// stageBase writes the spec of the latest tag where oasdiff, with the
// repository mounted, can read it.
func (r Repo) stageBase(spec []byte) error {
	base := filepath.Join(r.Root, baseSpec)
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		return err
	}
	return os.WriteFile(base, spec, 0o644)
}
