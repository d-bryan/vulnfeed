package fixtures

import (
	"os"
	"path/filepath"
	"testing"
)

// The copy is never a hard link: a later change to the source must not reach
// the snapshot (ADR-0022).
func TestCloneFileCopiesContent(t *testing.T) {
	dir := t.TempDir()
	src, dst := filepath.Join(dir, "src.sqlite"), filepath.Join(dir, "out", "dst.sqlite")
	write(t, dir, "src.sqlite", "generation data")
	if err := cloneFile(src, dst); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "generation data" {
		t.Errorf("copy = %q", b)
	}
	si, err := os.Stat(src)
	if err != nil {
		t.Fatal(err)
	}
	di, err := os.Stat(dst)
	if err != nil {
		t.Fatal(err)
	}
	if os.SameFile(si, di) {
		t.Error("the copy is a hard link to the source")
	}
}

func TestPlainCopyCopiesContent(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "src", "abc")
	if err := plainCopy(filepath.Join(dir, "src"), filepath.Join(dir, "dst")); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "dst")); string(b) != "abc" {
		t.Errorf("copy = %q", b)
	}
}
