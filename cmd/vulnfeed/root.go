package main

import (
	"fmt"
	"log/slog"
	"strings"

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
	// Exactly serve, ingest, spec and version (spec service-cli): no completion
	// subcommand, and cobra's help subcommand hidden (--help still works).
	root.CompletionOptions.DisableDefaultCmd = true
	root.SetHelpCommand(&cobra.Command{
		Use:    "help",
		Hidden: true,
		Run:    func(c *cobra.Command, _ []string) { _ = c.Root().Help() },
	})
	// cobra's usage template lists "help" even when hidden; list only
	// available commands.
	root.SetUsageTemplate(strings.ReplaceAll(root.UsageTemplate(),
		`(or .IsAvailableCommand (eq .Name "help"))`, `.IsAvailableCommand`))
	root.PersistentFlags().String("config", "", "path to a YAML config file")

	root.AddCommand(
		newServeCmd(logger),
		newIngestCmd(logger),
		newSpecCmd(logger),
		newVersionCmd(logger),
	)
	return root
}

// noArgs rejects positional arguments as a usage error.
func noArgs(cmd *cobra.Command, args []string) error {
	return usage(cobra.NoArgs(cmd, args))
}
