// Package workflowlint implements `sdktool workflow-lint` (capability ci-pipeline:
// "Actions pinned by commit", "No publishing or tagging"; design D3 and D7).
//
// In the monorepo every workflow lives in the root .github/workflows/ and gets
// the repository rules: actions by commit SHA and images by digest, no -latest
// runner image, no git push of tags, and no GitHub Release that could create
// its tag (gh release create needs --verify-tag). No workflow creates a tag:
// `make release` on the owner's machine pushes vX.Y.Z and sdk/go/vX.Y.Z
// (ADR-M009), and that holds for a tag made through the API (gh api) as for a
// pushed one; release.yml may read refs.
// The read-only workflows (-readonly, default ci.yml, which holds every
// component's checks) also publish nothing, create no tag or release, and grant
// no write permission. One job is the exception: the call of docs.yml, whose
// deploy job pushes gh-pages, may hold contents: write.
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

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
)

const name = "workflow-lint"

type workflow struct {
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

type command struct {
	re   *regexp.Regexp
	what string
}

// tagPush is the run line every workflow is refused: pushing tags from git.
var tagPush = command{regexp.MustCompile(`\bgit push\b.*(--tags|refs/tags/)`), "git push of tags"}

// A tag made through the API is refused in every workflow, as a pushed one is:
// a `gh api` call that writes (a field, --input, or a method other than GET)
// to a tag ref or to the tag objects. Reading refs stays allowed, so release.yml
// can ask which tags exist. The run is read line by line, with the lines a
// backslash continues joined.
var (
	apiCall      = regexp.MustCompile(`\bgh api\b`)
	apiTagTarget = regexp.MustCompile(`\brefs/tags/|/git/tags\b`)
	apiWrite     = regexp.MustCompile(`(^|\s)(-f|-F|--field|--raw-field|--input)(\s|=)|(^|\s)(-X|--method)[ =]*(POST|PUT|PATCH|DELETE)\b`)
)

func tagThroughAPI(run string) bool {
	for _, line := range strings.Split(strings.ReplaceAll(run, "\\\n", " "), "\n") {
		if apiCall.MatchString(line) && apiTagTarget.MatchString(line) && apiWrite.MatchString(line) {
			return true
		}
	}
	return false
}

// readonlyCommands are the run lines a read-only workflow is refused besides tagPush:
// publishing a package or an image, or creating a tag with git.
var readonlyCommands = []command{
	{regexp.MustCompile(`\b(npm|pnpm) publish\b`), "npm publish"},
	{regexp.MustCompile(`\byarn( npm)? publish\b`), "yarn publish"},
	{regexp.MustCompile(`\bmvn\b.*\bdeploy\b`), "mvn deploy"},
	{regexp.MustCompile(`\bgradlew?\b.*\bpublish`), "gradle publish"},
	{regexp.MustCompile(`\btwine upload\b|\bpython3? -m twine\b`), "twine upload"},
	{regexp.MustCompile(`\bgit tag\b`), "git tag"},
	{regexp.MustCompile(`\b(docker|podman) push\b`), "image push"},
}

// release matches a step that creates a GitHub Release; verifyTag is the flag
// that makes it refuse a tag the remote does not have instead of creating it.
var (
	release   = regexp.MustCompile(`\bgh release create\b`)
	verifyTag = regexp.MustCompile(`(^|\s)--verify-tag\b`)
)

// publishActions are actions whose purpose is publishing.
var publishActions = []string{"softprops/action-gh-release", "pypa/gh-action-pypi-publish", "JS-DevTools/npm-publish"}

// docsWorkflow is the one workflow a read-only workflow may call with contents: write.
const docsWorkflow = "./.github/workflows/docs.yml"

// Run lints every workflow in the directory given by -dir; the files named by
// -readonly (comma separated, "" for none) must exist there and get the
// read-only rules.
func Run(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("dir", "../.github/workflows", "workflow directory")
	readonlyList := fs.String("readonly", "ci.yml", "the workflows in that directory that may not publish or write, comma separated")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return cli.Usage(name, "workflow-lint [-dir <dir>] [-readonly <file>[,<file>...]]")
	}
	readonlyFiles := map[string]bool{}
	for _, f := range strings.Split(*readonlyList, ",") {
		if f = strings.TrimSpace(f); f != "" {
			readonlyFiles[f] = true
		}
	}
	entries, err := os.ReadDir(*dir)
	if err != nil {
		return cli.Fail(name, *dir, "cannot read the workflow directory: "+err.Error())
	}
	var findings []string
	seen := map[string]bool{}
	for _, e := range entries {
		if e.IsDir() || (!strings.HasSuffix(e.Name(), ".yml") && !strings.HasSuffix(e.Name(), ".yaml")) {
			continue
		}
		seen[e.Name()] = true
		path := filepath.Join(*dir, e.Name())
		data, err := os.ReadFile(path)
		if err != nil {
			return cli.Fail(name, path, err.Error())
		}
		var wf workflow
		if err := yaml.Unmarshal(data, &wf); err != nil {
			return cli.Fail(name, path, "not valid YAML: "+err.Error())
		}
		findings = append(findings, lint(e.Name(), wf, readonlyFiles[e.Name()])...)
	}
	// A renamed or deleted read-only workflow would otherwise leave its rules unchecked.
	missing := make([]string, 0, len(readonlyFiles))
	for f := range readonlyFiles {
		if !seen[f] {
			missing = append(missing, f)
		}
	}
	sort.Strings(missing)
	for _, f := range missing {
		findings = append(findings, fmt.Sprintf("%s: -: -: missing: the read-only workflow is not in %s", f, *dir))
	}
	if len(findings) > 0 {
		if _, err := io.WriteString(stdout, strings.Join(findings, "\n")+"\n"); err != nil {
			return cli.Fail(name, "stdout", "cannot write the findings: "+err.Error())
		}
		return cli.Fail(name, *dir, fmt.Sprintf("%d finding(s)", len(findings)))
	}
	return nil
}

