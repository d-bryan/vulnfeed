// Command synthdata writes a small invented dataset for the integration
// suites of the SDKs and the web client, which need a real server with data
// but may not carry a real feed (they are large, and one's terms forbid
// redistribution).
//
// It runs each source module's real load code, so the files are the ones
// vulnfeed ingest writes, only fed from hand-written records in place of the
// network. Nothing here is linked into an image: the Dockerfiles build
// ./cmd/vulnfeed only.
//
//	go run ./cmd/synthdata --config FILE --out DIR
//
// writes DIR/full, which holds every item FILE enables, and DIR/partial,
// which holds the same items without oval, so a suite can see a source that
// was never loaded. FILE is the settings file the server is later started
// with, with msrc.ref set to main, the one ref the fake MSRC upstream
// publishes. The records are in the modules' dataset files, internal/source/*/*test/dataset.go.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/inconshreveable/log15"

	"github.com/d-bryan/vulnfeed/server/internal/buildinfo"
	"github.com/d-bryan/vulnfeed/server/internal/config"
	"github.com/d-bryan/vulnfeed/server/internal/ingest"
	"github.com/d-bryan/vulnfeed/server/internal/source/cpe"
	"github.com/d-bryan/vulnfeed/server/internal/source/cpe/cpetest"
	"github.com/d-bryan/vulnfeed/server/internal/source/cve"
	"github.com/d-bryan/vulnfeed/server/internal/source/cve/cvetest"
	"github.com/d-bryan/vulnfeed/server/internal/source/msrc"
	"github.com/d-bryan/vulnfeed/server/internal/source/msrc/msrctest"
	"github.com/d-bryan/vulnfeed/server/internal/source/oval"
	"github.com/d-bryan/vulnfeed/server/internal/source/oval/ovaltest"
	"github.com/d-bryan/vulnfeed/server/internal/status"
)

// publishedRef is the one ref the fake MSRC upstream publishes.
const publishedRef = "main"

func main() {
	configPath := flag.String("config", "", "the settings file the server is started with, with msrc.ref set to "+publishedRef)
	out := flag.String("out", "", "the directory to write full and partial into; neither may exist")
	flag.Parse()
	if *configPath == "" || *out == "" || flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "usage: synthdata --config FILE --out DIR")
		os.Exit(2)
	}

	logger := slog.New(slog.NewJSONHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := run(ctx, *configPath, *out, logger); err != nil {
		logger.Error("synthdata failed", "error", err.Error())
		stop()
		os.Exit(1) //nolint:gocritic // exitAfterDefer: stop is called first
	}
}

// run writes outDir/full and outDir/partial from the settings in configPath.
// It refuses to touch either when it already exists, and removes both again
// when a load fails, so a directory it leaves is a whole dataset.
func run(ctx context.Context, configPath, outDir string, logger *slog.Logger) (err error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return fmt.Errorf("load %s: %w", configPath, err)
	}
	dirs := map[string]string{"full": filepath.Join(outDir, "full"), "partial": filepath.Join(outDir, "partial")}
	for _, d := range dirs {
		if _, err := os.Lstat(d); err == nil {
			return fmt.Errorf("%s exists already; remove it or pick another --out", d)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("check %s: %w", d, err)
		}
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil { //nolint:gosec // G301: the server may run as another user
		return fmt.Errorf("create %s: %w", outDir, err)
	}
	defer func() {
		if err == nil {
			return
		}
		for _, d := range dirs {
			if rerr := os.RemoveAll(d); rerr != nil {
				logger.Warn("remove a half-written dataset", "dir", d, "error", rerr.Error())
			}
		}
	}()

	// The modules log through slog's default logger, which is the caller's
	// logger for the run; the upstream libraries log through log15, which is
	// silenced.
	defer quiet(logger)()
	// The settings ingest makes before it loads: go-cpe's converter needs
	// threads, and the MSRC fetcher takes http.DefaultTransport.
	transport := http.DefaultTransport
	defer func() { http.DefaultTransport = transport }()
	if err := ingest.SetUpstreamSettings(""); err != nil {
		return err
	}

	up := msrctest.Start()
	defer up.Close()
	if err := up.PublishDataset(publishedRef); err != nil {
		return err
	}

	for _, d := range []struct {
		name    string
		skipped string
	}{{"full", ""}, {"partial", oval.Name}} {
		if err := load(ctx, cfg, up, dirs[d.name], d.skipped, logger); err != nil {
			return fmt.Errorf("write %s: %w", d.name, err)
		}
	}
	return makeReadable(outDir)
}

