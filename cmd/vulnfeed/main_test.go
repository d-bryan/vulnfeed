package main

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runCLI runs the CLI in-process with captured output.
func runCLI(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	// ingest replaces http.DefaultTransport, with the configured proxy on
	// it (harden-ingest-fetch design D1); later tests get the one they had.
	tr := http.DefaultTransport
	t.Cleanup(func() { http.DefaultTransport = tr })
	var out, errb bytes.Buffer
	code = run(t.Context(), args, &out, &errb)
	return code, out.String(), errb.String()
}

// Spec service-cli, "One binary with three subcommands": subcommands are
// listed (four since add-goreleaser added version).
func TestHelpListsSubcommands(t *testing.T) {
	code, stdout, _ := runCLI(t, "--help")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	for _, sub := range []string{"serve", "ingest", "spec", "version"} {
		if !strings.Contains(stdout, sub) {
			t.Errorf("--help output does not list %q:\n%s", sub, stdout)
		}
	}
}

// Spec service-cli, "One binary with three subcommands": exactly serve,
// ingest, spec and version; no cobra completion or help subcommand.
func TestOnlyFourSubcommands(t *testing.T) {
	var names []string
	for _, c := range newRootCmd(newLogger(&strings.Builder{})).Commands() {
		if c.IsAvailableCommand() {
			names = append(names, c.Name())
		}
	}
	if got := strings.Join(names, " "); got != "ingest serve spec version" {
		t.Errorf("subcommands = %q, want \"ingest serve spec version\"", got)
	}
	code, stdout, _ := runCLI(t, "--help")
	if code != 0 || strings.Contains(stdout, "completion") || strings.Contains(stdout, "\n  help") {
		t.Errorf("--help should list only serve, ingest, spec and version (exit %d):\n%s", code, stdout)
	}
}

// Spec service-cli, "One binary with three subcommands": unknown subcommand.
func TestUnknownSubcommand(t *testing.T) {
	code, _, stderr := runCLI(t, "frobnicate")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "frobnicate") || !strings.Contains(stderr, "Usage:") {
		t.Errorf("stderr should name the command and print usage:\n%s", stderr)
	}
}

// Spec service-config, "Stale threshold setting" and "Ingest proxy setting":
// an invalid value is a usage error (exit 2) that names the setting and
// never repeats proxy credentials.
func TestInvalidIngestSettingsExit2(t *testing.T) {
	for _, tc := range []struct{ env, value, name string }{
		{"VULNFEED_STALE_AFTER", "7d", "stale_after"},
		{"VULNFEED_INGEST_HTTP_PROXY", "ftp://user:secret@proxy", "ingest.http_proxy"},
		// Spec service-config, "CVE feed switches" and "CVE stale threshold setting".
		{"VULNFEED_SOURCES_CVE_NVD", "maybe", "sources.cve.nvd"},
		{"VULNFEED_SOURCES_CVE_STALE_AFTER", "0s", "sources.cve.stale_after"},
		// Spec service-config, "CPE feed switches" and "CPE stale threshold setting".
		{"VULNFEED_SOURCES_CPE_VULS", "maybe", "sources.cpe.vuls"},
		{"VULNFEED_SOURCES_CPE_STALE_AFTER", "0s", "sources.cpe.stale_after"},
		// Spec service-config, "MSRC source switch", "MSRC data ref setting"
		// and "MSRC stale threshold setting".
		{"VULNFEED_SOURCES_MSRC_ENABLED", "maybe", "sources.msrc.enabled"},
		{"VULNFEED_SOURCES_MSRC_REF", "../main", "sources.msrc.ref"},
		{"VULNFEED_SOURCES_MSRC_STALE_AFTER", "0s", "sources.msrc.stale_after"},
		// Spec service-config, "OVAL release lists" and "OVAL stale
		// threshold setting".
		{"VULNFEED_SOURCES_OVAL_DEBIAN", "bookworm", "sources.oval.debian"},
		{"VULNFEED_SOURCES_OVAL_SUSE_OPENSUSE_LEAP", "../16.0", "sources.oval.suse.opensuse-leap"},
		{"VULNFEED_SOURCES_OVAL_STALE_AFTER", "-1h", "sources.oval.stale_after"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.env, tc.value)
			code, _, stderr := runCLI(t, "serve")
			if code != 2 {
				t.Fatalf("exit code = %d, want 2", code)
			}
			if !strings.Contains(stderr, tc.name) || strings.Contains(stderr, "secret") {
				t.Errorf("stderr should name %s without credentials:\n%s", tc.name, stderr)
			}
		})
	}
}

// Spec service-config, "Amazon Linux 1 is refused": scenario "Amazon Linux
// 1 in the file" (harden-ingest-fetch design D9): exit 2, naming the
// setting and the reason.
func TestAmazonLinux1InFileExit2(t *testing.T) {
	t.Setenv("VULNFEED_SOURCES_OVAL_AMAZON", "")
	path := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(path, []byte("sources:\n  oval:\n    amazon: [\"2023\", \"1\"]\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, sub := range []string{"ingest", "serve"} {
		args := []string{"--config", path, sub}
		if sub == "ingest" {
			args = append(args, "oval")
		}
		code, _, stderr := runCLI(t, args...)
		if code != 2 {
			t.Fatalf("%s: exit code = %d, want 2; stderr:\n%s", sub, code, stderr)
		}
		if !strings.Contains(stderr, "sources.oval.amazon") || !strings.Contains(stderr, "plain HTTP") {
			t.Errorf("%s: stderr should name sources.oval.amazon and plain HTTP:\n%s", sub, stderr)
		}
	}
}

// Spec service-cli: running with no subcommand prints usage and is a usage error.
func TestNoSubcommand(t *testing.T) {
	code, _, stderr := runCLI(t)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr, "Usage:") {
		t.Errorf("stderr should print usage:\n%s", stderr)
	}
}
