package main

import (
	"os/exec"
	"strings"
	"testing"
)

// Spec ingest-runs, "Archive entries stay inside their directory"
// (harden-ingest-fetch design D4, CR-038): the binary refuses non-local
// tar and zip entry names. The //go:debug lines in main.go apply to the
// binary, not to this test binary, so the test reads the binary's default
// GODEBUG from go list.
func TestDefaultGODEBUG(t *testing.T) {
	out, err := exec.Command("go", "list", "-f", "{{.DefaultGODEBUG}}", ".").Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	settings := strings.Split(strings.TrimSpace(string(out)), ",")
	for _, want := range []string{"tarinsecurepath=0", "zipinsecurepath=0"} {
		found := false
		for _, s := range settings {
			found = found || s == want
		}
		if !found {
			t.Errorf("default GODEBUG = %q, want it to hold %s", strings.TrimSpace(string(out)), want)
		}
	}
}
