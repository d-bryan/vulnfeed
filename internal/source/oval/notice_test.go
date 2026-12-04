package oval

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// copiedFromGoval lists the files that copy goval-dictionary code (Apache
// License 2.0). Each keeps the upstream's notice and says what changed
// (§4(b), (c)); goval's licence ships with the binary's generated third-party
// licences (untrack-spikes-generate-licences D3).
var copiedFromGoval = []string{
	"glue.go",
	"glue_alpine.go", "glue_amazon.go", "glue_debian.go", "glue_fedora.go",
	"glue_oracle.go", "glue_redhat.go", "glue_suse.go", "glue_ubuntu.go",
	"pages.go", "rules.go", "fedora.go", "ubuntu.go",
}

// harden-deployment-config design D7 (CR-045; CON-004), as changed by
// untrack-spikes-generate-licences D3: every copied file carries the
// Apache-2.0 notice and names the goval version go.mod pins, so a bump cannot
// leave the notices stale silently; no file in the package carries such a
// notice without being on the list; and no notice points at the removed
// third_party/ directory.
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

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		flat := flatHeader(t, f)
		listed := slices.Contains(copiedFromGoval, f)
		hasNotice := strings.Contains(flat, "goval-dictionary") && strings.Contains(flat, "Apache License 2.0")
		switch {
		case listed && !hasNotice:
			t.Errorf("%s: header does not carry goval-dictionary's Apache License 2.0 notice", f)
		case !listed && hasNotice:
			t.Errorf("%s: carries goval-dictionary's notice but is not in copiedFromGoval", f)
		}
		if listed && !strings.Contains(flat, version) {
			t.Errorf("%s: header does not name goval %s, the version in go.mod; check the copy again", f, version)
		}
		if strings.Contains(flat, "third_party") {
			t.Errorf("%s: header still points at third_party/, which no longer exists", f)
		}
	}
	for _, f := range copiedFromGoval {
		if !slices.Contains(files, f) {
			t.Errorf("copiedFromGoval names %s, which does not exist", f)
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
