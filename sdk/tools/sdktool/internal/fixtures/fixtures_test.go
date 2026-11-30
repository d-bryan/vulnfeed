package fixtures

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
)

// runner answers each command line from the first rule whose prefix matches
// it, and succeeds with no output otherwise; it records every line.
type runner struct {
	rules []rule
	calls []string
}

type rule struct {
	prefix string
	out    string
	err    error
}

func (r *runner) on(prefix, out string, err error) { r.rules = append(r.rules, rule{prefix, out, err}) }

func (r *runner) Run(name string, args []string) ([]byte, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	r.calls = append(r.calls, line)
	for _, ru := range r.rules {
		if strings.HasPrefix(line, ru.prefix) {
			return []byte(ru.out), ru.err
		}
	}
	return nil, nil
}

func (r *runner) started() []string {
	var out []string
	for _, c := range r.calls {
		if strings.HasPrefix(c, "podman run ") || strings.HasPrefix(c, "podman network create") {
			out = append(out, c)
		}
	}
	return out
}

func (r *runner) index(t *testing.T, contains string) int {
	t.Helper()
	for i, c := range r.calls {
		if strings.Contains(c, contains) {
			return i
		}
	}
	t.Fatalf("no command contains %q; calls:\n%s", contains, strings.Join(r.calls, "\n"))
	return -1
}

const (
	serveRef  = "ghcr.io/d-bryan/vulnfeed@sha256:dd9f"
	ingestRef = "ghcr.io/d-bryan/vulnfeed-ingest@sha256:3d6d"
	pgRef     = "docker.io/library/postgres:18.7-trixie@sha256:c699"
)

func write(t *testing.T, root, rel, body string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

// repo writes a release lock whose files all match, the settings file and the
// init wrapper; edit changes the lock before it is written.
func repo(t *testing.T, edit func(*lock.Lock)) string {
	t.Helper()
	root := t.TempDir()
	l := lock.Lock{
		Server:    lock.Server{Repo: "d-bryan/vulnfeed", Source: "release", Tag: "v0.1.0", Commit: "efc6"},
		OpenAPI:   lock.File{Path: "spec/upstream/openapi.yaml"},
		OpenAPI30: lock.File{Path: "spec/upstream/openapi-3.0.yaml"},
		Roles: lock.Roles{
			Script: lock.File{Path: "spec/upstream/roles/10-roles.sh"},
			SQL:    lock.File{Path: "spec/upstream/roles/roles.sql"},
		},
		Images: &lock.Images{
			Serve:  &lock.Image{Name: "ghcr.io/d-bryan/vulnfeed", Digest: "sha256:dd9f"},
			Ingest: &lock.Image{Name: "ghcr.io/d-bryan/vulnfeed-ingest", Digest: "sha256:3d6d"},
		},
	}
	for _, f := range []*lock.File{&l.OpenAPI, &l.OpenAPI30, &l.Roles.Script, &l.Roles.SQL} {
		body := "content of " + f.Path + "\n"
		write(t, root, f.Path, body)
		f.SHA256 = lock.Quoted(lock.SHA256([]byte(body)))
	}
	if edit != nil {
		edit(&l)
	}
	write(t, root, lock.Path, string(lock.Marshal(l)))
	write(t, root, Settings, "stale_after: 87600h\n")
	write(t, root, "test/postgres/init/10-roles.sh", "#!/usr/bin/env bash\n")
	return root
}

const sourcesOK = `{"items":[{"source":"cve","feed":"nvd","status":"ok"},{"source":"cve","feed":"cisco","status":"disabled"},{"source":"oval","feed":"debian","release":"12","status":"ok"},{"source":"msrc","status":"ok"}]}`

func options(root, sources string) Options {
	return Options{
		Root:     root,
		Engine:   "podman",
		Postgres: pgRef,
		Sleep:    func(time.Duration) {},
		Get: func(url string) (int, []byte, error) {
			if strings.HasSuffix(url, "/v1/sources") {
				return 200, []byte(sources), nil
			}
			return 200, []byte("{}"), nil
		},
	}
}

// goodRunner answers like a working engine; the dumps the copies would bring
// back are written by the test into build/fixtures.
func goodRunner() *runner {
	r := &runner{}
	r.on("podman port ", "127.0.0.1:41234\n", nil)
	return r
}

func dumpsInBuild(t *testing.T, root string) {
	write(t, root, "build/fixtures/fixtures-partial.dump", "partial dump")
	write(t, root, "build/fixtures/fixtures.dump", "full dump")
}

func existsIn(root, rel string) bool {
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil
}

// Scenario: Existing snapshot
func TestExistingSnapshotIsKept(t *testing.T) {
	root := repo(t, nil)
	write(t, root, "test/fixtures/fixtures.dump", "old")
	r := goodRunner()
	err := Build(r, options(root, sourcesOK))
	if err == nil || !strings.Contains(err.Error(), "REBUILD=1") {
		t.Fatalf("Build = %v, want a refusal naming REBUILD=1", err)
	}
	if len(r.calls) != 0 {
		t.Fatalf("ran %v", r.calls)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "test/fixtures/fixtures.dump")); string(b) != "old" {
		t.Fatal("the existing dump changed")
	}
}

