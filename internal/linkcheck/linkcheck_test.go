package linkcheck

import (
	"errors"
	"go/ast"
	"go/token"
	"path/filepath"
	"strings"
	"testing"
)

// fixtures resolves example.com/up to testdata/up, the stand-in upstream.
// Other import paths are named by their last element.
var fixtures = resolver{
	dir: func(importPath string) (string, error) {
		if importPath == "example.com/up" {
			return filepath.Join("testdata", "up"), nil
		}
		return "", errors.New("unknown package " + importPath)
	},
	name: func(importPath string) (string, error) { return guessName(importPath), nil },
}

// strengthen-test-suite design D1 (CR-029): a linkname links by symbol name
// only, so the check compares each local declaration with upstream's by its
// ordered parameter and result types, every type named by import path.
func TestCheck(t *testing.T) {
	for name, tc := range map[string]struct {
		want []string // substrings of the one problem expected; nil for none
	}{
		"ok": {nil},
		"added": {[]string{
			"samePair's signature differs",
			"local    samePair func(string, string, bool) (bool, error)",
			"upstream example.com/up.pair func(string, string) (bool, error)",
		}},
		"result": {[]string{
			"local    samePair func(string, string) (int, error)",
			"upstream example.com/up.pair func(string, string) (bool, error)",
		}},
		"qualifier": {[]string{
			"local    load func(example.com/fork/other.Model, map[string][]byte) (error)",
			"upstream example.com/up.load func(example.com/other.Model, map[string][]byte) (error)",
		}},
		"missing": {[]string{"upstream no longer declares example.com/up.gone (linked as gone)"}},
		"none":    {[]string{"has no //go:linkname directive"}},
	} {
		t.Run(name, func(t *testing.T) {
			got := check(filepath.Join("testdata", name), "example.com/"+name, fixtures)
			if tc.want == nil {
				if len(got) != 0 {
					t.Fatalf("problems = %q, want none", got)
				}
				return
			}
			if len(got) != 1 {
				t.Fatalf("problems = %q, want one", got)
			}
			for _, w := range tc.want {
				if !strings.Contains(got[0], w) {
					t.Errorf("problem %q lacks %q", got[0], w)
				}
			}
		})
	}
}

// Types are rendered by import path, whatever name a file gives the
// package, and a bare name is qualified with its own package.
func TestSignatureRendering(t *testing.T) {
	fset := token.NewFileSet()
	files, err := parseDir(fset, filepath.Join("testdata", "up"))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"newDB": "func(string) (example.com/up.DB, error)",
		"match": "func(string, example.com/up.Model, ...*example.com/up.Model) (bool, bool, error)",
		"pair":  "func(string, string) (bool, error)",
		"load":  "func(example.com/other.Model, map[string][]byte) (error)",
	}
	for _, d := range files[0].Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		got, err := signature(fd.Type, files[0], "example.com/up", fixtures)
		if err != nil || got != want[fd.Name.Name] {
			t.Errorf("%s = %q, %v; want %q", fd.Name.Name, got, err, want[fd.Name.Name])
		}
		delete(want, fd.Name.Name)
	}
	if len(want) != 0 {
		t.Errorf("functions not found: %v", want)
	}
	if n := guessName("example.com/mod/v2"); n != "mod" {
		t.Errorf("guessName(example.com/mod/v2) = %q, want mod", n)
	}
}
