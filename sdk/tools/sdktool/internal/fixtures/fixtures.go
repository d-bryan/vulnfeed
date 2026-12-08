// Package fixtures builds the local integration snapshot (capability
// integration-testing; SPEC-003 section 4.4a; add-integration-testing design D2):
// PostgreSQL with the pinned roles, the pinned ingest image for cve, cpe and
// msrc, a partial dump, the oval ingest, a check of every enabled item through
// the pinned serve image, and the full dump.
package fixtures

import (
	"crypto/sha256"
	"encoding/hex"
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

	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/cli"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/images"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/lock"
	"github.com/d-bryan/vulnfeed-sdk/tools/sdktool/internal/run"
)

const (
	sub = "fixtures"
	// Settings is the one settings file of the ingest runs and the stack.
	Settings = "test/fixtures/vulnfeed-config.yaml"
	// Dir holds the snapshot: both dumps and snapshot.json.
	Dir = "test/fixtures"
	// Full and Partial are the dump file names.
	Full    = "fixtures.dump"
	Partial = "fixtures-partial.dump"
	// Snapshot records the dumps' SHA-256 and the sources answer.
	Snapshot = "snapshot.json"
	// DataDir holds the snapshot's two storage.dir copies (ADR-0022).
	DataDir = "test/fixtures/data"
	// FullDir and PartialDir are the storage.dir of the full and the partial API instance.
	FullDir    = "test/fixtures/data/full"
	PartialDir = "test/fixtures/data/partial"

	initWrapper = "test/postgres/init/10-roles.sh"
	work        = "build/fixtures"
	network     = "vulnfeed-sdk-fixtures"
	db          = "vulnfeed-sdk-fixtures-db"
	serve       = "vulnfeed-sdk-fixtures-serve"
	ingestName  = "vulnfeed-sdk-fixtures-ingest-"

	// Throwaway passwords: the database lives only for the build.
	adminPassword  = "fixtures-admin"
	ingestPassword = "fixtures-ingest"
	servePassword  = "fixtures-serve"
)

// Options configure one build.
type Options struct {
	Root     string
	Engine   string
	Postgres string // image@digest from tools/versions.env
	Rebuild  bool
	Out      io.Writer                                             // progress lines
	Sleep    func(time.Duration)                                   // between readiness polls
	Get      func(url string) (status int, body []byte, err error) // HTTP GET
}

