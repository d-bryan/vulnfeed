package oval

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// harden-deployment-config design D7 (CR-045; CON-004): the files that copy
// goval-dictionary code each carry the Apache-2.0 notice, each is listed in
// third_party/goval-dictionary/README.md, and that README names the goval
// version go.mod pins, so a bump cannot leave the notices stale silently.
func TestCopiedFilesCarryNotice(t *testing.T) {
	gomod, err := os.ReadFile(filepath.Join("..", "..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`github\.com/vulsio/goval-dictionary (v\S+)`).FindSubmatch(gomod)
	if m == nil {
		t.Fatal("go.mod does not require goval-dictionary")
	}
	version := string(m[1])

	readme, err := os.ReadFile(filepath.Join("..", "..", "..", "third_party", "goval-dictionary", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(readme), version) {
		t.Errorf("third_party/goval-dictionary/README.md does not name goval %s, the version in go.mod; check the licence again", version)
	}

	glue, err := filepath.Glob("glue_*.go")
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, f := range glue {
		if !strings.HasSuffix(f, "_test.go") {
			files = append(files, f)
		}
	}
	if len(files) != 8 {
		t.Fatalf("glue_<distro>.go files = %v, want the eight families", files)
	}
	files = append(files, "pages.go", "fedora.go", "ubuntu.go")

	for _, f := range files {
		src, err := os.ReadFile(f) //nolint:gosec // G304: a file name from this package's own list
		if err != nil {
			t.Fatal(err)
		}
		// The header is everything before the first import declaration.
		header, _, ok := strings.Cut(string(src), "\nimport")
		if !ok {
			t.Errorf("%s: no import declaration to end the header", f)
			continue
		}
		// A notice may wrap across comment lines.
		flat := strings.Join(strings.Fields(strings.ReplaceAll(header, "//", " ")), " ")
		for _, want := range []string{"goval-dictionary", "Apache License 2.0"} {
			if !strings.Contains(flat, want) {
				t.Errorf("%s: header does not name %q", f, want)
			}
		}
		if !strings.Contains(string(readme), f) {
			t.Errorf("third_party/goval-dictionary/README.md does not list %s", f)
		}
	}
}
