package snapshot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repo has both dumps and an expected.yaml written from them.
func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, "test/fixtures/fixtures.dump", "full")
	write(t, root, "test/fixtures/fixtures-partial.dump", "partial")
	write(t, root, Expected, "snapshot:\n  fixtures: "+lock.SHA256([]byte("full"))+"\n  partial: "+lock.SHA256([]byte("partial"))+"\nkb:\n  known: \"5034441\"\n")
	return root
}

// Scenario: Matching snapshot
func TestMatchingSnapshotPasses(t *testing.T) {
	if err := Check(repo(t)); err != nil {
		t.Fatal(err)
	}
}

// Scenario: No snapshot yet
func TestNoDumpAsksForMakeFixtures(t *testing.T) {
	root := repo(t)
	for _, f := range []string{"fixtures.dump", "fixtures-partial.dump"} {
		if err := os.Remove(filepath.Join(root, "test/fixtures", f)); err != nil {
			t.Fatal(err)
		}
	}
	err := Check(root)
	if err == nil || !strings.Contains(err.Error(), "make fixtures") {
		t.Fatalf("Check = %v", err)
	}
}

// Scenario: Snapshot rebuilt since expected values were written
func TestRebuiltDumpPrintsBothHashesAndAsksForARefresh(t *testing.T) {
	root := repo(t)
	write(t, root, "test/fixtures/fixtures.dump", "rebuilt")
	err := Check(root)
	if err == nil {
		t.Fatal("Check passed on a rebuilt dump")
	}
	msg := err.Error()
	for _, want := range []string{lock.SHA256([]byte("rebuilt")), lock.SHA256([]byte("full")), "expected.yaml", "snapshot:"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q: %s", want, msg)
		}
	}
	if strings.Contains(msg, lock.SHA256([]byte("partial"))) {
		t.Errorf("message names the matching partial dump: %s", msg)
	}
}

func TestMissingSnapshotKeyIsAnError(t *testing.T) {
	root := repo(t)
	write(t, root, Expected, "kb:\n  known: \"5034441\"\n")
	if err := Check(root); err == nil || !strings.Contains(err.Error(), "snapshot:") {
		t.Fatalf("Check = %v", err)
	}
}
