//go:build windows

package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Lock is a held exclusive file lock on one source's directory.
type Lock struct {
	f *os.File
}

// TryLock takes an exclusive lock on <root>/<source>/.lock without blocking,
// creating the directory and the file when they are missing. When another
// holder has the lock it returns ok false and a nil error.
func TryLock(root, source string) (l *Lock, ok bool, err error) {
	dir := filepath.Join(root, source)
	if err := os.MkdirAll(dir, 0o755); err != nil { //nolint:gosec // G301: other users, such as serve's, read the published files
		return nil, false, fmt.Errorf("create %s: %w", dir, err)
	}
	path := filepath.Join(dir, ".lock")
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600) //nolint:gosec // G304: a fixed name under the configured storage.dir
	if err != nil {
		return nil, false, fmt.Errorf("open %s: %w", path, err)
	}
	ol := new(windows.Overlapped)
	err = windows.LockFileEx(windows.Handle(f.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, ol)
	if err != nil {
		_ = f.Close() // the lock error is the one to report
		if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("lock %s: %w", path, err)
	}
	return &Lock{f: f}, true, nil
}

// Unlock releases the lock. Closing the file releases it too, so a crashed
// holder never leaves it held.
func (l *Lock) Unlock() error {
	ol := new(windows.Overlapped)
	uerr := windows.UnlockFileEx(windows.Handle(l.f.Fd()), 0, 1, 0, ol)
	cerr := l.f.Close()
	if uerr != nil {
		return uerr
	}
	return cerr
}
