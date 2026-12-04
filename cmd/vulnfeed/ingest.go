package main

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-bryan/vulnfeed/internal/db"
	"github.com/d-bryan/vulnfeed/internal/ingest"
)

// target is one source and the items a run of it loads.
type target struct {
	src   ingest.Source
	items []ingest.Item
}

// newIngestCmd builds `vulnfeed ingest <source|all>` (spec service-cli,
// spec ingest-runs): it validates the source and selection, prepares the
// database as the ingest role (spec database-setup) when a planned source
// loads into it, then runs each source under storage.dir.
func newIngestCmd(logger *slog.Logger) *cobra.Command {
	var sel ingest.Selection
	cmd := &cobra.Command{
		Use:   "ingest <source|all>",
		Short: "Fetch and load one source, or all of them",
		Long: "Fetch and load one source, or every known source with `all`.\n" +
			"--feed, --family and --release narrow a single source to matching items.",
		Args: func(cmd *cobra.Command, args []string) error {
			return usage(cobra.ExactArgs(1)(cmd, args))
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(configPath(cmd))
			if err != nil {
				return err
			}
			targets, err := plan(newSources(cfg), args[0], sel)
			if err != nil {
				return err
			}

			// Once, before preparation and before any item loads (design D7),
			// together with each planned source's own upstream settings
			// (add-cve-module design D2).
			if err := ingest.SetUpstreamSettings(cfg.Ingest.HTTPProxy); err != nil {
				return err
			}
			for _, t := range targets {
				t.src.ApplyUpstreamSettings()
			}
			logUpstreamSettings(logger, cfg.Ingest.HTTPProxy)

			// A run of file sources alone must not need PostgreSQL.
			if slices.ContainsFunc(targets, func(t target) bool { _, ok := t.src.(ingest.DBSource); return ok }) {
				logger.Info("preparing database", "database", db.Describe(cfg.Database.IngestDSN))
				if err := db.Prepare(cmd.Context(), cfg.Database.IngestDSN, cfg.Database.ServeRole); err != nil {
					return err
				}
			}
			if len(targets) == 0 {
				logger.Info("nothing to ingest: no source is known yet")
				return nil
			}

			opts := ingest.Options{
				IngestDSN:   cfg.Database.IngestDSN,
				StorageDir:  cfg.Storage.Dir,
				CodeVersion: codeVersion(),
				HTTPProxy:   cfg.Ingest.HTTPProxy,
				Logger:      logger,
			}
			// A source whose run stops with an error of its own is logged,
			// counted (Run returns it as Stopped) and does not stop the
			// sources after it (spec ingest-runs, "Ingest all";
			// harden-ingest-runs design D2).
			var total ingest.Result
			for _, t := range targets {
				res, err := ingest.Run(cmd.Context(), t.src, t.items, opts)
				total = total.Add(res)
				if err != nil {
					logger.Error("source run stopped; continuing with the next source",
						"source", t.src.Name(), "error", err.Error())
				}
			}
			return ingestOutcome(total)
		},
	}
	cmd.Flags().StringVar(&sel.Feed, "feed", "", "load only this feed of the source")
	cmd.Flags().StringVar(&sel.Family, "family", "", "load only this family of the source")
	cmd.Flags().StringVar(&sel.Release, "release", "", "load only this release of the source")
	return cmd
}

// logUpstreamSettings logs the upstream libraries' settings once per run,
// with ingest.http_proxy, which the default transport carries now that the
// upstreams' http-proxy key is empty (harden-ingest-fetch design D10),
// without its credentials.
func logUpstreamSettings(logger *slog.Logger, httpProxy string) {
	logger.Info("upstream settings", "settings", ingest.UpstreamSettings(),
		"http_proxy", ingest.RedactProxy(httpProxy))
}

// plan resolves the source argument and selection into targets. Every
// problem is a usage error (exit 2), found before any database work.
func plan(srcs []ingest.Source, arg string, sel ingest.Selection) ([]target, error) {
	if err := ingest.CheckSources(srcs); err != nil {
		return nil, fmt.Errorf("source modules are misconfigured: %w", err)
	}
	if arg == ingest.All {
		if !sel.Empty() {
			return nil, usage(ingest.ErrSelectionNeedsSource)
		}
		targets := make([]target, 0, len(srcs))
		for _, s := range srcs {
			items, err := ingest.Select(s, sel)
			if err != nil {
				return nil, usage(err)
			}
			targets = append(targets, target{s, items})
		}
		return targets, nil
	}

	names := make([]string, len(srcs))
	for i, s := range srcs {
		names[i] = s.Name()
		if s.Name() != arg {
			continue
		}
		items, err := ingest.Select(s, sel)
		if err != nil {
			return nil, usage(err)
		}
		return []target{{s, items}}, nil
	}
	known := "none yet"
	if len(names) > 0 {
		known = strings.Join(names, ", ")
	}
	return nil, usage(fmt.Errorf("unknown source %q (known sources: %s; or %s)", arg, known, ingest.All))
}
