# ADR-M004: No committed Go workspace (`go.work`)

- Status: Accepted
- Date: 2026-12-14

## Context

The monorepo (ADR-M001) has several Go modules: the server (`server/`, module `github.com/d-bryan/vulnfeed/server`), the Go SDK (`sdk/go/`, module `github.com/d-bryan/vulnfeed/sdk/go`), the SDK tool (`sdk/tools/sdktool/`), the SDK's Go examples and tests, and one module per pinned tool (`server/tools/<tool>/go.mod`, `sdk/tools/<tool>/go.mod`).

Every Go tool runs from its own module file: `go tool -modfile=tools/<tool>/go.mod <tool>` (golangci-lint, gitleaks, sqlc, oasdiff, gopls, ...). The server's Makefile, its CI, the pre-commit hook, the Claude Code hooks and the SDK Makefile all rely on it.

A root `go.work` listing the modules is the usual way to make a multi-module repository build as one.

## Options

**A. Commit a root `go.work`.** Editors and `go` commands at the root see every module. But Go rejects `-modfile` in workspace mode (`go: -modfile cannot be used in workspace mode`; Go's own test `work_reject_modfile.txt` asserts it), so every pinned-tool invocation would need `GOWORK=off`, and one missed call site fails.

**B. No workspace.** Each module builds on its own. The modules do not import each other: the server does not use the SDK, and the SDK's examples and tests reach the Go SDK with `replace` directives.

## Decision

Option B. No `go.work` is committed; `.gitignore` lists `go.work` and `go.work.sum`, so a developer may keep a personal one.

- Commands that run from the repository root run inside the module: `go -C server tool -modfile=tools/<tool>/go.mod <tool>`. `-modfile` needs a `go.mod` in the working directory, so it never works from the root itself.
- CI sets `go-version-file` to the module's own `go.mod` (`server/go.mod`, ...).

## Consequences

- The pinned-tool rule keeps working unchanged in every component.
- A workspace adds nothing the `replace` directives do not already give, so nothing is lost.
- A personal `go.work` breaks the pinned-tool commands for its owner unless they run with `GOWORK=off`.
