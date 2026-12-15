package repocheck

import (
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// ciNeeds is a job's needs: one name or a list of them.
type ciNeeds []string

func (n *ciNeeds) UnmarshalYAML(v *yaml.Node) error {
	if v.Kind == yaml.ScalarNode {
		*n = ciNeeds{v.Value}
		return nil
	}
	return v.Decode((*[]string)(n))
}

type ciShapeJob struct {
	Needs       ciNeeds           `yaml:"needs"`
	If          string            `yaml:"if"`
	Uses        string            `yaml:"uses"`
	With        map[string]string `yaml:"with"`
	Env         map[string]string `yaml:"env"`
	Permissions map[string]string `yaml:"permissions"`
	Concurrency *yaml.Node        `yaml:"concurrency"`
	Defaults    struct {
		Run struct {
			WorkingDirectory string `yaml:"working-directory"`
		} `yaml:"run"`
	} `yaml:"defaults"`
	Steps []ciShapeStep `yaml:"steps"`
}

type ciShapeStep struct {
	Uses string            `yaml:"uses"`
	Run  string            `yaml:"run"`
	With map[string]string `yaml:"with"`
	Env  map[string]string `yaml:"env"`
}

type ciWorkflow struct {
	On          map[string]yaml.Node `yaml:"on"`
	Concurrency struct {
		Group            string `yaml:"group"`
		CancelInProgress string `yaml:"cancel-in-progress"`
	} `yaml:"concurrency"`
	Permissions map[string]string     `yaml:"permissions"`
	Jobs        map[string]ciShapeJob `yaml:"jobs"`
}

func readCI(t *testing.T) ciWorkflow {
	t.Helper()
	return readWorkflow(t, filepath.Base(ciWorkflowFile))
}

// readWorkflow reads a root workflow by its file name.
func readWorkflow(t *testing.T, file string) ciWorkflow {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(filepath.Dir(ciWorkflowPath()), file))
	if err != nil {
		t.Fatal(err)
	}
	var wf ciWorkflow
	if err := yaml.Unmarshal(data, &wf); err != nil {
		t.Fatal(err)
	}
	return wf
}

// ciJobNamed returns a job of ci.yml, failing the test when there is none.
func ciJobNamed(t *testing.T, name string) ciShapeJob {
	t.Helper()
	job, ok := readCI(t).Jobs[name]
	if !ok {
		t.Fatalf("%s has no job %s", ciWorkflowFile, name)
	}
	return job
}

// Scenarios: Any pull request; Push to master; Manual run; Release. The root
// ci.yml holds the SDK's jobs, and nothing filters them by path.
func TestCITriggers(t *testing.T) {
	wf := readCI(t)
	got := keys(wf.On)
	slices.Sort(got)
	if want := []string{"pull_request", "push", "workflow_call", "workflow_dispatch"}; !slices.Equal(got, want) {
		t.Fatalf("%s has triggers %v, want exactly %v", ciWorkflowFile, got, want)
	}
	for _, event := range []string{"push", "pull_request"} {
		n := wf.On[event]
		var filters map[string][]string
		if err := n.Decode(&filters); err != nil {
			t.Fatalf("%s: %v", event, err)
		}
		if len(filters) != 1 || !slices.Equal(filters["branches"], []string{"master"}) {
			t.Errorf("%s runs on %s with %v, want only branches: [master]", ciWorkflowFile, event, filters)
		}
	}
	if wf.Concurrency.Group != "ci-${{ github.event.pull_request.number || github.run_id }}" {
		t.Errorf("%s concurrency group = %q: a pull request's runs share one, every other run has its own", ciWorkflowFile, wf.Concurrency.Group)
	}
	if wf.Concurrency.CancelInProgress != "${{ github.event_name == 'pull_request' }}" {
		t.Errorf("%s cancel-in-progress = %q, want only pull request runs cancelled", ciWorkflowFile, wf.Concurrency.CancelInProgress)
	}
}

