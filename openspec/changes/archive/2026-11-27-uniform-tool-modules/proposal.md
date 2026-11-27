# Proposal

## Why

`tools/` is inconsistent: golangci-lint is pinned in the bare `tools/go.mod`, while gopls, gitleaks and oasdiff each have `tools/<name>/go.mod`. The owner asked to move every tool into the main `go.mod`'s `tool (...)` block (2026-11-27). A test on a scratch copy of `go.mod` showed that this cannot work at the current pins:

- gopls v0.24.0 (the latest) does not compile once golangci-lint v2.15.0 raises `golang.org/x/tools` to v0.52.0 (`undefined: astutil.UnparenEnclosingCursor`); golangci-lint v2.14.0 does not help, because other tools still raise it;
- gitleaks v8.30.1 does not compile beside golangci-lint (`charmbracelet/x/cellbuf`: `ansi.Style has no field CurlyUnderline`);
- any tool in the main `go.mod` changes modules compiled into `vulnfeed` itself: oasdiff alone moves `fsnotify` 1.9.0 to 1.10.1, `mapstructure` 2.4.0 to 2.5.0, `locafero` 0.11.0 to 0.12.0 and drops `sourcegraph/conc`; golangci-lint alone moves one of them.

The owner chose (decision O1, 2026-11-27) to keep one module per tool and make the layout uniform instead.

## What Changes

- golangci-lint moves from `tools/go.mod` (and `go.sum`) to `tools/golangci-lint/go.mod`, same version (v2.15.0) and same graph.
- Every tool is then `tools/<name>/go.mod`, run as `go tool -modfile=tools/<name>/go.mod <name>`: golangci-lint, gopls, gitleaks, oasdiff. A `tools/README.md` gives the rule, why tools never join the main `go.mod`, and how to add or bump one.
- Every reference moves: `Makefile`, `.github/workflows/ci.yml`, `.githooks/pre-commit`, `.claude/hooks/go-fmt.sh` and its test in `.claude/hooks/test/run.sh`, `CLAUDE.md`.
- The `.claude/lsp-marketplace` plugin needs no change: it already runs `tools/gopls/go.mod`, which stays.

## Design IDs

None of FR, NFR, BR or CON covers tooling layout; the rule is CLAUDE.md's "Pin everything". Roadmap phase 4 (hardening).

## Out of scope

- Bumping any tool. The main `go.mod` and the binary's dependencies do not change.
- Merging any tool into the main `go.mod` (see Why).

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`tools/`, `Makefile`, `ci.yml`, `.githooks/pre-commit`, `.claude/hooks/go-fmt.sh`, `.claude/hooks/test/run.sh`, `CLAUDE.md`. Doc follow-up: tool paths in `docs/architecture/` (`06-ARCHITECTURE.md` and the validation plan's run log mention `tools/go.mod` only through `CLAUDE.md`; the follow-up checks).
