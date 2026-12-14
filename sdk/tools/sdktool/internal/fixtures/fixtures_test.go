package fixtures

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
)

// runner answers each command line from the first rule whose prefix matches
// it, and succeeds with no output otherwise; it records every line. A rule's
// effect stands in for what the command would write.
type runner struct {
	rules []rule
	calls []string
}

type rule struct {
	prefix string
	out    string
	err    error
	effect func(line string)
}

func (r *runner) on(prefix, out string, err error) {
	r.rules = append(r.rules, rule{prefix: prefix, out: out, err: err})
}

func (r *runner) Run(name string, args []string) ([]byte, error) {
	line := strings.Join(append([]string{name}, args...), " ")
	r.calls = append(r.calls, line)
	for _, ru := range r.rules {
		if strings.HasPrefix(line, ru.prefix) {
			if ru.effect != nil {
				ru.effect(line)
			}
			return []byte(ru.out), ru.err
		}
	}
	return nil, nil
}

func (r *runner) started() []string {
	var out []string
	for _, c := range r.calls {
		if strings.HasPrefix(c, "podman run ") || strings.HasPrefix(c, "docker run ") {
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
	serveRef  = "ghcr.io/d-bryan/vulnfeed@sha256:c144"
	ingestRef = "ghcr.io/d-bryan/vulnfeed-ingest@sha256:a651"
	msrcRef   = "0b4ca38ef81b450fbe185f0d14604eb267c37b02"

	// fixtureSettings enables the five items of test/fixtures/vulnfeed-config.yaml.
	fixtureSettings = `stale_after: 87600h
sources:
  cve:
    nvd: true
    paloalto: true
    mitre: false
  cpe:
    nvd: true
    vuls: false
  oval:
    debian: ["12"]
    ubuntu: []
  msrc:
    enabled: true
    ref: ` + msrcRef + "\n"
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

// repo writes a release lock whose files all match and the settings file;
// edit changes the lock before it is written.
func repo(t *testing.T, edit func(*lock.Lock)) string {
	t.Helper()
	root := t.TempDir()
	l := lock.Lock{
		Server:    lock.Server{Repo: "d-bryan/vulnfeed", Source: "release", Tag: "v0.1.1", Commit: "5dc2"},
		OpenAPI:   lock.File{Path: "spec/upstream/openapi.yaml"},
		OpenAPI30: lock.File{Path: "spec/upstream/openapi-3.0.yaml"},
		Images: &lock.Images{
			Serve:  &lock.Image{Name: "ghcr.io/d-bryan/vulnfeed", Digest: "sha256:c144"},
			Ingest: &lock.Image{Name: "ghcr.io/d-bryan/vulnfeed-ingest", Digest: "sha256:a651"},
		},
	}
	for _, f := range []*lock.File{&l.OpenAPI, &l.OpenAPI30} {
		body := "content of " + f.Path + "\n"
		write(t, root, f.Path, body)
		f.SHA256 = lock.Quoted(lock.SHA256([]byte(body)))
	}
	if edit != nil {
		edit(&l)
	}
	write(t, root, lock.Path, string(lock.Marshal(l)))
	write(t, root, Settings, fixtureSettings)
	return root
}

const sourcesOK = `{"items":[{"source":"cve","feed":"nvd","status":"ok"},{"source":"cve","feed":"mitre","status":"disabled"},{"source":"oval","feed":"debian","release":"12","status":"ok"},{"source":"msrc","status":"ok"}]}`

func options(root, sources string) Options {
	return Options{
		Root:   root,
		Engine: "podman",
		Sleep:  func(time.Duration) {},
		Get: func(url string) (int, []byte, error) {
			if strings.HasSuffix(url, "/v1/sources") {
				return 200, []byte(sources), nil
			}
			return 200, []byte("{}"), nil
		},
	}
}

// generation is the name every fake load gives its item.
func generation(item string) string {
	return "20261208T161934Z-" + fmt.Sprintf("%08x", len(item)) + ".sqlite"
}

// publish writes a loaded item into a storage.dir the way ingest does.
func publish(t *testing.T, dir, item string) {
	t.Helper()
	write(t, dir, item+"/CURRENT", generation(item)+"\n")
	write(t, dir, item+"/"+generation(item), "data of "+item)
}

// goodRunner answers like a working engine: each ingest publishes its source's
// enabled items and status file into build/fixtures/full.
func goodRunner(t *testing.T, root, engine string) *runner {
	r := &runner{}
	work := filepath.Join(root, "build", "fixtures", "full")
	for src, items := range map[string][]string{
		"cve":  {"cve/nvd", "cve/paloalto"},
		"cpe":  {"cpe/nvd"},
		"msrc": {"msrc/msrc"},
		"oval": {"oval/debian-12"},
	} {
		r.rules = append(r.rules, rule{prefix: engine + " run --rm --name vulnfeed-sdk-fixtures-ingest-" + src, effect: func(string) {
			for _, it := range items {
				publish(t, work, it)
			}
			write(t, work, "status/"+src+".json", "[]\n")
		}})
	}
	r.on(engine+" port ", "127.0.0.1:41234\n", nil)
	return r
}

func existsIn(root, rel string) bool {
	_, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel)))
	return err == nil
}

