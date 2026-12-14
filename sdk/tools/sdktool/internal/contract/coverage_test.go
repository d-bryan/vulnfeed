package contract

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const spec = `openapi: 3.0.3
paths:
  /healthz:
    get:
      operationId: health
  /v1/cves/{cveId}:
    get:
      operationId: getCve
    parameters: []
  /v1/advisories/{id}:
    get:
      operationId: getAdvisory
`

func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, body := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// full marks health, getCve and getAdvisory in every target's contract folder.
func full() map[string]string {
	files := map[string]string{
		"spec/derived/openapi-3.0.yaml":  spec,
		"codegen/config/sdk-common.yaml": "globalProperties: {}\n",
	}
	for _, target := range []string{"typescript-fetch", "typescript-angular", "go", "java", "python"} {
		files["tests/"+target+"/contract/c.go"] = "// op: health\n// op: getCve\n// op: getAdvisory\n"
	}
	return files
}

func TestOperationsAreTheSpecsMinusExcluded(t *testing.T) {
	files := full()
	files["codegen/config/sdk-common.yaml"] = "excludeOperations: [health]\n"
	got, err := Operations(tree(t, files))
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"getAdvisory", "getCve"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Operations = %v, want %v", got, want)
	}
}

func TestFullCoverageHasNoGaps(t *testing.T) {
	got, err := Check(tree(t, full()), nil)
	if err != nil || len(got) != 0 {
		t.Fatalf("Check = %v, %v; want no gaps", got, err)
	}
}

// Scenario: New operation without a test
func TestNewOperationWithoutAPythonTest(t *testing.T) {
	files := full()
	files["tests/python/contract/c.go"] = "// op: health\n// op: getCve\n"
	got, err := Check(tree(t, files), nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"getAdvisory: no contract test in python"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Check = %v, want %v", got, want)
	}
}

func TestMarkerOutsideContractFolderDoesNotCount(t *testing.T) {
	files := full()
	files["tests/go/contract/c.go"] = "// op: health\n// op: getAdvisory\n"
	files["tests/go/problem_test.go"] = "// op: getCve\n"
	got, err := Check(tree(t, files), nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"getCve: no contract test in go"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("Check = %v, want %v", got, want)
	}
}

func TestTargetsLimitTheCheck(t *testing.T) {
	files := full()
	files["tests/python/contract/c.go"] = ""
	got, err := Check(tree(t, files), []string{"go"})
	if err != nil || len(got) != 0 {
		t.Fatalf("Check(go) = %v, %v; want no gaps", got, err)
	}
}

func TestMissingSpecIsAnError(t *testing.T) {
	files := full()
	delete(files, "spec/derived/openapi-3.0.yaml")
	if _, err := Check(tree(t, files), nil); err == nil {
		t.Fatal("Check without the derived spec succeeded")
	}
}
