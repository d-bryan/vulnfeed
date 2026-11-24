// Command spec writes the spike's OpenAPI 3.1 and 3.0.3 documents without a
// database, as the real `vulnfeed spec` will (ADR-004).
package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"

	"vulnfeed.spike/s2/api"
)

// Usage: spec <dir> [as-written|tuned|open]
func main() {
	dir := "out"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	variant := api.AsWritten
	if len(os.Args) > 2 {
		variant = os.Args[2]
	}
	if err := run(dir, variant); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(dir, variant string) error {
	a := api.New(http.NewServeMux(), variant)
	v31, err := a.OpenAPI().YAML()
	if err != nil {
		return fmt.Errorf("3.1 yaml: %w", err)
	}
	v30, err := a.OpenAPI().DowngradeYAML()
	if err != nil {
		return fmt.Errorf("3.0.3 yaml: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "openapi.yaml"), v31, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "openapi-3.0.yaml"), v30, 0o644)
}
