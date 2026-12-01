package repocheck

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Prism runs from its npm package, pinned by test/prism/pnpm-lock.yaml (ADR-0018,
// ADR-0020); tools/versions.env records the same version.
func TestPrismVersionMatchesPackageJSON(t *testing.T) {
	env, err := os.ReadFile(filepath.Join(root(), "tools", "versions.env"))
	if err != nil {
		t.Fatal(err)
	}
	vars := envFile(env)
	if _, ok := vars["PRISM_IMAGE"]; ok {
		t.Error("tools/versions.env still has PRISM_IMAGE; Prism runs from npm (ADR-0018)")
	}
	raw, err := os.ReadFile(filepath.Join(root(), "test", "prism", "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatalf("test/prism/package.json: %v", err)
	}
	got := pkg.Dependencies["@stoplight/prism-cli"]
	if got == "" || got != vars["PRISM_VERSION"] {
		t.Fatalf("test/prism/package.json pins @stoplight/prism-cli %q, tools/versions.env PRISM_VERSION is %q; they must be equal and exact", got, vars["PRISM_VERSION"])
	}
	if _, err := os.Stat(filepath.Join(root(), "test", "prism", "pnpm-lock.yaml")); err != nil {
		t.Fatalf("test/prism/pnpm-lock.yaml: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root(), "test", "prism", "package-lock.json")); err == nil {
		t.Fatal("test/prism/package-lock.json still exists; Prism is pinned by pnpm-lock.yaml (ADR-0020)")
	}
}
