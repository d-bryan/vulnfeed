package main

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/d-bryan/vulnfeed/internal/api"
	"github.com/d-bryan/vulnfeed/internal/status"
)

// newSpecCmd builds `vulnfeed spec`, which writes the OpenAPI 3.1 and 3.0.3
// contract with no database and no configuration (FR-012, ADR-004).
func newSpecCmd(logger *slog.Logger) *cobra.Command {
	var out string
	cmd := &cobra.Command{
		Use:   "spec",
		Short: "Write the OpenAPI 3.1 and 3.0.3 contract files",
		Args:  noArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := writeSpec(out); err != nil {
				return err
			}
			logger.Info("wrote OpenAPI contract", "dir", out)
			return nil
		},
	}
	cmd.Flags().StringVar(&out, "out", "api", "directory to write openapi.yaml and openapi-3.0.yaml into")
	return cmd
}

// writeSpec builds the API exactly as serve does and writes both documents.
// Configuration is never loaded, so the contract cannot depend on it.
func writeSpec(dir string) error {
	a, err := api.New(modules(nil, status.Endpoint{})...)
	if err != nil {
		return fmt.Errorf("build API: %w", err)
	}
	// The same calls Huma uses to serve /openapi.yaml and /openapi-3.0.yaml.
	v31, err := a.OpenAPI().YAML()
	if err != nil {
		return fmt.Errorf("render OpenAPI 3.1: %w", err)
	}
	v30, err := a.OpenAPI().DowngradeYAML()
	if err != nil {
		return fmt.Errorf("render OpenAPI 3.0.3: %w", err)
	}

	if err := os.MkdirAll(dir, 0o750); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	for name, body := range map[string][]byte{"openapi.yaml": v31, "openapi-3.0.yaml": v30} {
		// The contract is public; it is committed and read by the SDK repo.
		if err := os.WriteFile(filepath.Join(dir, name), body, 0o644); err != nil { //nolint:gosec // G306: a public, committed file
			return fmt.Errorf("write %s: %w", name, err)
		}
	}
	return nil
}
