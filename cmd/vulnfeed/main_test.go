package main

import (
	"bytes"
	"strings"
	"testing"
)

// runCLI runs the CLI in-process with captured output.
func runCLI(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errb bytes.Buffer
	code = run(t.Context(), args, &out, &errb)
	return code, out.String(), errb.String()
}

// Spec service-cli, "One binary with three subcommands": subcommands are listed.
func TestHelpListsSubcommands(t *testing.T) {
	code, stdout, _ := runCLI(t, "--help")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}
	for _, sub := range []string{"serve", "ingest", "spec"} {
		if !strings.Contains(stdout, sub) {
			t.Errorf("--help output does not list %q:\n%s", sub, stdout)
		}
	}
}

// Spec service-cli, "One binary with three subcommands": exactly serve,
// ingest and spec; no cobra completion or help subcommand.
func TestOnlyThreeSubcommands(t *testing.T) {
	var names []string
	for _, c := range newRootCmd(newLogger(&strings.Builder{})).Commands() {
		if c.IsAvailableCommand() {
			names = append(names, c.Name())
		}
	}
	if got := strings.Join(names, " "); got != "ingest serve spec" {
		t.Errorf("subcommands = %q, want \"ingest serve spec\"", got)
	}
	code, stdout, _ := runCLI(t, "--help")
	if code != 0 || strings.Contains(stdout, "completion") || strings.Contains(stdout, "\n  help") {
		t.Errorf("--help should list only serve, ingest and spec (exit %d):\n%s", code, stdout)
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
