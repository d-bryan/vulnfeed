package store

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	currentFile    = "CURRENT"
	currentTmpFile = "CURRENT.tmp"
	generationExt  = ".sqlite"
	tempSuffix     = ".sqlite.tmp"
)

// ErrNotPublished is returned when an item has no CURRENT file, so no
// generation has been published.
var ErrNotPublished = errors.New("not published")

// Build is an unpublished generation of one item: a SQLite file under a
// temporary name that the caller fills through DB and then publishes or
// discards.
type Build struct {
	// DB is the build connection: one connection, journal off, synchronous
	// off. The file is not durable until Publish.
	DB *sql.DB
	// Generation is the file name the build takes once published.
	Generation string
	// Warn, which may be nil, receives non-fatal problems such as a
	// generation file that garbage collection could not remove.
	Warn func(msg string, args ...any)

	root, source, item string
	dir, tmpPath       string
}

// NewBuild creates the item directory under root, deletes the temporary
// files that a killed build left there, and opens a new build file.
func NewBuild(ctx context.Context, root, source, item string) (*Build, error) {
	dir := ItemDir(root, source, item)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create item directory %s: %w", dir, err)
	}
	if err := removeStaleTemps(dir); err != nil {
		return nil, err
	}
	gen, err := newGeneration(time.Now(), rand.Reader)
	if err != nil {
		return nil, err
	}
	tmp := filepath.Join(dir, "."+gen+".tmp")
	db, err := sql.Open(Driver, fileURI(tmp, "_pragma=journal_mode(OFF)&_pragma=synchronous(OFF)"))
	if err != nil {
		return nil, fmt.Errorf("open build file %s: %w", tmp, err)
	}
	db.SetMaxOpenConns(1)
	// Connect now, so an unwritable directory fails here and names the path.
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close() // The ping error is the one to report.
		_ = os.Remove(tmp)
		return nil, fmt.Errorf("open build file %s: %w", tmp, err)
	}
	return &Build{
		DB: db, Generation: gen,
		root: root, source: source, item: item, dir: dir, tmpPath: tmp,
	}, nil
}

// Root returns the storage root that was passed to NewBuild.
func (b *Build) Root() string { return b.root }

// Discard closes the build and removes its file. It is safe to call after
// Publish, and more than once.
func (b *Build) Discard() error {
	closeErr := b.DB.Close()
	if err := os.Remove(b.tmpPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove build file %s: %w", b.tmpPath, err)
	}
	if closeErr != nil {
		return fmt.Errorf("close build file %s: %w", b.tmpPath, closeErr)
	}
	return nil
}

// Publish stores m as the meta row (with Generation set from the build),
// analyzes and closes the database, makes the file durable, renames it into
// place and points CURRENT at it. It then removes old generations. When it
// fails before the rename it removes the temporary file and CURRENT is
// unchanged.
func (b *Build) Publish(ctx context.Context, m Meta) error {
	m.Generation = b.Generation
	if err := b.finish(ctx, m); err != nil {
		_ = b.Discard() // The finish error is the one to report.
		return err
	}
	final := filepath.Join(b.dir, b.Generation)
	if err := os.Rename(b.tmpPath, final); err != nil {
		_ = b.Discard()
		return fmt.Errorf("rename %s to %s: %w", b.tmpPath, final, err)
	}
	// The generation CURRENT names now becomes the previous one. A CURRENT
	// that is missing or unreadable means there is none to keep.
	previous, err := readCurrent(b.dir)
	if err != nil {
		previous = ""
	}
	if err := b.point(); err != nil {
		// CURRENT still names the earlier generation, so the file just
		// renamed into place was never published: do not leave it behind.
		if rmErr := os.Remove(final); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			b.warn("remove unpublished generation", "path", final, "error", rmErr)
		}
		return err
	}
	if err := syncDir(b.dir); err != nil {
		// CURRENT already names the new generation, so it stays.
		return err
	}
	b.gc(previous)
	return nil
}

// finish writes the meta row, runs ANALYZE, closes the database and syncs
// the file.
func (b *Build) finish(ctx context.Context, m Meta) error {
	if err := writeMeta(ctx, b.DB, m); err != nil {
		return err
	}
	if _, err := b.DB.ExecContext(ctx, "ANALYZE"); err != nil {
		return fmt.Errorf("analyze %s: %w", b.tmpPath, err)
	}
	if err := b.DB.Close(); err != nil {
		return fmt.Errorf("close build file %s: %w", b.tmpPath, err)
	}
	return syncFile(b.tmpPath)
}

