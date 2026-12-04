# Design

## Context

Tool modules on `master` (2026-11-27): `tools/go.mod` (golangci-lint v2.15.0, `golang.org/x/tools` v0.52.0), `tools/gopls/go.mod` (gopls v0.24.0, `x/tools` v0.51.1-0.20261014163302-24a65270771e), `tools/gitleaks/go.mod` (v8.30.1), `tools/oasdiff/go.mod` (v1.41.0). All use `go 1.27`, `toolchain go1.27.4`.

The merge experiment (scratch copies under the job's temporary directory; `go get -modfile=<copy> -tool …`, then `go build -modfile=<copy>` and `go list -deps ./cmd/vulnfeed`):

| Merged into the main `go.mod` | Tools build | Binary's modules changed |
| --- | --- | --- |
| all four, golangci-lint v2.15.0 | gopls fails (`x/tools` v0.52.0) | 4 modules |
| all four, golangci-lint v2.14.0 | fails (`x/tools` still v0.52.0; charmbracelet) | 4 |
| golangci-lint, gitleaks, oasdiff | gitleaks fails (charmbracelet) | 4 |
| oasdiff only | yes | 4 (7 diff lines) |
| golangci-lint only | yes | 1 (2 diff lines) |

`go.mod` would also grow from 125 to about 380 lines.

## Goals / Non-Goals

**Goals:** one rule for every tool; no change to any tool's graph or to the binary.

**Non-Goals:** version bumps; merging tools into the main module.

## Decisions

### D1. Layout (owner decision O1)

`tools/<name>/go.mod` and `go.sum` for each tool, module path `github.com/d-bryan/vulnfeed/tools/<name>`. golangci-lint's files move with `git mv` and only the module line changes (`…/tools` to `…/tools/golangci-lint`), so its graph stays identical; `go list -modfile=tools/golangci-lint/go.mod -m all` before and after must match except the main module's path.

Alternatives (owner, not chosen): a partial merge of golangci-lint and oasdiff into the main `go.mod`; no change.

### D2. References

`GOLANGCI_LINT` in the `Makefile`; the `lint` job in `ci.yml`; the pre-commit hook; `go-fmt.sh`, whose project check becomes `[ -f "$root/tools/golangci-lint/go.mod" ]`, and its foreign-repository test, which plants `tools/golangci-lint/go.mod`; `CLAUDE.md` (repository map, commands, "Pin everything"). The LSP plugin's `.lsp.json` already names `tools/gopls/go.mod`: no change.

### D3. `tools/README.md`

The rule (one module per tool, run with `go tool -modfile`), the reason (the table above, in short), and how to add or bump a tool: `go get -modfile=tools/<name>/go.mod -tool <path>@<version>`, then the checks that tool feeds.

## Risks / Trade-offs

- [A stale `tools/go.mod` in another worktree keeps the old path working there] → Worktrees are cut from `master` after the merge; the move is one commit.

## Owner decisions

- O1 (2026-11-27): uniform per-tool modules instead of the main `go.mod`, after the experiment above.

No ADR is touched.

## Open Questions

- None.