// ci-ok is the one required check: a job it does not need could fail unseen.
// The docs site is last, and is the one job a failure of which blocks nothing.
func TestCIOkNeedsEveryJobButDocs(t *testing.T) {
	wf := readCI(t)
	var want []string
	for name, job := range wf.Jobs {
		if name == "ci-ok" || name == "docs" {
			continue
		}
		want = append(want, name)
		if len(job.Needs) != 0 {
			t.Errorf("job %s needs %v; every check starts at once", name, job.Needs)
		}
		if job.If != "" {
			t.Errorf("job %s has if: %s; every check always runs, and ci-ok fails on a skipped one", name, job.If)
		}
	}
	got := slices.Clone(ciJobNamed(t, "ci-ok").Needs)
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("ci-ok needs %v, want every job but docs: %v", got, want)
	}
	if got := ciJobNamed(t, "ci-ok").If; got != "always()" {
		t.Errorf("ci-ok if = %q, want always(): a skipped required check counts as passed", got)
	}
}

func TestDocsSiteComesLast(t *testing.T) {
	docs := ciJobNamed(t, "docs")
	if !slices.Equal(docs.Needs, []string{"ci-ok"}) {
		t.Errorf("docs needs %v, want exactly ci-ok", docs.Needs)
	}
	if docs.If != "${{ !startsWith(github.ref, 'refs/tags/') }}" {
		t.Errorf("docs if = %q, want it skipped on a tag only", docs.If)
	}
	if docs.Uses != "./.github/workflows/docs.yml" {
		t.Errorf("docs uses %q, want docs.yml", docs.Uses)
	}
	if docs.With["deploy"] != "${{ github.ref == 'refs/heads/master' }}" {
		t.Errorf("docs deploy = %q, want it true on master only", docs.With["deploy"])
	}
}

// The docs site's write token never meets repository code: the job that builds
// the site only reads, and the job that pushes gh-pages checks nothing out.
func TestDocsWorkflowPermissions(t *testing.T) {
	jobs := readWorkflow(t, "docs.yml").Jobs
	if got := jobs["build"].Permissions; !maps.Equal(got, map[string]string{"contents": "read"}) {
		t.Errorf("docs.yml build has permissions %v, want contents: read alone", got)
	}
	if len(jobs["deploy"].Steps) == 0 {
		t.Fatal("docs.yml has no job deploy with steps")
	}
	for _, s := range jobs["deploy"].Steps {
		if strings.HasPrefix(s.Uses, "actions/checkout@") {
			t.Errorf("docs.yml deploy uses %s; the job with the write token must not check out the repository", s.Uses)
		}
	}
}

// On a release, ci.yml's nested docs job is skipped, and GitHub applies a skip
// to the whole chain of jobs after it unless their own if: has a status
// function. The jobs of docs.yml come after it too, as the last stage.
func TestDocsJobsRunAfterASkippedJob(t *testing.T) {
	jobs := readWorkflow(t, "docs.yml").Jobs
	if got := jobs["build"].If; got != "${{ !cancelled() }}" {
		t.Errorf("docs.yml build if = %q", got)
	}
	if got := jobs["deploy"].If; !strings.HasPrefix(got, "${{ !cancelled() && needs.build.result == 'success' && (") {
		t.Errorf("docs.yml deploy if = %q, want it to need a successful build and then the caller's word", got)
	}
}

// releaseStages are release.yml's jobs in order, each with exactly the
// permissions it may hold.
var releaseStages = []struct {
	name        string
	permissions map[string]string
}{
	{"ci", map[string]string{"contents": "write"}}, // GitHub asks for it: the nested docs call declares it
	{"images", map[string]string{"contents": "read", "packages": "write"}},
	{"release", map[string]string{"contents": "write"}},
	{"charts", map[string]string{"contents": "read", "packages": "write"}},
	{"docs", map[string]string{"contents": "write"}},
}

