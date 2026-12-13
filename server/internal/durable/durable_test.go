package durable_test

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/d-bryan/vulnfeed/server/internal/durable"
)

func TestWriteFileCreatesAndReplaces(t *testing.T) {
	path := filepath.Join(t.TempDir(), "CURRENT")
	for _, content := range []string{"first\n", "second, longer than the first\n", "x"} {
		if err := durable.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(path) //nolint:gosec // G304: a path in the test's temp directory
		if err != nil || string(got) != content {
			t.Fatalf("ReadFile = %q, %v, want %q", got, err, content)
		}
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("the temporary file is left behind: %v", err)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Errorf("mode = %v, want 0600", info.Mode().Perm())
		}
	}
}

func TestWriteFileErrors(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "no-such-dir", "f")
	if err := durable.WriteFile(missing, []byte("x"), 0o600); err == nil {
		t.Error("WriteFile into a missing directory = nil, want an error")
	}
	// A directory in the way of the rename: the old content is not lost.
	target := filepath.Join(dir, "target")
	if err := os.Mkdir(target, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := durable.WriteFile(target, []byte("x"), 0o600); err == nil {
		t.Error("WriteFile over a directory = nil, want an error")
	}
}

func TestSyncFileAndDir(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := durable.SyncFile(path); err != nil {
		t.Errorf("SyncFile = %v", err)
	}
	if err := durable.SyncDir(dir); err != nil {
		t.Errorf("SyncDir = %v", err)
	}
	if err := durable.SyncFile(filepath.Join(dir, "missing")); err == nil {
		t.Error("SyncFile of a missing file = nil, want an error")
	}
	if err := durable.SyncDir(filepath.Join(dir, "missing")); err == nil {
		t.Error("SyncDir of a missing directory = nil, want an error")
	}
}
