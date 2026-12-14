package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTryLockExcludesSecondHolder(t *testing.T) {
	root := t.TempDir()
	l1, ok, err := TryLock(root, "msrc")
	if err != nil || !ok {
		t.Fatalf("first TryLock = ok %v, err %v", ok, err)
	}
	l2, ok2, err2 := TryLock(root, "msrc")
	if err2 != nil || ok2 {
		t.Fatalf("second TryLock = ok %v, err %v, want false, nil", ok2, err2)
	}
	if l2 != nil {
		t.Error("second TryLock returned a lock with ok false")
	}
	if err := l1.Unlock(); err != nil {
		t.Fatal(err)
	}
	l3, ok3, err3 := TryLock(root, "msrc")
	if err3 != nil || !ok3 {
		t.Fatalf("third TryLock = ok %v, err %v", ok3, err3)
	}
	if err := l3.Unlock(); err != nil {
		t.Fatal(err)
	}
}

func TestTryLockOtherSourceIndependent(t *testing.T) {
	root := t.TempDir()
	l1, ok, err := TryLock(root, "cve")
	if err != nil || !ok {
		t.Fatalf("TryLock cve = ok %v, err %v", ok, err)
	}
	defer func() { _ = l1.Unlock() }() // the test ends here
	l2, ok, err := TryLock(root, "cpe")
	if err != nil || !ok {
		t.Fatalf("TryLock cpe = ok %v, err %v", ok, err)
	}
	defer func() { _ = l2.Unlock() }() // the test ends here
}

func TestTryLockUnwritableRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	root := filepath.Join(t.TempDir(), "ro")
	if err := os.Mkdir(root, 0o555); err != nil { //nolint:gosec // G301: the test needs a read-only directory
		t.Fatal(err)
	}
	l, ok, err := TryLock(root, "msrc")
	if err == nil {
		_ = l.Unlock()
		t.Fatalf("TryLock on a read-only root = ok %v, nil error", ok)
	}
	if !strings.Contains(err.Error(), root) {
		t.Errorf("error %q does not name %s", err, root)
	}
}
