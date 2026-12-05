package store

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func testMeta() Meta {
	return Meta{
		Module:           "msrc",
		Item:             "msrc",
		SchemaVersion:    1,
		CodeVersion:      "v0.0.1",
		UpstreamVersion:  "u1",
		UpstreamRevision: "abc123",
		LoadedAt:         time.Date(2026, 12, 4, 10, 11, 12, 123456789, time.UTC),
		Records:          3,
	}
}

func publishOne(t *testing.T, root string) *Build {
	t.Helper()
	ctx := context.Background()
	b, err := NewBuild(ctx, root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := b.DB.ExecContext(ctx, "CREATE TABLE t (x INTEGER) STRICT"); err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(ctx, testMeta()); err != nil {
		t.Fatal(err)
	}
	return b
}

func currentLine(t *testing.T, root string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(ItemDir(root, "msrc", "msrc"), "CURRENT"))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func dirNames(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(ItemDir(root, "msrc", "msrc"))
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names
}

func TestPublishNamesGeneration(t *testing.T) {
	root := t.TempDir()
	b := publishOne(t, root)
	if got := currentLine(t, root); got != b.Generation+"\n" {
		t.Errorf("CURRENT = %q, want %q", got, b.Generation+"\n")
	}
	m, err := Current(context.Background(), root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	want := testMeta()
	want.Generation = b.Generation
	if !m.LoadedAt.Equal(want.LoadedAt) {
		t.Errorf("LoadedAt = %v, want %v", m.LoadedAt, want.LoadedAt)
	}
	m.LoadedAt, want.LoadedAt = time.Time{}, time.Time{}
	if m != want {
		t.Errorf("Current = %+v, want %+v", m, want)
	}
}

func TestDiscardKeepsCurrent(t *testing.T) {
	root := t.TempDir()
	b1 := publishOne(t, root)
	b2, err := NewBuild(context.Background(), root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	if err := b2.Discard(); err != nil {
		t.Fatal(err)
	}
	if got := currentLine(t, root); got != b1.Generation+"\n" {
		t.Errorf("CURRENT = %q, want %q", got, b1.Generation)
	}
	for _, n := range dirNames(t, root) {
		if strings.HasSuffix(n, ".tmp") {
			t.Errorf("leftover temp file %s", n)
		}
	}
}

func TestCurrentBeforePublish(t *testing.T) {
	root := t.TempDir()
	_, err := Current(context.Background(), root, "msrc", "msrc")
	if !errors.Is(err, ErrNotPublished) {
		t.Fatalf("Current err = %v, want ErrNotPublished", err)
	}
}

func TestReadable(t *testing.T) {
	const missing = "20991231T000000Z-deadbeef.sqlite"
	for _, tc := range []struct {
		name   string
		setup  func(t *testing.T, root string)
		schema int
		// check judges Readable's error.
		check func(err error) bool
		want  string
	}{
		{
			name:  "not published",
			setup: func(*testing.T, string) {},
			check: func(err error) bool { return errors.Is(err, ErrNotPublished) },
			want:  "ErrNotPublished",
		},
		{
			name:  "same schema",
			setup: func(t *testing.T, root string) { t.Helper(); publishOne(t, root) },
			check: func(err error) bool { return err == nil },
			want:  "nil",
		},
		{
			name:   "other schema",
			setup:  func(t *testing.T, root string) { t.Helper(); publishOne(t, root) },
			schema: 2,
			check: func(err error) bool {
				var se *SchemaError
				return errors.As(err, &se) && *se == SchemaError{Item: "msrc", Have: 1, Want: 2}
			},
			want: "a *SchemaError{msrc 1 2}",
		},
		{
			name: "missing generation",
			setup: func(t *testing.T, root string) {
				t.Helper()
				dir := ItemDir(root, "msrc", "msrc")
				if err := os.MkdirAll(dir, 0o750); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "CURRENT"), []byte(missing+"\n"), 0o600); err != nil {
					t.Fatal(err)
				}
			},
			check: func(err error) bool {
				var se *SchemaError
				return err != nil && !errors.Is(err, ErrNotPublished) && !errors.As(err, &se)
			},
			want: "an open error",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			tc.setup(t, root)
			schema := tc.schema
			if schema == 0 {
				schema = testMeta().SchemaVersion
			}
			if err := Readable(context.Background(), root, "msrc", "msrc", schema); !tc.check(err) {
				t.Errorf("Readable = %v, want %s", err, tc.want)
			}
			// A read-only check must not create the generation it names.
			if _, err := os.Stat(filepath.Join(ItemDir(root, "msrc", "msrc"), missing)); !os.IsNotExist(err) {
				t.Errorf("Readable created %s: %v", missing, err)
			}
		})
	}
}

