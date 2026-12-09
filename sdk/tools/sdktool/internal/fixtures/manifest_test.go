package fixtures

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
)

func TestManifestIsPathAndSizeSorted(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "b/x", "12")
	write(t, dir, "a", "1")
	got, err := Manifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := lock.SHA256([]byte("a 1\nb/x 2\n")); got != want {
		t.Errorf("Manifest = %s, want %s", got, want)
	}
}

func TestManifestChangesWithAGenerationName(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "cve/nvd/20261208T161934Z-d060e3d3.sqlite", "data")
	before, err := Manifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(dir, "cve/nvd/20261208T161934Z-d060e3d3.sqlite"), filepath.Join(dir, "cve/nvd/20261209T000000Z-00000000.sqlite")); err != nil {
		t.Fatal(err)
	}
	after, err := Manifest(dir)
	if err != nil {
		t.Fatal(err)
	}
	if before == after {
		t.Error("Manifest did not change when a generation was renamed")
	}
}

func TestManifestOfMissingOrEmptyDirIsAnError(t *testing.T) {
	if _, err := Manifest(filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("Manifest of a missing directory succeeded")
	}
	empty := t.TempDir()
	if err := os.MkdirAll(filepath.Join(empty, "status"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Manifest(empty); err == nil {
		t.Error("Manifest of a directory without files succeeded")
	}
}
