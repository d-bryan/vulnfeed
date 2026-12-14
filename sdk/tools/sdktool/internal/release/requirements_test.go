package release

import (
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

// The tests in this file cover capability changelog, "Requirement changes in
// the changelog" (ADR-0024).

// requirement renders one requirement of a capability file.
func requirement(title, text string) string {
	return "### Requirement: " + title + "\n" + text + "\n\n#### Scenario: Example\n- **WHEN** it runs\n- **THEN** it works\n\n"
}

// capabilityFile renders a capability file with the given requirements.
func capabilityFile(name string, requirements ...string) string {
	return "# " + name + "\n\n## Purpose\n\nWhat " + name + " covers.\n\n## Requirements\n\n" + strings.Join(requirements, "")
}

// withRequirements writes the working tree's capability files and makes the
// fake answer with the tag's copies; a capability missing from atTag did not
// exist at the tag.
func withRequirements(t *testing.T, r Repo, tag string, atTag, current map[string]string) {
	t.Helper()
	for name, text := range current {
		write(t, r.Root, "docs/requirements/"+name+".md", text)
	}
	f := r.R.(*run.Fake)
	var listing []string
	for name, text := range atTag {
		path := "docs/requirements/" + name + ".md"
		listing = append(listing, path)
		f.On("git -C "+r.Root+" show "+tag+":./"+path, []byte(text), nil)
	}
	f.On("git -C "+r.Root+" ls-tree --name-only "+tag+" docs/requirements/", []byte(strings.Join(listing, "\n")+"\n"), nil)
}

var (
	typedErrors   = requirement("Typed error access", "Each generated SDK SHALL offer one way to read a problem.")
	readableGo    = requirement("Readable Go error text", "The Go SDK's error text SHALL hold the title and detail.")
	userAgent     = requirement("Project user agent", "Each SDK SHALL send its user agent.")
	brokenLinks   = requirement("No broken internal links", "The references SHALL have no broken link.")
	bothFormats   = requirement("Both formats written", "make docs SHALL write HTML and AsciiDoc.")
	pipelineRuns  = requirement("CI runs on pull requests", "CI SHALL run on pull requests into master.")
	pipelineLints = requirement("CI lints workflows", "CI SHALL lint its workflows.")
)

// Scenario: Requirement added
func TestRequirementAddedIsListed(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "0.1.1", "sdk/v0.1.0")
	withRequirements(t, r, "sdk/v0.1.0",
		map[string]string{"sdk-customization": capabilityFile("sdk-customization", userAgent)},
		map[string]string{"sdk-customization": capabilityFile("sdk-customization", userAgent, readableGo)})
	want := "### Requirements\n\n- sdk-customization: \"Readable Go error text\" added\n\n"
	if got := changes(t, r); !strings.Contains(got, want) {
		t.Fatalf("Changes =\n%s\nwant it to hold\n%s", got, want)
	}
}

// Scenario: Requirement changed
func TestRequirementChangedIsListed(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "0.1.1", "sdk/v0.1.0")
	changed := strings.Replace(typedErrors, "one way", "one documented way", 1)
	withRequirements(t, r, "sdk/v0.1.0",
		map[string]string{"sdk-generation": capabilityFile("sdk-generation", typedErrors)},
		map[string]string{"sdk-generation": capabilityFile("sdk-generation", changed)})
	want := "### Requirements\n\n- sdk-generation: \"Typed error access\" changed\n\n"
	if got := changes(t, r); !strings.Contains(got, want) {
		t.Fatalf("Changes =\n%s\nwant it to hold\n%s", got, want)
	}
}

// Scenario: Requirement removed
func TestRequirementRemovedIsListed(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "0.1.1", "sdk/v0.1.0")
	withRequirements(t, r, "sdk/v0.1.0",
		map[string]string{"api-docs": capabilityFile("api-docs", bothFormats, brokenLinks)},
		map[string]string{"api-docs": capabilityFile("api-docs", bothFormats)})
	want := "### Requirements\n\n- api-docs: \"No broken internal links\" removed\n\n"
	if got := changes(t, r); !strings.Contains(got, want) {
		t.Fatalf("Changes =\n%s\nwant it to hold\n%s", got, want)
	}
}

// Scenario: Tooling capability not listed
func TestToolingCapabilityIsNotListed(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "0.1.1", "sdk/v0.1.0")
	withRequirements(t, r, "sdk/v0.1.0",
		map[string]string{"ci-pipeline": capabilityFile("ci-pipeline", pipelineRuns)},
		map[string]string{"ci-pipeline": capabilityFile("ci-pipeline", pipelineRuns, pipelineLints)})
	if got := changes(t, r); strings.Contains(got, "### Requirements") || !strings.HasPrefix(got, "No API, requirement or tooling change") {
		t.Fatalf("Changes =\n%s", got)
	}
}

// A capability added after the tag lists each of its requirements as added.
func TestNewCapabilityListsEveryRequirement(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "0.1.1", "sdk/v0.1.0")
	withRequirements(t, r, "sdk/v0.1.0",
		map[string]string{},
		map[string]string{"sdk-scenarios": capabilityFile("sdk-scenarios", typedErrors, userAgent)})
	want := "### Requirements\n\n- sdk-scenarios: \"Typed error access\" added\n- sdk-scenarios: \"Project user agent\" added\n\n"
	if got := changes(t, r); !strings.Contains(got, want) {
		t.Fatalf("Changes =\n%s\nwant it to hold\n%s", got, want)
	}
}

// Requirements come before Tooling.
func TestRequirementsComeBeforeTooling(t *testing.T) {
	env := strings.Replace(envOld, "v7.25.0", "v7.26.0", 1)
	r := toolRepo(t, env, lockOld, "0.1.1", "sdk/v0.1.0")
	withRequirements(t, r, "sdk/v0.1.0",
		map[string]string{"sdk-customization": capabilityFile("sdk-customization", userAgent)},
		map[string]string{"sdk-customization": capabilityFile("sdk-customization", userAgent, readableGo)})
	want := "### Requirements\n\n- sdk-customization: \"Readable Go error text\" added\n\n" +
		"### Tooling\n\n- openapi-generator 7.25.0 to 7.26.0\n\n"
	if got := changes(t, r); !strings.Contains(got, want) {
		t.Fatalf("Changes =\n%s\nwant it to hold\n%s", got, want)
	}
}