// A v* tag starts one chain. Each stage names the result of the one before
// itself, so a skipped nested job of ci.yml does not stop the chain, and a
// stage that failed, was cancelled or was skipped does.
func TestReleaseStages(t *testing.T) {
	wf := readWorkflow(t, "release.yml")
	var filters map[string][]string
	push := wf.On["push"]
	if err := push.Decode(&filters); err != nil {
		t.Fatal(err)
	}
	if len(wf.On) != 1 || len(filters) != 1 || !slices.Equal(filters["tags"], []string{"v*"}) {
		t.Errorf("release.yml runs on %v with %v, want only a push of tags v*", keys(wf.On), filters)
	}
	if !maps.Equal(wf.Permissions, map[string]string{"contents": "read"}) {
		t.Errorf("release.yml has permissions %v, want contents: read; a job widens its own", wf.Permissions)
	}
	if len(wf.Jobs) != len(releaseStages) {
		t.Errorf("release.yml has jobs %v, want exactly the %d stages", keys(wf.Jobs), len(releaseStages))
	}
	for i, stage := range releaseStages {
		job, ok := wf.Jobs[stage.name]
		if !ok {
			t.Errorf("release.yml has no job %s", stage.name)
			continue
		}
		if !maps.Equal(job.Permissions, stage.permissions) {
			t.Errorf("%s has permissions %v, want exactly %v", stage.name, job.Permissions, stage.permissions)
		}
		var needs ciNeeds
		cond := ""
		if i > 0 {
			before := releaseStages[i-1].name
			needs = ciNeeds{before}
			cond = "${{ !cancelled() && needs." + before + ".result == 'success' }}"
		}
		if !slices.Equal(job.Needs, needs) {
			t.Errorf("%s needs %v, want %v", stage.name, job.Needs, needs)
		}
		if job.If != cond {
			t.Errorf("%s if = %q, want %q", stage.name, job.If, cond)
		}
	}
	if got := wf.Jobs["docs"]; got.Uses != "./.github/workflows/docs.yml" || got.With["deploy"] != "true" {
		t.Errorf("docs uses %q with deploy %q, want docs.yml with deploy: true", got.Uses, got.With["deploy"])
	}
}

// ci.yml takes the concurrency group ci-<run id> in the run that calls it. A
// caller in the same group would wait for itself, or be cancelled.
func TestReleaseDoesNotShareTheGroupOfCI(t *testing.T) {
	wf := readWorkflow(t, "release.yml")
	if wf.Concurrency.Group != "release-${{ github.ref_name }}" || wf.Concurrency.CancelInProgress != "false" {
		t.Errorf("release.yml concurrency = %+v, want one group per tag, never cancelled", wf.Concurrency)
	}
	calls := 0
	for name, job := range wf.Jobs {
		if job.Uses != "./.github/workflows/ci.yml" {
			continue
		}
		calls++
		if job.Concurrency != nil {
			t.Errorf("%s, which calls ci.yml, sets a concurrency group", name)
		}
	}
	if calls != 1 {
		t.Errorf("release.yml calls ci.yml from %d jobs, want one", calls)
	}
}

// The release packages with the tools the package job of ci.yml proved, set up
// by the same steps, but without handing them the job's token, which can write.
func TestReleasePackagesLikeCI(t *testing.T) {
	setup := func(job ciShapeJob) []ciShapeStep {
		var out []ciShapeStep
		for _, s := range job.Steps {
			if strings.Contains(s.Run, "make package") || strings.Contains(s.Run, "digests") {
				break
			}
			s.With = maps.Clone(s.With)
			delete(s.With, "github_token")
			out = append(out, s)
		}
		return out
	}
	release := readWorkflow(t, "release.yml").Jobs["release"]
	want, got := setup(ciJobNamed(t, "package")), setup(release)
	if len(want) < 4 || !reflect.DeepEqual(got, want) {
		t.Errorf("release.yml's release job is set up by\n%+v\nbut ci.yml's package job by\n%+v", got, want)
	}
	for _, s := range release.Steps {
		if strings.HasPrefix(s.Uses, "jdx/mise-action@") {
			if token, set := s.With["github_token"]; !set || token != "" {
				t.Errorf("the mise step must set github_token to nothing; its default is the job's token")
			}
		}
	}
	holders := tokenHolders(release)
	if len(holders) != 1 || !strings.Contains(holders[0].Run, "scripts/package.sh --release") {
		t.Errorf("the token is given to %+v, want package.sh's step alone", holders)
	}
	// Both packaging steps run on the tools installed before them.
	for name, job := range map[string]ciShapeJob{"ci.yml package": ciJobNamed(t, "package"), "release.yml release": release} {
		found := false
		for _, s := range job.Steps {
			if s.Run != "make package" && !strings.HasPrefix(s.Run, "scripts/package.sh ") {
				continue
			}
			found = true
			if s.Env["MISE_EXEC_AUTO_INSTALL"] != "false" {
				t.Errorf("%s: the packaging step lets mise install every tool of deploy/mise.toml", name)
			}
		}
		if !found {
			t.Errorf("%s has no packaging step", name)
		}
	}
}

