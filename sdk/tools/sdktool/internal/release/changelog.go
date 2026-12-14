package release

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
)

const (
	versionsEnv     = "tools/versions.env"
	apiChangesSub   = "### API changes"
	tooling         = "### Tooling"
	requirementsSub = "### Requirements"
	requirementsDir = "docs/requirements"
	// integrationReminder ends every set of release notes: integration tests
	// run locally only (ADR-0017), so the owner runs them before the merge
	// that releases.
	integrationReminder = "Before merging the release: run `make test-integration` locally (ADR-0017); CI does not run the integration suite."
)

// sdkCapabilities are the capabilities whose requirements describe what the
// SDKs and the API reference do; their requirement changes are listed in the
// release notes. The repository's own tooling capabilities are not (ADR-0024).
var sdkCapabilities = []string{"sdk-generation", "sdk-customization", "sdk-scenarios", "api-docs"}

// names are the display names of the keys of tools/versions.env. A key stays
// after its pin is removed (OPENSPEC, ADR-0021) so the "<name> removed" line of
// the next release still reads well.
var names = map[string]string{
	"GO": "Go", "NODE": "Node", "JDK": "JDK", "MAVEN": "Maven", "PYTHON": "Python", "MISE": "mise",
	"OPENSPEC": "OpenSpec", "SPECTRAL": "Spectral", "PRISM": "Prism", "MYPY": "mypy", "PYTEST": "pytest",
	"PYYAML": "PyYAML", "TYPES_DATEUTIL": "types-python-dateutil", "OPENAPI_GENERATOR": "openapi-generator",
	"OASDIFF": "oasdiff", "ASCIIDOCTOR": "asciidoctor", "POSTGRES": "PostgreSQL",
}

// Changes returns the SDK's lines for its release pull request (capability
// changelog; ADR-0027): what changed since the latest sdk/v* tag that the
// Conventional Commits release-please writes into CHANGELOG.md do not say. In
// order: the API changes between the specs (oasdiff changelog), the
// requirement changes of the SDK-facing capabilities (ADR-0024) and the tool
// version and image digest changes, then a reminder of the integration suite.
// It writes no file.
func Changes(r Repo) (string, error) {
	const sub = "changelog"
	tag, err := r.latestTag()
	if err != nil {
		return "", cli.Fail(sub, "git", err.Error())
	}
	var b strings.Builder
	if tag == "" {
		b.WriteString("No `" + TagPrefix + "*` release tag yet: there is nothing to compare with.\n")
	} else {
		api, err := r.apiChanges(tag)
		if err != nil {
			return "", cli.Fail(sub, Spec, err.Error())
		}
		reqLines, err := r.requirementLines()
		if err != nil {
			return "", cli.Fail(sub, requirementsDir, err.Error())
		}
		toolLines, err := r.toolingLines()
		if err != nil {
			return "", cli.Fail(sub, versionsEnv, err.Error())
		}
		var blocks []string
		if api != "" {
			blocks = append(blocks, api)
		}
		// Requirements before Tooling: they say what changed for an SDK user.
		for _, g := range []struct {
			heading string
			lines   []string
		}{{requirementsSub, reqLines}, {tooling, toolLines}} {
			if len(g.lines) > 0 {
				blocks = append(blocks, g.heading+"\n\n- "+strings.Join(g.lines, "\n- "))
			}
		}
		if len(blocks) == 0 {
			fmt.Fprintf(&b, "No API, requirement or tooling change since `%s`.\n", tag)
		} else {
			fmt.Fprintf(&b, "SDK changes since `%s` that the commit messages do not show (ADR-0027).\n\n%s\n", tag, strings.Join(blocks, "\n\n"))
		}
	}
	b.WriteString("\n" + integrationReminder + "\n")
	return b.String(), nil
}

// apiChanges is the "### API changes" block between the 3.1 spec at tag and
// now, or "" when the spec did not change. Its heading names the server
// versions of both locks.
func (r Repo) apiChanges(tag string) (string, error) {
	old, err := r.atTag(tag, Spec)
	if err != nil {
		return "", err
	}
	current, err := os.ReadFile(filepath.Join(r.Root, Spec))
	if err != nil {
		return "", fmt.Errorf("file is missing")
	}
	if bytes.Equal(old, current) {
		return "", nil
	}
	if err := r.stageBase(old); err != nil {
		return "", err
	}
	abs, err := filepath.Abs(r.Root)
	if err != nil {
		return "", err
	}
	md, err := r.R.Run(r.Engine, []string{"run", "--rm", "-v", abs + ":/repo:ro", "-w", "/repo", r.Oasdiff,
		"changelog", baseSpec, Spec, "--format", "markdown"})
	if err != nil {
		return "", fmt.Errorf("oasdiff changelog failed: %v", err)
	}
	from := "unknown"
	if b, err := r.atTag(tag, lock.Path); err == nil {
		if l, err := lock.Unmarshal(b); err == nil && l.Server.Tag != "" {
			from = l.Server.Tag
		}
	}
	now := "unknown"
	if l, err := lock.Read(filepath.Join(r.Root, lock.Path)); err == nil && l.Server.Tag != "" {
		now = l.Server.Tag
	}
	return fmt.Sprintf("%s (server %s, from %s)\n\n%s", apiChangesSub, now, from, nested(md)), nil
}

