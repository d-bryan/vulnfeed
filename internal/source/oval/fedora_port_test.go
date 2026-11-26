package oval

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// fedoraPortHashes are the SHA-256 sums of the upstream declarations
// fedora.go copies, from goval-dictionary's fetcher/fedora at the pinned
// version: each function, type or package-level value from its first token
// to its last, comments inside it included.
//
// On a goval bump this test fails when any of them changed. Review the
// upstream diff, carry it into fedora.go, then update the sums here (design
// D4).
var fedoraPortHashes = map[string]string{
	// fedora.go
	"archX8664":                       "6a5dac3ef6dbc84b5a063b6d67d77814be4e0d5dfb5cfe8717f32a44f2724e3c",
	"archAarch64":                     "9c1e99a8cb15bce54f5ddbf6c381221be864eae2fdff49a394e1b19c35db57a4",
	"pubUpdateURL":                    "3f7b775df26d973bbeea031f9a57ec90b5c103fcab31ab49d72fef504b017d3a",
	"archiveUpdateURL":                "efea5c766c1eb170aa35b6a3dc825dabfa4d25e6264f4e97dbe6d917781bbc52",
	"bugZillaURL":                     "6cc283c804ded8438776f187dd4c6b3a5ca218fd4fadba247528c2575d57a4a8",
	"FetchUpdateInfosFedora":          "0ddeb7d6a630dd55027cf0a2161fed87e287b9b2d4178bf04fe6a1c63156b9c5",
	"newFedoraFetchRequests":          "d2733ef72af4edf9aabb9a72626c6c5ce9dbf22e513cdc0b784bd9b2adf0079f",
	"fetchEverythingFedora":           "735b0be01a41955d765646488c6ca659392a84aad4689118ec7b6bbb5d184f1a",
	"fetchFeedFilesFedora":            "5f961094e281b2c2d3ed64918bbe039faf5a94369a63b1597b7c4c8b77170b47",
	"errNoUpdateInfoField":            "90a3919ff74b2ecc893470d5a36414940dbe3be8daa5b3d76ddf00bac25415ed",
	"fetchUpdateInfosFedora":          "d1a1ff25eeb1b58e2c07fa19736a30a53d4845f9d9b6e6e7aaa12c25969d6231",
	"variousFlawsPattern":             "dcfc014a696a3faf82d7ef407b08f99c14425b084727989a5dc1a168512344e6",
	"parseFetchResultsFedora":         "af9c9bf383abc72d6e0148f896ac89e5f33408af12039f107389e5fc0d8cb0f1",
	"isFedoraUpdateInfoTitleReliable": "33cb0106b90e78d1b370fc88ec0e23bd280966b76124acc059cf88aaef7daf94",
	"fetchCveIDsFromBugzilla":         "446024345fcfb798773c07be9b888d6cb6e495ad73b3fddda595f6fea47b1ca2",
	"extractInfoFromRepoMd":           "251fe078498e114a8571199f3dba0d6c7a10d629330b07749a475dbd456e1f1a",
	// types.go
	"repoMd":         "c6972975b4a7db326bb383484ff63c808063feb2daecd72dd4337517c109b4a6",
	"repo":           "35fc075577a18074889e5c9c37e303fda315042249cd5d7cec7ebf6119408ec0",
	"location":       "5f5237fa4d0c3e70e2fddc9c9e8828e44a05b1f37da632faab04e0b875adf3c3",
	"bugzillaXML":    "0a23df4ff2af9a6a2ba85d7cdf378ea6d961688fe0eab4ef4c68c7248d2d1611",
	"uniquePackages": "003b60104e560a26bb156a076db9dab724c436567275071017148ef93982e8b0",
}

// upstreamDir is goval-dictionary's directory in the module cache.
func upstreamDir(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("go", "list", "-m", "-json", upstreamModule).Output()
	if err != nil {
		t.Fatalf("go list -m %s: %v", upstreamModule, err)
	}
	var m struct{ Dir, Version string }
	if err := json.Unmarshal(out, &m); err != nil {
		t.Fatal(err)
	}
	if m.Dir == "" {
		t.Fatalf("go list -m %s gave no directory; run go mod download", upstreamModule)
	}
	return m.Dir
}

// upstreamDecls hashes every top-level declaration of the named Go files in
// dir by name.
func upstreamDecls(t *testing.T, dir string, files ...string) map[string]string {
	t.Helper()
	fset := token.NewFileSet()
	out := map[string]string{}
	for _, name := range files {
		path := filepath.Join(dir, name)
		src, err := os.ReadFile(path) //nolint:gosec // G304: goval's source in the module cache
		if err != nil {
			t.Fatal(err)
		}
		f, err := parser.ParseFile(fset, path, src, 0)
		if err != nil {
			t.Fatal(err)
		}
		hash := func(n ast.Node) string {
			sum := sha256.Sum256(src[fset.Position(n.Pos()).Offset:fset.Position(n.End()).Offset])
			return hex.EncodeToString(sum[:])
		}
		for _, d := range f.Decls {
			switch d := d.(type) {
			case *ast.FuncDecl:
				out[d.Name.Name] = hash(d)
			case *ast.GenDecl:
				for _, s := range d.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						out[s.Name.Name] = hash(s)
					case *ast.ValueSpec:
						for _, n := range s.Names {
							out[n.Name] = hash(s)
						}
					}
				}
			}
		}
	}
	return out
}

// Design D4: the port is held to upstream's fetcher/fedora at the pinned
// version.
func TestFedoraPortMatchesUpstream(t *testing.T) {
	checkPort(t, upstreamDecls(t, filepath.Join(upstreamDir(t), "fetcher", "fedora"), "fedora.go", "types.go"), fedoraPortHashes, "fedora.go", "fedoraPortHashes")
}

// checkPort compares upstream's declaration hashes, got, with a port's
// committed ones.
func checkPort(t *testing.T, got, hashes map[string]string, port, table string) {
	t.Helper()
	for name, want := range hashes {
		h, ok := got[name]
		switch {
		case !ok:
			t.Errorf("upstream no longer declares %s; review the bump and update %s", name, port)
		case h != want:
			t.Errorf("upstream %s changed (sha256 %s, want %s); review the diff, carry it into %s, then update %s", name, h, want, port, table)
		}
	}
}
