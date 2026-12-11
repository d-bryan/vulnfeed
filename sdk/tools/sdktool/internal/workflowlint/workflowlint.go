// Package workflowlint implements `sdktool workflow-lint` (capability ci-pipeline:
// "Actions pinned by commit", "No publishing or tagging"; design D3 and D7). The
// one release step it allows is the GitHub Release of a tag the owner pushed, in
// a workflow that only tag pushes trigger (SDK-08).
//
// It prints one line per finding, "<file>: <job>: <step>: <message>", with "-"
// where a finding has no job or step, and fails when there is any finding.
package workflowlint

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
)

const name = "workflow-lint"

type workflow struct {
	On          yaml.Node      `yaml:"on"`
	Permissions yaml.Node      `yaml:"permissions"`
	Jobs        map[string]job `yaml:"jobs"`
}

type job struct {
	RunsOn      yaml.Node `yaml:"runs-on"`
	Permissions yaml.Node `yaml:"permissions"`
	Uses        string    `yaml:"uses"`
	Steps       []step    `yaml:"steps"`
}

type step struct {
	Name string         `yaml:"name"`
	Uses string         `yaml:"uses"`
	Run  string         `yaml:"run"`
	With map[string]any `yaml:"with"`
}

// pinned is owner/repo[/path]@<40 hex>.
var pinned = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+(/[^@]+)?@[0-9a-f]{40}$`)

// publishCommands are run lines that publish a package or create or push a tag.
var publishCommands = []struct {
	re   *regexp.Regexp
	what string
}{
	{regexp.MustCompile(`\b(npm|pnpm) publish\b`), "npm publish"},
	{regexp.MustCompile(`\byarn( npm)? publish\b`), "yarn publish"},
	{regexp.MustCompile(`\bmvn\b.*\bdeploy\b`), "mvn deploy"},
	{regexp.MustCompile(`\bgradlew?\b.*\bpublish`), "gradle publish"},
	{regexp.MustCompile(`\btwine upload\b|\bpython3? -m twine\b`), "twine upload"},
	{regexp.MustCompile(`\bgit tag\b`), "git tag"},
	{regexp.MustCompile(`\bgit push\b.*(--tags|refs/tags/)`), "git push of tags"},
	{regexp.MustCompile(`\b(docker|podman) push\b`), "image push"},
}

// release matches a step that creates a GitHub Release; verifyTag is the flag
// that makes it refuse a tag the remote does not have.
var (
	release   = regexp.MustCompile(`\bgh release create\b`)
	verifyTag = regexp.MustCompile(`(^|\s)--verify-tag\b`)
)

// publishActions are actions whose purpose is publishing.
var publishActions = []string{"softprops/action-gh-release", "pypa/gh-action-pypi-publish", "JS-DevTools/npm-publish"}

var writeScopes = map[string]bool{"contents": true, "packages": true, "id-token": true}

// Run lints every workflow in the directory given by -dir.
func Run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("dir", ".github/workflows", "workflow directory")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return cli.Usage(name, "workflow-lint [-dir <dir>]")
	}
	entries, err := os.ReadDir(*dir)
	if err != nil {
		return cli.Fail(name, *dir, "cannot read the workflow directory: "+err.Error())
	}
	var findings []string
	for _, e := range entries {
		if e.IsDir() || (!strings.HasSuffix(e.Name(), ".yml") && !strings.HasSuffix(e.Name(), ".yaml")) {
			continue
		}
		path := filepath.Join(*dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return cli.Fail(name, path, err.Error())
		}
		var wf workflow
		if err := yaml.Unmarshal(data, &wf); err != nil {
			return cli.Fail(name, path, "not valid YAML: "+err.Error())
		}
		findings = append(findings, lint(e.Name(), wf)...)
	}
	if len(findings) > 0 {
		if _, err := io.WriteString(stdout, strings.Join(findings, "\n")+"\n"); err != nil {
			return cli.Fail(name, "stdout", "cannot write the findings: "+err.Error())
		}
	}
	if len(findings) > 0 {
		return cli.Fail(name, *dir, fmt.Sprintf("%d finding(s)", len(findings)))
	}
	return nil
}

func lint(file string, wf workflow) []string {
	var out []string
	add := func(job, stepName, msg string) {
		out = append(out, fmt.Sprintf("%s: %s: %s: %s", file, job, stepName, msg))
	}
	tagOnly := tagPushOnly(wf.On)
	for _, msg := range permissionFindings(wf.Permissions, false) {
		add("-", "-", msg)
	}
	ids := make([]string, 0, len(wf.Jobs))
	for id := range wf.Jobs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		j := wf.Jobs[id]
		// A release job needs contents: write, and only a tag workflow may have it.
		for _, msg := range permissionFindings(j.Permissions, tagOnly) {
			add(id, "-", msg)
		}
		for _, runner := range scalars(j.RunsOn) {
			if strings.HasSuffix(runner, "-latest") {
				add(id, "-", fmt.Sprintf("runs-on %s: use a fixed runner image, not -latest", runner))
			}
		}
		if j.Uses != "" {
			if msg := usesFinding(j.Uses, nil); msg != "" {
				add(id, "-", msg)
			}
		}
		for i, s := range j.Steps {
			label := s.Name
			if label == "" {
				label = fmt.Sprintf("step %d", i+1)
			}
			if s.Uses != "" {
				if msg := usesFinding(s.Uses, s.With); msg != "" {
					add(id, label, msg)
				}
			}
			for _, c := range publishCommands {
				if c.re.MatchString(s.Run) {
					add(id, label, "publishes or tags ("+c.what+"); CI must never publish or tag")
				}
			}
			if release.MatchString(s.Run) {
				switch {
				case !tagOnly:
					add(id, label, "publishes (gh release create); only a workflow triggered by tag pushes alone may create a release")
				case !verifyTag.MatchString(s.Run):
					add(id, label, "gh release create without --verify-tag; release only a tag the owner pushed, never create one")
				}
			}
		}
	}
	return out
}

func usesFinding(uses string, with map[string]any) string {
	if strings.HasPrefix(uses, "./") {
		return ""
	}
	if strings.HasPrefix(uses, "docker://") {
		if !strings.Contains(uses, "@sha256:") {
			return "uses " + uses + ": pin the image by digest"
		}
		return ""
	}
	repo := uses
	if i := strings.Index(uses, "@"); i >= 0 {
		repo = uses[:i]
	}
	for _, a := range publishActions {
		if strings.EqualFold(repo, a) {
			return "uses " + repo + ": a publishing action; CI must never publish or tag"
		}
	}
	if strings.EqualFold(repo, "docker/build-push-action") && fmt.Sprint(with["push"]) == "true" {
		return "uses docker/build-push-action with push: true; CI must never publish"
	}
	if !pinned.MatchString(uses) {
		return "uses " + uses + ": reference the action by a full commit SHA"
	}
	return ""
}

// tagPushOnly reports whether pushed tags are the workflow's only trigger.
func tagPushOnly(on yaml.Node) bool {
	if on.Kind != yaml.MappingNode || len(on.Content) != 2 || on.Content[0].Value != "push" {
		return false
	}
	push := on.Content[1]
	if push.Kind != yaml.MappingNode {
		return false
	}
	tags := false
	for i := 0; i+1 < len(push.Content); i += 2 {
		switch push.Content[i].Value {
		case "tags":
			tags = true
		case "branches", "branches-ignore":
			return false
		}
	}
	return tags
}

// permissionFindings lists write grants; releaseJob allows contents: write.
func permissionFindings(n yaml.Node, releaseJob bool) []string {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.Value == "write-all" {
			return []string{"permissions: write-all; grant read only"}
		}
	case yaml.MappingNode:
		var out []string
		for i := 0; i+1 < len(n.Content); i += 2 {
			key, val := n.Content[i].Value, n.Content[i+1].Value
			if writeScopes[key] && val == "write" && (!releaseJob || key != "contents") {
				out = append(out, "permissions "+key+": write; grant read only")
			}
		}
		return out
	}
	return nil
}

func scalars(n yaml.Node) []string {
	switch n.Kind {
	case yaml.ScalarNode:
		return []string{n.Value}
	case yaml.SequenceNode:
		var out []string
		for _, c := range n.Content {
			if c.Kind == yaml.ScalarNode {
				out = append(out, c.Value)
			}
		}
		return out
	}
	return nil
}
