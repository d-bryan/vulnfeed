// Package linkcheck holds every //go:linkname declaration of a source module
// to the upstream function it names (strengthen-test-suite design D1,
// CR-029). The toolchain resolves a linkname by symbol name only: a rename
// upstream fails the link, but a changed parameter or result list links and
// misbehaves at run time. Signatures compares the two signatures from source,
// reading upstream at the version go.sum pins. It is a test helper shared by
// the modules that link upstream code; it imports only the standard library,
// no upstream package and no source module.
package linkcheck

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// ModuleDir returns the directory of module, as go.mod pins it, in the
// module cache. It fails the test when the module is not downloaded.
func ModuleDir(t testing.TB, module string) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-json", module).Output() //nolint:gosec // G204: the go command on a module path a test names
	if err != nil {
		t.Fatalf("go list -m %s: %v", module, err)
	}
	var m struct{ Dir string }
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	if m.Dir == "" {
		t.Fatalf("go list -m %s gave no directory; run go mod download", module)
	}
	return m.Dir
}

// Signatures checks every //go:linkname directive in the non-test Go files
// of dir, the calling module's directory. Each must annotate a bodyless
// function whose parameter and result types equal those of the upstream
// function it names; parameter names are ignored. It fails when dir holds no
// directive, so it cannot pass on nothing.
func Signatures(t testing.TB, dir string) {
	t.Helper()
	local, err := goList(dir, "-f", "{{.ImportPath}}", ".")
	if err != nil {
		t.Fatalf("go list %s: %v", dir, err)
	}
	r := resolver{
		dir:  func(importPath string) (string, error) { return goList(dir, "-f", "{{.Dir}}", importPath) },
		name: func(importPath string) (string, error) { return goList(dir, "-f", "{{.Name}}", importPath) },
	}
	for _, p := range check(dir, local, r) {
		t.Error(p)
	}
}

// goList runs go list in dir and returns its trimmed output.
func goList(dir string, args ...string) (string, error) {
	cmd := exec.Command("go", append([]string{"list"}, args...)...) //nolint:gosec // G204: go list on package paths from the linkname directives
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			return "", fmt.Errorf("%w: %s", err, strings.TrimSpace(string(ee.Stderr)))
		}
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// resolver finds a package's directory and its name by import path.
type resolver struct {
	dir  func(importPath string) (string, error)
	name func(importPath string) (string, error)
}

// link is one //go:linkname directive and the declaration it annotates.
type link struct {
	local, target string
	pos           token.Position
	decl          *ast.FuncDecl
	file          *ast.File
}

// check returns one problem per failed directive in dir, whose package has
// import path localPath.
func check(dir, localPath string, r resolver) []string {
	fset := token.NewFileSet()
	files, err := parseDir(fset, dir)
	if err != nil {
		return []string{err.Error()}
	}
	links, problems := directives(fset, files)
	if len(links) == 0 && len(problems) == 0 {
		return []string{fmt.Sprintf("%s has no //go:linkname directive: nothing to check", dir)}
	}
	for _, l := range links {
		if p := checkLink(fset, l, localPath, r); p != "" {
			problems = append(problems, p)
		}
	}
	return problems
}

// directives collects each //go:linkname with the bodyless function it names.
func directives(fset *token.FileSet, files []*ast.File) ([]link, []string) {
	bodyless := map[string]struct {
		decl *ast.FuncDecl
		file *ast.File
	}{}
	for _, f := range files {
		for _, d := range f.Decls {
			if fd, ok := d.(*ast.FuncDecl); ok && fd.Recv == nil && fd.Body == nil {
				bodyless[fd.Name.Name] = struct {
					decl *ast.FuncDecl
					file *ast.File
				}{fd, f}
			}
		}
	}
	var links []link
	var problems []string
	for _, f := range files {
		for _, cg := range f.Comments {
			for _, c := range cg.List {
				if !strings.HasPrefix(c.Text, "//go:linkname ") {
					continue
				}
				pos := fset.Position(c.Pos())
				fields := strings.Fields(strings.TrimPrefix(c.Text, "//go:linkname "))
				if len(fields) != 2 || !strings.Contains(fields[1], ".") {
					problems = append(problems, fmt.Sprintf("%s: %q: want //go:linkname local importpath.name", pos, c.Text))
					continue
				}
				fn, ok := bodyless[fields[0]]
				if !ok {
					problems = append(problems, fmt.Sprintf("%s: //go:linkname %s names no bodyless func %s", pos, fields[0], fields[0]))
					continue
				}
				links = append(links, link{local: fields[0], target: fields[1], pos: pos, decl: fn.decl, file: fn.file})
			}
		}
	}
	return links, problems
}

