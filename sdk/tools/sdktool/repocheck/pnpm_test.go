package repocheck

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
)

// The checks in this file keep the JavaScript packages on pnpm with committed
// lockfiles (capability sdk-build-gates; switch-to-pnpm design D1 and D2, ADR-0020).

var typeScriptSDKs = []string{"typescript-fetch", "typescript-angular"}

// inGeneratedSDK reports a path inside one of the five generated SDK directories.
func inGeneratedSDK(path string) bool {
	for _, target := range sdkTargets {
		if strings.HasPrefix(path, target+"/") {
			return true
		}
	}
	return false
}

// trackedFiles lists the files git tracks under the repository root.
func trackedFiles(t *testing.T) []string {
	t.Helper()
	cmd := exec.Command("git", "ls-files", "-z")
	cmd.Dir = root()
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	return strings.Split(strings.TrimRight(string(out), "\x00"), "\x00")
}

// Every handwritten JavaScript package is its own pnpm project with a committed
// pnpm-lock.yaml; no npm lockfile or .npmrc is left (switch-to-pnpm design D2).
func TestNoNpmLockfiles(t *testing.T) {
	files := trackedFiles(t)
	have := map[string]bool{}
	for _, f := range files {
		have[f] = true
		switch filepath.Base(f) {
		case "package-lock.json", ".npmrc":
			t.Errorf("%s is tracked; JavaScript packages use pnpm (ADR-0020)", f)
		}
	}
	for _, f := range files {
		if filepath.Base(f) != "package.json" || f == "package.json" || inGeneratedSDK(f) {
			continue
		}
		dir := filepath.Dir(f)
		for _, want := range []string{"pnpm-lock.yaml", "pnpm-workspace.yaml"} {
			if !have[dir+"/"+want] {
				t.Errorf("%s has no tracked %s/%s", f, dir, want)
			}
		}
	}
}

// Scenarios: Locked versions; No lockfile inside the generated SDK
func TestTypeScriptGatesUseTheRootLockfile(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join(root(), "pnpm-workspace.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	var ws struct {
		Packages []string `yaml:"packages"`
	}
	if err := yaml.Unmarshal(raw, &ws); err != nil {
		t.Fatalf("pnpm-workspace.yaml: %v", err)
	}
	if !reflect.DeepEqual(ws.Packages, typeScriptSDKs) {
		t.Errorf("pnpm-workspace.yaml packages = %v, want exactly %v", ws.Packages, typeScriptSDKs)
	}

	lock, err := os.ReadFile(filepath.Join(root(), "pnpm-lock.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, sdk := range typeScriptSDKs {
		if !strings.Contains(string(lock), "\n  "+sdk+":\n") {
			t.Errorf("pnpm-lock.yaml has no importer %s", sdk)
		}
	}

	for _, f := range trackedFiles(t) {
		base := filepath.Base(f)
		if inGeneratedSDK(f) && (base == "pnpm-lock.yaml" || base == "package-lock.json") {
			t.Errorf("%s is tracked; the SDK lockfile is the root pnpm-lock.yaml", f)
		}
	}

	makefile, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range []string{"build-typescript-fetch", "build-typescript-angular"} {
		lines := strings.Join(recipe(string(makefile), target), "\n")
		if lines == "" {
			t.Errorf("Makefile has no target %s", target)
			continue
		}
		if !strings.Contains(lines, "--frozen-lockfile") {
			t.Errorf("%s does not install with --frozen-lockfile:\n%s", target, lines)
		}
		if strings.Contains(lines, "npm ") || strings.Contains(lines, "npx ") {
			t.Errorf("%s still calls npm or npx:\n%s", target, lines)
		}
	}
}
