package main

import (
	"strings"
	"testing"
)

// Spec service-cli, "Ingest validates its source argument": no source modules yet.
func TestIngestUnknownSource(t *testing.T) {
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr:\n%s", code, stderr)
	}
	if !strings.Contains(stderr, `"cve"`) || !strings.Contains(stderr, "unknown source") {
		t.Errorf("stderr should name cve as an unknown source:\n%s", stderr)
	}
}

// Spec service-cli: missing source argument.
func TestIngestMissingSource(t *testing.T) {
	code, _, stderr := runCLI(t, "ingest")
	if code != 2 || !strings.Contains(stderr, "Usage:") {
		t.Fatalf("exit code = %d, want 2 with usage; stderr:\n%s", code, stderr)
	}
}
