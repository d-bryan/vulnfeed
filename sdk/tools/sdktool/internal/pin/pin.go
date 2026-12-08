// Package pin implements `sdktool pin`: pin one server tag as the input of every
// generated output (capability spec-pinning; add-spec-pinning design D1, D5, D7).
//
// Everything is staged under build/pin/ first; committed files change only
// after every check passed, and spec/spec.lock is written last.
package pin

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/images"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/source"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/subset"
)

const (
	sub       = "pin"
	repoName  = "d-bryan/vulnfeed"
	staging   = "build/pin"
	breaking  = "build/breaking.txt"
	changelog = "CHANGELOG.md"
	// roles held the server's PostgreSQL role files until vulnfeed v0.1.1,
	// which has none (ADR-0022); an accepted pin removes what an earlier one left.
	roles = "spec/upstream/roles"
)

// pinned maps each server file to where it is kept in this repository.
var pinned = []struct{ server, local string }{
	{"api/openapi.yaml", "spec/upstream/openapi.yaml"},
	{"api/openapi-3.0.yaml", "spec/upstream/openapi-3.0.yaml"},
}

// Options configure one pin.
type Options struct {
	Root            string // repository root
	Tag             string // server tag, for example v0.1.0
	Engine          string // podman or docker
	SpectralVersion string
	Oasdiff         string // oasdiff image reference, pinned by digest
	ServeImage      string // local pins only
	IngestImage     string // local pins only
	Today           string // pinned_at, YYYY-MM-DD
}

// Run pins o.Tag from src. r runs Spectral, the container engine and oasdiff.
func Run(r run.Runner, src source.Source, o Options, stdout io.Writer) (err error) {
	stage := filepath.Join(o.Root, staging)
	if err := os.RemoveAll(stage); err != nil {
		return cli.Fail(sub, staging, err.Error())
	}
	defer func() { _ = os.RemoveAll(stage) }()

	commit, err := src.Commit(o.Tag)
	if err != nil {
		return err
	}
	content := map[string][]byte{}
	for _, f := range pinned {
		b, err := src.File(o.Tag, f.server)
		if err != nil {
			return err
		}
		content[f.local] = b
	}

	version, err := infoVersion(content["spec/upstream/openapi.yaml"])
	if err != nil {
		return err
	}
	if version != strings.TrimPrefix(o.Tag, "v") {
		return cli.Fail(sub, "api/openapi.yaml", fmt.Sprintf("info.version is %s, but the tag is %s", version, o.Tag))
	}

	for path, b := range content {
		if err := writeFile(filepath.Join(stage, path), b); err != nil {
			return cli.Fail(sub, filepath.Join(staging, path), err.Error())
		}
	}

	res, err := subset.Check(r, o.SpectralVersion, filepath.ToSlash(filepath.Join(staging, "spec/upstream/openapi.yaml")))
	if err != nil {
		return cli.Fail(sub, subset.Ruleset, err.Error())
	}
	report := append(append([]string(nil), res.Warnings...), res.Errors...)
	if len(report) > 0 {
		if _, err := io.WriteString(stdout, strings.Join(report, "\n")+"\n"); err != nil {
			return cli.Fail(sub, "stdout", err.Error())
		}
	}
	if len(res.Errors) > 0 {
		return cli.Fail(sub, "api/openapi.yaml", fmt.Sprintf("breaks %d subset rule(s); nothing was changed", len(res.Errors)))
	}

	l := lock.Lock{
		Server:    lock.Server{Repo: repoName, Source: src.Kind(), Tag: o.Tag, Commit: lock.Quoted(commit)},
		OpenAPI:   lockFile("spec/upstream/openapi.yaml", content, version),
		OpenAPI30: lockFile("spec/upstream/openapi-3.0.yaml", content, ""),
		PinnedAt:  lock.Quoted(o.Today),
	}
	if src.Kind() == "release" {
		serve, ingest, err := images.Release(r, o.Engine, version)
		if err != nil {
			return err
		}
		l.Images = &lock.Images{
			Serve:  &lock.Image{Name: serve.Name, Digest: lock.Quoted(serve.Digest)},
			Ingest: &lock.Image{Name: ingest.Name, Digest: lock.Quoted(ingest.Digest)},
		}
	} else {
		serve, ingest, missing := images.Local(r, o.Engine, o.ServeImage, o.IngestImage)
		for _, name := range missing {
			if _, err := fmt.Fprintf(stdout, "local image %s not found; the lock records no entry for it\n", name); err != nil {
				return cli.Fail(sub, "stdout", err.Error())
			}
		}
		if serve != nil || ingest != nil {
			l.Images = &lock.Images{}
			if serve != nil {
				l.Images.Serve = &lock.Image{Name: serve.Name, ID: lock.Quoted(serve.ID)}
			}
			if ingest != nil {
				l.Images.Ingest = &lock.Image{Name: ingest.Name, ID: lock.Quoted(ingest.ID)}
			}
		}
	}

	var breakingReport []byte
	if _, err := os.Stat(filepath.Join(o.Root, "spec/upstream/openapi.yaml")); err == nil {
		previous := "unknown"
		if old, err := lock.Read(filepath.Join(o.Root, lock.Path)); err == nil {
			previous = old.Server.Tag
		}
		breakingReport, err = oasdiffRun(r, o, "breaking")
		if err != nil {
			return err
		}
		md, err := oasdiffRun(r, o, "changelog", "--format", "markdown")
		if err != nil {
			return err
		}
		updated, err := withChangelog(filepath.Join(o.Root, changelog), o.Tag, previous, md)
		if err != nil {
			return cli.Fail(sub, changelog, err.Error())
		}
		if err := writeFile(filepath.Join(stage, changelog), updated); err != nil {
			return cli.Fail(sub, changelog, err.Error())
		}
	}
	if err := writeFile(filepath.Join(stage, lock.Path), lock.Marshal(l)); err != nil {
		return cli.Fail(sub, lock.Path, err.Error())
	}

	return commitStage(o.Root, breakingReport)
}

