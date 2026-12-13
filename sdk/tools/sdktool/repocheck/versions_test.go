package repocheck

import (
	"bufio"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// miseKeys maps each mise.toml tool to its line in tools/versions.env.
var miseKeys = map[string]string{
	"go":     "GO_VERSION",
	"java":   "JDK_VERSION",
	"maven":  "MAVEN_VERSION",
	"node":   "NODE_VERSION",
	"pnpm":   "PNPM_VERSION",
	"python": "PYTHON_VERSION",
}

// envFile parses KEY=value lines, skipping comments and blank lines.
func envFile(data []byte) map[string]string {
	out := map[string]string{}
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			out[k] = v
		}
	}
	return out
}

// miseTools parses `name = "version"` lines of the [tools] table.
func miseTools(data []byte) map[string]string {
	out := map[string]string{}
	inTools := false
	s := bufio.NewScanner(bytes.NewReader(data))
	for s.Scan() {
		line := strings.TrimSpace(s.Text())
		if i := strings.Index(line, "#"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if strings.HasPrefix(line, "[") {
			inTools = line == "[tools]"
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok && inTools {
			out[strings.TrimSpace(k)] = strings.Trim(strings.TrimSpace(v), `"`)
		}
	}
	return out
}

func TestVersionsEnvMatchesMise(t *testing.T) {
	env, err := os.ReadFile(filepath.Join(root(), "tools", "versions.env"))
	if err != nil {
		t.Fatal(err)
	}
	mise, err := os.ReadFile(filepath.Join(root(), "mise.toml"))
	if err != nil {
		t.Fatal(err)
	}
	versions, tools := envFile(env), miseTools(mise)
	if len(tools) == 0 {
		t.Fatal("mise.toml lists no tools")
	}
	for tool, want := range tools {
		key, ok := miseKeys[tool]
		if !ok {
			t.Errorf("mise.toml tool %q has no tools/versions.env key; add it to miseKeys and versions.env", tool)
			continue
		}
		if got := versions[key]; got != want {
			t.Errorf("tools/versions.env %s=%q, mise.toml %s=%q", key, got, tool, want)
		}
	}
	for tool := range miseKeys {
		if _, ok := tools[tool]; !ok {
			t.Errorf("mise.toml has no %s; every toolchain in miseKeys is pinned there", tool)
		}
	}
}

// The root package.json pins the same pnpm as tools/versions.env (switch-to-pnpm design D4).
func TestPackageManagerMatchesPnpmVersion(t *testing.T) {
	env, err := os.ReadFile(filepath.Join(root(), "tools", "versions.env"))
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(filepath.Join(root(), "package.json"))
	if err != nil {
		t.Fatal(err)
	}
	var pkg struct {
		PackageManager string `json:"packageManager"`
	}
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatalf("package.json: %v", err)
	}
	want := "pnpm@" + envFile(env)["PNPM_VERSION"]
	if want == "pnpm@" || pkg.PackageManager != want {
		t.Fatalf("package.json packageManager = %q, want %q from tools/versions.env PNPM_VERSION", pkg.PackageManager, want)
	}
}

func TestVersionsCheckDetectsADifference(t *testing.T) {
	versions := envFile([]byte("GO_VERSION=1.27.3\n"))
	tools := miseTools([]byte("[tools]\ngo = \"1.27.4\"  # comment\n"))
	if versions[miseKeys["go"]] == tools["go"] {
		t.Fatal("a version difference went unnoticed")
	}
}
