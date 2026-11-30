// Package contract checks that every operation the SDKs expose has a contract
// test in every target (capability contract-testing, "Every operation is
// exercised"; add-contract-testing design D5).
package contract

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/genconfig"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/markers"
	"gopkg.in/yaml.v3"
)

const (
	// Spec is the generation input; its operations are the ones the SDKs expose.
	Spec = "spec/derived/openapi-3.0.yaml"
	// Common holds excludeOperations, the operations filtered out of the SDKs.
	Common = "config/sdk-common.yaml"
)

var methods = map[string]bool{"get": true, "put": true, "post": true, "delete": true, "patch": true, "head": true, "options": true, "trace": true}

// Operations returns the operationIds of the derived spec minus excludeOperations, sorted.
func Operations(root string) ([]string, error) {
	raw, err := os.ReadFile(filepath.Join(root, Spec))
	if err != nil {
		return nil, fmt.Errorf("%s: file is missing", Spec)
	}
	var doc struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if err := yaml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("%s: %v", Spec, err)
	}
	excluded := map[string]bool{}
	if raw, err := os.ReadFile(filepath.Join(root, Common)); err == nil {
		var common struct {
			ExcludeOperations []string `yaml:"excludeOperations"`
		}
		if err := yaml.Unmarshal(raw, &common); err != nil {
			return nil, fmt.Errorf("%s: %v", Common, err)
		}
		for _, id := range common.ExcludeOperations {
			excluded[id] = true
		}
	}
	var ops []string
	for _, item := range doc.Paths {
		for method, node := range item {
			if !methods[method] {
				continue
			}
			var op struct {
				OperationID string `yaml:"operationId"`
			}
			if err := node.Decode(&op); err != nil {
				return nil, fmt.Errorf("%s: %v", Spec, err)
			}
			if op.OperationID != "" && !excluded[op.OperationID] {
				ops = append(ops, op.OperationID)
			}
		}
	}
	sort.Strings(ops)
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