// Scenario: Edited role file stops the build
func TestEditedRoleFileStopsBeforeAnyContainer(t *testing.T) {
	root := repo(t, nil)
	write(t, root, "spec/upstream/roles/roles.sql", "edited\n")
	r := goodRunner()
	err := Build(r, options(root, sourcesOK))
	want := lock.SHA256([]byte("edited\n"))
	if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), lock.SHA256([]byte("content of spec/upstream/roles/roles.sql\n"))) {
		t.Fatalf("Build = %v, want both hashes", err)
	}
	if len(r.calls) != 0 {
		t.Fatalf("ran %v", r.calls)
	}
}

// Scenario: Local pin without an ingest image
func TestLocalPinWithoutIngestImageStopsBeforeAnyContainer(t *testing.T) {
	root := repo(t, func(l *lock.Lock) {
		l.Server.Source = "local"
		l.Images = &lock.Images{Serve: &lock.Image{Name: "localhost/vulnfeed:local", ID: "sha256:33"}}
	})
	r := goodRunner()
	err := Build(r, options(root, sourcesOK))
	if err == nil || !strings.Contains(err.Error(), "ingest image") {
		t.Fatalf("Build = %v, want the missing ingest image named", err)
	}
	if len(r.calls) != 0 {
		t.Fatalf("ran %v", r.calls)
	}
}

// Scenario: No registry login for a private image
func TestMissingLoginStopsBeforeAnyIngest(t *testing.T) {
	root := repo(t, nil)
	r := goodRunner()
	r.rules = append([]rule{
		{"podman image inspect --format {{.Id}} " + ingestRef, "", errors.New("image not known")},
		{"podman pull --quiet " + ingestRef, "", errors.New("unauthorized: authentication required")},
	}, r.rules...)
	err := Build(r, options(root, sourcesOK))
	if err == nil || !strings.Contains(err.Error(), "ghcr.io") || !strings.Contains(err.Error(), "podman login ghcr.io") {
		t.Fatalf("Build = %v", err)
	}
	if s := r.started(); len(s) != 0 {
		t.Fatalf("started %v", s)
	}
}

// Scenario: Upstream download failed
func TestUnavailableItemKeepsNoDump(t *testing.T) {
	root := repo(t, nil)
	dumpsInBuild(t, root)
	sources := `{"items":[{"source":"cve","feed":"nvd","status":"ok"},{"source":"oval","feed":"debian","release":"12","status":"unavailable"}]}`
	r := goodRunner()
	err := Build(r, options(root, sources))
	if err == nil || !strings.Contains(err.Error(), "oval/debian/12: unavailable") {
		t.Fatalf("Build = %v, want the OVAL release named with its status", err)
	}
	for _, f := range []string{"test/fixtures/fixtures.dump", "test/fixtures/fixtures-partial.dump", "test/fixtures/snapshot.json"} {
		if existsIn(root, f) {
			t.Errorf("%s exists after a failed build", f)
		}
	}
	cleanedUp(t, r)
}

func TestFailedIngestStopsAndCleansUp(t *testing.T) {
	root := repo(t, nil)
	r := goodRunner()
	r.rules = append([]rule{{"podman run --rm --name vulnfeed-sdk-fixtures-ingest-cpe", "", errors.New("exit status 1: out of memory")}}, r.rules...)
	err := Build(r, options(root, sourcesOK))
	if err == nil || !strings.Contains(err.Error(), "ingest cpe") || !strings.Contains(err.Error(), "out of memory") {
		t.Fatalf("Build = %v", err)
	}
	for _, c := range r.calls {
		if strings.Contains(c, "run --rm --name vulnfeed-sdk-fixtures-ingest-oval") {
			t.Fatal("ran the OVAL ingest after a failed CPE ingest")
		}
	}
	cleanedUp(t, r)
}

