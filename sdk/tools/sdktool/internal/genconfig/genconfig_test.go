package genconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/testutil"
)

func tree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	files["VERSION"] = "0.1.0\n"
	for p, c := range files {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(root, p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, p), []byte(c), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

var base = map[string]string{
	"codegen/config/common.yaml": `normalizer: {KEEP_ONLY_FIRST_TAG_IN_OPERATION: true}
enumNameMappings: {}
additionalProperties: {appName: vulnfeed, licenseInfo: Apache-2.0}
`,
	"codegen/config/sdk-common.yaml": `excludeOperations: [health, ready]
globalProperties: {apiTests: false, modelTests: false, apiDocs: true}
`,
	"spec/derived/openapi-3.0.yaml": `openapi: 3.0.3
paths:
  /healthz:
    get: {operationId: health}
  /readyz:
    get: {operationId: ready}
  /v1/sources:
    get: {operationId: listSources}
  /v1/cves/{cveId}:
    parameters: []
    get: {operationId: getCve}
`,
	"spec/spec.lock": `server: {repo: d-bryan/vulnfeed, source: release, tag: v0.1.0, commit: "efc6"}
openapi: {path: spec/upstream/openapi.yaml, sha256: "aaaa"}
openapi30: {path: spec/upstream/openapi-3.0.yaml, sha256: "bbbb"}
`,
	"tools/versions.env": "GO_VERSION=1.27.4\nOPENAPI_GENERATOR_IMAGE=docker.io/openapitools/openapi-generator-cli:v7.25.0\n",
	"codegen/config/sdk-go.yaml": `generator: go
additionalProperties: {packageName: vulnfeed, packageVersion: "${VERSION}", appName: vulnfeed-go}
git: {host: github.com, userId: d-bryan, repoId: vulnfeed-sdk/sdks/go}
`,
	"codegen/config/sdk-java.yaml": `generator: java
additionalProperties: {library: native, artifactVersion: "${VERSION}"}
templateDir: codegen/templates/java
files:
  Problems.mustache: {templateType: SupportingFiles, destinationFilename: Problems.java}
`,
}

func copyBase() map[string]string {
	m := map[string]string{}
	for k, v := range base {
		m[k] = v
	}
	return m
}

func TestGoRendersMergedFileAndArgs(t *testing.T) {
	root := tree(t, copyBase())
	cfg, args, err := Render(root, "go")
	if err != nil {
		t.Fatal(err)
	}
	want := "additionalProperties:\n  appName: vulnfeed-go\n  licenseInfo: Apache-2.0\n  packageName: vulnfeed\n  packageVersion: 0.1.0\n" +
		"  vulnfeedGeneratorVersion: 7.25.0\n  vulnfeedSdkVersion: 0.1.0\n  vulnfeedServerTag: v0.1.0\n  vulnfeedSpecSha256: bbbb\n"
	if string(cfg) != want {
		t.Fatalf("config =\n%s\nwant\n%s", cfg, want)
	}
	wantArgs := []string{
		"-g", "go",
		"--global-property", "apiDocs=true,apiTests=false,modelTests=false",
		"--openapi-normalizer", "FILTER=operationId:getCve|listSources,KEEP_ONLY_FIRST_TAG_IN_OPERATION=true",
		"--git-host", "github.com", "--git-user-id", "d-bryan", "--git-repo-id", "vulnfeed-sdk/sdks/go",
	}
	if strings.Join(args, " ") != strings.Join(wantArgs, " ") {
		t.Fatalf("args = %q\nwant  %q", args, wantArgs)
	}
}

func TestJavaKeepsTemplateDirAndFiles(t *testing.T) {
	root := tree(t, copyBase())
	cfg, _, err := Render(root, "java")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"artifactVersion: 0.1.0", "templateDir: codegen/templates/java", "Problems.mustache:", "destinationFilename: Problems.java"} {
		if !strings.Contains(string(cfg), want) {
			t.Fatalf("config does not contain %q:\n%s", want, cfg)
		}
	}
}