type snapshotFile struct {
	Full    string `json:"full"`
	Partial string `json:"partial"`
	BuiltBy string `json:"builtBy"`
	Image   string `json:"image"`
	From    string `json:"from"`
	Items   []struct {
		Item             string `json:"item"`
		Generation       string `json:"generation"`
		SchemaVersion    int    `json:"schemaVersion"`
		CodeVersion      string `json:"codeVersion"`
		UpstreamVersion  string `json:"upstreamVersion"`
		UpstreamRevision string `json:"upstreamRevision"`
	} `json:"items"`
	Sources json.RawMessage `json:"sources"`
}

func readSnapshot(t *testing.T, root string) snapshotFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(root, Dir, Snapshot))
	if err != nil {
		t.Fatal(err)
	}
	var s snapshotFile
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatalf("snapshot.json: %v\n%s", err, raw)
	}
	return s
}

// nothingKept checks the requirement "Failed build keeps no snapshot".
func nothingKept(t *testing.T, root string) {
	t.Helper()
	for _, f := range []string{DataDir, Dir + "/" + Snapshot, "build/fixtures"} {
		if existsIn(root, f) {
			t.Errorf("%s exists after a failed build", f)
		}
	}
}

func cleanedUp(t *testing.T, r *runner) {
	t.Helper()
	if last := r.calls[len(r.calls)-1]; !strings.Contains(last, " rm --force ") {
		t.Fatalf("the last command does not remove the containers: %s", last)
	}
}

// Scenario: Snapshot from images built from source
func TestImagesBuiltFromSourceReplaceThePublishedOnes(t *testing.T) {
	root := repo(t, nil)
	r := goodRunner(t, root, "podman")
	o := options(root, sourcesOK)
	o.ServeImage, o.IngestImage = "localhost/vulnfeed:local", "localhost/vulnfeed-ingest:local"
	if err := Build(r, o); err != nil {
		t.Fatal(err)
	}
	for _, c := range r.calls {
		if strings.Contains(c, "ghcr.io") {
			t.Errorf("ran a published image: %s", c)
		}
	}
	if ing := r.calls[r.index(t, "--name vulnfeed-sdk-fixtures-ingest-cve")]; !strings.Contains(ing, " localhost/vulnfeed-ingest:local ") {
		t.Errorf("ingest does not run the image built from source: %s", ing)
	}
	if srv := r.calls[r.index(t, "--name vulnfeed-sdk-fixtures-serve")]; !strings.Contains(srv, " localhost/vulnfeed:local") {
		t.Errorf("serve check does not run the image built from source: %s", srv)
	}
	if s := readSnapshot(t, root); s.Image != "localhost/vulnfeed-ingest:local" {
		t.Errorf("snapshot.json image = %q, want the image built from source", s.Image)
	}
}

