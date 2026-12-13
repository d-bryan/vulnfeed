// Package fixtures builds the local integration snapshot (capability
// integration-testing; SPEC-003 section 4.4a; ADR-0017, ADR-0022): a full
// storage.dir, written by the pinned ingest image for cve, cpe, msrc and oval or
// copied from a server export, checked item by item through the pinned serve
// image, and a partial storage.dir derived from it without OVAL.
package fixtures

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/images"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/lock"
	"github.com/d-bryan/vulnfeed/sdk/tools/sdktool/internal/run"
)

const (
	sub = "fixtures"
	// Settings is the one settings file of the snapshot build and the stack.
	Settings = "test/fixtures/vulnfeed-config.yaml"
	// Dir holds snapshot.json and the data directories.
	Dir = "test/fixtures"
	// Snapshot records the directories' identities, how they were built, and
	// the sources answer.
	Snapshot = "snapshot.json"
	// DataDir holds the snapshot's two storage.dir copies (ADR-0022).
	DataDir = "test/fixtures/data"
	// FullDir and PartialDir are the storage.dir of the full and the partial API instance.
	FullDir    = "test/fixtures/data/full"
	PartialDir = "test/fixtures/data/partial"

	work       = "build/fixtures"
	serve      = "vulnfeed-sdk-fixtures-serve"
	ingestName = "vulnfeed-sdk-fixtures-ingest-"
	storage    = "/var/lib/vulnfeed"
	settingsAt = "/etc/vulnfeed/config.yaml"
	// ingestUser is the UID and GID the server's ingest image runs as.
	ingestUser = "65532"
)

// Options configure one build.
type Options struct {
	Root    string
	Engine  string
	From    string // a server export to copy from; empty runs the pinned ingest image
	Rebuild bool
	// ServeImage and IngestImage, when set, replace the lock's published images:
	// make fixtures FROM_SOURCE=1 passes the images it built from
	// ../server/Dockerfile (MR-SDK-025).
	ServeImage  string
	IngestImage string
	Out         io.Writer                                             // progress lines
	Sleep       func(time.Duration)                                   // between readiness polls
	Get         func(url string) (status int, body []byte, err error) // HTTP GET
	Copy        func(src, dst string) error                           // copies one file
}

func (o *Options) defaults() {
	if o.Out == nil {
		o.Out = io.Discard
	}
	if o.Sleep == nil {
		o.Sleep = time.Sleep
	}
	if o.Copy == nil {
		o.Copy = cloneFile
	}
	if o.Get == nil {
		client := &http.Client{Timeout: 10 * time.Second}
		o.Get = func(url string) (int, []byte, error) {
			resp, err := client.Get(url)
			if err != nil {
				return 0, nil, err
			}
			defer func() { _ = resp.Body.Close() }()
			b, err := io.ReadAll(resp.Body)
			return resp.StatusCode, b, err
		}
	}
}

// record is snapshot.json.
type record struct {
	Full    string          `json:"full"`
	Partial string          `json:"partial"`
	BuiltBy string          `json:"builtBy"` // "ingest" or "export"
	Image   string          `json:"image,omitempty"`
	From    string          `json:"from,omitempty"`
	Items   []itemRecord    `json:"items"`
	Sources json.RawMessage `json:"sources"`
}

// itemRecord is one item of the snapshot; the meta fields are read from export
// copies only.
type itemRecord struct {
	Item             string `json:"item"`
	Generation       string `json:"generation"`
	SchemaVersion    int    `json:"schemaVersion,omitempty"`
	CodeVersion      string `json:"codeVersion,omitempty"`
	UpstreamVersion  string `json:"upstreamVersion,omitempty"`
	UpstreamRevision string `json:"upstreamRevision,omitempty"`
}

