package main

import (
	"errors"
	"fmt"

	"github.com/d-bryan/vulnfeed/server/internal/ingest"
)

// Exit codes (spec service-cli, "Exit codes"; Q-002 answered in
// add-ingest-framework design D2).
const (
	exitOK      = 0
	exitFailure = 1
	exitUsage   = 2
	// exitPartial: ingest loaded some items, and others failed or their
	// source was busy.
	exitPartial = 3
)

// usageError marks an error caused by how vulnfeed was invoked: an unknown
// subcommand, flag or argument, or invalid configuration.
type usageError struct{ err error }

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

// usage wraps err as a usage error. It returns nil for a nil err.
func usage(err error) error {
	if err == nil {
		return nil
	}
	return &usageError{err: err}
}

// partialError marks an ingest run in which some items succeeded and others
// failed, or a source was busy or stopped.
type partialError struct{ res ingest.Result }

func (e *partialError) Error() string {
	return fmt.Sprintf("ingest partly failed: %d item(s) loaded, %d failed, %d source(s) busy, %d source(s) stopped",
		e.res.Succeeded, e.res.Failed, e.res.Busy, e.res.Stopped)
}

// ingestOutcome maps an ingest result to the command's error (design D2):
// nil when nothing failed, a partialError (exit 3) when some items loaded
// and others did not, and a plain error (exit 1) when nothing loaded. A
// source whose run stopped with an error counts like a failed item
// (harden-ingest-runs design D2).
func ingestOutcome(res ingest.Result) error {
	bad := res.Failed + res.Busy + res.Stopped
	switch {
	case bad == 0:
		return nil
	case res.Succeeded > 0:
		return &partialError{res: res}
	default:
		return fmt.Errorf("ingest failed: no item loaded (%d failed, %d source(s) busy, %d source(s) stopped)",
			res.Failed, res.Busy, res.Stopped)
	}
}

// exitCode maps an error returned by a command to the process exit code.
func exitCode(err error) int {
	if err == nil {
		return exitOK
	}
	var ue *usageError
	if errors.As(err, &ue) {
		return exitUsage
	}
	var pe *partialError
	if errors.As(err, &pe) {
		return exitPartial
	}
	return exitFailure
}
