package main

import (
	"context"
	"errors"
	"log/slog"
	"path/filepath"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/cpe"
	"github.com/d-bryan/vulnfeed/internal/source/cve"
	"github.com/d-bryan/vulnfeed/internal/source/msrc"
	"github.com/d-bryan/vulnfeed/internal/source/oval"
	"github.com/d-bryan/vulnfeed/internal/status"
	"github.com/d-bryan/vulnfeed/internal/store"
)

// newSources builds every source module's ingest.Source from the
// configuration, in a fixed order: the order `ingest all` runs them and
// /v1/sources lists them. Tests replace it with fakes.
var newSources = func(cfg config.Config) []ingest.Source {
	return []ingest.Source{
		cve.NewSource(cfg.Sources.CVE),
		cpe.NewSource(cfg.Sources.CPE),
		oval.NewSource(cfg.Sources.OVAL),
		msrc.NewSource(cfg.Sources.MSRC, cfg.Ingest.HTTPProxy),
	}
}

// sourceModule is one source module as cmd/vulnfeed wires it
// (lift-shared-module-code design D6): serve mounts it, building its store
// and its operations over it; spec registers the same operations without a
// store.
type sourceModule struct {
	name  string
	mount func(cfg config.Config, logger *slog.Logger) (api.Mount, error)
	spec  func(logger *slog.Logger) api.Module
}

// sourceModules lists the source modules in the order the API registers
// them. serve and spec both build from it, so the
// served and the written contract match (FR-012). Tests replace it.
var sourceModules = []sourceModule{
	{
		name: "cve",
		mount: func(cfg config.Config, logger *slog.Logger) (api.Mount, error) {
			return cve.Mount(cfg.Database.ServeDSN, cfg.Sources.CVE, logger)
		},
		spec: func(logger *slog.Logger) api.Module { return cve.Register(nil, logger) },
	},
	{
		name: "cpe",
		mount: func(cfg config.Config, logger *slog.Logger) (api.Mount, error) {
			return cpe.Mount(cfg.Database.ServeDSN, cfg.Sources.CPE, logger)
		},
		spec: func(logger *slog.Logger) api.Module { return cpe.Register(nil, logger) },
	},
	{
		name: "oval",
		mount: func(cfg config.Config, logger *slog.Logger) (api.Mount, error) {
			return oval.Mount(cfg.Database.ServeDSN, cfg.Sources.OVAL, logger)
		},
		spec: func(logger *slog.Logger) api.Module { return oval.Register(nil, logger) },
	},
	{
		name: "msrc",
		mount: func(cfg config.Config, logger *slog.Logger) (api.Mount, error) {
			return msrc.Mount(cfg.Storage.Dir, cfg.Sources.MSRC, logger)
		},
		spec: func(logger *slog.Logger) api.Module { return msrc.Register(nil, logger) },
	},
}

// moduleDeps is what the modules read through (add-cve-module design D12).
// serve fills every field; spec passes the zero value, which registers the
// same operations without a database.
type moduleDeps struct {
	// Ready answers /readyz: serve's read-only pool.
	Ready api.Pinger
	// Sources answers /v1/sources.
	Sources status.Endpoint
	// Mounted holds the source modules serve mounted, in sourceModules
	// order. Nil means spec: each source module registers without a store.
	Mounted []api.Module
	// Logger receives the modules' own log lines; nil discards them.
	Logger *slog.Logger
}

// modules lists every module's registration, in a fixed order: readiness,
// the status endpoint, then the source modules. cmd/vulnfeed is the only
// place modules are wired; internal/api imports none of them (design D11).
func modules(d moduleDeps) []api.Module {
	logger := d.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	mods := []api.Module{api.Readiness(d.Ready), status.Register(d.Sources)}
	if d.Mounted != nil {
		return append(mods, d.Mounted...)
	}
	for _, m := range sourceModules {
		mods = append(mods, m.spec(logger))
	}
	return mods
}

// statusEndpoint builds GET /v1/sources for serve: every configured item of
// every known source, read from the status files in storage.dir and the
// status table through d, the read-only pool (spec source-status; design
// D10). logger receives the cause of a failed read (fix-api-data-edge-cases
// D3).
func statusEndpoint(cfg config.Config, d status.DB, logger *slog.Logger) status.Endpoint {
	var items []status.Item
	for _, src := range newSources(cfg) {
		for _, it := range src.Items() {
			k := ingest.StatusKey(src.Name(), it)
			item := status.Item{
				Source: k.Source, Feed: k.Feed, Release: k.Release,
				Enabled: it.Enabled, StaleAfter: src.StaleAfter(),
			}
			// A source whose data lives in storage.dir may have its status
			// file before its data, or data this build cannot read:
			// Published lets /v1/sources tell.
			if fs, ok := src.(ingest.FileSource); ok {
				item.Published = publishedCheck(cfg.Storage.Dir, src.Name(), fs.StoreItem(it), fs.SchemaVersion())
			}
			items = append(items, item)
		}
	}
	return status.Endpoint{
		Items:      items,
		StaleAfter: cfg.StaleAfter,
		List: mergedStatus(cfg.Storage.Dir, func(ctx context.Context) ([]status.Record, error) {
			return status.List(ctx, d)
		}),
		Logger: logger,
	}
}

// publishedCheck returns the status.Item.Published check of one FileSource
// item: whether its published generation is one this build reads. A schema
// mismatch is reported as is, since its text holds no path and says what to
// run; any other failure names files under storage.dir, so status logs it
// and shows fixed text.
func publishedCheck(root, source, item string, schema int) func(context.Context) (bool, error) {
	return func(ctx context.Context) (bool, error) {
		err := store.Readable(ctx, root, source, item, schema)
		var schemaErr *store.SchemaError
		switch {
		case err == nil:
			return true, nil
		case errors.Is(err, store.ErrNotPublished):
			return false, nil
		case errors.As(err, &schemaErr):
			return false, &status.PublicError{Err: schemaErr}
		default:
			return false, err
		}
	}
}

// mergedStatus lists the records in <storageDir>/status, where ingest records
// every source, together with the PostgreSQL records that runs before the
// move left; a file record wins for its key. Either read failing fails the
// whole list, which /v1/sources answers with 503: a partial list would show
// loaded items as never-loaded. The files are read first, so a corrupt one
// is reported even when the database is fine.
func mergedStatus(storageDir string, listDB func(context.Context) ([]status.Record, error)) func(context.Context) ([]status.Record, error) {
	files := status.Files{Dir: filepath.Join(storageDir, "status")}
	return func(ctx context.Context) ([]status.Record, error) {
		fromFiles, err := files.List()
		if err != nil {
			return nil, err
		}
		fromDB, err := listDB(ctx)
		if err != nil {
			return nil, err
		}
		return status.Merge(fromFiles, fromDB), nil
	}
}
