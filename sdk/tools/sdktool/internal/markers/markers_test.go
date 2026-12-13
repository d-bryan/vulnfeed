package markers

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestScanFindsMarkersAfterSlashesAndHash(t *testing.T) {
	root := t.TempDir()
	write(t, root, "tests/go/contract/a_test.go", "package c\n\n// op: getCve\nfunc TestA() {}\n  // scenario: Unknown CVE ID is not found  \n")
	write(t, root, "tests/python/test_b.py", "# scenario: Unknown CVE ID is not found\n#op: listSources\n")
	got, err := Scan(root, "tests")
	if err != nil {
		t.Fatal(err)
	}
	want := []Marker{
		{Kind: "op", Value: "getCve", File: "tests/go/contract/a_test.go", Line: 3},
		{Kind: "scenario", Value: "Unknown CVE ID is not found", File: "tests/go/contract/a_test.go", Line: 5},
		{Kind: "scenario", Value: "Unknown CVE ID is not found", File: "tests/python/test_b.py", Line: 1},
		{Kind: "op", Value: "listSources", File: "tests/python/test_b.py", Line: 2},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Scan =\n%+v\nwant\n%+v", got, want)
	}
}

func TestScanSkipsDependencyAndOutputFolders(t *testing.T) {
	root := t.TempDir()
	for _, dir := range []string{"node_modules", "target", "build", "dist", "__pycache__", ".venv"} {
		write(t, root, "tests/x/"+dir+"/m.ts", "// op: getCve\n")
	}
	write(t, root, "tests/x/notes.md", "// op: getCve\n")
	got, err := Scan(root, "tests")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("Scan found %+v, want nothing", got)
	}
}

func TestMarkerLabelsThatAreNotMarkers(t *testing.T) {
	root := t.TempDir()
	write(t, root, "tests/go/h_test.go", "// sdk-generation: Declared not found\n// op:\nx := 1 // op: getCve\n")
	got, err := Scan(root, "tests")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("Scan found %+v, want nothing", got)
	}
}

func TestInContract(t *testing.T) {
	cases := map[string]bool{
		"tests/go/contract/contract_test.go":                             true,
		"tests/java/src/test/java/io/x/tests/contract/ContractTest.java": true,
		"tests/go/problem_test.go":                                       false,
		"tests/python/contracts/test_x.py":                               false,
	}
	for file, want := range cases {
		if got := (Marker{File: file}).InContract(); got != want {
			t.Errorf("InContract(%s) = %v, want %v", file, got, want)
		}
	}
}

func TestTargetIsTheFolderUnderTests(t *testing.T) {
	if got := (Marker{File: "tests/typescript-fetch/contract/c.test.ts"}).Target(); got != "typescript-fetch" {
		t.Fatalf("Target = %q", got)
	}
}
