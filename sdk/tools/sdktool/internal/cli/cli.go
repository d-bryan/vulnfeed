// Package cli holds the error and exit conventions every sdktool subcommand
// shares (capability repo-tooling): a failure is one stderr line naming the
// subcommand, the file and the reason, with exit code 1; a usage error exits 2.
package cli

import (
	"errors"
	"fmt"
	"io"
	"strings"
)

// Error is a subcommand failure tied to one file.
type Error struct {
	Sub    string
	File   string
	Reason string
}

func (e *Error) Error() string {
	return fmt.Sprintf("sdktool %s: %s: %s", e.Sub, e.File, e.Reason)
}

// UsageError reports wrong arguments to a subcommand.
type UsageError struct {
	Sub      string
	Synopsis string
}

func (e *UsageError) Error() string {
	if e.Sub == "" {
		return "usage: sdktool " + e.Synopsis
	}
	return fmt.Sprintf("sdktool %s: usage: sdktool %s", e.Sub, e.Synopsis)
}

// Fail returns a failure of subcommand sub on file for reason.
func Fail(sub, file, reason string) error {
	return &Error{Sub: sub, File: file, Reason: reason}
}

// Usage returns a usage error for subcommand sub; sub may be empty.
func Usage(sub, synopsis string) error {
	return &UsageError{Sub: sub, Synopsis: synopsis}
}

// Exit writes err to stderr as one line and returns the process exit code.
func Exit(err error, stderr io.Writer) int {
	if err == nil {
		return 0
	}
	code := 1
	msg := err.Error()
	var usage *UsageError
	var failure *Error
	switch {
	case errors.As(err, &usage):
		code = 2
	case errors.As(err, &failure):
	default:
		msg = "sdktool: " + msg
	}
	msg = strings.Join(strings.Fields(strings.ReplaceAll(msg, "\n", " ")), " ")
	// A failed write to stderr cannot be reported anywhere; the exit code still is.
	_, _ = fmt.Fprintln(stderr, msg)
	return code
}
