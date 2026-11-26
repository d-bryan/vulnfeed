package main

import (
	"context"
	"log/slog"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/config"
	"github.com/d-bryan/vulnfeed/internal/ingest"
	"github.com/d-bryan/vulnfeed/internal/source/cpe"
	"github.com/d-bryan/vulnfeed/internal/source/cve"
	"github.com/d-bryan/vulnfeed/internal/source/msrc"
	"github.com/d-bryan/vulnfeed/internal/source/oval"
	"github.com/d-bryan/vulnfeed/internal/status"
)

// newSources builds every source module's ingest.Source from the
// configuration, in a fixed order: the order `ingest all` runs them and
// /v1/sources lists them, matching db.SourceSchemas. Tests replace it with
// fakes.
var newSources = func(cfg config.Config) []ingest.Source {
	return []ingest.Source{
		cve.NewSource(cfg.Sources.CVE),
		cpe.NewSource(cfg.Sources.CPE),
		oval.NewSource(cfg.Sources.OVAL),
		msrc.NewSource(cfg.Sources.MSRC, cfg.Ingest.HTTPProxy),
	}
}

// moduleDeps is what the modules read through (add-cve-module design D12).
// serve fills every field; spec passes the zero value, which registers the
// same operations without a database. Each later module adds a field.
type moduleDeps struct {
	// Ready answers /readyz: serve's read-only pool.
	Ready api.Pinger
	// Sources answers /v1/sources.
	Sources status.Endpoint
	// CVE answers the cve operations: the store over the cve schema.
	CVE cve.Reader
	// CPE answers the cpe operations: the store over the cpe schema.
	CPE cpe.Reader
	// OVAL answers the oval operations: the store over the oval schema.
	OVAL oval.Reader
	// MSRC answers the msrc operations: the store over the msrc schema.
	MSRC msrc.Reader
	// Logger receives the modules' own log lines; nil discards them.
	Logger *slog.Logger
}

// modules lists every module's registration, in a fixed order. serve and
// spec both build the API from this list, so the served contract and the
// written contract match (FR-012). cmd/vulnfeed is the only place modules are
// wired; internal/api imports none of them (design D11).
func modules(d moduleDeps) []api.Module {
	logger := d.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return []api.Module{
		api.Readiness(d.Ready),
		status.Register(d.Sources),
		cve.Register(d.CVE, logger),
		cpe.Register(d.CPE, logger),
		oval.Register(d.OVAL, logger),
		msrc.Register(d.MSRC, logger),
	}
}

// statusEndpoint builds GET /v1/sources for serve: every configured item of
// every known source, read from the status table through d, the read-only
// pool (spec source-status; design D10).
func statusEndpoint(cfg config.Config, d status.DB) status.Endpoint {
	var items []status.Item
	for _, src := range newSources(cfg) {
		for _, it := range src.Items() {
			k := ingest.StatusKey(src.Name(), it)
			items = append(items, status.Item{
				Source: k.Source, Feed: k.Feed, Release: k.Release,
				Enabled: it.Enabled, StaleAfter: src.StaleAfter(),
			})
		}
	}
	return status.Endpoint{
		Items:      items,
		StaleAfter: cfg.StaleAfter,
		List:       func(ctx context.Context) ([]status.Record, error) { return status.List(ctx, d) },
	}
}