// Scenario: First build from the ingest image
func TestIngestBuildRunsStepsInOrder(t *testing.T) {
	root := repo(t, nil)
	r := goodRunner(t, root, "podman")
	if err := Build(r, options(root, sourcesOK)); err != nil {
		t.Fatal(err)
	}
	prev := -1
	for _, step := range []string{
		"--name vulnfeed-sdk-fixtures-ingest-cve",
		"--name vulnfeed-sdk-fixtures-ingest-cpe",
		"--name vulnfeed-sdk-fixtures-ingest-msrc",
		"--name vulnfeed-sdk-fixtures-ingest-oval",
		"--name vulnfeed-sdk-fixtures-serve",
	} {
		i := r.index(t, step)
		if i <= prev {
			t.Fatalf("%q runs out of order", step)
		}
		prev = i
	}
	for _, c := range r.calls {
		for _, banned := range []string{"network create", "postgres", "pg_"} {
			if strings.Contains(c, banned) {
				t.Errorf("command contains %q: %s", banned, c)
			}
		}
	}
	work := filepath.Join(root, "build", "fixtures", "full")
	ing := r.calls[r.index(t, "--name vulnfeed-sdk-fixtures-ingest-cve")]
	for _, want := range []string{ingestRef, work + ":/var/lib/vulnfeed ", "-e VULNFEED_STORAGE_DIR=/var/lib/vulnfeed", "--userns=keep-id:uid=65532,gid=65532", "/etc/vulnfeed/config.yaml:ro", "ingest --config=/etc/vulnfeed/config.yaml cve"} {
		if !strings.Contains(ing, want) {
			t.Errorf("ingest lacks %q: %s", want, ing)
		}
	}
	srv := r.calls[r.index(t, "--name vulnfeed-sdk-fixtures-serve")]
	for _, want := range []string{serveRef, "127.0.0.1::8080", work + ":/var/lib/vulnfeed:ro", "-e VULNFEED_STORAGE_DIR=/var/lib/vulnfeed"} {
		if !strings.Contains(srv, want) {
			t.Errorf("serve check lacks %q: %s", want, srv)
		}
	}
	for _, f := range []string{FullDir + "/cve/nvd/CURRENT", FullDir + "/oval/debian-12/CURRENT", PartialDir + "/msrc/msrc/CURRENT"} {
		if !existsIn(root, f) {
			t.Errorf("%s missing", f)
		}
	}
	s := readSnapshot(t, root)
	full, err := Manifest(filepath.Join(root, FullDir))
	if err != nil {
		t.Fatal(err)
	}
	partial, err := Manifest(filepath.Join(root, PartialDir))
	if err != nil {
		t.Fatal(err)
	}
	if s.Full != full || s.Partial != partial || s.BuiltBy != "ingest" || s.Image != ingestRef || !strings.Contains(string(s.Sources), `"msrc"`) {
		t.Errorf("snapshot.json = %+v", s)
	}
	var items []string
	for _, it := range s.Items {
		items = append(items, it.Item+" "+it.Generation)
	}
	want := []string{"cve/nvd", "cve/paloalto", "cpe/nvd", "oval/debian-12", "msrc/msrc"}
	if len(items) != len(want) {
		t.Fatalf("snapshot items = %v", items)
	}
	for i, it := range want {
		if items[i] != it+" "+generation(it) {
			t.Errorf("item %d = %q, want %q", i, items[i], it+" "+generation(it))
		}
	}
	if existsIn(root, "build/fixtures") {
		t.Error("build/fixtures left behind")
	}
	cleanedUp(t, r)
}

