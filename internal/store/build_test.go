package store

import (
	"context"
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
	ok, err := Published(root, "msrc", "msrc")
	if err != nil || !ok {
		t.Fatalf("Published = %v, %v", ok, err)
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
	ok, err := Published(root, "msrc", "msrc")
	if err != nil || ok {
		t.Errorf("Published = %v, %v, want false, nil", ok, err)
	}
}

func TestGCKeepsCurrentAndPrevious(t *testing.T) {
	root := t.TempDir()
	var gens []string
	for i := 0; i < 3; i++ {
		b := publishOne(t, root)
		gens = append(gens, b.Generation)
		// Generation names sort by second; make them differ.
		time.Sleep(1100 * time.Millisecond)
	}
	want := []string{"CURRENT", gens[1], gens[2]}
	sort.Strings(want)
	got := dirNames(t, root)
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("dir = %v, want %v", got, want)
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
