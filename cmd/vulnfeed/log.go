package main

import (
	"io"
	"log/slog"
)

// newLogger returns the JSON logger every subcommand writes to: one object
// per line, at INFO and above (spec service-cli, "Structured logs"; NFR-007).
// Errors go under the key "error", which sloglint enforces.
func newLogger(w io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(w, &slog.HandlerOptions{Level: slog.LevelInfo}))
}
