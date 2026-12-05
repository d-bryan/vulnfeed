package cpe

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// copiedFromGoCPE lists the files that copy go-cpe-dictionary code (Apache
// License 2.0). Each keeps the upstream's notice and says what changed
// (§4(b), (c)); go-cpe's licence ships with the binary's generated
// third-party licences (untrack-spikes-generate-licences D3).
var copiedFromGoCPE = []string{"convert.go"}

// Global constraints, "Upstream code": every copied file carries the
// Apache-2.0 notice and names the go-cpe version go.mod pins, so a bump
// cannot leave a notice stale silently, and no other file in the package
// carries such a notice.
func TestCopiedFilesCarryNotice(t *testing.T) {
	gomod, err := os.ReadFile(filepath.Join("..", "..", "..", "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`github\.com/vulsio/go-cpe-dictionary (v\S+)`).FindSubmatch(gomod)
	if m == nil {
		t.Fatal("go.mod does not require go-cpe-dictionary")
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
		listed := slices.Contains(copiedFromGoCPE, f)
		hasNotice := strings.Contains(flat, "go-cpe-dictionary") && strings.Contains(flat, "Apache License")
		switch {
		case listed && !hasNotice:
			t.Errorf("%s: header does not carry go-cpe-dictionary's Apache License notice", f)
		case !listed && hasNotice:
			t.Errorf("%s: carries go-cpe-dictionary's notice but is not in copiedFromGoCPE", f)
		}
		if listed && !strings.Contains(flat, version) {
			t.Errorf("%s: header does not name go-cpe %s, the version in go.mod; check the copy again", f, version)
		}
	}
	for _, f := range copiedFromGoCPE {
		if !slices.Contains(files, f) {
			t.Errorf("copiedFromGoCPE names %s, which does not exist", f)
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

// convertChunks restates go-cpe's insert loop and calls its converter: on a
// go-cpe bump this fails when either changed. Review the diff, carry it into
// convert.go (and the count guard in load.go), then update convertHashes.
func TestConvertMatchesUpstream(t *testing.T) {
	hashes, _ := scanHTTPPaths(t, upstreamSourceDir(t))
	want := []string{"db/rdb.go:RDBDriver.deleteAndInsertCpes", "models/models.go:ConvertToModels"}
	var keys []string
	for k := range convertHashes {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if !slices.Equal(keys, want) {
		t.Errorf("convertHashes keys = %v, want %v", keys, want)
	}
	for name, sum := range convertHashes {
		got, ok := hashes[name]
		switch {
		case !ok:
			t.Errorf("go-cpe no longer declares %s; review the bump against convert.go", name)
		case got != sum:
			t.Errorf("go-cpe %s changed (sha256 %s, want %s); carry the change into convert.go, then update convertHashes", name, got, sum)
		}
	}
}
