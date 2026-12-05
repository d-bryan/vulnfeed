package cve

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// portHashes are the SHA-256 sums of the go-cve declarations this module
// copies or relies on, at the pinned version, keyed as scanHTTPPaths keys
// them. On a go-cve bump TestPortMatchesUpstream fails when one changed:
// review the upstream diff, carry it into the copy (or recheck what relies
// on it), then update the sum.
var portHashes = map[string]string{
	// Copied into match.go.
	"db/db.go:match":                                   "8c12673b0c5b234dc191e2586f1fb115c47a120db77fceff5779771766283131",
	"db/db.go:isSamePartVendorProduct":                 "8c7c220fc05b324bcf7e0d6c2c9c8e4ae295367baa66a3b96f2b04e3140b8304",
	"db/db.go:filterCveDetailByCpeURI":                 "d264cdc44538855437521b573a77e35d50d009fc4a7b6b144002b594e3ea1026",
	"db/db.go:makeVersionConstraint":                   "fba4e88e0b629093fc8cb673fe178c91198a255c312368b168a68848fea8040c",
	"db/db.go:matchSemver":                             "8c321316f3a522c8f690e13f8a0b1306007bad6063a23a66b71d164594903573",
	"db/db.go:matchRpmVer":                             "76e169a3035558e0b0706966a9435f2354533f40d3e20df9af9cff953a9c96fe",
	"db/db.go:matchPANOSVer":                           "1bb7d6fbf6dcc925108cbb5cd04d84d2ef316b5d29949364bd58f745b130912e",
	"db/db.go:isSuperORSubset":                         "e5273bbd6b682086843ea49479416c5e23df99086e0c7ad9979cadbc06f257c4",
	"db/db.go:isCpeURIAlsoDefinedInVerifiedDataSource": "182479cb750c029b53edf2b47394e54fffd7fd42bf94a2586077969a160b259b",
	// What a CVE's arrays hold, per feed, and the reads the SQLite store
	// answers in their place.
	"db/rdb.go:RDBDriver.Get":                          "2b658da2f928304cd06afa0244c580fcb6bff4d9f98a5fecae33e404873d1c2d",
	"db/rdb.go:RDBDriver.GetCveIDs":                    "0a09ab5ffcddadda152ee883f9b4265c96d1624e68c59cb1b0bd44ab0305290f",
	"db/rdb.go:RDBDriver.getCveIDsByPartVendorProduct": "b44c5de67afef9e228aa60ac101e4924ee48eb40eb4ec9736755e481efe920db",
	"db/rdb.go:RDBDriver.GetByCpeURI":                  "23339537f94022001a3f59565d56b49affc59514ce3f8d2001f0de17cccd3fa2",
	"db/rdb.go:RDBDriver.GetAdvisoriesEuvd":            "11bdd6e87b27947a746fa54ae71a009fa9d04897438971f33b3fb11cad353191",
	"db/rdb.go:RDBDriver.GetAdvisoriesFortinet":        "df9a95299b6e98efc286b3d1e5642c53bc46a646a8f04671e08a80319ee064c5",
	"db/rdb.go:RDBDriver.GetAdvisoriesPaloalto":        "4e98259a92d0163b20fbf4f33145387084eacfed544f72aafd1511cba4691fe0",
	"db/rdb.go:RDBDriver.GetAdvisoriesCisco":           "5dee5f021c1b2abbf1d9b6850f6d0b202bd312c971332cc988a06a8160e15111",
	// The fetch loops fetch.go restates.
	"db/rdb.go:RDBDriver.InsertJvn":   "a865ba4ae757830a3383921789fca7e85a06a597fead136e806a5f90f7c58021",
	"db/rdb.go:RDBDriver.InsertMitre": "f1fd4d7f159ceb61b232f8e9b6c7638b2115c61fbace7494f00e07eff83c07c9",
	"db/rdb.go:RDBDriver.InsertNvd":   "b5c0199e8d30304864595e354b7a77f8272c784664fc9671e765fc50eb631c72",
	// The record loops seqStep and fortinetAll restate: each keeps every
	// record, and the four iterators stop at the first error they yield.
	"db/rdb.go:RDBDriver.InsertCisco":     "a1b970fcdbeec68f56e2ce8bb96273c06936f37184fabf4006d7ae143b9e9e8a",
	"db/rdb.go:RDBDriver.InsertEuvd":      "1330806d35271ba6ce88cad79db4ff56d148f2495bd3dc21a37a16203afcd299",
	"db/rdb.go:RDBDriver.InsertFortinet":  "ba60c29436975ae34032c96a4b77fb352ac49131d0ec87b15ec51b3f5bca3cfd",
	"db/rdb.go:RDBDriver.InsertPaloalto":  "a040dafaa8a3f7aef31f8a8ab051b64ba90ea7467908b61fccbd6909b835176a",
	"db/rdb.go:RDBDriver.InsertVulncheck": "8067824198075ef230c740ed73dbe77999e6d1f2b38fba44856ac7572216fefc",
	// Copied by the parity recorder's gormInsert (phase 4 ruling F9), so
	// the parity goldens hold the rows upstream writes. The recorder went
	// with the PostgreSQL path; a change here means the goldens may no
	// longer show what upstream would store.
	"db/rdb.go:insertNvd":   "8993ab0f0e88e3479dfb2845a347fe07bcf3210dfddc6dd38b0e9ddcd607e01a",
	"db/rdb.go:insertJvn":   "663acf61acd55c909e8be32120bd8e727eaeaa376b6cbf5865a7f14a0dc527a7",
	"db/rdb.go:insertMitre": "f067d72c58abd04f7f9902a23cfd3971965a44507a225bcc86819cfac5238a4c",
}

