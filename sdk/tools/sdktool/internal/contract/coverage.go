// Package contract checks that every operation the SDKs expose has a contract
// test in every target (capability contract-testing, "Every operation is
// exercised"; add-contract-testing design D5).
package contract

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/genconfig"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/markers"
	"gopkg.in/yaml.v3"
)

const (
	// Spec is the generation input; its operations are the ones the SDKs expose.
	Spec = genconfig.Spec
	// Common holds excludeOperations, the operations filtered out of the SDKs.
	Common = "codegen/config/sdk-common.yaml"
)

// Operations returns the operationIds of the derived spec minus excludeOperations, sorted.
func Operations(root string) ([]string, error) {
	all, err := genconfig.SpecOperations(root)
	if err != nil {
		return nil, err
	}
	excluded := map[string]bool{}
	if raw, err := os.ReadFile(filepath.Join(root, Common)); err == nil {
		var common map[string]any
		if err := yaml.Unmarshal(raw, &common); err != nil {
			return nil, fmt.Errorf("%s: %v", Common, err)
		}
		for _, id := range genconfig.Excluded(common) {
			excluded[id] = true
		}
	}
	var ops []string
	for _, op := range all {
		if !excluded[op] {
			ops = append(ops, op)
		}
	}
	return ops, nil
}

// Check returns one line per operation without a contract test in a target,
// "<operationId>: no contract test in <target>". No targets means all five.
func Check(root string, targets []string) ([]string, error) {
	if len(targets) == 0 {
		targets = genconfig.SDKs
	}
	ops, err := Operations(root)
	if err != nil {
		return nil, err
	}
	found, err := markers.Scan(root, "tests")
	if err != nil {
		return nil, err
	}
	have := map[string]bool{}
	for _, m := range found {
		if m.Kind == "op" && m.InContract() {
			have[m.Target()+" "+m.Value] = true
		}
	}
	var gaps []string
	for _, op := range ops {
		for _, target := range targets {
			if !have[target+" "+op] {
				gaps = append(gaps, op+": no contract test in "+target)
			}
		}
	}
	return gaps, nil
}