// checkLink compares one directive's declaration with upstream's.
func checkLink(fset *token.FileSet, l link, localPath string, r resolver) string {
	i := strings.LastIndex(l.target, ".")
	importPath, name := l.target[:i], l.target[i+1:]
	want, err := signature(l.decl.Type, l.file, localPath, r)
	if err != nil {
		return fmt.Sprintf("%s: local %s: %v", l.pos, l.local, err)
	}
	dir, err := r.dir(importPath)
	if err != nil {
		return fmt.Sprintf("%s: resolving %s: %v", l.pos, importPath, err)
	}
	upFiles, err := parseDir(fset, dir)
	if err != nil {
		return fmt.Sprintf("%s: %v", l.pos, err)
	}
	found := false
	for _, f := range upFiles {
		for _, d := range f.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok || fd.Recv != nil || fd.Name.Name != name {
				continue
			}
			found = true
			got, err := signature(fd.Type, f, importPath, r)
			if err != nil {
				return fmt.Sprintf("%s: upstream %s: %v", l.pos, l.target, err)
			}
			if got != want {
				return fmt.Sprintf("%s: %s's signature differs from upstream's; review the bump\n  local    %s %s\n  upstream %s %s (%s)",
					l.pos, l.local, l.local, want, l.target, got, fset.Position(fd.Pos()))
			}
		}
	}
	if !found {
		return fmt.Sprintf("%s: upstream no longer declares %s (linked as %s); review the bump", l.pos, l.target, l.local)
	}
	return ""
}

// parseDir parses the non-test Go files of dir, comments included.
func parseDir(fset *token.FileSet, dir string) ([]*ast.File, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []*ast.File
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("%s holds no Go file", dir)
	}
	return files, nil
}

// signature renders a function type as its ordered parameter and result
// types, every type named by import path: func(T1, T2) (R1, R2).
func signature(ft *ast.FuncType, f *ast.File, pkgPath string, r resolver) (string, error) {
	q := qualifier{file: f, pkgPath: pkgPath, r: r}
	params, err := q.fields(ft.Params)
	if err != nil {
		return "", err
	}
	results, err := q.fields(ft.Results)
	if err != nil {
		return "", err
	}
	s := "func(" + strings.Join(params, ", ") + ")"
	if len(results) > 0 {
		s += " (" + strings.Join(results, ", ") + ")"
	}
	return s, nil
}

// qualifier renders type expressions of one file of package pkgPath.
type qualifier struct {
	file    *ast.File
	pkgPath string
	r       resolver
}

// fields renders each field's type once per name it declares.
func (q *qualifier) fields(fl *ast.FieldList) ([]string, error) {
	if fl == nil {
		return nil, nil
	}
	var out []string
	for _, fd := range fl.List {
		s, err := q.expr(fd.Type)
		if err != nil {
			return nil, err
		}
		for range max(1, len(fd.Names)) {
			out = append(out, s)
		}
	}
	return out, nil
}