// portRenames maps the functions match.go renames to their upstream names;
// every other function there keeps its upstream name.
var portRenames = map[string]string{
	"cpeMatch":              "match",
	"samePartVendorProduct": "isSamePartVendorProduct",
	"filterByCpeURI":        "filterCveDetailByCpeURI",
}

// copiedFromGoCVE lists the files that copy go-cve-dictionary code (Apache
// License 2.0). Each keeps the upstream's notice and says what changed
// (§4(b), (c)); go-cve's licence ships with the binary's generated
// third-party licences (untrack-spikes-generate-licences D3).
var copiedFromGoCVE = []string{"fetch.go", "match.go", "rules.go"}

// portHashKeys is the set portHashes must hold, written out so that
// deleting an entry, and with it a check, fails TestPortMatchesUpstream.
var portHashKeys = []string{
	"db/db.go:filterCveDetailByCpeURI",
	"db/db.go:isCpeURIAlsoDefinedInVerifiedDataSource",
	"db/db.go:isSamePartVendorProduct",
	"db/db.go:isSuperORSubset",
	"db/db.go:makeVersionConstraint",
	"db/db.go:match",
	"db/db.go:matchPANOSVer",
	"db/db.go:matchRpmVer",
	"db/db.go:matchSemver",
	"db/rdb.go:RDBDriver.Get",
	"db/rdb.go:RDBDriver.GetAdvisoriesCisco",
	"db/rdb.go:RDBDriver.GetAdvisoriesEuvd",
	"db/rdb.go:RDBDriver.GetAdvisoriesFortinet",
	"db/rdb.go:RDBDriver.GetAdvisoriesPaloalto",
	"db/rdb.go:RDBDriver.GetByCpeURI",
	"db/rdb.go:RDBDriver.GetCveIDs",
	"db/rdb.go:RDBDriver.InsertCisco",
	"db/rdb.go:RDBDriver.InsertEuvd",
	"db/rdb.go:RDBDriver.InsertFortinet",
	"db/rdb.go:RDBDriver.InsertJvn",
	"db/rdb.go:RDBDriver.InsertMitre",
	"db/rdb.go:RDBDriver.InsertNvd",
	"db/rdb.go:RDBDriver.InsertPaloalto",
	"db/rdb.go:RDBDriver.InsertVulncheck",
	"db/rdb.go:RDBDriver.getCveIDsByPartVendorProduct",
	"db/rdb.go:insertJvn",
	"db/rdb.go:insertMitre",
	"db/rdb.go:insertNvd",
}

