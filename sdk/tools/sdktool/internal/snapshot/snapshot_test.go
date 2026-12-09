package snapshot

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/fixtures"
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

func identity(t *testing.T, root, rel string) string {
	t.Helper()
	id, err := fixtures.Manifest(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// repo has both data directories and an expected.yaml written from them.
func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	write(t, root, "test/fixtures/data/full/cve/nvd/20261208T161934Z-d060e3d3.sqlite", "full")
	write(t, root, "test/fixtures/data/partial/cve/nvd/20261208T161934Z-d060e3d3.sqlite", "partial")
	write(t, root, Expected, "snapshot:\n  full: "+identity(t, root, "test/fixtures/data/full")+
		"\n  partial: "+identity(t, root, "test/fixtures/data/partial")+"\nkb:\n  known: \"5034441\"\n")
	return root
}

// Scenario: Matching snapshot
func TestMatchingSnapshotPasses(t *testing.T) {
	if err := Check(repo(t)); err != nil {
		t.Fatal(err)
	}
}

// Scenario: No snapshot yet
func TestNoDataDirectoryAsksForMakeFixtures(t *testing.T) {
	root := repo(t)
	if err := os.RemoveAll(filepath.Join(root, "test/fixtures/data")); err != nil {
		t.Fatal(err)
	}
	err := Check(root)
	if err == nil || !strings.Contains(err.Error(), "make fixtures") {
		t.Fatalf("Check = %v", err)
	}
}

// Scenario: No snapshot yet (serve calls a missing or empty storage.dir ready,
// so an empty directory must stop the suite too)
func TestEmptyDataDirectoryAsksForMakeFixtures(t *testing.T) {
	root := repo(t)
	partial := filepath.Join(root, "test/fixtures/data/partial")
	if err := os.RemoveAll(partial); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(partial, 0o755); err != nil {
		t.Fatal(err)
	}
	err := Check(root)
	if err == nil || !strings.Contains(err.Error(), "make fixtures") {
		t.Fatalf("Check = %v", err)
	}
}

// Scenario: Snapshot rebuilt since expected values were written
func TestRebuiltDirectoryPrintsBothIdentitiesAndAsksForARefresh(t *testing.T) {
	root := repo(t)
	old := identity(t, root, "test/fixtures/data/full")
	partial := identity(t, root, "test/fixtures/data/partial")
	dir := filepath.Join(root, "test/fixtures/data/full/cve/nvd")
	if err := os.Rename(filepath.Join(dir, "20261208T161934Z-d060e3d3.sqlite"), filepath.Join(dir, "20261209T000000Z-00000000.sqlite")); err != nil {
		t.Fatal(err)
	}
	rebuilt := identity(t, root, "test/fixtures/data/full")
	err := Check(root)
	if err == nil {
		t.Fatal("Check passed on a rebuilt directory")
	}
	msg := err.Error()
	for _, want := range []string{rebuilt, old, "expected.yaml", "snapshot:"} {
		if !strings.Contains(msg, want) {
			t.Errorf("message lacks %q: %s", want, msg)
		}
	}
	if strings.Contains(msg, partial) {
		t.Errorf("message names the matching partial directory: %s", msg)
	}
}

func TestMissingSnapshotKeyIsAnError(t *testing.T) {
	root := repo(t)
	write(t, root, Expected, "kb:\n  known: \"5034441\"\n")
	if err := Check(root); err == nil || !strings.Contains(err.Error(), "snapshot: full") {
		t.Fatalf("Check = %v", err)
	}
}

// Review Focus 5: an expected.yaml from the PostgreSQL snapshot names the new key.
func TestOldSnapshotKeyNamesTheNewKey(t *testing.T) {
	root := repo(t)
	write(t, root, Expected, "snapshot:\n  fixtures: 8773cc9f\n  partial: a04cd002\n")
	if err := Check(root); err == nil || !strings.Contains(err.Error(), "snapshot: full") {
		t.Fatalf("Check = %v", err)
	}
}
