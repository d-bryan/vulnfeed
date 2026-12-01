// Package subset runs the subset rules (spec/rules/.spectral.yaml) on a spec
// with Spectral and turns its JSON into one line per finding
// (capability spec-subset-rules; add-spec-pinning design D4).
package subset

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

// Ruleset is the ruleset path, relative to the repository root.
const Ruleset = "spec/rules/.spectral.yaml"

// Result holds error and warning lines, "<rule>: <JSON Pointer>: <message>".
// Only errors reject a spec.
type Result struct {
	Errors   []string
	Warnings []string
}

type finding struct {
	Code     string `json:"code"`
	Message  string `json:"message"`
	Path     []any  `json:"path"`
	Severity int    `json:"severity"`
}

// Check lints file (relative to the runner's directory) with the pinned Spectral
// and the subset ruleset.
func Check(r run.Runner, spectralVersion, file string) (Result, error) {
	return CheckWith(r, spectralVersion, Ruleset, file)
}

// CheckWith lints file with the pinned Spectral and the given ruleset. Spectral
// runs as a one-off download through pnpm dlx (ADR-0020); pnpm's progress goes to
// stderr, so stdout holds only Spectral's output.
func CheckWith(r run.Runner, spectralVersion, ruleset, file string) (Result, error) {
	args := []string{"dlx", "@stoplight/spectral-cli@" + spectralVersion, "lint",
		"-r", ruleset, "-f", "json", "--fail-severity", "error", file}
	out, runErr := r.Run("pnpm", args)
	// Spectral may print a "No results" line after the JSON array; read only the array.
	var findings []finding
	if err := json.NewDecoder(bytes.NewReader(out)).Decode(&findings); err != nil {
		if runErr != nil {
			return Result{}, fmt.Errorf("spectral did not run: %w", runErr)
		}
		return Result{}, fmt.Errorf("spectral printed no JSON: %w", err)
	}
	var res Result
	for _, f := range findings {
		line := fmt.Sprintf("%s: %s: %s", f.Code, Pointer(f.Path), f.Message)
		if f.Severity == 0 {
			res.Errors = append(res.Errors, line)
		} else {
			res.Warnings = append(res.Warnings, line)
		}
	}
	return res, nil
}

// Pointer renders a Spectral path as a JSON Pointer.
func Pointer(path []any) string {
	if len(path) == 0 {
		return "/"
	}
	var b strings.Builder
	for _, p := range path {
		s := fmt.Sprint(p)
		s = strings.ReplaceAll(s, "~", "~0")
		s = strings.ReplaceAll(s, "/", "~1")
		b.WriteString("/" + s)
	}
	return b.String()
}