// Every portHashes sum equals upstream's declaration at the pinned version,
// and portHashes holds exactly portHashKeys.
func TestPortMatchesUpstream(t *testing.T) {
	if got := slices.Sorted(maps.Keys(portHashes)); !slices.Equal(got, portHashKeys) {
		t.Errorf("portHashes keys = %v, want %v", got, portHashKeys)
	}
	hashes, _ := scanHTTPPaths(t, upstreamSourceDir(t))
	for name, want := range portHashes {
		got, ok := hashes[name]
		switch {
		case !ok:
			t.Errorf("go-cve no longer declares %s; review the bump against what copies or relies on it", name)
		case got != want:
			t.Errorf("go-cve %s changed (sha256 %s, want %s); review the diff, carry it into the copy, then update portHashes", name, got, want)
		}
	}
}

// Every function match.go declares is a copy held by a portHashes sum, so a
// copied function cannot go unchecked on a bump.
func TestPortCoversMatchGo(t *testing.T) {
	f, err := parser.ParseFile(token.NewFileSet(), "match.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		n++
		name := fn.Name.Name
		if up, ok := portRenames[name]; ok {
			name = up
		}
		if _, ok := portHashes["db/db.go:"+name]; !ok {
			t.Errorf("match.go declares %s, but portHashes holds no db/db.go:%s", fn.Name.Name, name)
		}
	}
	if n != 9 {
		t.Errorf("match.go declares %d functions, want the 9 copied from go-cve", n)
	}
}

// Global constraints, "Upstream code": every copied file carries the
// Apache-2.0 notice and names the go-cve version go.mod pins, so a bump
// cannot leave a notice stale silently, and no other file in the package
// carries such a notice.
func TestCopiedFilesCarryNotice(t *testing.T) {
	gomod, err := os.ReadFile(filepath.Join("..", "..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^\s*` + regexp.QuoteMeta(upstreamModule) + `\s+(v\S+)`).FindSubmatch(gomod)
	if m == nil {
		t.Fatalf("go.mod does not require %s", upstreamModule)
	}
	version := string(m[1])

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		flat := flatHeader(t, f)
		listed := slices.Contains(copiedFromGoCVE, f)
		hasNotice := strings.Contains(flat, "go-cve-dictionary") && strings.Contains(flat, "Apache License")
		switch {
		case listed && !hasNotice:
			t.Errorf("%s: header does not carry go-cve-dictionary's Apache License notice", f)
		case !listed && hasNotice:
			t.Errorf("%s: carries go-cve-dictionary's notice but is not in copiedFromGoCVE", f)
		}
		if listed && !strings.Contains(flat, version) {
			t.Errorf("%s: header does not name go-cve %s, the version in go.mod; check the copy again", f, version)
		}
	}
	for _, f := range copiedFromGoCVE {
		if !slices.Contains(files, f) {
			t.Errorf("copiedFromGoCVE names %s, which does not exist", f)
		}
	}
}

// flatHeader returns a file's comments before its first import declaration,
// as one line of words, since a notice may wrap across comment lines.
func flatHeader(t *testing.T, f string) string {
	t.Helper()
	src, err := os.ReadFile(f) //nolint:gosec // G304: a file name from this package's own directory
	if err != nil {
		t.Fatal(err)
	}
	header, _, ok := strings.Cut(string(src), "\nimport")
	if !ok {
		header = string(src)
	}
	return strings.Join(strings.Fields(strings.ReplaceAll(header, "//", " ")), " ")
}
