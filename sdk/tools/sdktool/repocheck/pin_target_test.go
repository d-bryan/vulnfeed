package repocheck

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// recipe returns the recipe lines of a Makefile target, continuation lines joined.
func recipe(makefile, target string) []string {
	var lines []string
	in := false
	for _, line := range strings.Split(makefile, "\n") {
		switch {
		case strings.HasPrefix(line, target+":"):
			in = true
		case in && strings.HasPrefix(line, "\t"):
			text := strings.TrimSpace(line)
			if n := len(lines); n > 0 && strings.HasSuffix(lines[n-1], `\`) {
				lines[n-1] = strings.TrimSuffix(lines[n-1], `\`) + " " + text
			} else {
				lines = append(lines, text)
			}
		case in:
			return lines
		}
	}
	return lines
}

// make spec runs the pipeline of SPEC-001 section 4.7 in order, the write last
// (scenarios: Edited upstream file stops the pipeline; Invalid 3.0 document is not written).
func TestMakeSpecRunsThePipelineInOrder(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"$(SDKTOOL) lock verify",
		"$(SDKTOOL) validate30 --spectral-version $(SPECTRAL_VERSION)",
		"$(SDKTOOL) check30",
		"$(SDKTOOL) parity",
		"$(SDKTOOL) derive",
	}
	got := recipe(string(b), "spec")
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("spec recipe = %q, want %q", got, want)
	}
}

// Scenario: Pipeline after pin
func TestMakePinRunsTheSpecPipelineLast(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root(), "Makefile"))
	if err != nil {
		t.Fatal(err)
	}
	lines := recipe(string(b), "pin")
	if len(lines) < 2 {
		t.Fatalf("pin recipe = %q", lines)
	}
	if !strings.Contains(lines[len(lines)-2], "$(SDKTOOL) pin ") {
		t.Fatalf("pin recipe does not run sdktool pin before its last step: %q", lines)
	}
	if lines[len(lines)-1] != "$(MAKE) spec" {
		t.Fatalf("last step of pin is %q, want $(MAKE) spec", lines[len(lines)-1])
	}
}
