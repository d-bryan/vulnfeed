package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const readme = "# vulnfeed-sdk\n\n## Compatibility\n\n<!-- compat:start -->\nold table\n<!-- compat:end -->\n\nMore text.\n"

// compatRepo writes the files compat reads, every SDK at version.
func compatRepo(t *testing.T, version string) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"VERSION":            "0.1.0\n",
		"README.md":          readme,
		"tools/versions.env": "OPENAPI_GENERATOR_IMAGE=docker.io/openapitools/openapi-generator-cli:v7.25.0\n",
		"spec/spec.lock": `server: {repo: d-bryan/vulnfeed, source: release, tag: v0.1.0, commit: "efc6"}
openapi: {path: spec/upstream/openapi.yaml, sha256: "aaaa", info_version: "0.1.0"}
`,
		"sdks/typescript-fetch/package.json":   `{"name": "@d-bryan/vulnfeed-sdk-fetch", "version": "` + version + `"}`,
		"sdks/typescript-angular/package.json": `{"name": "@d-bryan/vulnfeed-sdk-angular", "version": "` + version + `", "peerDependencies": {"@angular/core": "^22.0.0", "rxjs": "^7.4.0"}}`,
		"sdks/go/go.mod":                       "module github.com/d-bryan/vulnfeed-sdk/sdks/go\n\ngo 1.23\n",
		"sdks/go/README.md":                    "- API version: 0.1.0\n- Package version: " + version + "\n",
		"sdks/java/pom.xml":                    "<project>\n  <artifactId>vulnfeed-sdk</artifactId>\n  <version>" + version + "</version>\n  <properties>\n    <maven.compiler.source>11</maven.compiler.source>\n  </properties>\n  <dependency><version>2.21.5</version></dependency>\n</project>\n",
		"sdks/python/pyproject.toml":           "[project]\nname = \"vulnfeed_sdk\"\nversion = \"" + version + "\"\nrequires-python = \">=3.10\"\n",
	}
	for rel, body := range files {
		write(t, root, rel, body)
	}
	return root
}

// Scenarios: Table after a release prep; Java minimum
func TestCompatWritesFiveRows(t *testing.T) {
	root := compatRepo(t, "0.1.0")
	if err := Compat(root); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(root, "README.md"))
	text := string(b)
	want := []string{
		"| typescript-fetch | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | not declared |",
		"| typescript-angular | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Angular ^22.0.0 |",
		"| go | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Go 1.23 |",
		"| java | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Java 11 |",
		"| python | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Python >=3.10 |",
	}
	for _, row := range want {
		if !strings.Contains(text, row) {
			t.Errorf("README lacks row %q:\n%s", row, text)
		}
	}
	if strings.Contains(text, "old table") || !strings.HasSuffix(text, "<!-- compat:end -->\n\nMore text.\n") {
		t.Fatalf("README outside the markers changed or the old table stayed:\n%s", text)
	}
	before := text
	if err := Compat(root); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "README.md")); string(b) != before {
		t.Fatal("a second run changed README.md")
	}
}

// Scenario: End marker deleted
func TestMissingMarkerLeavesReadmeUnchanged(t *testing.T) {
	root := compatRepo(t, "0.1.0")
	broken := strings.Replace(readme, "<!-- compat:end -->\n", "", 1)
	write(t, root, "README.md", broken)
	if err := Compat(root); err == nil || !strings.Contains(err.Error(), "compat:end") {
		t.Fatalf("Compat = %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "README.md")); string(b) != broken {
		t.Fatal("README.md changed")
	}
}

// Scenario: Stale Python version
func TestStaleSDKVersionIsNamed(t *testing.T) {
	root := compatRepo(t, "0.1.0")
	write(t, root, "sdks/python/pyproject.toml", "[project]\nversion = \"0.0.9\"\nrequires-python = \">=3.10\"\n")
	err := Compat(root)
	if err == nil || !strings.Contains(err.Error(), "python") || !strings.Contains(err.Error(), "0.0.9") {
		t.Fatalf("Compat = %v", err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "README.md")); string(b) != readme {
		t.Fatal("README.md changed")
	}
}