func cleanedUp(t *testing.T, r *runner) {
	t.Helper()
	last := strings.Join(r.calls[len(r.calls)-2:], "\n")
	if !strings.Contains(last, "podman rm --force") || !strings.Contains(last, "podman network rm") {
		t.Fatalf("the last commands do not remove the containers and the network:\n%s", last)
	}
}

// Scenario: First build
func TestFirstBuildRunsTheStepsInOrderAndWritesTheSnapshot(t *testing.T) {
	root := repo(t, nil)
	dumpsInBuild(t, root)
	r := goodRunner()
	if err := Build(r, options(root, sourcesOK)); err != nil {
		t.Fatal(err)
	}
	order := []string{
		"network create vulnfeed-sdk-fixtures",
		"--name vulnfeed-sdk-fixtures-db",
		"pg_isready -h 127.0.0.1",
		"--name vulnfeed-sdk-fixtures-ingest-cve",
		"--name vulnfeed-sdk-fixtures-ingest-cpe",
		"--name vulnfeed-sdk-fixtures-ingest-msrc",
		"--file=/tmp/fixtures-partial.dump",
		"--name vulnfeed-sdk-fixtures-ingest-oval",
		"--name vulnfeed-sdk-fixtures-serve",
		"--file=/tmp/fixtures.dump",
	}
	prev := -1
	for _, step := range order {
		i := r.index(t, step)
		if i <= prev {
			t.Fatalf("%q runs out of order", step)
		}
		prev = i
	}
	db := r.calls[r.index(t, "--name vulnfeed-sdk-fixtures-db")]
	for _, want := range []string{pgRef, "/vulnfeed/sql/roles.sql:ro", "/vulnfeed/initdb/10-roles.sh:ro", "/docker-entrypoint-initdb.d/10-roles.sh:ro"} {
		if !strings.Contains(db, want) {
			t.Errorf("database container lacks %q: %s", want, db)
		}
	}
	ing := r.calls[r.index(t, "--name vulnfeed-sdk-fixtures-ingest-cve")]
	for _, want := range []string{ingestRef, "/etc/vulnfeed/config.yaml:ro", "ingest --config=/etc/vulnfeed/config.yaml cve"} {
		if !strings.Contains(ing, want) {
			t.Errorf("ingest lacks %q: %s", want, ing)
		}
	}
	if srv := r.calls[r.index(t, "--name vulnfeed-sdk-fixtures-serve")]; !strings.Contains(srv, serveRef) || !strings.Contains(srv, "127.0.0.1::8080") {
		t.Errorf("serve container: %s", srv)
	}
	for _, f := range []string{"test/fixtures/fixtures.dump", "test/fixtures/fixtures-partial.dump"} {
		if !existsIn(root, f) {
			t.Errorf("%s missing", f)
		}
	}
	raw, err := os.ReadFile(filepath.Join(root, "test/fixtures/snapshot.json"))
	if err != nil {
		t.Fatal(err)
	}
	var snap struct {
		Fixtures string          `json:"fixtures"`
		Partial  string          `json:"partial"`
		Sources  json.RawMessage `json:"sources"`
	}
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Fixtures != lock.SHA256([]byte("full dump")) || snap.Partial != lock.SHA256([]byte("partial dump")) || !strings.Contains(string(snap.Sources), `"msrc"`) {
		t.Fatalf("snapshot.json = %s", raw)
	}
	cleanedUp(t, r)
}

// Scenario: Deliberate rebuild
func TestRebuildReplacesTheSnapshot(t *testing.T) {
	root := repo(t, nil)
	write(t, root, "test/fixtures/fixtures.dump", "old")
	write(t, root, "test/fixtures/expected.yaml", "kb: {known: \"5034441\"}\n")
	dumpsInBuild(t, root)
	o := options(root, sourcesOK)
	o.Rebuild = true
	if err := Build(goodRunner(), o); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "test/fixtures/fixtures.dump")); string(b) != "full dump" {
		t.Fatalf("fixtures.dump = %q", b)
	}
	if b, _ := os.ReadFile(filepath.Join(root, "test/fixtures/expected.yaml")); string(b) != "kb: {known: \"5034441\"}\n" {
		t.Fatal("expected.yaml changed")
	}
}
