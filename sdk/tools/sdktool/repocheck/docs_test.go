package repocheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
)

// The tests in this file check the committed API references against capability
// api-docs (add-api-docs design D4).

var references = []string{"docs/api/html/index.html", "docs/api/asciidoc/index.adoc"}

// Scenarios: Both formats written; Probe endpoints documented
func TestReferencesDocumentEveryOperationOfThePinnedRelease(t *testing.T) {
	l, err := lock.Read(filepath.Join(root(), lock.Path))
	if err != nil {
		t.Fatal(err)
	}
	release := strings.TrimPrefix(l.Server.Tag, "v")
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
