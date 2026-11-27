package oval

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// httpPathHashes are the SHA-256 sums of goval's functions that fetch over
// HTTP, at the pinned version: each from its first token to its
// last, comments inside it included, keyed by file and function.
//
// ingest relies on each of them using http.DefaultTransport when the
// http-proxy key is empty (harden-ingest-fetch design D1, D2 b, D8). On a
// goval bump this test fails when any of them changed: check that the
// path without a proxy still uses http.DefaultTransport, then update the sums.
var httpPathHashes = map[string]string{
	"fetcher/util/fetcher.go:fetchFileWithUA": "0bbebf880ce21de4d42240288def1cb516d1f96e3c3aef85d13e58a7d24e3278",
}

// httpClientSites are every place in goval's non-test code, outside
// commands/ and cmd/, that builds an http.Client or http.Transport or
// reads http-proxy, with the number of times each pattern appears in that
// top-level declaration. A new site fails the test: it may bypass the
// default transport, and with it the fetch limits and the proxy.
var httpClientSites = map[string]int{
	// fetchFileWithUA (every goval fetcher, and the Fedora port through
	// FetchFeedFiles): the proxy branch builds a bare transport; with
	// http-proxy empty, &http.Client{} uses http.DefaultTransport.
	"fetcher/util/fetcher.go:fetchFileWithUA http.Client{":    2,
	"fetcher/util/fetcher.go:fetchFileWithUA http.Transport{": 1,
	`fetcher/util/fetcher.go:fetchFileWithUA "http-proxy"`:    1,
}

// httpSitePatterns are the texts httpClientSites counts.
var httpSitePatterns = []string{"http.Client{", "http.Transport{", `"http-proxy"`}

// scanHTTPPaths hashes every top-level declaration of the module's non-test
// Go files outside commands/ and cmd/, keyed "file:name", and counts
// httpSitePatterns in each, keyed "file:name pattern".
func scanHTTPPaths(t *testing.T, dir string) (hashes map[string]string, sites map[string]int) {
	t.Helper()
	hashes, sites = map[string]string{}, map[string]int{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		rel = filepath.ToSlash(rel)
		if d.IsDir() {
			if rel == "commands" || rel == "cmd" || strings.HasPrefix(d.Name(), ".") && rel != "." {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".go") || strings.HasSuffix(rel, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path) //nolint:gosec // G304: goval's source in the module cache
		if err != nil {
			return err
		}
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			return err
		}
		for _, decl := range f.Decls {
			name := declName(decl)
			text := string(src[fset.Position(decl.Pos()).Offset:fset.Position(decl.End()).Offset])
			sum := sha256.Sum256([]byte(text))
			hashes[rel+":"+name] = hex.EncodeToString(sum[:])
			for _, p := range httpSitePatterns {
				if n := strings.Count(text, p); n > 0 {
					sites[rel+":"+name+" "+p] += n
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return hashes, sites
}

// declName names a top-level declaration: a function by its name, a
// method by receiver and name, anything else by its first name.
func declName(d ast.Decl) string {
	switch d := d.(type) {
	case *ast.FuncDecl:
		if d.Recv != nil && len(d.Recv.List) > 0 {
			return fmt.Sprintf("%s.%s", recvName(d.Recv.List[0].Type), d.Name.Name)
		}
		return d.Name.Name
	case *ast.GenDecl:
		for _, s := range d.Specs {
			switch s := s.(type) {
			case *ast.TypeSpec:
				return s.Name.Name
			case *ast.ValueSpec:
				return s.Names[0].Name
			case *ast.ImportSpec:
				return "import"
			}
		}
	}
	return "?"
}

func recvName(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.StarExpr:
		return recvName(e.X)
	case *ast.Ident:
		return e.Name
	case *ast.IndexExpr:
		return recvName(e.X)
	}
	return "?"
}

// Design D8: goval's HTTP client code is what ingest's transport and proxy
// handling were checked against.
func TestHTTPPathsMatchUpstream(t *testing.T) {
	hashes, sites := scanHTTPPaths(t, upstreamDir(t))
	for name, want := range httpPathHashes {
		got, ok := hashes[name]
		switch {
		case !ok:
			t.Errorf("goval no longer declares %s; review the bump (harden-ingest-fetch D8)", name)
		case got != want:
			t.Errorf("goval %s changed (sha256 %s, want %s); check it still uses http.DefaultTransport with http-proxy empty, then update httpPathHashes", name, got, want)
		}
	}
	for site, n := range sites {
		if httpClientSites[site] != n {
			t.Errorf("goval site %s appears %d times, want %d; check it uses http.DefaultTransport with http-proxy empty, then update httpClientSites", site, n, httpClientSites[site])
		}
	}
	for site, n := range httpClientSites {
		if _, ok := sites[site]; !ok {
			t.Errorf("goval site %s (%d) is gone; review the bump, then update httpClientSites", site, n)
		}
	}
}
