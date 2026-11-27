package cve

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// httpPathHashes are the SHA-256 sums of go-cve's functions that fetch over
// HTTP, at the pinned version: each from its first token to its
// last, comments inside it included, keyed by file and function.
//
// ingest relies on each of them using http.DefaultTransport when the
// http-proxy key is empty (harden-ingest-fetch design D1, D2 b, D8). On a
// go-cve bump this test fails when any of them changed: check that the
// path without a proxy still uses http.DefaultTransport, then update the sums.
var httpPathHashes = map[string]string{
	"fetcher/fetcher.go:fetchFile":        "6a45cccc85e0cdeb6c8064dfbc0ff30e3ad667c575b4c7e0de304312f960df94",
	"fetcher/fetcher.go:FetchFromGHCR":    "4db981740d8e3e8c583ec2c8bf98e1780daa22f05c475e0a5ace4ff965130312",
	"fetcher/jvn/jvn.go:collectCertLinks": "db4e96b2c8bb0558067b056a3dfea5574a18855939f0ceb194b6bccfd0d76e64",
}

// httpClientSites are every place in go-cve's non-test code, outside
// commands/ and cmd/, that builds an http.Client or http.Transport or
// reads http-proxy, with the number of times each pattern appears in that
// top-level declaration. A new site fails the test: it may bypass the
// default transport, and with it the fetch limits and the proxy.
var httpClientSites = map[string]int{
	// fetchFile (mitre, fortinet, jvn feed files): the proxy branch builds
	// a bare transport; with http-proxy empty, &http.Client{Timeout: 180s}
	// uses http.DefaultTransport.
	"fetcher/fetcher.go:fetchFile http.Client{":    2,
	"fetcher/fetcher.go:fetchFile http.Transport{": 1,
	`fetcher/fetcher.go:fetchFile "http-proxy"`:    2,
	// FetchFromGHCR (nvd, vulncheck, euvd, cisco, paloalto): with
	// http-proxy empty, oras' auth.DefaultClient, whose retry transport
	// resolves http.DefaultTransport on every round trip (oras-go v2.7.0
	// registry/remote/retry/client.go).
	"fetcher/fetcher.go:FetchFromGHCR http.Client{": 1,
	`fetcher/fetcher.go:FetchFromGHCR "http-proxy"`: 2,
	// collectCertLinks (JVN cert pages): with http-proxy empty,
	// &http.Client{}.
	"fetcher/jvn/jvn.go:collectCertLinks http.Client{":    2,
	"fetcher/jvn/jvn.go:collectCertLinks http.Transport{": 1,
	`fetcher/jvn/jvn.go:collectCertLinks "http-proxy"`:    2,
}

// httpSitePatterns are the texts httpClientSites counts.
var httpSitePatterns = []string{"http.Client{", "http.Transport{", `"http-proxy"`}

// upstreamSourceDir is go-cve's directory in the module cache.
func upstreamSourceDir(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-json", upstreamModule).Output()
	if err != nil {
		t.Fatalf("go list -m %s: %v", upstreamModule, err)
	}
	var m struct{ Dir string }
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	if m.Dir == "" {
		t.Fatalf("go list -m %s gave no directory; run go mod download", upstreamModule)
	}
	return m.Dir
}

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
		src, err := os.ReadFile(path) //nolint:gosec // G304: go-cve's source in the module cache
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

// Design D8: go-cve's HTTP client code is what ingest's transport and proxy
// handling were checked against.
func TestHTTPPathsMatchUpstream(t *testing.T) {
	hashes, sites := scanHTTPPaths(t, upstreamSourceDir(t))
	for name, want := range httpPathHashes {
		got, ok := hashes[name]
		switch {
		case !ok:
			t.Errorf("go-cve no longer declares %s; review the bump (harden-ingest-fetch D8)", name)
		case got != want:
			t.Errorf("go-cve %s changed (sha256 %s, want %s); check it still uses http.DefaultTransport with http-proxy empty, then update httpPathHashes", name, got, want)
		}
	}
	for site, n := range sites {
		if httpClientSites[site] != n {
			t.Errorf("go-cve site %s appears %d times, want %d; check it uses http.DefaultTransport with http-proxy empty, then update httpClientSites", site, n, httpClientSites[site])
		}
	}
	for site, n := range httpClientSites {
		if _, ok := sites[site]; !ok {
			t.Errorf("go-cve site %s (%d) is gone; review the bump, then update httpClientSites", site, n)
		}
	}
}
