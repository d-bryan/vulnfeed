package lock

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func releaseLock() Lock {
	return Lock{
		Server:    Server{Repo: "d-bryan/vulnfeed", Source: "release", Tag: "v0.1.0", Commit: "efc64b598de8c5bff0836d06195494d6bfb46018"},
		OpenAPI:   File{Path: "spec/upstream/openapi.yaml", SHA256: "aa", InfoVersion: "0.1.0"},
		OpenAPI30: File{Path: "spec/upstream/openapi-3.0.yaml", SHA256: "bb"},
		Images: &Images{
			Serve:  &Image{Name: "ghcr.io/d-bryan/vulnfeed", Digest: "sha256:11"},
			Ingest: &Image{Name: "ghcr.io/d-bryan/vulnfeed-ingest", Digest: "sha256:22"},
		},
		PinnedAt: "2026-11-30",
	}
}

func TestReleaseLockRoundTripsInSpecOrder(t *testing.T) {
	first := Marshal(releaseLock())
	l, err := Unmarshal(first)
	if err != nil {
		t.Fatal(err)
	}
	if second := Marshal(l); string(second) != string(first) {
		t.Fatalf("round trip changed the file:\n%s\nvs\n%s", first, second)
	}
	text := string(first)
	last := -1
	for _, key := range []string{"server:", "  repo:", "  source:", "  tag:", "  commit:", "openapi:", "openapi30:", "images:", "  serve:", "  ingest:", "pinned_at:"} {
		i := strings.Index(text, "\n"+key)
		if key == "server:" {
			i = strings.Index(text, key)
		}
		if i <= last {
			t.Fatalf("%q is missing or out of SPEC-001 order:\n%s", key, text)
		}
		last = i
	}
	if !strings.Contains(text, `sha256: "aa"`) || !strings.Contains(text, `digest: "sha256:11"`) {
		t.Fatalf("hashes and digests are not quoted:\n%s", text)
	}
	if strings.Contains(text, "roles") {
		t.Fatalf("the lock still records role files:\n%s", text)
	}
}

// A lock written before v0.1.1 still names role files; Verify checks the spec files only.
func TestVerifyIgnoresRoleFilesOfAnOlderLock(t *testing.T) {
	root := repo(t)
	b, err := os.ReadFile(filepath.Join(root, Path))
	if err != nil {
		t.Fatal(err)
	}
	old := string(b) + "roles:\n  sql:\n    path: spec/upstream/roles/roles.sql\n    sha256: \"dd\"\n"
	write(t, filepath.Join(root, Path), []byte(old))
	if err := Verify(root); err != nil {
		t.Fatalf("Verify = %v, want the missing role file ignored", err)
	}
}

// A workspace lock records no images (ADR-0028); every reader of the lock must
// take one without them: a release pin's lock still has them.
func TestLockWithoutImagesRoundTripsVerifiesAndPassesInCI(t *testing.T) {
	root := t.TempDir()
	l := releaseLock()
	l.Server.Source, l.Server.Tag, l.Server.Version = Workspace, "v0.4.0", "v0.4.0"
	l.Images = nil
	for _, f := range []*File{&l.OpenAPI, &l.OpenAPI30} {
		content := []byte("content of " + f.Path + "\n")
		write(t, filepath.Join(root, f.Path), content)
		f.SHA256 = Quoted(sum(content))
	}
	first := Marshal(l)
	if strings.Contains(string(first), "images") {
		t.Fatalf("a lock without images writes the key:\n%s", first)
	}
	back, err := Unmarshal(first)
	if err != nil || back.Images != nil {
		t.Fatalf("Unmarshal = images %+v, %v", back.Images, err)
	}
	if second := Marshal(back); string(second) != string(first) {
		t.Fatalf("round trip changed the file:\n%s\nvs\n%s", first, second)
	}
	write(t, filepath.Join(root, Path), first)
	if err := Verify(root); err != nil {
		t.Fatalf("Verify = %v", err)
	}
	if msg, err := Source(root, true); err != nil || msg != "pin of v0.4.0, source workspace" {
		t.Fatalf("Source in CI = %q, %v", msg, err)
	}
}