func (o *Options) defaults() {
	if o.Out == nil {
		o.Out = io.Discard
	}
	if o.Sleep == nil {
		o.Sleep = time.Sleep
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

// Build checks everything it can before starting a container, then builds the
// snapshot; containers and the network are removed on every exit path.
func Build(r run.Runner, o Options) error {
	o.defaults()
	full, partial := filepath.Join(o.Root, Dir, Full), filepath.Join(o.Root, Dir, Partial)
	if (exists(full) || exists(partial)) && !o.Rebuild {
		return cli.Fail(sub, Dir, "a snapshot exists; nothing changed. `make fixtures REBUILD=1` builds a new one, after which expected.yaml needs a refresh from it")
	}
	if err := lock.Verify(o.Root); err != nil {
		return err
	}
	for _, f := range []string{Settings, initWrapper} {
		if !exists(filepath.Join(o.Root, f)) {
			return cli.Fail(sub, f, "file is missing")
		}
	}
	l, err := lock.Read(filepath.Join(o.Root, lock.Path))
	if err != nil {
		return cli.Fail(sub, lock.Path, "cannot be read: "+err.Error())
	}
	ingestRef, err := l.ImageRef("ingest")
	if err != nil {
		return cli.Fail(sub, lock.Path, err.Error())
	}
	serveRef, err := l.ImageRef("serve")
	if err != nil {
		return cli.Fail(sub, lock.Path, err.Error())
	}
	for _, ref := range []string{o.Postgres, ingestRef, serveRef} {
		if err := images.Ensure(r, o.Engine, sub, ref); err != nil {
			return err
		}
	}
	abs, err := filepath.Abs(o.Root)
	if err != nil {
		return cli.Fail(sub, o.Root, err.Error())
	}
	if o.Rebuild {
		for _, f := range []string{full, partial, filepath.Join(o.Root, Dir, Snapshot)} {
			if err := os.Remove(f); err != nil && !errors.Is(err, fs.ErrNotExist) {
				return cli.Fail(sub, f, err.Error())
			}
		}
	}
	if err := os.MkdirAll(filepath.Join(o.Root, work), 0o755); err != nil {
		return cli.Fail(sub, work, err.Error())
	}
	b := builder{r: r, o: o, abs: abs}
	b.cleanup()
	defer b.cleanup()
	return b.build(ingestRef, serveRef)
}

type builder struct {
	r   run.Runner
	o   Options
	abs string
}

func (b builder) engine(args ...string) ([]byte, error) { return b.r.Run(b.o.Engine, args) }

func (b builder) say(format string, args ...any) {
	_, _ = fmt.Fprintf(b.o.Out, "fixtures: "+format+"\n", args...)
}

// cleanup removes the build's containers and network, ignoring what is not there.
func (b builder) cleanup() {
	names := []string{serve, db}
	for _, s := range []string{"cve", "cpe", "msrc", "oval"} {
		names = append(names, ingestName+s)
	}
	_, _ = b.engine(append([]string{"rm", "--force"}, names...)...)
	_, _ = b.engine("network", "rm", network)
}

func (b builder) mount(rel, target string) string {
	return filepath.Join(b.abs, filepath.FromSlash(rel)) + ":" + target + ":ro"
}

func (b builder) build(ingestRef, serveRef string) error {
	if _, err := b.engine("network", "create", network); err != nil {
		return cli.Fail(sub, network, "cannot create the network: "+err.Error())
	}
	b.say("starting PostgreSQL with the pinned roles")
	if _, err := b.engine("run", "-d", "--name", db, "--network", network,
		"-e", "POSTGRES_DB=vulnfeed", "-e", "POSTGRES_PASSWORD="+adminPassword,
		"-e", "VULNFEED_INGEST_PASSWORD="+ingestPassword, "-e", "VULNFEED_SERVE_PASSWORD="+servePassword,
		"-v", b.mount(initWrapper, "/docker-entrypoint-initdb.d/10-roles.sh"),
		"-v", b.mount("spec/upstream/roles/10-roles.sh", "/vulnfeed/initdb/10-roles.sh"),
		"-v", b.mount("spec/upstream/roles/roles.sql", "/vulnfeed/sql/roles.sql"),
		b.o.Postgres); err != nil {
		return cli.Fail(sub, db, "cannot start PostgreSQL: "+err.Error())
	}
	if err := b.waitForDatabase(); err != nil {
		return err
	}
	for _, src := range []string{"cve", "cpe", "msrc"} {
		if err := b.ingest(ingestRef, src); err != nil {
			return err
		}
	}
	if err := b.dump(Partial); err != nil {
		return err
	}
	if err := b.ingest(ingestRef, "oval"); err != nil {
		return err
	}
	sources, err := b.checkSources(serveRef)
	if err != nil {
		return err
	}
	if err := b.dump(Full); err != nil {
		return err
	}
	return b.keep(sources)
}

func (b builder) waitForDatabase() error {
	for i := 0; i < 90; i++ {
		if _, err := b.engine("exec", db, "pg_isready", "-h", "127.0.0.1", "-U", "postgres", "-d", "vulnfeed"); err == nil {
			return nil
		}
		b.o.Sleep(2 * time.Second)
	}
	logs, _ := b.engine("logs", "--tail", "20", db)
	return cli.Fail(sub, db, "PostgreSQL was not ready within 3 minutes: "+string(logs))
}

func (b builder) ingest(ref, src string) error {
	b.say("ingest %s (the CVE and CPE ingests take several minutes each)", src)
	start := time.Now()
	_, err := b.engine("run", "--rm", "--name", ingestName+src, "--network", network,
		"-v", b.mount(Settings, "/etc/vulnfeed/config.yaml"),
		"-e", "VULNFEED_DATABASE_INGEST_DSN=postgres://vulnfeed_ingest:"+ingestPassword+"@"+db+":5432/vulnfeed?sslmode=disable",
		"-e", "GOMEMLIMIT=8GiB",
		"--entrypoint", "/usr/local/bin/vulnfeed",
		ref, "ingest", "--config=/etc/vulnfeed/config.yaml", src)
	if err != nil {
		return cli.Fail(sub, "ingest "+src, tail(err.Error(), 600))
	}
	b.say("ingest %s done in %s", src, time.Since(start).Round(time.Second))
	return nil
}

func (b builder) dump(name string) error {
	b.say("pg_dump to %s", name)
	inside := "/tmp/" + name
	if _, err := b.engine("exec", db, "pg_dump", "-U", "postgres", "--format=custom", "--file="+inside, "vulnfeed"); err != nil {
		return cli.Fail(sub, name, "pg_dump failed: "+err.Error())
	}
	if _, err := b.engine("cp", db+":"+inside, filepath.Join(b.abs, work, name)); err != nil {
		return cli.Fail(sub, name, "cannot copy the dump out: "+err.Error())
	}
	return nil
}

// checkSources serves the database with the pinned serve image and the same
// settings, and fails on every item that is neither ok nor disabled.
func (b builder) checkSources(ref string) (json.RawMessage, error) {
	b.say("checking every enabled item through the serve image")
	if _, err := b.engine("run", "-d", "--name", serve, "--network", network, "-p", "127.0.0.1::8080",
		"-v", b.mount(Settings, "/etc/vulnfeed/config.yaml"),
		"-e", "VULNFEED_SERVER_LISTEN=0.0.0.0:8080",
		"-e", "VULNFEED_DATABASE_SERVE_DSN=postgres://vulnfeed_serve:"+servePassword+"@"+db+":5432/vulnfeed?sslmode=disable",
		ref, "--config=/etc/vulnfeed/config.yaml", "serve"); err != nil {
		return nil, cli.Fail(sub, serve, "cannot start serve: "+err.Error())
	}
	out, err := b.engine("port", serve, "8080")
	if err != nil {
		return nil, cli.Fail(sub, serve, "no published port: "+err.Error())
	}
	addr := strings.TrimSpace(strings.SplitN(string(out), "\n", 2)[0])
	base := "http://" + strings.Replace(addr, "0.0.0.0", "127.0.0.1", 1)
	ready := false
	for i := 0; i < 60; i++ {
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
		return nil, cli.Fail(sub, Settings, "items not ok after the ingest runs, so no snapshot is kept: "+strings.Join(bad, ", "))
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
		name := it.Source
		for _, part := range []string{it.Feed, it.Release} {
			if part != "" {
				name += "/" + part
			}
		}
		bad = append(bad, name+": "+it.Status)
	}
	return bad
}

// keep moves both dumps into test/fixtures and writes snapshot.json.
func (b builder) keep(sources json.RawMessage) error {
	dir := filepath.Join(b.o.Root, Dir)
	snap := map[string]any{"sources": sources}
	for key, name := range map[string]string{"fixtures": Full, "partial": Partial} {
		from, to := filepath.Join(b.o.Root, work, name), filepath.Join(dir, name)
		if err := os.Rename(from, to); err != nil {
			return cli.Fail(sub, to, err.Error())
		}
		sum, err := FileSHA256(to)
		if err != nil {
			return cli.Fail(sub, to, err.Error())
		}
		snap[key] = sum
	}
	out, err := json.MarshalIndent(snap, "", "  ")
	if err != nil {
		return cli.Fail(sub, Snapshot, err.Error())
	}
	if err := os.WriteFile(filepath.Join(dir, Snapshot), append(out, '\n'), 0o644); err != nil {
		return cli.Fail(sub, Snapshot, err.Error())
	}
	b.say("snapshot written: %s, %s, %s", Full, Partial, Snapshot)
	return nil
}

// FileSHA256 hashes a file without reading it into memory at once.
func FileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	_, err = io.Copy(h, f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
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
