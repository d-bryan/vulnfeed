package msrc

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// parityRequest is one request of the storage-move parity check. The golden
// file testdata/parity/<Name>.golden holds what the API answered when the
// data was in PostgreSQL: the status code, a newline, then the raw body.
// Enabled false is the source switched off (BR-002).
type parityRequest struct {
	Name, Path string
	Enabled    bool
}

// parityCVEs and parityKBs are every key the parity check asks for: each
// fixture record, one the fixture lacks, and the keys the path patterns
// refuse (an advisory ID, a lower-case CVE ID, a 9-digit KB).
var (
	parityCVEs = []struct{ name, id string }{
		{"CVE-2099-0001", "CVE-2099-0001"},
		{"CVE-2099-0002-null-products", "CVE-2099-0002"},
		{"CVE-2099-0004-full", "CVE-2099-0004"},
		{"CVE-2099-0005-empty-products", "CVE-2099-0005"},
		{"ADV990001-advisory", "ADV990001"},
		{"CVE-2099-9999-unknown", "CVE-2099-9999"},
		{"cve-2024-0001-lowercase", "cve-2024-0001"},
		// The record is stored lower case, so the upper-case ID has no row:
		// the lookup is exact.
		{"CVE-2024-0001-uppercase", "CVE-2024-0001"},
	}
	parityKBs = []struct{ name, id string }{
		{"4000001", "4000001"},
		{"4000009-self-only", "4000009"},
		{"4000020-self-and-other", "4000020"},
		{"4100000-three-unordered", "4100000"},
		{"123456789-nine-digits", "123456789"},
		{"9999999-unknown", "9999999"},
		// 4000003 is only ever a successor, never a key.
		{"4000003-successor-only", "4000003"},
		// A 9-digit successor under a valid key: only keys are filtered.
		{"4200000-nine-digit-successor", "4200000"},
		// Duplicates in the stored list are listed once.
		{"4300000-duplicate-successors", "4300000"},
	}
)

// parityRequests is the full list, each request once enabled and once not.
// Task 11 of owned-sqlite-storage replays it against the SQLite path.
var parityRequests = func() []parityRequest {
	var out []parityRequest
	for _, enabled := range []bool{true, false} {
		suffix := ""
		if !enabled {
			suffix = "-disabled"
		}
		for _, c := range parityCVEs {
			out = append(out, parityRequest{"getMsrcVulnerability-" + c.name + suffix, "/v1/msrc/vulnerabilities/" + c.id, enabled})
		}
		for _, k := range parityKBs {
			out = append(out, parityRequest{"getKbSupersedence-" + k.name + suffix, "/v1/msrc/kbs/" + k.id + "/supersedence", enabled})
		}
	}
	return out
}()

// parityFixture returns the two upstream files the parity check loads:
// vulnerability.json and supercedence.json under testdata/parity/upstream.
func parityFixture(t *testing.T) (vulnerabilities, supersedence string) {
	t.Helper()
	read := func(name string) string {
		b, err := os.ReadFile(filepath.Join("testdata", "parity", "upstream", name)) //nolint:gosec // G304: a fixed name under testdata/
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	return read("vulnerability.json"), read("supercedence.json")
}

var (
	parityNameOK     = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
	goldenStatusLine = regexp.MustCompile(`^\d{3}\n`)
)

// Every request has a recorded answer, under a name that is safe as a file
// name and unique, and every golden file belongs to a request.
func TestParityGoldensPresent(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range parityRequests {
		if !parityNameOK.MatchString(r.Name) {
			t.Errorf("request name %q is not file-name safe", r.Name)
		}
		// Lower-cased: the goldens must also stay distinct on a
		// case-insensitive file system.
		if key := strings.ToLower(r.Name); seen[key] {
			t.Errorf("request name %q is used twice", r.Name)
		} else {
			seen[key] = true
		}
		path := filepath.Join("testdata", "parity", r.Name+".golden")
		b, err := os.ReadFile(path) //nolint:gosec // G304: a request name under testdata/
		if err != nil {
			t.Errorf("%s: no golden file: %v", r.Name, err)
			continue
		}
		if !goldenStatusLine.Match(b) {
			t.Errorf("%s: golden does not start with a 3-digit status line", path)
		}
	}
	files, err := filepath.Glob(filepath.Join("testdata", "parity", "*.golden"))
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, r := range parityRequests {
		known[r.Name+".golden"] = true
	}
	for _, f := range files {
		if !known[filepath.Base(f)] {
			t.Errorf("%s belongs to no request", f)
		}
	}
	if len(parityRequests) == 0 {
		t.Error("no parity requests")
	}
}
