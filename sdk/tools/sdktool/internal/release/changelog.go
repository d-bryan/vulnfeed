package release

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
)

const (
	versionsEnv     = "tools/versions.env"
	unreleased      = "## Unreleased"
	tooling         = "### Tooling"
	requirementsSub = "### Requirements"
	requirementsDir = "docs/requirements"
	// noChanges is the body of a release with no API, tooling or requirement change.
	noChanges = "No changes since the previous release."
)

// sdkCapabilities are the capabilities whose requirements describe what the
// SDKs and the API reference do; their requirement changes are listed in the
// changelog. The repository's own tooling capabilities are not (ADR-0024).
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

// ChangelogTooling writes the Requirements and Tooling lines of the changes
// since the latest tag into CHANGELOG.md (capability changelog; design D3,
// ADR-0024).
func ChangelogTooling(r Repo) error {
	const sub = "changelog-tooling"
	toolLines, err := r.toolingLines()
	if err != nil {
		return cli.Fail(sub, versionsEnv, err.Error())
	}
	reqLines, err := r.requirementLines()
	if err != nil {
		return cli.Fail(sub, requirementsDir, err.Error())
	}
	// Requirements come first: they say what changed for an SDK user.
	blocks := []generated{{requirementsSub, reqLines}, {tooling, toolLines}}
	changed := len(reqLines) > 0 || len(toolLines) > 0

	path := filepath.Join(r.Root, Changelog)
	raw, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		if !changed {
			return nil
		}
		raw = []byte("# Changelog\n")
	} else if err != nil {
		return cli.Fail(sub, Changelog, err.Error())
	}
	target, err := r.targetHeading(string(raw))
	if err != nil {
		return cli.Fail(sub, Changelog, err.Error())
	}
	doc := parseChangelog(string(raw))
	i := doc.find(target)
	if i < 0 && !changed {
		return nil
	}
	created := i < 0
	if created {
		doc.sections = append([]section{{heading: target}}, doc.sections...)
		i = 0
	}
	old := doc.sections[i].body
	body := old
	for _, b := range blocks {
		body = withoutSubsection(body, b.heading)
	}
	// A release prepared without changes that has some now loses the line,
	// and gets it back when they go.
	if body == noChanges && changed {
		body = ""
	}
	for _, b := range blocks {
		if len(b.lines) == 0 {
			continue
		}
		block := b.heading + "\n\n- " + strings.Join(b.lines, "\n- ")
		if body == "" {
			body = block
		} else {
			body += "\n\n" + block
		}
	}
	if body == "" && target != unreleased && old != "" {
		body = noChanges
	}
	if body == old && !created {
		return nil
	}
	doc.sections[i].body = body
	if body == "" && target == unreleased {
		doc.sections = slices.Delete(doc.sections, i, i+1)
	}
	if err := os.WriteFile(path, []byte(doc.render()), 0o644); err != nil {
		return cli.Fail(sub, Changelog, err.Error())
	}
	return nil
}

// generated is one generated subsection of a changelog section.
type generated struct {
	heading string
	lines   []string
}

// targetHeading is the prepared, untagged release's heading, else Unreleased.
func (r Repo) targetHeading(text string) (string, error) {
	version, err := r.version()
	if err != nil {
		return "", err
	}
	tag, err := r.latestTag()
	if err != nil {
		return "", err
	}
	if tag != TagPrefix+version {
		for _, line := range strings.Split(text, "\n") {
			if strings.HasPrefix(line, "## "+version+" - ") {
				return line, nil
			}
		}
	}
	return unreleased, nil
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
	if img.Digest != "" {
		return string(img.Digest)
	}
	return string(img.ID)
}

// changelog is the title and the "## " sections of CHANGELOG.md.
type changelog struct {
	title    string
	sections []section
}

type section struct {
	heading string
	body    string // trimmed of blank lines at both ends
}

func parseChangelog(text string) changelog {
	var doc changelog
	var current *section
	var body []string
	flush := func() {
		if current != nil {
			current.body = strings.Trim(strings.Join(body, "\n"), "\n")
			doc.sections = append(doc.sections, *current)
		}
		body = nil
	}
	for _, line := range strings.Split(strings.TrimRight(text, "\n"), "\n") {
		if strings.HasPrefix(line, "## ") {
			flush()
			current = &section{heading: line}
			continue
		}
		if current == nil {
			doc.title = strings.TrimSpace(doc.title + "\n" + line)
			continue
		}
		body = append(body, line)
	}
	flush()
	if doc.title == "" {
		doc.title = "# Changelog"
	}
	return doc
}

func (c changelog) find(heading string) int {
	for i, s := range c.sections {
		if s.heading == heading {
			return i
		}
	}
	return -1
}

func (c changelog) render() string {
	var b strings.Builder
	b.WriteString(c.title + "\n")
	for _, s := range c.sections {
		b.WriteString("\n" + s.heading + "\n")
		if s.body != "" {
			b.WriteString("\n" + s.body + "\n")
		}
	}
	return b.String()
}

// withoutSubsection removes the "### " subsection with the given heading from
// a section body.
func withoutSubsection(body, heading string) string {
	var kept []string
	in := false
	for _, line := range strings.Split(body, "\n") {
		if line == heading {
			in = true
			continue
		}
		if in && strings.HasPrefix(line, "### ") {
			in = false
		}
		if !in {
			kept = append(kept, line)
		}
	}
	return strings.Trim(strings.Join(kept, "\n"), "\n")
}