// nested drops oasdiff's own "# API Changelog" title and moves its section
// headings ("## Info") down two levels, under "### API changes".
func nested(md []byte) string {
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
	return strings.Trim(strings.Join(body, "\n"), "\n")
}

// toolingLines lists each tool version or digest change since the latest tag.
func (r Repo) toolingLines() ([]string, error) {
	tag, err := r.latestTag()
	if err != nil || tag == "" {
		return nil, err
	}
	oldEnv, err := r.atTag(tag, versionsEnv)
	if err != nil {
		return nil, err
	}
	newEnv, err := os.ReadFile(filepath.Join(r.Root, versionsEnv))
	if err != nil {
		return nil, fmt.Errorf("file is missing")
	}
	before, after := envMap(oldEnv), envMap(newEnv)
	var lines []string
	for _, key := range envKeys(newEnv) {
		old, was := before[key]
		now := after[key]
		if was && old == now {
			continue
		}
		name, kind := toolName(key)
		switch {
		case !was:
			lines = append(lines, fmt.Sprintf("%s added: %s", name, display(kind, now)))
		case kind == "digest":
			lines = append(lines, fmt.Sprintf("%s image digest %s to %s", name, short(old), short(now)))
		default:
			lines = append(lines, fmt.Sprintf("%s %s to %s", name, display(kind, old), display(kind, now)))
		}
	}
	// A tool pinned by an image and a digest key is one tool, removed once.
	removed := map[string]bool{}
	for _, key := range envKeys(oldEnv) {
		if _, still := after[key]; !still {
			name, _ := toolName(key)
			if !removed[name] {
				removed[name] = true
				lines = append(lines, name+" removed")
			}
		}
	}
	oldLock, err := r.atTag(tag, lock.Path)
	if err != nil {
		return nil, err
	}
	newLock, err := os.ReadFile(filepath.Join(r.Root, lock.Path))
	if err != nil {
		return nil, fmt.Errorf("%s: file is missing", lock.Path)
	}
	for _, which := range []string{"serve", "ingest"} {
		old, now := imageDigest(oldLock, which), imageDigest(newLock, which)
		if old != now && old != "" && now != "" {
			lines = append(lines, fmt.Sprintf("vulnfeed %s image digest %s to %s", which, short(old), short(now)))
		}
	}
	return lines, nil
}

func envMap(b []byte) map[string]string {
	m := map[string]string{}
	s := bufio.NewScanner(bytes.NewReader(b))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if k, v, ok := strings.Cut(line, "="); ok && !strings.HasPrefix(line, "#") {
			m[k] = v
		}
	}
	return m
}

func envKeys(b []byte) []string {
	var keys []string
	s := bufio.NewScanner(bytes.NewReader(b))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if k, _, ok := strings.Cut(line, "="); ok && !strings.HasPrefix(line, "#") {
			keys = append(keys, k)
		}
	}
	return keys
}

// toolName returns the display name of a key and what its value is.
func toolName(key string) (string, string) {
	kind, base := "version", key
	for suffix, k := range map[string]string{"_VERSION": "version", "_IMAGE": "image", "_DIGEST": "digest"} {
		if b, ok := strings.CutSuffix(key, suffix); ok {
			kind, base = k, b
		}
	}
	if name, ok := names[base]; ok {
		return name, kind
	}
	return strings.ToLower(strings.ReplaceAll(base, "_", "-")), kind
}

// display shows an image by its tag without "v", anything else as it is.
func display(kind, value string) string {
	if kind == "image" {
		if i := strings.LastIndex(value, ":"); i >= 0 {
			return strings.TrimPrefix(value[i+1:], "v")
		}
	}
	if kind == "digest" {
		return short(value)
	}
	return value
}

func short(digest string) string {
	hex := strings.TrimPrefix(digest, "sha256:")
	if len(hex) > 12 {
		return hex[:12]
	}
	return hex
}

func imageDigest(lockText []byte, which string) string {
	l, err := lock.Unmarshal(lockText)
	if err != nil || l.Images == nil {
		return ""
	}
	img := l.Images.Serve
	if which == "ingest" {
		img = l.Images.Ingest
	}
	if img == nil {
		return ""
	}
	return string(img.Digest)
}
