// Archive entries whose names are absolute or leave the archive's
// directory are refused (CR-038; harden-ingest-fetch design D4): with these
// settings, archive/tar's Reader.Next and archive/zip's NewReader return
// ErrInsecurePath for them, and upstream's GHCR untar loops fail the item
// before the entry is written. Only ingest reads archives.

//go:debug tarinsecurepath=0
//go:debug zipinsecurepath=0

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

	"github.com/inconshreveable/log15"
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
	// Upstream libraries log through log15's root logger; route it here for
	// every subcommand (design D6). Output routing only: no upstream setting
	// changes, so serve and spec may do it too.
	log15.Root().SetHandler(upstreamLogHandler(logger)) //nolint:contextcheck // log15.Handler.Log takes no context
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
