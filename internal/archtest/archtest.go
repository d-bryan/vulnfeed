// Package archtest checks the module boundaries of the source tree (TEST-010;
// add-service-foundation design D11):
//
//   - internal/source/<a> never imports internal/source/<b> for another b;
//   - internal/api imports no source module, because cmd/vulnfeed wires the
//     modules into internal/api.New.
//
// depguard in .golangci.yml reports the same rules in the editor.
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
const Module = "github.com/d-bryan/vulnfeed"

// Check parses every non-test Go file under root/internal/source and
// root/internal/api and returns one line per violation, sorted.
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

	// internal/api imports no source module.
	err = visit("internal/api", func(_, imp string) string {
		if strings.HasPrefix(imp, sourcePrefix) {
			return "internal/api imports no source module"
		}
		return ""
	})
	if err != nil {
		return nil, err
	}

	sort.Strings(violations)
	return violations, nil
}
