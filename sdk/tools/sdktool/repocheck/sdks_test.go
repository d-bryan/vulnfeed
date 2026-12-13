package repocheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The tests in this file check the five generated SDK directories against capability
// sdk-generation. They read what `make generate` wrote and never edit it.

var sdkTargets = []string{"typescript-fetch", "typescript-angular", "go", "java", "python"}

// buildOutput reports a folder that building or installing an SDK writes and
// git ignores (dependencies, compiled output, Python build and egg-info); the
// checks read what make generate wrote, never these.
func buildOutput(name string) bool {
	switch name {
	case "node_modules", "target", "dist", "build", "__pycache__", ".venv":
		return true
	}
	return strings.HasSuffix(name, ".egg-info")
}

func sdkFile(t *testing.T, target, rel string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(root(), target, rel))
	if err != nil {
		t.Fatalf("%s/%s: %v", target, rel, err)
	}
	return string(b)
}

// Scenarios: Generator default files; Python SDK
func TestNoForeignCIFilesOrTestStubs(t *testing.T) {
	banned := map[string]bool{
		".travis.yml": true, ".gitlab-ci.yml": true, ".github": true, "git_push.sh": true,
		"build.gradle": true, "settings.gradle": true, "gradlew": true, "build.sbt": true,
		"tox.ini": true, "test-requirements.txt": true, "test": true, "tests": true,
	}
	for _, target := range sdkTargets {
		dir := filepath.Join(root(), target)
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && buildOutput(d.Name()) {
				return filepath.SkipDir
			}
			if banned[d.Name()] {
				t.Errorf("%s: generator file %s must not be in the SDK", target, strings.TrimPrefix(p, dir+"/"))
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// Scenarios: MSRC operations; Meta operations
func TestOneAPIClassPerTag(t *testing.T) {
	files := map[string]map[string]string{
		"typescript-fetch":   {"cve": "src/apis/CveApi.ts", "cpe": "src/apis/CpeApi.ts", "oval": "src/apis/OvalApi.ts", "msrc": "src/apis/MsrcApi.ts", "meta": "src/apis/MetaApi.ts"},
		"typescript-angular": {"cve": "api/cve.service.ts", "cpe": "api/cpe.service.ts", "oval": "api/oval.service.ts", "msrc": "api/msrc.service.ts", "meta": "api/meta.service.ts"},
		"go":                 {"cve": "api_cve.go", "cpe": "api_cpe.go", "oval": "api_oval.go", "msrc": "api_msrc.go", "meta": "api_meta.go"},
		"java":               {"cve": "src/main/java/io/github/dbryan/vulnfeed/api/CveApi.java", "cpe": "src/main/java/io/github/dbryan/vulnfeed/api/CpeApi.java", "oval": "src/main/java/io/github/dbryan/vulnfeed/api/OvalApi.java", "msrc": "src/main/java/io/github/dbryan/vulnfeed/api/MsrcApi.java", "meta": "src/main/java/io/github/dbryan/vulnfeed/api/MetaApi.java"},
		"python":             {"cve": "vulnfeed_sdk/api/cve_api.py", "cpe": "vulnfeed_sdk/api/cpe_api.py", "oval": "vulnfeed_sdk/api/oval_api.py", "msrc": "vulnfeed_sdk/api/msrc_api.py", "meta": "vulnfeed_sdk/api/meta_api.py"},
	}
	norm := func(s string) string { return strings.ToLower(strings.ReplaceAll(s, "_", "")) }
	for target, byTag := range files {
		msrc := norm(sdkFile(t, target, byTag["msrc"]))
		for _, op := range []string{"getkbsupersedence", "getmsrcvulnerability"} {
			if !strings.Contains(msrc, op) {
				t.Errorf("%s: MSRC API lacks %s", target, op)
			}
		}
		if !strings.Contains(norm(sdkFile(t, target, byTag["meta"])), "listsources") {
			t.Errorf("%s: meta API lacks listSources", target)
		}
		for _, tag := range []string{"cve", "cpe", "oval"} {
			sdkFile(t, target, byTag[tag])
		}
	}
}

// Scenario: Version 0.1.0
func TestPackageVersionFollowsVERSION(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root(), "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	v := strings.TrimSpace(string(b))
	checks := map[string]struct{ file, want string }{
		"typescript-fetch":   {"package.json", `"version": "` + v + `"`},
		"typescript-angular": {"package.json", `"version": "` + v + `"`},
		"java":               {"pom.xml", "<version>" + v + "</version>"},
		"python":             {"pyproject.toml", `version = "` + v + `"`},
		"go":                 {"README.md", "Package version: " + v},
	}
	for target, c := range checks {
		if !strings.Contains(sdkFile(t, target, c.file), c.want) {
			t.Errorf("%s/%s does not declare %q", target, c.file, c.want)
		}
	}
}

// Scenario: Model docs
func TestMarkdownModelDocs(t *testing.T) {
	for _, target := range []string{"typescript-fetch", "go", "java", "python"} {
		sdkFile(t, target, "docs/ErrorModel.md")
	}
}

// Scenario: HTTP dependencies (jackson-databind-nullable is declared by the native pom template, unused; owner decision 2026-11-30)
func TestJavaDependencies(t *testing.T) {
	pom := sdkFile(t, "java", "pom.xml")
	for _, banned := range []string{"okhttp", "org.apache.httpcomponents"} {
		if strings.Contains(pom, banned) {
			t.Errorf("java/pom.xml depends on %s", banned)
		}
	}
}

// Scenario: Module line after generation
func TestGoModulePath(t *testing.T) {
	first := strings.SplitN(sdkFile(t, "go", "go.mod"), "\n", 2)[0]
	if first != "module github.com/d-bryan/vulnfeed-sdk/sdks/go" {
		t.Fatalf("go.mod first line = %q", first)
	}
	for _, target := range sdkTargets {
		err := filepath.WalkDir(filepath.Join(root(), target), func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				if d != nil && (d.Name() == "node_modules" || d.Name() == "target") {
					return filepath.SkipDir
				}
				return err
			}
			b, _ := os.ReadFile(p)
			if strings.Contains(string(b), "GIT_USER_ID") || strings.Contains(string(b), "GIT_REPO_ID") {
				t.Errorf("%s still holds a git placeholder", p)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// Scenario: Built output (source side: relative imports carry .js)
func TestFetchRelativeImportsCarryJS(t *testing.T) {
	re := regexp.MustCompile(`from '(\.[^']*)'`)
	dir := filepath.Join(root(), "typescript-fetch", "src")
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".ts") {
			return err
		}
		b, _ := os.ReadFile(p)
		for _, m := range re.FindAllStringSubmatch(string(b), -1) {
			if !strings.HasSuffix(m[1], ".js") {
				t.Errorf("%s imports %q without .js", strings.TrimPrefix(p, dir+"/"), m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
