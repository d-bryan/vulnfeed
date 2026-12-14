package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
)

// The tests in this file check the committed API references against capability
// api-docs (add-api-docs design D4).

var references = []string{"docs/api/html/index.html", "docs/api/asciidoc/index.adoc"}

// Scenario: Primitive types are not cross-referenced
func TestAsciiDocReferenceDoesNotCrossReferencePrimitives(t *testing.T) {
	rel := "docs/api/asciidoc/index.adoc"
	b, err := os.ReadFile(filepath.Join(root(), rel))
	if err != nil {
		t.Fatalf("%s: %v", rel, err)
	}
	text := string(b)
	// The generator pads table cells; AsciiDoc collapses the spaces when rendered.
	if !regexp.MustCompile(`(?m)^\|[ \t]*List[ \t]+of[ \t]+string[ \t]*$`).MatchString(text) {
		t.Errorf("%s lacks the plain type %q", rel, "List of string")
	}
	for _, ref := range []string{"<<string>>", "<<String>>"} {
		if n := strings.Count(text, ref); n > 0 {
			t.Errorf("%s has %d cross-reference(s) %s, which no section defines", rel, n, ref)
		}
	}
}

// Scenarios: Both formats written; Probe endpoints documented
func TestReferencesDocumentEveryOperationOfThePinnedRelease(t *testing.T) {
	l, err := lock.Read(filepath.Join(root(), lock.Path))
	if err != nil {
		t.Fatal(err)
	}
	// The references show the spec's info.version. A workspace intake's
	// server tag (vX.Y.Z+<commit>) is not in them (MR-SDK-020).
	release := string(l.OpenAPI.InfoVersion)
	for _, rel := range references {
		b, err := os.ReadFile(filepath.Join(root(), rel))
		if err != nil {
			t.Fatalf("%s: %v", rel, err)
		}
		text := string(b)
		for _, want := range []string{"/healthz", "/readyz", "/v1/sources", "/v1/cves/batch", release} {
			if !strings.Contains(text, want) {
				t.Errorf("%s lacks %q", rel, want)
			}
		}
	}
}

// Since vulnfeed v0.1.1 (ADR-0022) a 503 means published data cannot be read;
// there is no database.
func TestErrorsSectionDescribesStorageNotADatabase(t *testing.T) {
	for _, f := range []string{"docs/asciidoc/includes/errors.adoc", "docs/specs/SPEC-004-api-docs.md"} {
		b, err := os.ReadFile(filepath.Join(root(), f))
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(strings.ToLower(string(b)), "database") {
			t.Errorf("%s still describes a database", f)
		}
	}
}