// quiet points slog's default logger at logger and silences log15, and
// returns the function that puts both back.
func quiet(logger *slog.Logger) func() {
	prevSlog := slog.Default()
	slog.SetDefault(logger)
	prevLog15 := log15.Root().GetHandler()
	log15.Root().SetHandler(log15.DiscardHandler())
	return func() {
		log15.Root().SetHandler(prevLog15)
		slog.SetDefault(prevSlog)
	}
}

// load ingests every enabled item of every source into dir, except the items
// of the source named skip. Any item that does not load is an error.
func load(ctx context.Context, cfg config.Config, up *msrctest.Upstream, dir, skip string, logger *slog.Logger) error {
	cfg.Storage.Dir = dir
	srcs := []ingest.Source{
		cve.NewSource(cfg.Sources.CVE, cve.WithFetchSteps(cvetest.Steps())),
		cpe.NewSource(cfg.Sources.CPE, cpe.WithFetchSteps(cpetest.Steps())),
		oval.NewSource(cfg.Sources.OVAL, oval.WithFetchSteps(ovaltest.Steps())),
		msrc.NewSource(cfg.Sources.MSRC, "", msrc.WithBaseURLs(up.URL, up.URL)),
	}
	opts := ingest.Options{StorageDir: dir, CodeVersion: buildinfo.Version(), Logger: logger}
	for _, src := range srcs {
		if src.Name() == skip {
			continue
		}
		items, err := ingest.Select(src, ingest.Selection{})
		if err != nil {
			return fmt.Errorf("select the items of %s: %w", src.Name(), err)
		}
		src.ApplyUpstreamSettings()
		res, err := ingest.Run(ctx, src, items, opts)
		if err != nil {
			return fmt.Errorf("load %s: %w", src.Name(), err)
		}
		if res.Failed != 0 || res.Busy != 0 || res.Stopped != 0 {
			return fmt.Errorf("load %s: %d items failed, %d busy, %d stopped%s",
				src.Name(), res.Failed, res.Busy, res.Stopped, failures(dir, src.Name()))
		}
	}
	return nil
}

// failures returns what the status records of source say went wrong, as text
// to append to an error: ingest logs each cause, but the caller may have
// discarded the log.
func failures(dir, source string) string {
	recs, err := status.Files{Dir: filepath.Join(dir, "status")}.List()
	if err != nil {
		return ""
	}
	var parts []string
	for _, r := range recs {
		if r.Source == source && r.LastError != "" {
			parts = append(parts, status.Key{Source: r.Source, Feed: r.Feed, Release: r.Release}.String()+": "+r.LastError)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return " (" + strings.Join(parts, "; ") + ")"
}

// makeReadable gives every directory under dir at least 0755 and every file
// at least 0644. The server that reads the dataset may run as another user,
// and ingest's lock files are 0600 whatever the umask.
func makeReadable(dir string) error {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return fmt.Errorf("open %s: %w", dir, err)
	}
	defer func() { _ = root.Close() }()
	return fs.WalkDir(root.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		perm := info.Mode().Perm()
		want := perm | 0o644
		if d.IsDir() {
			want = perm | 0o755
		}
		if want == perm {
			return nil
		}
		return root.Chmod(path, want)
	})
}