// Final review finding 4: serve may run as another user than ingest, so the
// item directory and CURRENT are readable by all, as the generation files
// are. The reference file and directory take the same umask, so the test
// holds whatever umask it runs under.
func TestPublishModes(t *testing.T) {
	root := t.TempDir()
	publishOne(t, root)
	dir := ItemDir(root, "msrc", "msrc")
	refDir := filepath.Join(t.TempDir(), "ref")
	if err := os.Mkdir(refDir, 0o755); err != nil { //nolint:gosec // G301: the reference for a world-readable directory
		t.Fatal(err)
	}
	refFile := filepath.Join(refDir, "f")
	if err := os.WriteFile(refFile, nil, 0o644); err != nil { //nolint:gosec // G306: the reference for a world-readable file
		t.Fatal(err)
	}
	for _, tc := range []struct{ path, ref string }{
		{dir, refDir},
		{filepath.Join(dir, "CURRENT"), refFile},
	} {
		got, err := os.Stat(tc.path)
		if err != nil {
			t.Fatal(err)
		}
		want, err := os.Stat(tc.ref)
		if err != nil {
			t.Fatal(err)
		}
		if got.Mode().Perm() != want.Mode().Perm() {
			t.Errorf("mode of %s = %v, want %v", filepath.Base(tc.path), got.Mode().Perm(), want.Mode().Perm())
		}
	}
}

func TestGCKeepsCurrentAndPrevious(t *testing.T) {
	root := t.TempDir()
	var gens []string
	for i := 0; i < 3; i++ {
		gens = append(gens, publishOne(t, root).Generation)
	}
	wantDir(t, root, "CURRENT", gens[1], gens[2])
}

// TestGCSameSecond publishes back to back, so generation names share a
// second and only the random part differs: GC must keep the generation
// published last and the one before it, whatever the names sort like.
func TestGCSameSecond(t *testing.T) {
	root := t.TempDir()
	var gens []string
	for i := 0; i < 6; i++ {
		gens = append(gens, publishOne(t, root).Generation)
		wantDir(t, root, append([]string{"CURRENT"}, gens[max(0, len(gens)-2):]...)...)
	}
}

func wantDir(t *testing.T, root string, names ...string) {
	t.Helper()
	want := append([]string(nil), names...)
	sort.Strings(want)
	got := dirNames(t, root)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("dir = %v, want %v", got, want)
	}
}

func TestPublishFailedPointLeavesNoOrphan(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	g1 := publishOne(t, root).Generation
	g2 := publishOne(t, root).Generation

	// A directory named CURRENT.tmp makes the write of CURRENT fail.
	blocker := filepath.Join(ItemDir(root, "msrc", "msrc"), currentTmpFile)
	if err := os.Mkdir(blocker, 0o750); err != nil {
		t.Fatal(err)
	}
	b, err := NewBuild(ctx, root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Publish(ctx, testMeta()); err == nil {
		t.Fatal("Publish succeeded with CURRENT.tmp blocked")
	}
	if _, err := os.Stat(filepath.Join(ItemDir(root, "msrc", "msrc"), b.Generation)); !os.IsNotExist(err) {
		t.Errorf("unpublished generation still there: %v", err)
	}
	if got := currentLine(t, root); got != g2+"\n" {
		t.Errorf("CURRENT = %q, want %q", got, g2)
	}
	wantDir(t, root, "CURRENT", currentTmpFile, g1, g2)

	if err := os.Remove(blocker); err != nil {
		t.Fatal(err)
	}
	g3 := publishOne(t, root).Generation
	wantDir(t, root, "CURRENT", g2, g3)
}

func TestReadCurrentRejectsBadNames(t *testing.T) {
	for _, name := range []string{".", "..", "x.tmp", ".hidden.sqlite", "../x.sqlite", ""} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			dir := ItemDir(root, "msrc", "msrc")
			if err := os.MkdirAll(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, "CURRENT"), []byte(name+"\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			_, err := Current(context.Background(), root, "msrc", "msrc")
			if err == nil || errors.Is(err, ErrNotPublished) {
				t.Errorf("Current err = %v, want an error that is not ErrNotPublished", err)
			}
		})
	}
}

