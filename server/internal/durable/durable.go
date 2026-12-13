// Package durable holds the file-durability steps that storage.dir writers
// share: write a file through a temporary name, fsync it, rename it into
// place, and fsync a directory. internal/store (CURRENT) and internal/status
// (source status files) both use it, so the order and the Windows exception
// live in one place. It imports only the standard library.
package durable

import (
	"fmt"
	"os"
	"runtime"
)

// WriteFile replaces path with data, so that a crash leaves the old file or
// the new one, whole. It writes path+".tmp" with perm, fsyncs it and renames
// it over path. It does not sync the directory: the caller does that with
// SyncDir once the rename, and anything that must land with it, is done.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	tmp := path + ".tmp"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm) //nolint:gosec // G304: a path under the storage root
	if err != nil {
		return fmt.Errorf("create %s: %w", tmp, err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close() // The write error is the one to report.
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close() // The sync error is the one to report.
		return fmt.Errorf("sync %s: %w", tmp, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("rename %s to %s: %w", tmp, path, err)
	}
	return nil
}

// SyncFile fsyncs the file at path.
func SyncFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0) //nolint:gosec // G304: a path under the storage root
	if err != nil {
		return fmt.Errorf("open %s to sync: %w", path, err)
	}
	if err := f.Sync(); err != nil {
		_ = f.Close() // The sync error is the one to report.
		return fmt.Errorf("sync %s: %w", path, err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("close %s: %w", path, err)
	}
	return nil
}

// SyncDir fsyncs the directory dir. Windows cannot sync a directory, so a
// sync error is ignored there.
func SyncDir(dir string) error {
	d, err := os.Open(dir) //nolint:gosec // G304: a directory under the storage root
	if err != nil {
		return fmt.Errorf("open %s to sync: %w", dir, err)
	}
	defer func() { _ = d.Close() }() // read-only: a close error loses nothing
	if err := d.Sync(); err != nil && runtime.GOOS != "windows" {
		return fmt.Errorf("sync %s: %w", dir, err)
	}
	return nil
}
