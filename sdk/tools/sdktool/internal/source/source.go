// Package source reads the server's spec files: from the workspace, the server
// beside the SDK in the monorepo (MR-SDK-020), or, to rebuild an SDK from an old
// server release, from a GitHub release at a tag (add-spec-pinning design D2,
// ADR-0025). The local checkout source of ADR-0014 is removed (MR-SDK-022).
package source

import (
	"fmt"
	"strings"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

const sub = "pin"

// Source reads files as committed at a tag.
type Source interface {
	// Kind is the source recorded in spec/spec.lock: "release".
	Kind() string
	// Commit returns the full commit SHA the tag points to.
	Commit(tag string) (string, error)
	// File returns a file's content at the tagged commit.
	File(tag, path string) ([]byte, error)
}

type release struct {
	r    run.Runner
	repo string
}

// Release reads from the GitHub release of repo through gh.
func Release(r run.Runner, repo string) Source { return release{r: r, repo: repo} }

func (s release) Kind() string { return "release" }

func (s release) Commit(tag string) (string, error) {
	if _, err := s.r.Run("gh", []string{"release", "view", tag, "-R", s.repo, "--json", "tagName"}); err != nil {
		if _, tagErr := s.r.Run("gh", []string{"api", "repos/" + s.repo + "/git/ref/tags/" + tag}); tagErr == nil {
			return "", cli.Fail(sub, s.repo, fmt.Sprintf("tag %s has no release", tag))
		}
		return "", cli.Fail(sub, s.repo, fmt.Sprintf("no release %s", tag))
	}
	out, err := s.r.Run("gh", []string{"api", "repos/" + s.repo + "/commits/" + tag, "--jq", ".sha"})
	if err != nil {
		return "", cli.Fail(sub, s.repo, fmt.Sprintf("cannot read the commit of %s: %v", tag, err))
	}
	return strings.TrimSpace(string(out)), nil
}

func (s release) File(tag, path string) ([]byte, error) {
	out, err := s.r.Run("gh", []string{"api", "-H", "Accept: application/vnd.github.raw",
		"repos/" + s.repo + "/contents/" + path + "?ref=" + tag})
	if err != nil {
		return nil, cli.Fail(sub, path, fmt.Sprintf("missing at %s in %s", tag, s.repo))
	}
	return out, nil
}
