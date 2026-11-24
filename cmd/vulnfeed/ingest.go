package main

import (
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/spf13/cobra"
)

// knownSources lists the sources ingest accepts. Source modules add their
// names here as they arrive (FR-010); until then every source is unknown.
var knownSources []string

// newIngestCmd builds `vulnfeed ingest <source>`. In this change it only
// validates its argument; real ingest arrives with add-ingest-framework.
func newIngestCmd(_ *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "ingest <source>",
		Short: "Fetch and load one source",
		Args: func(cmd *cobra.Command, args []string) error {
			return usage(cobra.ExactArgs(1)(cmd, args))
		},
		RunE: func(_ *cobra.Command, args []string) error {
			if !slices.Contains(knownSources, args[0]) {
				known := "none yet"
				if len(knownSources) > 0 {
					known = strings.Join(knownSources, ", ")
				}
				return usage(fmt.Errorf("unknown source %q (known sources: %s)", args[0], known))
			}
			return nil
		},
	}
}
