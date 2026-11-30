package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestUnknownSubcommandIsAUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"nope"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(errOut.String(), "usage: sdktool") {
		t.Fatalf("stderr = %q, want a usage line", errOut.String())
	}
}

func TestNoSubcommandIsAUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
}

func TestWorkflowLintIsDispatched(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"workflow-lint", "-dir", t.TempDir()}, &out, &errOut)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr %q", code, errOut.String())
	}
}

func TestDriftWithoutPathsIsAUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	code := run([]string{"drift"}, &out, &errOut)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.HasPrefix(errOut.String(), "sdktool drift: ") {
		t.Fatalf("stderr = %q, want it to name the subcommand", errOut.String())
	}
}
