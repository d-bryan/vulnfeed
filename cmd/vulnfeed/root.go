package main

import (
	"fmt"
	"log/slog"

	"github.com/spf13/cobra"
)

// newRootCmd builds the vulnfeed command tree. Subcommands log through logger.
func newRootCmd(logger *slog.Logger) *cobra.Command {
	root := &cobra.Command{
		Use:   "vulnfeed",
		Short: "Unified vulnerability data API over the vulsio dictionaries",
		// Errors and usage are printed by run, so exit codes stay ours.
		SilenceErrors: true,
		SilenceUsage:  true,
		// Arguments that match no subcommand reach the root command; report
		// them as an unknown command instead of cobra's own error.
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) > 0 {
				return usage(fmt.Errorf("unknown command %q for \"vulnfeed\"", args[0]))
			}
			return nil
		},
		RunE: func(_ *cobra.Command, _ []string) error {
			return usage(fmt.Errorf("a subcommand is required"))
		},
	}
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usage(err) })
	root.PersistentFlags().String("config", "", "path to a YAML config file")

	root.AddCommand(
		newServeCmd(logger),
		newIngestCmd(logger),
		newSpecCmd(logger),
	)
	return root
}

func newServeCmd(_ *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "serve",
		Short: "Serve the HTTP API",
		Args:  noArgs,
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
}

func newIngestCmd(_ *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "ingest <source>",
		Short: "Fetch and load one source",
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
}

func newSpecCmd(_ *slog.Logger) *cobra.Command {
	return &cobra.Command{
		Use:   "spec",
		Short: "Write the OpenAPI 3.1 and 3.0.3 contract files",
		Args:  noArgs,
		RunE:  func(_ *cobra.Command, _ []string) error { return nil },
	}
}

// noArgs rejects positional arguments as a usage error.
func noArgs(cmd *cobra.Command, args []string) error {
	return usage(cobra.NoArgs(cmd, args))
}