func TestWorkspaceLockFieldsAreWrittenOnlyWhenSet(t *testing.T) {
	l := releaseLock()
	if text := string(Marshal(l)); strings.Contains(text, "\n  version:") || strings.Contains(text, "dirty:") {
		t.Fatalf("a release lock writes workspace fields:\n%s", text)
	}
	l.Server.Source, l.Server.Tag, l.Server.Version, l.Server.Dirty = Workspace, "v0.1.3+0a3515d-dirty", "v0.1.3", true
	text := string(Marshal(l))
	want := "  source: workspace\n  tag: v0.1.3+0a3515d-dirty\n  version: \"v0.1.3\"\n  commit: \"efc64b598de8c5bff0836d06195494d6bfb46018\"\n  dirty: true\n"
	if !strings.Contains(text, want) {
		t.Fatalf("workspace lock:\n%s\nwant it to hold\n%s", text, want)
	}
	back, err := Unmarshal([]byte(text))
	if err != nil || back.Server != l.Server {
		t.Fatalf("round trip = %+v, %v", back.Server, err)
	}
}

// repo writes a lock and the four files it names, all matching.
func repo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	l := releaseLock()
	for _, f := range []*File{&l.OpenAPI, &l.OpenAPI30} {
		content := []byte("content of " + f.Path + "\n")
		write(t, filepath.Join(root, f.Path), content)
		f.SHA256 = Quoted(sum(content))
	}
	write(t, filepath.Join(root, Path), Marshal(l))
	return root
}

func write(t *testing.T, path string, b []byte) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestVerifyPassesOnMatchingFiles(t *testing.T) {
	if err := Verify(repo(t)); err != nil {
		t.Fatalf("Verify = %v", err)
	}
}

func TestVerifyNamesAnEditedFileAndBothHashes(t *testing.T) {
	root := repo(t)
	edited := []byte("edited\n")
	write(t, filepath.Join(root, "spec/upstream/openapi.yaml"), edited)
	err := Verify(root)
	if err == nil {
		t.Fatal("Verify = nil, want a failure")
	}
	for _, want := range []string{"lock verify", "spec/upstream/openapi.yaml", sum(edited), sum([]byte("content of spec/upstream/openapi.yaml\n"))} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error %q does not contain %q", err, want)
		}
	}
}

// Scenario (repo-tooling): Missing input file
func TestVerifyNamesAMissingLock(t *testing.T) {
	err := Verify(t.TempDir())
	if err == nil || err.Error() != "sdktool lock verify: spec/spec.lock: file is missing" {
		t.Fatalf("Verify = %v", err)
	}
}

// Scenarios: Workspace lock in CI; Release or local lock in CI; Dirty workspace lock in CI; Any lock on a development machine
func TestSourceInCIAcceptsOnlyACleanWorkspaceIntake(t *testing.T) {
	root := repo(t)
	l, _ := Read(filepath.Join(root, Path))
	set := func(source string, dirty bool) {
		l.Server.Source, l.Server.Dirty = source, dirty
		write(t, filepath.Join(root, Path), Marshal(l))
	}
	set("workspace", false)
	if msg, err := Source(root, true); err != nil || msg != "pin of v0.1.0, source workspace" {
		t.Fatalf("workspace lock in CI: %q, %v", msg, err)
	}
	for _, source := range []string{"release", "local"} {
		set(source, false)
		if _, err := Source(root, false); err != nil {
			t.Fatalf("%s lock outside CI: %v", source, err)
		}
		_, err := Source(root, true)
		if err == nil || !strings.Contains(err.Error(), "source "+source) || !strings.Contains(err.Error(), "v0.1.0") || !strings.Contains(err.Error(), "workspace") {
			t.Fatalf("%s lock in CI: %v, want a failure naming the source, the tag and the workspace", source, err)
		}
	}
	set("workspace", true)
	if msg, err := Source(root, false); err != nil || !strings.HasSuffix(msg, ", dirty") {
		t.Fatalf("dirty workspace lock outside CI: %q, %v", msg, err)
	}
	if _, err := Source(root, true); err == nil || !strings.Contains(err.Error(), "dirty") {
		t.Fatalf("dirty workspace lock in CI: %v, want a failure", err)
	}
}

func TestSourcePassesWithoutALock(t *testing.T) {
	if _, err := Source(t.TempDir(), true); err != nil {
		t.Fatalf("Source = %v", err)
	}
}
