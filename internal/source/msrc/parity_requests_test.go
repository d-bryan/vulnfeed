package msrc

import (
	"os"
	"path/filepath"
	"regexp"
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
	}
	parityKBs = []struct{ name, id string }{
		{"4000001", "4000001"},
		{"4000009-self-only", "4000009"},
		{"4000020-self-and-other", "4000020"},
		{"4100000-three-unordered", "4100000"},
		{"123456789-nine-digits", "123456789"},
		{"9999999-unknown", "9999999"},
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

var parityNameOK = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// Every request has a recorded answer, under a name that is safe as a file
// name and unique.
func TestParityGoldensPresent(t *testing.T) {
	seen := map[string]bool{}
	for _, r := range parityRequests {
		if !parityNameOK.MatchString(r.Name) {
			t.Errorf("request name %q is not file-name safe", r.Name)
		}
		if seen[r.Name] {
			t.Errorf("request name %q is used twice", r.Name)
		}
		seen[r.Name] = true
		if _, err := os.Stat(filepath.Join("testdata", "parity", r.Name+".golden")); err != nil {
			t.Errorf("%s: no golden file: %v", r.Name, err)
		}
	}
	if len(parityRequests) == 0 {
		t.Error("no parity requests")
	}
}