func TestNewBuildRemovesStaleTemp(t *testing.T) {
	root := t.TempDir()
	dir := ItemDir(root, "msrc", "msrc")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	stale := filepath.Join(dir, ".x.sqlite.tmp")
	if err := os.WriteFile(stale, []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	b, err := NewBuild(context.Background(), root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(stale); !os.IsNotExist(err) {
		t.Errorf("stale temp still there: %v", err)
	}
	if err := b.Discard(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "CURRENT")); !os.IsNotExist(err) {
		t.Errorf("CURRENT exists after a discarded first build: %v", err)
	}
}

func TestPublishRejectsUnknownModule(t *testing.T) {
	root := t.TempDir()
	b1 := publishOne(t, root)
	ctx := context.Background()
	b2, err := NewBuild(ctx, root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	m := testMeta()
	m.Module = "nvd"
	if err := b2.Publish(ctx, m); err == nil {
		t.Fatal("Publish accepted module nvd")
	}
	if got := currentLine(t, root); got != b1.Generation+"\n" {
		t.Errorf("CURRENT = %q, want %q", got, b1.Generation)
	}
	for _, n := range dirNames(t, root) {
		if strings.HasSuffix(n, ".tmp") {
			t.Errorf("leftover temp file %s", n)
		}
	}
}

func TestNewBuildUnwritableRoot(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	root := filepath.Join(t.TempDir(), "ro")
	if err := os.Mkdir(root, 0o500); err != nil {
		t.Fatal(err)
	}
	_, err := NewBuild(context.Background(), root, "msrc", "msrc")
	if err == nil {
		t.Fatal("NewBuild succeeded in an unwritable root")
	}
	if !strings.Contains(err.Error(), root) {
		t.Errorf("error %q does not name %s", err, root)
	}
}

func TestPublishPathWithURICharacters(t *testing.T) {
	root := filepath.Join(t.TempDir(), "a#b?c%d")
	b := publishOne(t, root)
	m, err := Current(context.Background(), root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	if m.Generation != b.Generation {
		t.Errorf("Current generation = %q, want %q", m.Generation, b.Generation)
	}
}

// serve opens generations with fileURI's mode=ro&immutable=1 and relies on
// SQLite itself refusing writes: a driver that dropped the URI query would
// open the file read-write. The root holds URI characters, so the escaping
// is exercised too.
func TestReadOnlyOpenRefusesWrites(t *testing.T) {
	root := filepath.Join(t.TempDir(), "a#b?c%d")
	b := publishOne(t, root)
	path := filepath.Join(ItemDir(root, "msrc", "msrc"), b.Generation)
	before, err := os.ReadFile(path) //nolint:gosec // G304: a path under the test's temp dir
	if err != nil {
		t.Fatal(err)
	}
	db, err := sql.Open(Driver, fileURI(path, "mode=ro&immutable=1"))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = db.Close() }() // read-only: a close error loses nothing
	ctx := context.Background()
	var n int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM t").Scan(&n); err != nil {
		t.Fatalf("read on a read-only open: %v", err)
	}
	for _, stmt := range []string{"INSERT INTO t VALUES (1)", "CREATE TABLE u (x INTEGER)"} {
		if _, err := db.ExecContext(ctx, stmt); err == nil {
			t.Errorf("Exec(%q) on a read-only open = nil error, want a refusal", stmt)
		}
	}
	after, err := os.ReadFile(path) //nolint:gosec // G304: a path under the test's temp dir
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(before, after) {
		t.Error("generation file changed under a read-only open")
	}
}

func TestBuildRoot(t *testing.T) {
	root := t.TempDir()
	b, err := NewBuild(context.Background(), root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = b.Discard() }()
	if b.Root() != root {
		t.Errorf("Root = %q, want %q", b.Root(), root)
	}
}

// swapSyncDir replaces syncDir for the test and returns the directories it
// was called with.
func swapSyncDir(t *testing.T, fn func(call int, dir string) error) *[]string {
	t.Helper()
	var dirs []string
	old := syncDir
	syncDir = func(dir string) error {
		dirs = append(dirs, dir)
		return fn(len(dirs), dir)
	}
	t.Cleanup(func() { syncDir = old })
	return &dirs
}

// The generation's directory entry must be durable before CURRENT names it,
// or a crash could leave CURRENT pointing at a file the directory lost.
func TestPublishSyncsDirBeforeCurrent(t *testing.T) {
	root := t.TempDir()
	prev := publishOne(t, root).Generation
	ctx := context.Background()
	b, err := NewBuild(ctx, root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	dir := ItemDir(root, "msrc", "msrc")
	dirs := swapSyncDir(t, func(call int, d string) error {
		switch call {
		case 1:
			if _, err := os.Stat(filepath.Join(d, b.Generation)); err != nil {
				t.Errorf("at sync 1 the generation file is missing: %v", err)
			}
			if got := currentLine(t, root); got != prev+"\n" {
				t.Errorf("at sync 1 CURRENT = %q, want the previous %q", got, prev+"\n")
			}
		case 2:
			if got := currentLine(t, root); got != b.Generation+"\n" {
				t.Errorf("at sync 2 CURRENT = %q, want %q", got, b.Generation+"\n")
			}
		}
		return nil
	})
	if err := b.Publish(ctx, testMeta()); err != nil {
		t.Fatal(err)
	}
	if len(*dirs) != 2 || (*dirs)[0] != dir || (*dirs)[1] != dir {
		t.Errorf("syncDir calls = %q, want two of %q", *dirs, dir)
	}
}

func TestPublishSyncsDirOnFirstPublish(t *testing.T) {
	root := t.TempDir()
	ctx := context.Background()
	b, err := NewBuild(ctx, root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	dirs := swapSyncDir(t, func(call int, d string) error {
		if call == 1 {
			if _, err := os.Stat(filepath.Join(d, "CURRENT")); !os.IsNotExist(err) {
				t.Errorf("at sync 1 CURRENT exists: %v", err)
			}
		}
		return nil
	})
	if err := b.Publish(ctx, testMeta()); err != nil {
		t.Fatal(err)
	}
	if len(*dirs) != 2 {
		t.Errorf("syncDir calls = %d, want 2", len(*dirs))
	}
}

func TestPublishFirstDirSyncFails(t *testing.T) {
	root := t.TempDir()
	prev := publishOne(t, root).Generation
	ctx := context.Background()
	b, err := NewBuild(ctx, root, "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	boom := errors.New("sync boom")
	dirs := swapSyncDir(t, func(int, string) error { return boom })
	if err := b.Publish(ctx, testMeta()); !errors.Is(err, boom) {
		t.Fatalf("Publish error = %v, want %v", err, boom)
	}
	if len(*dirs) != 1 {
		t.Errorf("syncDir calls = %d, want 1: CURRENT must not be written after a failed sync", len(*dirs))
	}
	if got := currentLine(t, root); got != prev+"\n" {
		t.Errorf("CURRENT = %q, want %q", got, prev+"\n")
	}
	wantDir(t, root, "CURRENT", prev)
}

func TestBuildEnforcesForeignKeys(t *testing.T) {
	ctx := context.Background()
	b, err := NewBuild(ctx, t.TempDir(), "msrc", "msrc")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = b.Discard() })
	for _, q := range []string{
		"CREATE TABLE p(k TEXT PRIMARY KEY) STRICT",
		"CREATE TABLE c(k TEXT REFERENCES p(k)) STRICT",
	} {
		if _, err := b.DB.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	_, err = b.DB.ExecContext(ctx, "INSERT INTO c VALUES('x')")
	if err == nil || !strings.Contains(err.Error(), "FOREIGN KEY") {
		t.Errorf("insert of an orphan row error = %v, want a FOREIGN KEY error", err)
	}
}
