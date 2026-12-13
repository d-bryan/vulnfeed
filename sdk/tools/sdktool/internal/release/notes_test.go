package release

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

const notesChangelog = `# Changelog

## 0.1.3 - 2026-12-11

### API changes (server v0.1.1, from v0.1.1)

No changes detected

### Tooling

- vulnfeed serve image digest c144da551068 to 3c3453ce51f6

## 0.1.2 - 2026-12-10

### API changes (server v0.1.1, from v0.1.0)
`

const onMaster = "git -C %s merge-base --is-ancestor HEAD origin/master"

// notesRepo is a checkout with VERSION and CHANGELOG.md whose HEAD is on
// origin/master unless notOnMaster says otherwise.
func notesRepo(t *testing.T, version, changelog string, notOnMaster error) Repo {
	t.Helper()
	root := t.TempDir()
	for name, body := range map[string]string{"VERSION": version + "\n", "CHANGELOG.md": changelog} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	f := run.NewFake()
	f.On(strings.Replace(onMaster, "%s", root, 1), nil, notOnMaster)
	return Repo{Root: root, R: f}
}

// Scenario: Prepared release
func TestNotesAreTheVersionsChangelogSection(t *testing.T) {
	got, err := Notes(notesRepo(t, "0.1.3", notesChangelog, nil), "sdk/v0.1.3")
	if err != nil {
		t.Fatal(err)
	}
	want := "### API changes (server v0.1.1, from v0.1.1)\n\nNo changes detected\n\n### Tooling\n\n- vulnfeed serve image digest c144da551068 to 3c3453ce51f6\n"
	if got != want {
		t.Fatalf("Notes =\n%q\nwant\n%q", got, want)
	}
}

// Scenario: Tag before release-prep
func TestNotesRefuseATagVersionDoesNotMatch(t *testing.T) {
	_, err := Notes(notesRepo(t, "0.1.0", notesChangelog, nil), "sdk/v0.1.1")
	if err == nil || !strings.Contains(err.Error(), "0.1.0") || !strings.Contains(err.Error(), "sdk/v0.1.1") {
		t.Fatalf("Notes = %v, want a refusal naming both versions", err)
	}
}

// Scenario: Tag not on master
func TestNotesRefuseACommitOffMaster(t *testing.T) {
	_, err := Notes(notesRepo(t, "0.1.3", notesChangelog, errors.New("exit status 1")), "sdk/v0.1.3")
	if err == nil || !strings.Contains(err.Error(), "not on master") {
		t.Fatalf("Notes = %v, want a refusal saying the commit is not on master", err)
	}
}

// Scenario: No changelog section
func TestNotesRefuseAMissingSection(t *testing.T) {
	_, err := Notes(notesRepo(t, "0.1.4", strings.Replace(notesChangelog, "0.1.3", "0.1.4-rc", 1), nil), "sdk/v0.1.4")
	if err == nil || !strings.Contains(err.Error(), "CHANGELOG.md") {
		t.Fatalf("Notes = %v, want a refusal naming CHANGELOG.md", err)
	}
}

func TestNotesRefuseATagThatIsNotAVersion(t *testing.T) {
	for _, tag := range []string{"0.1.3", "v0.1.3", "sdk/v0.1", "sdk/v0.1.3-rc1", "sdk/go/v0.1.3", "release-1"} {
		if _, err := Notes(notesRepo(t, "0.1.3", notesChangelog, nil), tag); err == nil {
			t.Errorf("Notes accepted tag %q", tag)
		}
	}
}

func TestNotesRefuseAnEmptySection(t *testing.T) {
	cl := "# Changelog\n\n## 0.1.3 - 2026-12-11\n\n## 0.1.2 - 2026-12-10\n\nsomething\n"
	if _, err := Notes(notesRepo(t, "0.1.3", cl, nil), "sdk/v0.1.3"); err == nil || !strings.Contains(err.Error(), "CHANGELOG.md") {
		t.Fatalf("Notes = %v, want a refusal naming CHANGELOG.md", err)
	}
}