func TestDockerIngestRunsAsTheCaller(t *testing.T) {
	root := repo(t, nil)
	r := goodRunner(t, root, "docker")
	o := options(root, sourcesOK)
	o.Engine = "docker"
	if err := Build(r, o); err != nil {
		t.Fatal(err)
	}
	ing := r.calls[r.index(t, "--name vulnfeed-sdk-fixtures-ingest-cve")]
	if want := fmt.Sprintf("--user %d:%d -e HOME=/tmp", os.Getuid(), os.Getgid()); !strings.Contains(ing, want) {
		t.Errorf("ingest lacks %q: %s", want, ing)
	}
	if strings.Contains(ing, "--userns") {
		t.Errorf("docker ingest uses --userns: %s", ing)
	}
}

// Scenario: Partial directory
func TestDerivePartialDropsOval(t *testing.T) {
	dir := t.TempDir()
	full, partial := filepath.Join(dir, "full"), filepath.Join(dir, "partial")
	for _, f := range []string{"cve/nvd/CURRENT", "oval/debian-12/CURRENT", "status/cve.json", "status/oval.json"} {
		write(t, full, f, f)
	}
	if err := derivePartial(full, partial, cloneFile); err != nil {
		t.Fatal(err)
	}
	for f, want := range map[string]bool{"cve/nvd/CURRENT": true, "status/cve.json": true, "oval/debian-12/CURRENT": false, "status/oval.json": false} {
		if got := existsIn(partial, f); got != want {
			t.Errorf("partial has %s = %v, want %v", f, got, want)
		}
	}
}

// Scenario: Existing snapshot
func TestExistingSnapshotIsKept(t *testing.T) {
	root := repo(t, nil)
	write(t, root, FullDir+"/cve/nvd/CURRENT", "old\n")
	r := goodRunner(t, root, "podman")
	err := Build(r, options(root, sourcesOK))
	if err == nil || !strings.Contains(err.Error(), "REBUILD=1") {
		t.Fatalf("Build = %v, want a refusal naming REBUILD=1", err)
	}
	if len(r.calls) != 0 {
		t.Fatalf("ran %v", r.calls)
	}
	if b, _ := os.ReadFile(filepath.Join(root, FullDir, "cve/nvd/CURRENT")); string(b) != "old\n" {
		t.Fatal("the existing snapshot changed")
	}
}

// Scenario: Deliberate rebuild
func TestRebuildReplacesTheSnapshot(t *testing.T) {
	root := repo(t, nil)
	write(t, root, FullDir+"/cve/nvd/old.sqlite", "old")
	write(t, root, PartialDir+"/cve/nvd/old.sqlite", "old")
	write(t, root, "test/fixtures/expected.yaml", "kb: {known: \"5034441\"}\n")
	o := options(root, sourcesOK)
	o.Rebuild = true
	if err := Build(goodRunner(t, root, "podman"), o); err != nil {
		t.Fatal(err)
	}
	if existsIn(root, FullDir+"/cve/nvd/old.sqlite") || existsIn(root, PartialDir+"/cve/nvd/old.sqlite") {
		t.Error("the old snapshot's files survived the rebuild")
	}
	if !existsIn(root, FullDir+"/cve/nvd/"+generation("cve/nvd")) {
		t.Error("the new snapshot is missing")
	}
	if b, _ := os.ReadFile(filepath.Join(root, "test/fixtures/expected.yaml")); string(b) != "kb: {known: \"5034441\"}\n" {
		t.Errorf("expected.yaml changed: %s", b)
	}
}

// Scenario: Lock without an ingest image
func TestLockWithoutIngestImageStopsBeforeAnyContainer(t *testing.T) {
	root := repo(t, func(l *lock.Lock) {
		l.Images = &lock.Images{Serve: &lock.Image{Name: "ghcr.io/d-bryan/vulnfeed", Digest: "sha256:33"}}
	})
	r := goodRunner(t, root, "podman")
	err := Build(r, options(root, sourcesOK))
	if err == nil || !strings.Contains(err.Error(), "ingest image") {
		t.Fatalf("Build = %v, want the missing ingest image named", err)
	}
	if len(r.calls) != 0 {
		t.Fatalf("ran %v", r.calls)
	}
}

