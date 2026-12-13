// Package archtest checks the module boundaries of the source tree (TEST-010;
// add-service-foundation design D11; lift-shared-module-code design D7):
//
//   - internal/source/<a> never imports internal/source/<b> for another b;
//   - the shared packages, every directory under internal/ except
//     internal/source, import no source module, because cmd/vulnfeed wires
//     the modules into them;
//   - only the source modules import upstream packages (github.com/vulsio/...
//     and gorm.io/...): no non-test file under cmd/ or a shared package
//     does, so upstream types stay in their module (ADR-003).
//
// Test files are not checked: integration tests read upstream tables. depguard
// in .golangci.yml reports the same rules in the editor.
package archtest

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// Module is this repository's module path.
const Module = "github.com/d-bryan/vulnfeed/server"

// upstreamPrefixes start the import paths only source modules may use.
var upstreamPrefixes = []string{"github.com/vulsio/", "gorm.io/"}

// SharedPackages returns the shared packages under root: every directory
// directly under root/internal except internal/source, as "internal/<name>".
// Deriving the set means a new shared package is checked without anyone
// listing it.
func SharedPackages(root string) ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(root, "internal"))
	if err != nil {
		return nil, err
	}
	var out []string
	for _, e := range entries {
		if e.IsDir() && e.Name() != "source" && e.Name() != "testdata" {
			out = append(out, "internal/"+e.Name())
		}
	}
	return out, nil
}

// Check parses every non-test Go file under root/internal and root/cmd and
// returns one line per violation, sorted.
func Check(root, module string) ([]string, error) {
	sourcePrefix := module + "/internal/source/"
	var violations []string

	visit := func(dir string, rule func(rel, imp string) string) error {
		base := filepath.Join(root, dir)
		if _, err := os.Stat(base); os.IsNotExist(err) {
			return nil
		}
		return filepath.WalkDir(base, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == "testdata" {
					return filepath.SkipDir
				}
				return nil
			}
			if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			rel = filepath.ToSlash(rel)
			f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return fmt.Errorf("parse %s: %w", rel, err)
			}
			for _, spec := range f.Imports {
				imp, err := strconv.Unquote(spec.Path.Value)
				if err != nil {
					return fmt.Errorf("%s: %w", rel, err)
				}
				if why := rule(rel, imp); why != "" {
					violations = append(violations, fmt.Sprintf("%s imports %s: %s", rel, imp, why))
				}
			}
			return nil
		})
	}
	upstream := func(_, imp string) string {
		for _, p := range upstreamPrefixes {
			if strings.HasPrefix(imp, p) {
				return "only source modules import upstream packages (ADR-003)"
			}
		}
		return ""
	}

	// internal/source/<a>/... may import only internal/source/<a>/...
	err := visit("internal/source", func(rel, imp string) string {
		target, ok := strings.CutPrefix(imp, sourcePrefix)
		if !ok {
			return ""
		}
		own := strings.SplitN(strings.TrimPrefix(rel, "internal/source/"), "/", 2)[0]
		if strings.SplitN(target, "/", 2)[0] != own {
			return "source modules never import each other"
		}
		return ""
	})
	if err != nil {
		return nil, err
	}

	// The shared packages import no source module, since cmd/vulnfeed hands
	// each module to them (add-ingest-framework design D12), and no upstream
	// package.
	shared, err := SharedPackages(root)
	if err != nil {
		return nil, err
	}
	for _, dir := range shared {
		why := dir + " imports no source module"
		err = visit(dir, func(rel, imp string) string {
			if strings.HasPrefix(imp, sourcePrefix) {
				return why
			}
			return upstream(rel, imp)
		})
		if err != nil {
			return nil, err
		}
	}

	// Commands wire source modules, but import no upstream package.
	if err := visit("cmd", upstream); err != nil {
		return nil, err
	}

	sort.Strings(violations)
	return violations, nil
}
