package repocheck

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// ciJob is a CI job and the make call it runs, NAME=value arguments removed.
type ciJob struct {
	Name string
	Make string // for example "make build test-unit"
}

// ciJobs returns the SDK's jobs of a workflow (sdkJobPrefix) in order, each
// with its make call.
func ciJobs(t *testing.T, workflow []byte) []ciJob {
	t.Helper()
	var doc yaml.Node
	if err := yaml.Unmarshal(workflow, &doc); err != nil {
		t.Fatalf("%s: %v", ciWorkflowFile, err)
	}
	jobs := mappingValue(doc.Content[0], "jobs")
	if jobs == nil {
		t.Fatalf("%s has no jobs", ciWorkflowFile)
	}
	makeCall := regexp.MustCompile(`^make\s+(.+)$`)
	variable := regexp.MustCompile(`\S+=(\$\{\{[^}]*\}\}|\S*)`)
	var out []ciJob
	for i := 0; i+1 < len(jobs.Content); i += 2 {
		job := ciJob{Name: jobs.Content[i].Value}
		if !strings.HasPrefix(job.Name, sdkJobPrefix) {
			continue
		}
		if steps := mappingValue(jobs.Content[i+1], "steps"); steps != nil {
			for _, step := range steps.Content {
				if run := mappingValue(step, "run"); run != nil {
					for _, line := range strings.Split(run.Value, "\n") {
						if m := makeCall.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
							job.Make = "make " + strings.Join(strings.Fields(variable.ReplaceAllString(m[1], "")), " ")
						}
					}
				}
			}
		}
		out = append(out, job)
	}
	return out
}

// specSection returns the text of the "### <number>" section of a markdown
// document, up to the next "### " or "## " heading, or "" if it is missing.
func specSection(doc, number string) string {
	var b strings.Builder
	in := false
	for _, line := range strings.Split(doc, "\n") {
		switch {
		case strings.HasPrefix(line, "### "+number+" "):
			in = true
		case in && (strings.HasPrefix(line, "### ") || strings.HasPrefix(line, "## ")):
			return b.String()
		case in:
			b.WriteString(line + "\n")
		}
	}
	return b.String()
}

// spec005Missing names every pin, subcommand and job the document leaves out:
// keys in section 4.1, subcommands in section 4.2, and in section 4.5 a table row
// per job naming the job and its make call.
func spec005Missing(doc string, keys, subcommands []string, jobs []ciJob) []string {
	var out []string
	s41, s42, s45 := specSection(doc, "4.1"), specSection(doc, "4.2"), specSection(doc, "4.5")
	for _, s := range []struct{ number, text string }{{"4.1", s41}, {"4.2", s42}, {"4.5", s45}} {
		if s.text == "" {
			out = append(out, fmt.Sprintf("section %s is missing", s.number))
		}
	}
	for _, k := range keys {
		if !strings.Contains(s41, "`"+k+"`") {
			out = append(out, fmt.Sprintf("section 4.1 does not name tools/versions.env key `%s`", k))
		}
	}
	for _, c := range subcommands {
		if !strings.Contains(s42, "`"+c+"`") {
			out = append(out, fmt.Sprintf("section 4.2 does not name sdktool subcommand `%s`", c))
		}
	}
	for _, j := range jobs {
		var row string
		for _, line := range strings.Split(s45, "\n") {
			if strings.HasPrefix(line, "| `"+j.Name+"` |") {
				row = line
			}
		}
		switch {
		case row == "":
			out = append(out, fmt.Sprintf("section 4.5 has no table row for CI job `%s`", j.Name))
		case j.Make != "" && !strings.Contains(row, "`"+j.Make+"`"):
			out = append(out, fmt.Sprintf("section 4.5 row for CI job `%s` does not name `%s`", j.Name, j.Make))
		}
	}
	return out
}

