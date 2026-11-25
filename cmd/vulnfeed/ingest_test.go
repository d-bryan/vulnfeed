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

// withKnownSource registers a source name for the duration of a test.
func withKnownSource(t *testing.T, name string) {
	t.Helper()
	saved := knownSources
	knownSources = append([]string{name}, saved...)
	t.Cleanup(func() { knownSources = saved })
}

// Nothing listens on port 1; connect_timeout bounds the attempt.
const unreachableIngestDSN = "postgres://vulnfeed_ingest:s3cret@127.0.0.1:1/vulnfeed?connect_timeout=2" //nolint:gosec // G101: a fake password the test checks never leaks

// Spec database-setup, "Ingest prepares the database before loading a
// source": database unreachable.
func TestIngestPreparesBeforeSource(t *testing.T) {
	withKnownSource(t, "testsrc")
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "ingest", "testsrc")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1; stderr:\n%s", code, stderr)
	}
	for _, want := range []string{"host=127.0.0.1", "user=vulnfeed_ingest"} {
		if !strings.Contains(stderr, want) {
			t.Errorf("stderr should contain %q:\n%s", want, stderr)
		}
	}
	if strings.Contains(stderr, "s3cret") {
		t.Errorf("stderr leaks the password:\n%s", stderr)
	}
}

// An unknown source is rejected before any database work.
func TestIngestUnknownSourceSkipsDatabase(t *testing.T) {
	t.Setenv("VULNFEED_DATABASE_INGEST_DSN", unreachableIngestDSN)
	code, _, stderr := runCLI(t, "ingest", "cve")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr:\n%s", code, stderr)
	}
	if strings.Contains(stderr, "prepare database") || strings.Contains(stderr, "127.0.0.1") {
		t.Errorf("ingest touched the database for an unknown source:\n%s", stderr)
	}
}

// Spec service-cli: missing source argument.
func TestIngestMissingSource(t *testing.T) {
	code, _, stderr := runCLI(t, "ingest")
	if code != 2 || !strings.Contains(stderr, "Usage:") {
		t.Fatalf("exit code = %d, want 2 with usage; stderr:\n%s", code, stderr)
	}
}