// Build checks everything it can before starting a container, then builds the
// snapshot; containers and build/fixtures are removed on every exit path, and a
// failed build keeps no snapshot.
func Build(r run.Runner, o Options) error {
	o.defaults()
	full, partial := filepath.Join(o.Root, FullDir), filepath.Join(o.Root, PartialDir)
	if (exists(full) || exists(partial)) && !o.Rebuild {
		return cli.Fail(sub, DataDir, "a snapshot exists; nothing changed. `make fixtures REBUILD=1` builds a new one, after which expected.yaml needs a refresh from it")
	}
	if err := lock.Verify(o.Root); err != nil {
		return err
	}
	if !exists(filepath.Join(o.Root, Settings)) {
		return cli.Fail(sub, Settings, "file is missing")
	}
	cfg, err := ReadSettings(filepath.Join(o.Root, Settings))
	if err != nil {
		return cli.Fail(sub, Settings, err.Error())
	}
	l, err := lock.Read(filepath.Join(o.Root, lock.Path))
	if err != nil {
		return cli.Fail(sub, lock.Path, "cannot be read: "+err.Error())
	}
	abs, err := filepath.Abs(o.Root)
	if err != nil {
		return cli.Fail(sub, o.Root, err.Error())
	}
	b := builder{r: r, o: o, abs: abs, cfg: cfg}
	var ingestRef, from string
	var items []itemRecord
	if o.From == "" {
		if ingestRef = o.IngestImage; ingestRef == "" {
			if ingestRef, err = l.ImageRef("ingest"); err != nil {
				return cli.Fail(sub, lock.Path, err.Error())
			}
		}
	} else if from, items, err = checkExport(r, abs, o.From, cfg, b.say); err != nil {
		return err
	}
	serveRef := o.ServeImage
	if serveRef == "" {
		if serveRef, err = l.ImageRef("serve"); err != nil {
			return cli.Fail(sub, lock.Path, err.Error())
		}
	}
	for _, ref := range []string{ingestRef, serveRef} {
		if ref == "" {
			continue
		}
		if err := images.Ensure(r, o.Engine, sub, ref); err != nil {
			return err
		}
	}
	if o.Rebuild {
		if err := os.RemoveAll(filepath.Join(abs, DataDir)); err != nil {
			return cli.Fail(sub, DataDir, err.Error())
		}
	}
	// Without data directories a snapshot.json describes nothing (a v0.1.0
	// checkout, or directories removed by hand); a failed build keeps none.
	if err := os.Remove(filepath.Join(abs, Dir, Snapshot)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return cli.Fail(sub, Snapshot, err.Error())
	}
	// A build interrupted earlier may have left its work directory behind.
	if err := os.RemoveAll(filepath.Join(abs, work)); err != nil {
		return cli.Fail(sub, work, err.Error())
	}
	if err := os.MkdirAll(b.workFull(), 0o755); err != nil {
		return cli.Fail(sub, work, err.Error())
	}
	defer func() { _ = os.RemoveAll(filepath.Join(abs, work)) }()
	b.cleanup()
	defer b.cleanup()
	if from != "" {
		return b.fromExport(from, items, serveRef)
	}
	return b.fromIngest(ingestRef, serveRef)
}

type builder struct {
	r   run.Runner
	o   Options
	abs string
	cfg Config
}

func (b builder) engine(args ...string) ([]byte, error) { return b.r.Run(b.o.Engine, args) }

func (b builder) say(format string, args ...any) {
	_, _ = fmt.Fprintf(b.o.Out, "fixtures: "+format+"\n", args...)
}

func (b builder) workFull() string    { return filepath.Join(b.abs, work, "full") }
func (b builder) workPartial() string { return filepath.Join(b.abs, work, "partial") }

// cleanup removes the build's containers, ignoring what is not there.
func (b builder) cleanup() {
	names := []string{serve}
	for _, s := range []string{"cve", "cpe", "msrc", "oval"} {
		names = append(names, ingestName+s)
	}
	_, _ = b.engine(append([]string{"rm", "--force"}, names...)...)
}

func (b builder) settingsMount() string {
	return filepath.Join(b.abs, filepath.FromSlash(Settings)) + ":" + settingsAt + ":ro"
}

// userArgs make the bind-mounted work directory writable for the ingest image's
// user: rootless Podman maps that user to the caller; Docker runs as the caller.
func (b builder) userArgs() []string {
	if b.o.Engine == "docker" {
		return []string{"--user", fmt.Sprintf("%d:%d", os.Getuid(), os.Getgid()), "-e", "HOME=/tmp"}
	}
	return []string{"--userns=keep-id:uid=" + ingestUser + ",gid=" + ingestUser}
}

func (b builder) fromIngest(ingestRef, serveRef string) error {
	for _, src := range []string{"cve", "cpe", "msrc", "oval"} {
		if err := b.ingest(ingestRef, src); err != nil {
			return err
		}
	}
	sources, err := b.checkSources(serveRef)
	if err != nil {
		return err
	}
	var items []itemRecord
	for _, it := range b.cfg.Items {
		gen, err := current(b.workFull(), it)
		if err != nil {
			return cli.Fail(sub, it.Path(), err.Error())
		}
		items = append(items, itemRecord{Item: it.Path(), Generation: gen})
	}
	return b.keep(sources, record{BuiltBy: "ingest", Image: ingestRef, Items: items})
}

func (b builder) ingest(ref, src string) error {
	b.say("ingest %s (the CVE and CPE ingests take several minutes each)", src)
	start := time.Now()
	args := append([]string{"run", "--rm", "--name", ingestName + src}, b.userArgs()...)
	args = append(args,
		"-v", b.settingsMount(),
		"-v", b.workFull()+":"+storage,
		"-e", "VULNFEED_STORAGE_DIR="+storage,
		"-e", "GOMEMLIMIT=8GiB",
		"--entrypoint", "/usr/local/bin/vulnfeed",
		ref, "ingest", "--config="+settingsAt, src)
	if _, err := b.engine(args...); err != nil {
		return cli.Fail(sub, "ingest "+src, tail(err.Error(), 600))
	}
	b.say("ingest %s done in %s", src, time.Since(start).Round(time.Second))
	return nil
}

