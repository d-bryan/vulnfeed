package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Scenarios: Release pin at release time; Dirty workspace intake at release time
func TestPrepRefusesAnythingButACleanWorkspaceIntakeAndChangesNothing(t *testing.T) {
	for name, c := range map[string]struct{ from, to, want string }{
		"release": {"source: workspace", "source: release", "only a workspace intake"},
		"local":   {"source: workspace", "source: local", "only a workspace intake"},
		"dirty":   {"source: workspace", "source: workspace, dirty: true", "is dirty"},
	} {
		t.Run(name, func(t *testing.T) {
			r := toolRepo(t, envOld, strings.Replace(lockOld, c.from, c.to, 1), "# Changelog\n\n## Unreleased\n\n### API changes\n", "0.0.9", "")
			_, err := Prep(r, "0.1.0", "2026-12-01")
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Fatalf("Prep = %v, want a refusal saying %q", err, c.want)
			}
			if v, _ := os.ReadFile(filepath.Join(r.Root, "VERSION")); string(v) != "0.0.9\n" {
				t.Fatalf("VERSION = %q", v)
			}
			if got := read(t, r.Root); got != "# Changelog\n\n## Unreleased\n\n### API changes\n" {
				t.Fatalf("CHANGELOG.md changed:\n%s", got)
			}
		})
	}
}

func TestInvalidVersionIsRefused(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "", "0.0.9", "")
	if _, err := Prep(r, "0.1", "2026-12-01"); err == nil {
		t.Fatal("Prep accepted 0.1")
	}
}

// Scenario: Preparing 0.1.0
func TestFirstReleaseAddsItsHeadingAndVersion(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "", "0.0.9", "")
	if _, err := Prep(r, "0.1.0", "2026-12-01"); err != nil {
		t.Fatal(err)
	}
	want := "# Changelog\n\n## 0.1.0 - 2026-12-01\n\nFirst release, generated from `d-bryan/vulnfeed` v0.1.0.\n"
	if got := read(t, r.Root); got != want {
		t.Fatalf("CHANGELOG.md =\n%s\nwant\n%s", got, want)
	}
	if v, _ := os.ReadFile(filepath.Join(r.Root, "VERSION")); string(v) != "0.1.0\n" {
		t.Fatalf("VERSION = %q", v)
	}
	// Running the changelog command afterwards changes nothing.
	if err := ChangelogTooling(r); err != nil || read(t, r.Root) != want {
		t.Fatalf("changelog after prep:\n%s", read(t, r.Root))
	}
}

func TestUnreleasedIsRenamed(t *testing.T) {
	env := strings.Replace(envOld, "v7.25.0", "v7.26.0", 1)
	r := toolRepo(t, env, lockOld, "# Changelog\n\n## Unreleased\n\n### API changes (server v0.2.0, from v0.1.0)\n\n- added a field\n\n## 0.1.0 - 2026-12-01\n", "0.1.0", "sdk/v0.1.0")
	if _, err := Prep(r, "0.2.0", "2026-12-10"); err != nil {
		t.Fatal(err)
	}
	want := "# Changelog\n\n## 0.2.0 - 2026-12-10\n\n### API changes (server v0.2.0, from v0.1.0)\n\n- added a field\n\n### Tooling\n\n- openapi-generator 7.25.0 to 7.26.0\n\n## 0.1.0 - 2026-12-01\n"
	if got := read(t, r.Root); got != want {
		t.Fatalf("CHANGELOG.md =\n%s\nwant\n%s", got, want)
	}
	if err := ChangelogTooling(r); err != nil || read(t, r.Root) != want {
		t.Fatalf("changelog after prep:\n%s", read(t, r.Root))
	}
}

// Scenario: After preparation
func TestPrepRunsNoTagCommand(t *testing.T) {
	r := toolRepo(t, envOld, lockOld, "", "0.0.9", "")
	if _, err := Prep(r, "0.1.0", "2026-12-01"); err != nil {
		t.Fatal(err)
	}
	for _, c := range r.R.(interface{ Calls() []string }).Calls() {
		if strings.Contains(c, " tag ") && !strings.Contains(c, "--list") || strings.Contains(c, " push") {
			t.Fatalf("Prep ran %q", c)
		}
	}
}
