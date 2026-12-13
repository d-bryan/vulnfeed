// Package snapshot checks that the local integration snapshot is the one
// test/fixtures/expected.yaml describes (capability integration-testing,
// "Snapshot mismatch stops the suite"; SPEC-003 section 4.5; ADR-0022).
package snapshot

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/fixtures"
)

const (
	sub = "snapshot-check"
	// Expected holds the expected values and, under snapshot:, the identities
	// of the two data directories.
	Expected = "test/fixtures/expected.yaml"
)

// Check fails when a data directory is missing or empty, or when its identity
// differs from snapshot: in expected.yaml. An empty directory must fail here:
// serve calls a missing storage.dir ready and would answer with no data.
func Check(root string) error {
	dirs := []struct{ key, dir string }{
		{"full", fixtures.FullDir},
		{"partial", fixtures.PartialDir},
	}
	got := map[string]string{}
	for _, d := range dirs {
		id, err := fixtures.Manifest(filepath.Join(root, filepath.FromSlash(d.dir)))
		if err != nil {
			return cli.Fail(sub, d.dir, "no local snapshot; `make fixtures` builds it (local only, ADR-0017, ADR-0022)")
		}
		got[d.key] = id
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
	for _, d := range dirs {
		want := doc.Snapshot[d.key]
		if want == "" {
			return cli.Fail(sub, Expected, fmt.Sprintf("has no snapshot: %s identity", d.key))
		}
		if got[d.key] != want {
			diffs = append(diffs, fmt.Sprintf("%s has identity %s, snapshot: %s in expected.yaml is %s", d.dir, got[d.key], d.key, want))
		}
	}
	if len(diffs) > 0 {
		return cli.Fail(sub, Expected, strings.Join(diffs, "; ")+
			"; the local snapshot is not the one expected.yaml describes: refresh expected.yaml, values and snapshot: together, from the local snapshot (make fixtures never writes it)")
	}
	return nil
}