func TestSpec005MissingNamesWhatIsAbsent(t *testing.T) {
	doc := "## 4. Design\n\n### 4.1 Versions\n\n| `GO_VERSION` | Go |\n\n### 4.2 Subcommands\n\n| `pin` |\n\n### 4.5 Jobs\n\n| `spec` | `make spec-check` |\n| `docs` | `make docs` |\n\n## 5. After\n"
	got := spec005Missing(doc,
		[]string{"GO_VERSION", "NODE_VERSION"},
		[]string{"pin", "lock verify"},
		[]ciJob{{"spec", "make spec-check"}, {"docs", "make docs-check"}, {"build", "make build test-unit"}})
	want := []string{
		"section 4.1 does not name tools/versions.env key `NODE_VERSION`",
		"section 4.2 does not name sdktool subcommand `lock verify`",
		"section 4.5 row for CI job `docs` does not name `make docs-check`",
		"section 4.5 has no table row for CI job `build`",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("spec005Missing =\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if got := spec005Missing("## 4. Design\n", nil, nil, nil); len(got) != 3 {
		t.Fatalf("missing sections not reported: %v", got)
	}
}

// Scenarios: New pinned tool; New CI job; Reference in step with the tooling
func TestSpec005NamesEveryPinSubcommandAndJob(t *testing.T) {
	read := func(rel ...string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(append([]string{root()}, rel...)...))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	var keys []string
	for _, m := range regexp.MustCompile(`(?m)^([A-Z][A-Z0-9_]*)=`).FindAllSubmatch(read("tools", "versions.env"), -1) {
		keys = append(keys, string(m[1]))
	}
	block := regexp.MustCompile(`(?s)var subcommands = map\[string\]subcommand\{(.*?)\n\}`).FindSubmatch(read("tools", "sdktool", "main.go"))
	if block == nil {
		t.Fatal("tools/sdktool/main.go has no subcommands map")
	}
	var subcommands []string
	for _, m := range regexp.MustCompile(`"([a-z0-9 -]+)":`).FindAllSubmatch(block[1], -1) {
		subcommands = append(subcommands, string(m[1]))
	}
	workflow, err := os.ReadFile(ciWorkflowPath())
	if err != nil {
		t.Fatal(err)
	}
	jobs := ciJobs(t, workflow)
	if len(keys) == 0 || len(subcommands) == 0 || len(jobs) == 0 {
		t.Fatalf("read %d keys, %d subcommands, %d jobs; expected all three", len(keys), len(subcommands), len(jobs))
	}
	if missing := spec005Missing(string(read("docs", "specs", "SPEC-005-release-tooling-and-ci.md")), keys, subcommands, jobs); len(missing) > 0 {
		t.Fatalf("docs/specs/SPEC-005-release-tooling-and-ci.md is behind the tooling:\n%s", strings.Join(missing, "\n"))
	}
}

// The checks in this file keep the tooling honest about itself (capability
// repo-tooling; fix-drift-review-high design D1 and D4).

// Requirement: Go code is formatted. golangci-lint v2 runs no formatter unless its
// configuration enables one, so the configuration must keep gofmt on.
func TestGolangciEnablesGofmt(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(root(), "tools", "sdktool", ".golangci.yml"))
	if err != nil {
		t.Fatalf("tools/sdktool/.golangci.yml: %v", err)
	}
	var cfg struct {
		Version    string `yaml:"version"`
		Formatters struct {
			Enable []string `yaml:"enable"`
		} `yaml:"formatters"`
	}
	if err := yaml.Unmarshal(raw, &cfg); err != nil {
		t.Fatalf("tools/sdktool/.golangci.yml: %v", err)
	}
	if cfg.Version != "2" {
		t.Errorf(`tools/sdktool/.golangci.yml version = %q, want "2" (golangci-lint v2 configuration)`, cfg.Version)
	}
	if !slices.Contains(cfg.Formatters.Enable, "gofmt") {
		t.Errorf("tools/sdktool/.golangci.yml formatters.enable = %v, want it to include gofmt", cfg.Formatters.Enable)
	}
}