func lint(file string, wf workflow, readonly bool) []string {
	var out []string
	add := func(job, stepName, msg string) {
		out = append(out, fmt.Sprintf("%s: %s: %s: %s", file, job, stepName, msg))
	}
	if readonly {
		for _, msg := range permissionFindings(wf.Permissions, "") {
			add("-", "-", msg)
		}
	}
	ids := make([]string, 0, len(wf.Jobs))
	for id := range wf.Jobs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		j := wf.Jobs[id]
		if readonly {
			for _, msg := range permissionFindings(j.Permissions, j.Uses) {
				add(id, "-", msg)
			}
		}
		for _, runner := range scalars(j.RunsOn) {
			if strings.HasSuffix(runner, "-latest") {
				add(id, "-", fmt.Sprintf("runs-on %s: use a fixed runner image, not -latest", runner))
			}
		}
		if j.Uses != "" {
			if msg := usesFinding(j.Uses, nil, readonly); msg != "" {
				add(id, "-", msg)
			}
		}
		for i, s := range j.Steps {
			label := s.Name
			if label == "" {
				label = fmt.Sprintf("step %d", i+1)
			}
			if s.Uses != "" {
				if msg := usesFinding(s.Uses, s.With, readonly); msg != "" {
					add(id, label, msg)
				}
			}
			if tagPush.re.MatchString(s.Run) {
				add(id, label, "tags ("+tagPush.what+"); no workflow creates tags, make release pushes them (ADR-M009)")
			}
			if tagThroughAPI(s.Run) {
				add(id, label, "tags (tag through the API); no workflow creates tags, make release pushes them (ADR-M009)")
			}
			if readonly {
				for _, c := range readonlyCommands {
					if c.re.MatchString(s.Run) {
						add(id, label, "publishes or tags ("+c.what+"); CI must never publish or tag")
					}
				}
			}
			if release.MatchString(s.Run) {
				switch {
				case readonly:
					add(id, label, "publishes (gh release create); only release.yml publishes a release (ADR-M009)")
				case !verifyTag.MatchString(s.Run):
					add(id, label, "gh release create without --verify-tag; release only an existing tag, never create one")
				}
			}
		}
	}
	return out
}

func usesFinding(uses string, with map[string]any, readonly bool) string {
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
	if readonly {
		for _, a := range publishActions {
			if strings.EqualFold(repo, a) {
				return "uses " + repo + ": a publishing action; CI must never publish or tag"
			}
		}
		if strings.EqualFold(repo, "docker/build-push-action") && fmt.Sprint(with["push"]) == "true" {
			return "uses docker/build-push-action with push: true; CI must never publish"
		}
	}
	if !pinned.MatchString(uses) {
		return "uses " + uses + ": reference the action by a full commit SHA"
	}
	return ""
}

// permissionFindings lists the write grants a read-only workflow, or a job of
// it that calls the workflow uses, may not have.
func permissionFindings(n yaml.Node, uses string) []string {
	switch n.Kind {
	case yaml.ScalarNode:
		if n.Value == "write-all" {
			return []string{"permissions: write-all; grant read only"}
		}
	case yaml.MappingNode:
		var out []string
		for i := 0; i+1 < len(n.Content); i += 2 {
			key, val := n.Content[i].Value, n.Content[i+1].Value
			if key == "contents" && uses == docsWorkflow {
				continue
			}
			if val == "write" {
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