func lockFile(path string, content map[string][]byte, version string) lock.File {
	return lock.File{Path: path, SHA256: lock.Quoted(lock.SHA256(content[path])), InfoVersion: lock.Quoted(version)}
}

func infoVersion(spec []byte) (string, error) {
	var doc struct {
		Info struct {
			Version string `yaml:"version"`
		} `yaml:"info"`
	}
	if err := yaml.Unmarshal(spec, &doc); err != nil {
		return "", cli.Fail(sub, "api/openapi.yaml", "not valid YAML: "+err.Error())
	}
	if doc.Info.Version == "" {
		return "", cli.Fail(sub, "api/openapi.yaml", "has no info.version")
	}
	return doc.Info.Version, nil
}

// oasdiffRun compares the pinned 3.1 spec with the staged one.
func oasdiffRun(r run.Runner, o Options, command string, extra ...string) ([]byte, error) {
	// A bind mount needs an absolute host path; make pin passes Root ".".
	root, err := filepath.Abs(o.Root)
	if err != nil {
		return nil, cli.Fail(sub, o.Root, err.Error())
	}
	args := []string{"run", "--rm", "-v", root + ":/repo:ro", "-w", "/repo", o.Oasdiff, command,
		"spec/upstream/openapi.yaml", filepath.ToSlash(filepath.Join(staging, "spec/upstream/openapi.yaml"))}
	out, err := r.Run(o.Engine, append(args, extra...))
	if err != nil {
		return nil, cli.Fail(sub, "spec/upstream/openapi.yaml", "oasdiff "+command+" failed: "+err.Error())
	}
	return out, nil
}

// withChangelog adds an API changes block under "## Unreleased".
func withChangelog(path, tag, previous string, md []byte) ([]byte, error) {
	text := "# Changelog\n\n## Unreleased\n"
	if b, err := os.ReadFile(path); err == nil {
		text = string(b)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	// oasdiff opens with its own "# API Changelog" title; the block has its own
	// heading. Its section headings ("## Info") move down two levels to nest
	// under "### API changes": a "## " line would read as a release heading.
	var body []string
	for _, line := range strings.Split(string(md), "\n") {
		switch {
		case strings.HasPrefix(line, "# "):
			continue
		case strings.HasPrefix(line, "#"):
			line = "##" + line
		}
		body = append(body, line)
	}
	changes := strings.Trim(strings.Join(body, "\n"), "\n")
	block := fmt.Sprintf("\n### API changes (server %s, from %s)\n\n%s\n", tag, previous, changes)
	const heading = "## Unreleased\n"
	i := strings.Index(text, heading)
	if i < 0 {
		title, rest, _ := strings.Cut(text, "\n")
		return []byte(title + "\n\n" + heading + block + rest), nil
	}
	at := i + len(heading)
	return []byte(text[:at] + block + text[at:]), nil
}

// commitStage moves the staged files into place, spec/spec.lock last.
func commitStage(root string, breakingReport []byte) error {
	stage := filepath.Join(root, staging)
	moves := []string{}
	for _, f := range pinned {
		moves = append(moves, f.local)
	}
	if _, err := os.Stat(filepath.Join(stage, changelog)); err == nil {
		moves = append(moves, changelog)
	}
	if err := os.RemoveAll(filepath.Join(root, roles)); err != nil {
		return cli.Fail(sub, roles, err.Error())
	}
	moves = append(moves, lock.Path)
	for _, rel := range moves {
		dst := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return cli.Fail(sub, rel, err.Error())
		}
		if err := os.Rename(filepath.Join(stage, rel), dst); err != nil {
			return cli.Fail(sub, rel, err.Error())
		}
	}
	if breakingReport != nil {
		if err := writeFile(filepath.Join(root, breaking), breakingReport); err != nil {
			return cli.Fail(sub, breaking, err.Error())
		}
	}
	return nil
}

func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}