// GoReleaser refuses a changed working tree only in a real release, so a file
// that packaging changes would first show on release day. The package job
// checks the tree itself, after packaging, and prints what changed.
func TestPackageJobFailsWhenPackagingChangesTheTree(t *testing.T) {
	steps := ciJobNamed(t, "package").Steps
	packaged := -1
	for i, s := range steps {
		if s.Run == "make package" {
			packaged = i
		}
	}
	if packaged < 0 {
		t.Fatal("ci.yml's package job has no make package step")
	}
	for _, s := range steps[packaged+1:] {
		if !strings.Contains(s.Run, "git status --porcelain") {
			continue
		}
		if !strings.Contains(s.Run, "exit 1") || !strings.Contains(s.Run, "-n ") {
			t.Errorf("the tree check does not fail when git status prints something:\n%s", s.Run)
		}
		return
	}
	t.Error("ci.yml's package job does not run git status --porcelain after make package")
}

// tokenHolders returns the steps that are given a token of the workflow.
func tokenHolders(job ciShapeJob) []ciShapeStep {
	var out []ciShapeStep
	for _, s := range job.Steps {
		values := append(slices.Collect(maps.Values(s.Env)), slices.Collect(maps.Values(s.With))...)
		values = append(values, s.Run)
		if slices.ContainsFunc(values, tokenExpression.MatchString) {
			out = append(out, s)
		}
	}
	return out
}

// tokenExpression matches every way to name a token: secrets.X, secrets['X'],
// github.token and github['token'].
var tokenExpression = regexp.MustCompile(`\$\{\{[^}]*(\bsecrets\b|\bgithub\s*(\.\s*|\[\s*')token\b)`)

// A token given to an action arrives in with:, one given to a command in env:
// or in the command itself.
func TestTokenHoldersReadsWithAndRun(t *testing.T) {
	for _, step := range []string{
		"uses: a/b@c\n        with: {token: '${{ github.token }}'}",
		"uses: a/b@c\n        with: {password: '${{ secrets.GITHUB_TOKEN }}'}",
		"run: x\n        env: {T: '${{ secrets.GITHUB_TOKEN }}'}",
		"run: x ${{ github['token'] }}",
	} {
		var wf ciWorkflow
		if err := yaml.Unmarshal([]byte("jobs:\n  release:\n    steps:\n      - "+step+"\n"), &wf); err != nil {
			t.Fatal(err)
		}
		if got := tokenHolders(wf.Jobs["release"]); len(got) != 1 {
			t.Errorf("a step with a token is not seen:\n%s", step)
		}
	}
	plain := ciShapeJob{Steps: []ciShapeStep{{Run: "echo $X", With: map[string]string{"github_token": ""}, Env: map[string]string{"X": "${{ github.actor }}"}}}}
	if got := tokenHolders(plain); len(got) != 0 {
		t.Errorf("a step without a token is seen as a holder: %+v", got)
	}
}

func TestSDKJobs(t *testing.T) {
	for _, name := range []string{"sdk-checks", "sdk-languages", "sdk-docs"} {
		job := ciJobNamed(t, name)
		if job.Defaults.Run.WorkingDirectory != "sdk" {
			t.Errorf("%s defaults.run.working-directory = %q, want sdk", name, job.Defaults.Run.WorkingDirectory)
		}
		if job.Concurrency != nil {
			t.Errorf("%s sets a concurrency group; the workflow's covers it", name)
		}
	}
}

// Scenario: Local default (and CI uses docker)
func TestContainerEngineDefaults(t *testing.T) {
	for _, name := range []string{"sdk-checks", "sdk-languages", "sdk-docs"} {
		if got := ciJobNamed(t, name).Env["ENGINE"]; got != "docker" {
			t.Errorf("%s env ENGINE = %q, want docker", name, got)
		}
	}
	makefile, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`(?m)^ENGINE \?= podman$`).Match(makefile) {
		t.Fatal("Makefile does not default ENGINE to podman with ?=")
	}
}

// runs returns the commands of a job's steps, one per line.
func (j ciShapeJob) runs() []string {
	var out []string
	for _, s := range j.Steps {
		for _, line := range strings.Split(s.Run, "\n") {
			if line = strings.TrimSpace(line); line != "" {
				out = append(out, line)
			}
		}
	}
	return out
}

func keys[V any](m map[string]V) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}
