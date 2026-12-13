package cpe

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"testing"
)

// update rewrites the golden files instead of comparing against them:
//
//	go test ./internal/source/cpe -run Golden -update
var update = flag.Bool("update", false, "rewrite testdata/*.golden.json")

// golden compares v's JSON, as the API encodes it, with
// testdata/<name>.golden.json (TEST-008; design D10).
func golden(t *testing.T, name string, v any) {
	t.Helper()
	got, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	got = append(got, '\n')
	path := filepath.Join("testdata", name+".golden.json")
	if *update {
		if err := os.MkdirAll("testdata", 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o600); err != nil {
			t.Fatal(err)
		}
		return
	}
	want, err := os.ReadFile(path) //nolint:gosec // G304: a test-chosen name under testdata/
	if err != nil {
		t.Fatalf("%v (run with -update to create it)", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("%s differs from the golden file; run with -update after checking the change\n--- got ---\n%s", path, got)
	}
}

// The helper round-trips: written with -update, then read back equal.
func TestGoldenHelper(t *testing.T) {
	if *update {
		t.Skip("not while rewriting golden files")
	}
	dir := t.TempDir()
	t.Chdir(dir)
	*update = true
	golden(t, "probe", map[string]int{"a": 1})
	*update = false
	golden(t, "probe", map[string]int{"a": 1})
	if _, err := os.Stat(filepath.Join(dir, "testdata", "probe.golden.json")); err != nil {
		t.Error(err)
	}
}
