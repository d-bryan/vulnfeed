package main

import (
	"errors"
	"fmt"
	"testing"

	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// Spec service-cli, "Exit codes": 0 success, 1 runtime failure, 2 usage
// error, 3 ingest partial success (design D2).
func TestExitCodes(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want int
	}{
		{"success", nil, 0},
		{"runtime failure", errors.New("disk full"), 1},
		{"usage error", usage(errors.New("unknown flag")), 2},
		{"wrapped usage error", fmt.Errorf("serve: %w", usage(errors.New("bad listen"))), 2},
		{"partial success", ingestOutcome(ingest.Result{Succeeded: 2, Failed: 1}), 3},
		{"partial with a busy source", ingestOutcome(ingest.Result{Succeeded: 1, Busy: 1}), 3},
		{"nothing succeeded", ingestOutcome(ingest.Result{Failed: 2}), 1},
		{"busy only", ingestOutcome(ingest.Result{Busy: 1}), 1},
		{"all succeeded", ingestOutcome(ingest.Result{Succeeded: 3}), 0},
		{"nothing to do", ingestOutcome(ingest.Result{}), 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCode(tt.err); got != tt.want {
				t.Errorf("exitCode(%v) = %d, want %d", tt.err, got, tt.want)
			}
		})
	}
	if usage(nil) != nil {
		t.Error("usage(nil) should be nil")
	}
}

// A bad flag is a usage error.
func TestUnknownFlag(t *testing.T) {
	code, _, stderr := runCLI(t, "spec", "--no-such-flag")
	if code != 2 {
		t.Fatalf("exit code = %d, want 2; stderr:\n%s", code, stderr)
	}
}
