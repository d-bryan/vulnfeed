// Package snapshot checks that the local integration snapshot is the one
// test/fixtures/expected.yaml describes (capability integration-testing,
// "Snapshot mismatch stops the suite"; SPEC-003 section 4.5).
package snapshot

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/fixtures"
	"gopkg.in/yaml.v3"
)

const (
	sub = "snapshot-check"
	// Expected holds the expected values and, under snapshot:, the dumps' SHA-256.
	Expected = "test/fixtures/expected.yaml"
)

// Check fails when a dump is missing or differs from snapshot: in expected.yaml.
func Check(root string) error {
	dumps := []struct{ key, file string }{
		{"fixtures", filepath.Join(fixtures.Dir, fixtures.Full)},
		{"partial", filepath.Join(fixtures.Dir, fixtures.Partial)},
	}
	for _, d := range dumps {
		if _, err := os.Stat(filepath.Join(root, d.file)); err != nil {
			return cli.Fail(sub, d.file, "no local snapshot; `make fixtures` builds it (local only, ADR-0017)")
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, Expected))
	if err != nil {
		return cli.Fail(sub, Expected, "file is missing")
	}
	var doc struct {
		Snapshot map[string]string `yaml:"snapshot"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return cli.Fail(sub, Expected, err.Error())
	}
	var diffs []string
	for _, d := range dumps {
		want := doc.Snapshot[d.key]
		if want == "" {
			return cli.Fail(sub, Expected, fmt.Sprintf("has no snapshot: %s hash", d.key))
		}
		got, err := fixtures.FileSHA256(filepath.Join(root, d.file))
		if err != nil {
			return cli.Fail(sub, d.file, err.Error())
		}
		if got != want {
			diffs = append(diffs, fmt.Sprintf("%s has sha256 %s, snapshot: %s in expected.yaml is %s", d.file, got, d.key, want))
		}
	}
	if len(diffs) > 0 {
		return cli.Fail(sub, Expected, strings.Join(diffs, "; ")+
			"; the local snapshot is not the one expected.yaml describes: refresh expected.yaml, values and snapshot: together, from the local snapshot (make fixtures never writes it)")
	}
	return nil
}
