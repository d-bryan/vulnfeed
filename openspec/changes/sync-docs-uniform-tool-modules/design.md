# Design

## Context

Built (`git log --oneline --grep '^uniform-tool-modules:'`): `6914183` (task 1.1: the move, every reference; `make lint` 0 issues, `make hooks-test` 175 passed, the pre-commit scenarios pass in a throwaway clone), `ac1590c` (2.1: `tools/README.md`, `CLAUDE.md`), `b509278` (3.1: `make check`, `go test ./...`, strict validation; gopls v0.24.0 still runs for the LSP plugin). No correction during apply.

A sweep of `docs/architecture/` for tool paths finds `tools/gitleaks/go.mod` (`06`, "Security") and `tools/oasdiff/go.mod` (`09`, TEST-006), both unchanged.

## Decisions

### D1. Items

| # | Place | Change | ID |
| --- | --- | --- | --- |
| 1 | `08` new dated note | the layout, the merge experiment's result, owner decision O1; no gate moves | phase 4 |
| 2 | `09` run log | one sentence: what moved and which checks passed | — |
| 3 | `06`, `09` tool paths | no change | — |

## Owner decisions

None new (O1 was taken in `uniform-tool-modules`).

## Open Questions

- None.