// checkSources serves the work directory read-only with the pinned serve image
// and the same settings, and fails on every item that is neither ok nor disabled.
func (b builder) checkSources(ref string) (json.RawMessage, error) {
	b.say("checking every enabled item through the serve image")
	if _, err := b.engine("run", "-d", "--name", serve, "-p", "127.0.0.1::8080",
		"-v", b.settingsMount(),
		"-v", b.workFull()+":"+storage+":ro",
		"-e", "VULNFEED_SERVER_LISTEN=0.0.0.0:8080",
		"-e", "VULNFEED_STORAGE_DIR="+storage,
		ref, "--config="+settingsAt, "serve"); err != nil {
		return nil, cli.Fail(sub, serve, "cannot start serve: "+err.Error())
	}
	out, err := b.engine("port", serve, "8080")
	if err != nil {
		return nil, cli.Fail(sub, serve, "no published port: "+err.Error())
	}
	addr := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	base := "http://" + strings.Replace(addr, "0.0.0.0", "127.0.0.1", 1)
	ready := false
	for range 60 {
		if status, _, err := b.o.Get(base + "/readyz"); err == nil && status == http.StatusOK {
			ready = true
			break
		}
		b.o.Sleep(time.Second)
	}
	if !ready {
		logs, _ := b.engine("logs", "--tail", "20", serve)
		return nil, cli.Fail(sub, serve, "serve was not ready within 60 seconds: "+string(logs))
	}
	status, body, err := b.o.Get(base + "/v1/sources")
	if err != nil || status != http.StatusOK {
		return nil, cli.Fail(sub, serve, fmt.Sprintf("listSources answered %d: %v", status, err))
	}
	if bad := notOK(body); len(bad) > 0 {
		return nil, cli.Fail(sub, Settings, "items not ok, so no snapshot is kept: "+strings.Join(bad, ", "))
	}
	return json.RawMessage(body), nil
}

// notOK lists "source/feed/release: status" for every item neither ok nor disabled.
func notOK(body []byte) []string {
	var answer struct {
		Items []struct {
			Source  string `json:"source"`
			Feed    string `json:"feed"`
			Release string `json:"release"`
			Status  string `json:"status"`
		} `json:"items"`
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return []string{"listSources answer is not JSON: " + err.Error()}
	}
	var bad []string
	for _, it := range answer.Items {
		if it.Status == "ok" || it.Status == "disabled" {
			continue
		}
		parts := []string{it.Source}
		for _, part := range []string{it.Feed, it.Release} {
			if part != "" {
				parts = append(parts, part)
			}
		}
		bad = append(bad, strings.Join(parts, "/")+": "+it.Status)
	}
	return bad
}

// keep derives the partial directory, moves both into test/fixtures/data and
// writes snapshot.json; on any failure it leaves no data directory behind.
func (b builder) keep(sources json.RawMessage, rec record) (err error) {
	if err := derivePartial(b.workFull(), b.workPartial(), b.o.Copy); err != nil {
		return cli.Fail(sub, PartialDir, "cannot derive the partial directory: "+err.Error())
	}
	data := filepath.Join(b.abs, DataDir)
	if err := os.MkdirAll(data, 0o755); err != nil {
		return cli.Fail(sub, DataDir, err.Error())
	}
	defer func() {
		if err != nil {
			_ = os.RemoveAll(data)
		}
	}()
	for _, m := range []struct {
		from, to string
		id       *string
	}{{b.workFull(), FullDir, &rec.Full}, {b.workPartial(), PartialDir, &rec.Partial}} {
		to := filepath.Join(b.abs, m.to)
		if err := os.Rename(m.from, to); err != nil {
			return cli.Fail(sub, m.to, err.Error())
		}
		id, err := Manifest(to)
		if err != nil {
			return cli.Fail(sub, m.to, err.Error())
		}
		*m.id = id
	}
	rec.Sources = sources
	out, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return cli.Fail(sub, Snapshot, err.Error())
	}
	if err := os.WriteFile(filepath.Join(b.abs, Dir, Snapshot), append(out, '\n'), 0o644); err != nil {
		return cli.Fail(sub, Snapshot, err.Error())
	}
	b.say("snapshot written: %s (%s), %s (%s), %s", FullDir, rec.Full, PartialDir, rec.Partial, Snapshot)
	return nil
}

// current reads the generation an item's CURRENT file names under dir.
func current(dir string, it Item) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(it.Path()), "CURRENT"))
	if err != nil {
		return "", errors.New("has no CURRENT file")
	}
	gen := strings.TrimSpace(string(b))
	if gen == "" || strings.ContainsAny(gen, `/\`) {
		return "", fmt.Errorf("CURRENT names %q, not a generation", gen)
	}
	return gen, nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func tail(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[len(s)-n:]
}