// Scenario: Public image pulled without a login
func TestMissingImageIsPulledWithoutALogin(t *testing.T) {
	root := repo(t, nil)
	r := goodRunner(t, root, "podman")
	r.rules = append([]rule{
		{prefix: "podman image inspect --format {{.Id}} " + ingestRef, err: errors.New("image not known")},
	}, r.rules...)
	if err := Build(r, options(root, sourcesOK)); err != nil {
		t.Fatal(err)
	}
	if r.index(t, "podman pull --quiet "+ingestRef) > r.index(t, "vulnfeed-sdk-fixtures-ingest-cve") {
		t.Fatalf("the ingest started before the pull; calls:\n%s", strings.Join(r.calls, "\n"))
	}
	for _, c := range r.calls {
		if strings.Contains(c, "login") {
			t.Fatalf("ran %q", c)
		}
	}
}

// Scenario: Registry refuses an anonymous pull
func TestMissingLoginStopsBeforeAnyIngest(t *testing.T) {
	root := repo(t, nil)
	r := goodRunner(t, root, "podman")
	r.rules = append([]rule{
		{prefix: "podman image inspect --format {{.Id}} " + ingestRef, err: errors.New("image not known")},
		{prefix: "podman pull --quiet " + ingestRef, err: errors.New("unauthorized: authentication required")},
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
func TestUnavailableItemKeepsNothing(t *testing.T) {
	root := repo(t, nil)
	sources := `{"items":[{"source":"cve","feed":"nvd","status":"ok"},{"source":"oval","feed":"debian","release":"12","status":"unavailable"}]}`
	r := goodRunner(t, root, "podman")
	err := Build(r, options(root, sources))
	if err == nil || !strings.Contains(err.Error(), "oval/debian/12: unavailable") {
		t.Fatalf("Build = %v, want the OVAL release named with its status", err)
	}
	nothingKept(t, root)
	cleanedUp(t, r)
}

// Scenario: Upstream download failed, after an earlier snapshot.json was left
// without data directories (a v0.1.0 checkout, or directories removed by hand).
func TestFailedBuildRemovesAStaleSnapshotRecord(t *testing.T) {
	root := repo(t, nil)
	write(t, root, Dir+"/"+Snapshot, `{"fixtures": "8773cc9f"}`+"\n")
	sources := `{"items":[{"source":"oval","feed":"debian","release":"12","status":"unavailable"}]}`
	if err := Build(goodRunner(t, root, "podman"), options(root, sources)); err == nil {
		t.Fatal("Build passed with an unavailable item")
	}
	nothingKept(t, root)
}

// Review Focus 4: an ingest that fails part way keeps nothing.
func TestFailedIngestKeepsNothing(t *testing.T) {
	root := repo(t, nil)
	r := goodRunner(t, root, "podman")
	r.rules = append([]rule{{prefix: "podman run --rm --name vulnfeed-sdk-fixtures-ingest-cpe", err: errors.New("exit status 1: out of memory")}}, r.rules...)
	err := Build(r, options(root, sourcesOK))
	if err == nil || !strings.Contains(err.Error(), "ingest cpe") || !strings.Contains(err.Error(), "out of memory") {
		t.Fatalf("Build = %v", err)
	}
	for _, c := range r.calls {
		if strings.Contains(c, "--name vulnfeed-sdk-fixtures-ingest-oval") {
			t.Fatal("ran the OVAL ingest after a failed CPE ingest")
		}
	}
	nothingKept(t, root)
	cleanedUp(t, r)
}

// Review Focus 3: a build interrupted earlier left build/fixtures behind.
func TestStaleWorkDirIsReplaced(t *testing.T) {
	root := repo(t, nil)
	write(t, root, "build/fixtures/full/cve/nvd/old.sqlite", "stale")
	if err := Build(goodRunner(t, root, "podman"), options(root, sourcesOK)); err != nil {
		t.Fatal(err)
	}
	if existsIn(root, FullDir+"/cve/nvd/old.sqlite") || existsIn(root, "build/fixtures") {
		t.Error("the stale work directory leaked into the snapshot or survived")
	}
}