// point writes CURRENT through CURRENT.tmp: the new generation's name,
// synced, then renamed over CURRENT.
func (b *Build) point() error {
	tmp := filepath.Join(b.dir, currentTmpFile)
	if err := writeSynced(tmp, []byte(b.Generation+"\n")); err != nil {
		return err
	}
	cur := filepath.Join(b.dir, currentFile)
	if err := os.Rename(tmp, cur); err != nil {
		return fmt.Errorf("rename %s to %s: %w", tmp, cur, err)
	}
	return nil
}

// gc keeps the new generation and previous (which may be empty) and removes
// every other generation file. A failed remove is reported through Warn and
// retried at the next publish.
func (b *Build) gc(previous string) {
	entries, err := os.ReadDir(b.dir)
	if err != nil {
		b.warn("garbage collection skipped", "dir", b.dir, "error", err)
		return
	}
	for _, e := range entries {
		n := e.Name()
		if !strings.HasSuffix(n, generationExt) || strings.HasPrefix(n, ".") ||
			n == b.Generation || n == previous {
			continue
		}
		p := filepath.Join(b.dir, n)
		if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			b.warn("remove old generation", "path", p, "error", err)
		}
	}
}

func (b *Build) warn(msg string, args ...any) {
	if b.Warn != nil {
		b.Warn(msg, args...)
	}
}

// Current returns the meta row of the generation CURRENT names, read from the
// file read-only. It returns ErrNotPublished when the item has no CURRENT.
func Current(ctx context.Context, root, source, item string) (Meta, error) {
	dir := ItemDir(root, source, item)
	gen, err := readCurrent(dir)
	if err != nil {
		return Meta{}, err
	}
	path := filepath.Join(dir, gen)
	db, err := sql.Open(Driver, fileURI(path, "mode=ro&immutable=1"))
	if err != nil {
		return Meta{}, fmt.Errorf("open %s: %w", path, err)
	}
	defer func() { _ = db.Close() }() // read-only: a close error loses nothing
	m, err := readMeta(ctx, db)
	if err != nil {
		return Meta{}, fmt.Errorf("%s: %w", path, err)
	}
	return m, nil
}

// Published reports whether the item has a CURRENT file.
func Published(root, source, item string) (bool, error) {
	_, err := readCurrent(ItemDir(root, source, item))
	if errors.Is(err, ErrNotPublished) {
		return false, nil
	}
	return err == nil, err
}

// readCurrent returns the generation file name in dir's CURRENT, or
// ErrNotPublished when there is none.
func readCurrent(dir string) (string, error) {
	path := filepath.Join(dir, currentFile)
	data, err := os.ReadFile(path) //nolint:gosec // G304: a path under the storage root
	if errors.Is(err, os.ErrNotExist) {
		return "", ErrNotPublished
	}
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	name := strings.TrimSpace(string(data))
	if !strings.HasSuffix(name, generationExt) || strings.HasPrefix(name, ".") || filepath.Base(name) != name {
		return "", fmt.Errorf("%s names no generation file: %q", path, name)
	}
	return name, nil
}

// removeStaleTemps deletes the .*.sqlite.tmp files in dir.
func removeStaleTemps(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("list item directory %s: %w", dir, err)
	}
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, ".") && strings.HasSuffix(n, tempSuffix) {
			p := filepath.Join(dir, n)
			if err := os.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
				return fmt.Errorf("remove stale build file %s: %w", p, err)
			}
		}
	}
	return nil
}

// fileURI builds a SQLite file: URI for path with the given query. It
// escapes the characters that would end the path or start an escape.
func fileURI(path, query string) string {
	esc := strings.NewReplacer("%", "%25", "?", "%3F", "#", "%23").Replace(path)
	return "file:" + esc + "?" + query
}

// syncFile fsyncs the file at path.
func syncFile(path string) error {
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

// writeSynced writes data to path and fsyncs it.
func writeSynced(path string, data []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) //nolint:gosec // G304: a path under the storage root
	if err != nil {
		return fmt.Errorf("create %s: %w", path, err)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close() // The write error is the one to report.
		return fmt.Errorf("write %s: %w", path, err)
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

// syncDir fsyncs the directory dir. Windows cannot sync a directory, so a
// sync error is ignored there.
func syncDir(dir string) error {
	d, err := os.Open(dir) //nolint:gosec // G304: the item directory under the storage root
	if err != nil {
		return fmt.Errorf("open %s to sync: %w", dir, err)
	}
	defer func() { _ = d.Close() }() // read-only: a close error loses nothing
	if err := d.Sync(); err != nil && runtime.GOOS != "windows" {
		return fmt.Errorf("sync %s: %w", dir, err)
	}
	return nil
}
