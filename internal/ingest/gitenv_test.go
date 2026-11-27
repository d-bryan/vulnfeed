package ingest

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// dockerfileGitEnv is the git environment of the ingest image
// (Dockerfile, ingest stage ENV; add-cve-module D15).
var dockerfileGitEnv = map[string]string{
	"GIT_CONFIG_NOSYSTEM": "1",
	"GIT_CONFIG_GLOBAL":   "/dev/null",
	"GIT_ATTR_NOSYSTEM":   "1",
	"GIT_CONFIG_COUNT":    "2",
	"GIT_CONFIG_KEY_0":    "core.fsmonitor",
	"GIT_CONFIG_VALUE_0":  "false",
	"GIT_CONFIG_KEY_1":    "core.hooksPath",
	"GIT_CONFIG_VALUE_1":  "/dev/null",
}

// withGitEnv lets a test change the git variables and restores them, and
// Go's default transport, when it ends.
func withGitEnv(t *testing.T) {
	t.Helper()
	withFetchTimeouts(t, idleTimeout, headerTimeout)
	for k := range dockerfileGitEnv {
		t.Setenv(k, "") // restored when the test ends
		if err := os.Unsetenv(k); err != nil {
			t.Fatal(err)
		}
	}
}

// Spec ingest-runs, "Git runs without system, global or artifact hooks"
// (harden-ingest-fetch design D5): ingest sets the image's eight variables,
// with the image's values, replacing what the user set.
func TestSetUpstreamSettingsGitEnv(t *testing.T) {
	withGitEnv(t)
	t.Setenv("GIT_CONFIG_COUNT", "3")
	t.Setenv("GIT_CONFIG_GLOBAL", "/home/someone/.gitconfig")
	if err := SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	for k, want := range dockerfileGitEnv {
		if got, ok := os.LookupEnv(k); !ok || got != want {
			t.Errorf("%s = %q (set %v), want %q", k, got, ok, want)
		}
	}
	got := map[string]string{}
	for _, kv := range GitEnv() {
		k, v, _ := strings.Cut(kv, "=")
		got[k] = v
	}
	if len(got) != len(dockerfileGitEnv) {
		t.Errorf("GitEnv has %d variables, want %d: %v", len(got), len(dockerfileGitEnv), got)
	}
	for k, want := range dockerfileGitEnv {
		if got[k] != want {
			t.Errorf("GitEnv %s = %q, want %q", k, got[k], want)
		}
	}
}

// Spec ingest-runs, "Git runs without system, global or artifact hooks":
// scenario "Host binary run". A git process started after
// SetUpstreamSettings ignores the user's global configuration and forces
// core.fsmonitor and core.hooksPath over the repository's own.
func TestGitHonoursIngestEnv(t *testing.T) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		t.Skip("git is not on PATH")
	}
	withGitEnv(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	writeFile(t, filepath.Join(home, ".gitconfig"), "[core]\n\thooksPath = "+filepath.Join(home, "hooks")+"\n[user]\n\tname = global-user\n")

	repo := filepath.Join(t.TempDir(), "repo")
	if out, err := exec.Command(gitPath, "init", "-q", repo).CombinedOutput(); err != nil { //nolint:gosec // G204: git from PATH, test-made path
		t.Fatalf("git init: %v\n%s", err, out)
	}
	cfg := filepath.Join(repo, ".git", "config")
	b, err := os.ReadFile(cfg) //nolint:gosec // G304: the test's own repository
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, cfg, string(b)+"[core]\n\tfsmonitor = "+filepath.Join(repo, "fsmonitor.sh")+"\n\thooksPath = "+filepath.Join(repo, "hooks")+"\n")

	gitGet := func(key string) (string, bool) {
		t.Helper()
		var out bytes.Buffer
		cmd := exec.Command(gitPath, "-C", repo, "config", "--get", key) //nolint:gosec // G204: git from PATH, test-chosen key
		cmd.Stdout = &out
		err := cmd.Run()
		return strings.TrimSpace(out.String()), err == nil
	}
	// Before: the repository's and the user's settings apply.
	if v, _ := gitGet("core.hooksPath"); v != filepath.Join(repo, "hooks") {
		t.Fatalf("before ingest, core.hooksPath = %q, want the repository's", v)
	}
	if v, _ := gitGet("user.name"); v != "global-user" {
		t.Fatalf("before ingest, user.name = %q, want the global configuration's", v)
	}

	if err := SetUpstreamSettings(""); err != nil {
		t.Fatal(err)
	}
	for key, want := range map[string]string{"core.fsmonitor": "false", "core.hooksPath": "/dev/null"} {
		if v, ok := gitGet(key); !ok || v != want {
			t.Errorf("%s = %q, want %q", key, v, want)
		}
	}
	if v, ok := gitGet("user.name"); ok {
		t.Errorf("user.name = %q: git read the global configuration", v)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil { //nolint:gosec // G703: a path under t.TempDir
		t.Fatal(err)
	}
}
