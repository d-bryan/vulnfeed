package repocheck

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The Java tests resolve the SDK from the local Maven repository, where every
// version ever built stays installed. A version written in tests/java/pom.xml
// goes stale at the next release-prep and then silently tests an old jar
// (passing locally, failing in CI's empty repository), so the Makefile passes
// the version from VERSION and the pom names none.
func TestJavaTestsTakeTheSDKVersionFromVersionFile(t *testing.T) {
	b, err := os.ReadFile(filepath.Join(root(), "VERSION"))
	if err != nil {
		t.Fatal(err)
	}
	want := "-Dvulnfeed-sdk.version=" + strings.TrimSpace(string(b))

	for _, target := range []string{"test-unit-java", "test-contract-java", "test-integration-java"} {
		t.Run(target, func(t *testing.T) {
			out, err := makeIn(t, nil, "-n", target)
			if err != nil {
				t.Fatalf("make -n %s: %v %s", target, err, out)
			}
			for _, line := range strings.Split(out, "\n") {
				if strings.Contains(line, "mvn") && !strings.Contains(line, want) {
					t.Errorf("make -n %s runs %q, want it to pass %s", target, line, want)
				}
			}
			if !strings.Contains(out, "mvn") {
				t.Errorf("make -n %s = %q, want a mvn command", target, out)
			}
		})
	}

	pom, err := os.ReadFile(filepath.Join(root(), "tests", "java", "pom.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if m := regexp.MustCompile(`<vulnfeed-sdk\.version>[^<]*</vulnfeed-sdk\.version>`).Find(pom); m != nil {
		t.Errorf("tests/java/pom.xml sets %s, want no version there (make passes it from VERSION)", m)
	}
	if !strings.Contains(string(pom), "<version>${vulnfeed-sdk.version}</version>") {
		t.Errorf("tests/java/pom.xml does not take the SDK version from ${vulnfeed-sdk.version}")
	}
}
