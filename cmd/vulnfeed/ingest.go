package main

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"github.com/d-bryan/vulnfeed/internal/db"
)

// knownSources lists the sources ingest accepts. Source modules add their
// names here as they arrive (FR-010); until then every source is unknown.
var knownSources []string

// newIngestCmd builds `vulnfeed ingest <source>`: it validates the source,
// prepares the database as the ingest role (spec database-setup), then loads
// the source. Loading arrives with add-ingest-framework and the modules.
func newIngestCmd(logger *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "ingest <source>",
		Short: "Fetch and load one source",
		Args: func(cmd *cobra.Command, args []string) error {
			return usage(cobra.ExactArgs(1)(cmd, args))
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			source := args[0]
			if !slices.Contains(knownSources, source) {
				known := "none yet"
				if len(knownSources) > 0 {
					known = strings.Join(knownSources, ", ")
				}
				return usage(fmt.Errorf("unknown source %q (known sources: %s)", source, known))
			}

			cfg, err := loadConfig(configPath(cmd))
			if err != nil {
				return err
			}
			logger.Info("preparing database", "database", db.Describe(cfg.Database.IngestDSN))
			if err := db.Prepare(cmd.Context(), cfg.Database.IngestDSN, cfg.Database.ServeRole); err != nil {
				return err
			}
			return nil
		},
	}
}
