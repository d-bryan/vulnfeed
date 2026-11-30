package genconfig

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/testutil"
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
	"config/common.yaml": `normalizer: {KEEP_ONLY_FIRST_TAG_IN_OPERATION: true}
enumNameMappings: {}
additionalProperties: {appName: vulnfeed, licenseInfo: Apache-2.0}
`,
	"config/sdk-common.yaml": `globalProperties: {apiTests: false, modelTests: false, apiDocs: true}
`,
	"config/sdk-go.yaml": `generator: go
additionalProperties: {packageName: vulnfeed, packageVersion: "${VERSION}", appName: vulnfeed-go}
git: {host: github.com, userId: d-bryan, repoId: vulnfeed-sdk/sdks/go}
`,
	"config/sdk-java.yaml": `generator: java
additionalProperties: {library: native, artifactVersion: "${VERSION}"}
templateDir: templates/java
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
	want := "additionalProperties:\n  appName: vulnfeed-go\n  licenseInfo: Apache-2.0\n  packageName: vulnfeed\n  packageVersion: 0.1.0\n"
	if string(cfg) != want {
		t.Fatalf("config =\n%s\nwant\n%s", cfg, want)
	}
	wantArgs := []string{
		"-g", "go",
		"--global-property", "apiDocs=true,apiTests=false,modelTests=false",
		"--openapi-normalizer", "KEEP_ONLY_FIRST_TAG_IN_OPERATION=true",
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
	for _, want := range []string{"artifactVersion: 0.1.0", "templateDir: templates/java", "Problems.mustache:", "destinationFilename: Problems.java"} {
		if !strings.Contains(string(cfg), want) {
			t.Fatalf("config does not contain %q:\n%s", want, cfg)
		}
	}
}

func TestUnknownTargetNamesItsConfigFile(t *testing.T) {
	_, _, err := Render(tree(t, copyBase()), "rust")
	if err == nil || !strings.Contains(err.Error(), "config/sdk-rust.yaml") {
		t.Fatalf("Render = %v", err)
	}
}

func TestInvalidYAMLNamesTheFile(t *testing.T) {
	files := copyBase()
	files["config/sdk-common.yaml"] = "globalProperties: [unclosed\n"
	_, _, err := Render(tree(t, files), "go")
	if err == nil || !strings.Contains(err.Error(), "config/sdk-common.yaml") {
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
