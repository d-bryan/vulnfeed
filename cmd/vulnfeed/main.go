// Command vulnfeed is the single binary of the vulnerability feed service:
// serve the API, ingest upstream data, and write the OpenAPI contract.
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
)

func main() {
	// Libraries that log through slog's default logger write JSON too.
	slog.SetDefault(newLogger(os.Stderr))
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

// run executes the CLI with the given arguments and returns the exit code.
// Usage errors print the message and usage text; runtime failures are logged
// as a JSON error line.
func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	logger := newLogger(stderr)
	// The commands receive ctx through ExecuteContextC and read it with
	// cmd.Context(), which contextcheck cannot follow.
	root := newRootCmd(logger) //nolint:contextcheck // ctx flows through ExecuteContextC
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	cmd, err := root.ExecuteContextC(ctx)
	if err == nil {
		return exitOK
	}
	var ue *usageError
	if errors.As(err, &ue) {
		_, _ = fmt.Fprintf(stderr, "Error: %v\n%s", err, cmd.UsageString())
	} else {
		logger.Error("command failed", "command", cmd.Name(), "error", err)
	}
	return exitCode(err)
}
