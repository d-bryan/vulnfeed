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
	"path"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/images"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/source"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/subset"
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

// pinned maps each server API file to where it is kept in this repository. The
// server's API directory is a parameter (Options.ServerAPI): "api" at the top
// of a server release, "../server/api" in the monorepo workspace.
var pinned = []struct{ server, local string }{
	{"openapi.yaml", "spec/upstream/openapi.yaml"},
	{"openapi-3.0.yaml", "spec/upstream/openapi-3.0.yaml"},
}

// ReleaseAPI is the server's API directory in a release or local tag of the
// server's own repository, before the monorepo.
const ReleaseAPI = "api"

// Options configure one pin.
type Options struct {
	Root            string // repository root
	Tag             string // server tag, for example v0.1.0 (release and local pins)
	ServerAPI       string // the server's API directory; ReleaseAPI when empty
	Engine          string // podman or docker
	SpectralVersion string
	Oasdiff         string // oasdiff image reference, pinned by digest
	ServeImage      string // local pins only
	IngestImage     string // local pins only
	Today           string // pinned_at, YYYY-MM-DD
}

// input is what one pin read, before any check.
type input struct {
	server  lock.Server
	content map[string][]byte // by local path
	version string            // the spec's info.version
	date    string            // pinned_at
}

// Run pins o.Tag from src. r runs Spectral, the container engine and oasdiff.
func Run(r run.Runner, src source.Source, o Options, stdout io.Writer) error {
	dir := o.ServerAPI
	if dir == "" {
		dir = ReleaseAPI
	}
	commit, err := src.Commit(o.Tag)
	if err != nil {
		return err
	}
	in := input{
		server:  lock.Server{Repo: repoName, Source: src.Kind(), Tag: o.Tag, Commit: lock.Quoted(commit)},
		content: map[string][]byte{},
		date:    o.Today,
	}
	for _, f := range pinned {
		b, err := src.File(o.Tag, path.Join(dir, f.server))
		if err != nil {
			return err
		}
		in.content[f.local] = b
	}
	if in.version, err = infoVersion(in.content["spec/upstream/openapi.yaml"]); err != nil {
		return err
	}
	if in.version != strings.TrimPrefix(o.Tag, "v") {
		return cli.Fail(sub, path.Join(dir, "openapi.yaml"), fmt.Sprintf("info.version is %s, but the tag is %s", in.version, o.Tag))
	}
	return accept(r, o, in, stdout)
}

// Intake takes the server's spec from the workspace: the server beside the SDK
// in the same checkout (MR-SDK-020). It runs every check a release pin runs,
// except the info.version check: a workspace has no tag to compare with.
// pinned_at is the spec commit's date, so an intake of an unchanged spec
// rewrites the lock byte for byte.
func Intake(r run.Runner, ws source.Workspace, o Options, stdout io.Writer) error {
	names := make([]string, len(pinned))
	for i, f := range pinned {
		names[i] = f.server
	}
	snap, err := ws.Read(names...)
	if err != nil {
		return err
	}
	in := input{
		server: lock.Server{Repo: repoName, Source: Workspace, Tag: snap.Label(), Version: lock.Quoted(snap.Version),
			Commit: lock.Quoted(snap.Commit), Dirty: snap.Dirty},
		content: map[string][]byte{},
		date:    snap.Date,
	}
	for _, f := range pinned {
		in.content[f.local] = snap.Files[f.server]
	}
	if in.version, err = infoVersion(in.content["spec/upstream/openapi.yaml"]); err != nil {
		return err
	}
	return accept(r, o, in, stdout)
}

// Workspace is the lock's source for an intake from the workspace.
const Workspace = lock.Workspace

// accept checks what a pin read and, when every check passes, writes it.
func accept(r run.Runner, o Options, in input, stdout io.Writer) error {
	stage := filepath.Join(o.Root, staging)
	if err := os.RemoveAll(stage); err != nil {
		return cli.Fail(sub, staging, err.Error())
	}
	defer func() { _ = os.RemoveAll(stage) }()

	for rel, b := range in.content {
		if err := writeFile(filepath.Join(stage, rel), b); err != nil {
			return cli.Fail(sub, filepath.Join(staging, rel), err.Error())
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
		return cli.Fail(sub, "openapi.yaml", fmt.Sprintf("breaks %d subset rule(s); nothing was changed", len(res.Errors)))
	}

	old, oldErr := lock.Read(filepath.Join(o.Root, lock.Path))
	l := lock.Lock{
		Server:    in.server,
		OpenAPI:   lockFile("spec/upstream/openapi.yaml", in.content, in.version),
		OpenAPI30: lockFile("spec/upstream/openapi-3.0.yaml", in.content, ""),
		PinnedAt:  lock.Quoted(in.date),
	}
	switch in.server.Source {
	case Workspace:
		// The published images of the server version; kept from the previous
		// lock while that version holds, so an intake needs the registry only
		// when the server version moves.
		version := string(in.server.Version)
		if oldErr == nil && imagesVersion(old) == version && hasDigests(old.Images) {
			l.Images = old.Images
			break
		}
		if l.Images, err = releaseImages(r, o.Engine, strings.TrimPrefix(version, "v")); err != nil {
			return err
		}
	case "release":
		if l.Images, err = releaseImages(r, o.Engine, in.version); err != nil {
			return err
		}
	default:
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
		if oldErr == nil {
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
		// A workspace intake runs on every spec change and in CI; an unchanged
		// spec adds no changelog block, so a repeated intake changes nothing.
		if in.server.Source != Workspace || !noChanges(md) {
			updated, err := withChangelog(filepath.Join(o.Root, changelog), in.server.Tag, previous, md)
			if err != nil {
				return cli.Fail(sub, changelog, err.Error())
			}
			if err := writeFile(filepath.Join(stage, changelog), updated); err != nil {
				return cli.Fail(sub, changelog, err.Error())
			}
		}
	}
	if err := writeFile(filepath.Join(stage, lock.Path), lock.Marshal(l)); err != nil {
		return cli.Fail(sub, lock.Path, err.Error())
	}

	return commitStage(o.Root, breakingReport)
}

// releaseImages records the index digests of the server's published images of version.
func releaseImages(r run.Runner, engine, version string) (*lock.Images, error) {
	serve, ingest, err := images.Release(r, engine, version)
	if err != nil {
		return nil, err
	}
	return &lock.Images{
		Serve:  &lock.Image{Name: serve.Name, Digest: lock.Quoted(serve.Digest)},
		Ingest: &lock.Image{Name: ingest.Name, Digest: lock.Quoted(ingest.Digest)},
	}, nil
}

// imagesVersion is the server version a lock's images were recorded for.
func imagesVersion(l lock.Lock) string {
	switch l.Server.Source {
	case Workspace:
		return string(l.Server.Version)
	case "release":
		return l.Server.Tag
	}
	return ""
}

func hasDigests(i *lock.Images) bool {
	return i != nil && i.Serve != nil && i.Serve.Digest != "" && i.Ingest != nil && i.Ingest.Digest != ""
}

// noChanges reports an oasdiff changelog that lists no change.
func noChanges(md []byte) bool {
	for _, line := range strings.Split(string(md), "\n") {
		line = strings.TrimSpace(line)
		if line != "" && !strings.HasPrefix(line, "# ") && line != "No changes detected" {
			return false
		}
	}
	return true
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