func (q *qualifier) expr(e ast.Expr) (string, error) {
	switch e := e.(type) {
	case *ast.Ident:
		if obj := types.Universe.Lookup(e.Name); obj != nil {
			if _, ok := obj.(*types.TypeName); ok {
				return e.Name, nil
			}
		}
		return q.pkgPath + "." + e.Name, nil
	case *ast.SelectorExpr:
		x, ok := e.X.(*ast.Ident)
		if !ok {
			return "", fmt.Errorf("unsupported qualified type %T", e.X)
		}
		p, err := q.importPath(x.Name)
		if err != nil {
			return "", err
		}
		return p + "." + e.Sel.Name, nil
	case *ast.StarExpr:
		return q.prefixed("*", e.X)
	case *ast.ParenExpr:
		return q.expr(e.X)
	case *ast.Ellipsis:
		return q.prefixed("...", e.Elt)
	case *ast.ArrayType:
		if e.Len == nil {
			return q.prefixed("[]", e.Elt)
		}
		n, ok := e.Len.(*ast.BasicLit)
		if !ok {
			return "", fmt.Errorf("unsupported array length %T", e.Len)
		}
		return q.prefixed("["+n.Value+"]", e.Elt)
	case *ast.MapType:
		k, err := q.expr(e.Key)
		if err != nil {
			return "", err
		}
		return q.prefixed("map["+k+"]", e.Value)
	case *ast.ChanType:
		dir := "chan "
		switch e.Dir {
		case ast.SEND:
			dir = "chan<- "
		case ast.RECV:
			dir = "<-chan "
		}
		return q.prefixed(dir, e.Value)
	case *ast.FuncType:
		return signature(e, q.file, q.pkgPath, q.r)
	case *ast.InterfaceType:
		return q.members("interface{", e.Methods)
	case *ast.StructType:
		return q.members("struct{", e.Fields)
	case *ast.IndexExpr:
		return q.instance(e.X, e.Index)
	case *ast.IndexListExpr:
		return q.instance(e.X, e.Indices...)
	}
	return "", fmt.Errorf("unsupported type expression %T", e)
}

func (q *qualifier) prefixed(prefix string, e ast.Expr) (string, error) {
	s, err := q.expr(e)
	return prefix + s, err
}

// members renders an interface's methods or a struct's fields by name and
// type, embedded ones by type.
func (q *qualifier) members(open string, fl *ast.FieldList) (string, error) {
	var parts []string
	for _, fd := range fl.List {
		s, err := q.expr(fd.Type)
		if err != nil {
			return "", err
		}
		if len(fd.Names) == 0 {
			parts = append(parts, s)
		}
		for _, n := range fd.Names {
			parts = append(parts, n.Name+" "+s)
		}
	}
	return open + strings.Join(parts, "; ") + "}", nil
}

func (q *qualifier) instance(x ast.Expr, args ...ast.Expr) (string, error) {
	s, err := q.expr(x)
	if err != nil {
		return "", err
	}
	var as []string
	for _, a := range args {
		t, err := q.expr(a)
		if err != nil {
			return "", err
		}
		as = append(as, t)
	}
	return s + "[" + strings.Join(as, ", ") + "]", nil
}

// majorSuffix matches a module major-version path element such as v2.
var majorSuffix = regexp.MustCompile(`^v[0-9]+$`)

// importPath maps a package name used in the file to its import path: an
// explicit import name first, then an unnamed import whose last path element
// is that name, then an unnamed import whose declared package name (from
// the resolver) is.
func (q *qualifier) importPath(name string) (string, error) {
	var unnamed []string
	for _, s := range q.file.Imports {
		p := strings.Trim(s.Path.Value, "`\"")
		if s.Name == nil {
			unnamed = append(unnamed, p)
		} else if s.Name.Name == name {
			return p, nil
		}
	}
	for _, p := range unnamed {
		if guessName(p) == name {
			return p, nil
		}
	}
	for _, p := range unnamed {
		if n, err := q.r.name(p); err == nil && n == name {
			return p, nil
		}
	}
	return "", fmt.Errorf("package name %s matches no import of this %s file", name, q.pkgPath)
}

// guessName is the name an unnamed import usually has: its last path
// element, skipping a major-version element.
func guessName(p string) string {
	base := path.Base(p)
	if majorSuffix.MatchString(base) {
		base = path.Base(path.Dir(p))
	}
	return base
}
