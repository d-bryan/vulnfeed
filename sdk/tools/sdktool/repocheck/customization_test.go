package repocheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
)

// The tests in this file check the generated SDKs against capability
// sdk-customization (add-sdk-customization design D5).

// Scenario: Probes absent
func TestNoSDKHasTheProbeOperations(t *testing.T) {
	for _, target := range sdkTargets {
		dir := filepath.Join(root(), "sdks", target)
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if buildOutput(d.Name()) {
					return filepath.SkipDir
				}
				return nil
			}
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for _, probe := range []string{"/healthz", "/readyz"} {
				if strings.Contains(string(b), probe) {
					t.Errorf("%s: %s mentions %s", target, strings.TrimPrefix(p, dir+"/"), probe)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// specVersionFiles are the spec version files of design D3.
var specVersionFiles = map[string]string{
	"typescript-fetch":   "src/specVersion.ts",
	"typescript-angular": "spec-version/index.ts",
	"go":                 "spec_version.go",
	"java":               "src/main/java/io/github/dbryan/vulnfeed/SpecVersion.java",
	"python":             "vulnfeed_sdk/spec_version.py",
}

// Scenarios: Constants after a pin; Constants after a workspace intake of an unreleased spec
func TestSpecVersionConstantsMatchTheirSources(t *testing.T) {
	l, err := lock.Read(filepath.Join(root(), lock.Path))
	if err != nil {
		t.Fatal(err)
	}
	version, err := os.ReadFile(filepath.Join(root(), "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	env, err := os.ReadFile(filepath.Join(root(), "tools", "versions.env"))
	if err != nil {
		t.Fatal(err)
	}
	image := envFile(env)["OPENAPI_GENERATOR_IMAGE"]
	want := map[string]string{
		"SERVER_TAG":        l.Server.Tag,
		"SPEC_SHA256":       string(l.OpenAPI30.SHA256),
		"SDK_VERSION":       strings.TrimSpace(string(version)),
		"GENERATOR_VERSION": strings.TrimPrefix(image[strings.LastIndex(image, ":")+1:], "v"),
	}
	for target, rel := range specVersionFiles {
		text := sdkFile(t, target, rel)
		for name, value := range want {
			re := regexp.MustCompile(`\b` + name + `\b[^"\n]*"` + regexp.QuoteMeta(value) + `"`)
			if !re.MatchString(text) {
				t.Errorf("%s: %s does not set %s to %q", target, rel, name, value)
			}
		}
	}
}
