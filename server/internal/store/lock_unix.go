//go:build !windows

package store

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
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
	for {
		err = unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		if !errors.Is(err, unix.EINTR) {
			break
		}
	}
	if err != nil {
		_ = f.Close() // the lock error is the one to report
		if errors.Is(err, unix.EWOULDBLOCK) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("lock %s: %w", path, err)
	}
	return &Lock{f: f}, true, nil
}

// Unlock releases the lock. Closing the file releases it too, so a crashed
// holder never leaves it held.
func (l *Lock) Unlock() error {
	return l.f.Close()
}