func TestUnknownTargetNamesItsConfigFile(t *testing.T) {
	_, _, err := Render(tree(t, copyBase()), "rust")
	if err == nil || !strings.Contains(err.Error(), "codegen/config/sdk-rust.yaml") {
		t.Fatalf("Render = %v", err)
	}
}

func TestInvalidYAMLNamesTheFile(t *testing.T) {
	files := copyBase()
	files["codegen/config/sdk-common.yaml"] = "globalProperties: [unclosed\n"
	_, _, err := Render(tree(t, files), "go")
	if err == nil || !strings.Contains(err.Error(), "codegen/config/sdk-common.yaml") {
		t.Fatalf("Render = %v", err)
	}
}

func TestWriteIsReproducible(t *testing.T) {
	root := tree(t, copyBase())
	testutil.Twice(t, func() ([]byte, error) {
		if err := Write(root, "go"); err != nil {
			return nil, err
		}
		cfg, err := os.ReadFile(filepath.Join(root, "build/config/go.yaml"))
		if err != nil {
			return nil, err
		}
		args, err := os.ReadFile(filepath.Join(root, "build/config/go.args"))
		return append(cfg, args...), err
	})
}

// Docs targets merge common.yaml and their own file, never sdk-common.yaml, so
// the operation filter does not apply (add-api-docs design D1).
func TestDocsTargetsSkipTheSDKLayer(t *testing.T) {
	files := copyBase()
	files["codegen/config/docs-asciidoc.yaml"] = "generator: asciidoc\nadditionalProperties: {useMethodAndPath: true}\n"
	cfg, args, err := Render(tree(t, files), "docs-asciidoc")
	if err != nil {
		t.Fatal(err)
	}
	all := string(cfg) + strings.Join(args, " ")
	for _, banned := range []string{"FILTER", "apiTests", "d-bryan"} {
		if strings.Contains(all, banned) {
			t.Errorf("docs-asciidoc rendered %q from sdk-common.yaml:\n%s", banned, all)
		}
	}
	for _, want := range []string{"-g asciidoc", "useMethodAndPath: true", "appName: vulnfeed", "KEEP_ONLY_FIRST_TAG_IN_OPERATION=true"} {
		if !strings.Contains(all, want) {
			t.Errorf("docs-asciidoc lacks %q:\n%s", want, all)
		}
	}
}

// Scenario: Operation added by a new pin
func TestNewOperationIsKeptByTheFilter(t *testing.T) {
	files := copyBase()
	files["spec/derived/openapi-3.0.yaml"] += "  /v1/msrc/kbs:\n    get: {operationId: listMsrcKbs}\n"
	_, args, err := Render(tree(t, files), "go")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(strings.Join(args, " "), "FILTER=operationId:getCve|listMsrcKbs|listSources,") {
		t.Fatalf("args = %q", args)
	}
}

// Scenario: Exclusion names an unknown operation
func TestExclusionOfAnUnknownOperationFails(t *testing.T) {
	files := copyBase()
	files["codegen/config/sdk-common.yaml"] = "excludeOperations: [health, getMetrics]\n"
	_, _, err := Render(tree(t, files), "go")
	if err == nil || !strings.Contains(err.Error(), "getMetrics") {
		t.Fatalf("Render = %v, want getMetrics named", err)
	}
}

func TestExcludeOperationsIsNotPassedToTheGenerator(t *testing.T) {
	cfg, args, err := Render(tree(t, copyBase()), "go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(cfg)+strings.Join(args, " "), "excludeOperations") {
		t.Fatalf("excludeOperations reached the generator:\n%s\n%q", cfg, args)
	}
}

func TestNoExclusionListMeansNoFilter(t *testing.T) {
	files := copyBase()
	files["codegen/config/sdk-common.yaml"] = "globalProperties: {apiTests: false}\n"
	_, args, err := Render(tree(t, files), "go")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(strings.Join(args, " "), "FILTER") {
		t.Fatalf("args = %q", args)
	}
}

func TestMissingLockIsAnError(t *testing.T) {
	files := copyBase()
	delete(files, "spec/spec.lock")
	if _, _, err := Render(tree(t, files), "go"); err == nil || !strings.Contains(err.Error(), "spec/spec.lock") {
		t.Fatalf("Render = %v", err)
	}
}
