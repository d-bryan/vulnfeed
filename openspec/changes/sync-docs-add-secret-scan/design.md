# Design

## Context

What was built, from `git log --oneline --grep '^add-secret-scan:'`:

| Commit | Task | What |
| --- | --- | --- |
| `61e640b` | 1.1 | `tools/gitleaks/go.mod` and `go.sum`; `go list -m` gives `v8.30.1`; the built tool lists `git` |
| `a81cd74` | 2.1 | `make secret-scan` with the D3 command; report at `$TMPDIR/vulnfeed-gitleaks-report.json` |
| `e76e7a6` | 2.2 | full-history scan: 923 commits with content scanned of 955 reachable (the other 32 add no lines: pure renames, deletions, binary-only), about 7 MB, report `[]`; nothing to triage, D6 not triggered |
| `f1163ca` | 2.3 | `.gitleaksignore` with the triage rule and no entries; scan exits 0 |
| `487ac42` | 2.4 | negative test in a throwaway clone: a made-up `ghp_` token fails the scan with exactly one `github-pat` finding, its value redacted |
| `adedfe0` | 3.1 | `check` gains `secret-scan`; the scan takes about 0.3 s; `check`'s help comment moved onto the target line, so `make help` lists `check` (it did not before; found during `add-readme-and-license`) |
| `66c09de` | 3.2 | `CLAUDE.md`: tool-module row, `.gitleaksignore` row, command list, pin rule |
| `35a89da` | 4.1 | lint, tests, `make check`, strict validation pass |

**Found during apply** (`adedfe0` message): the first `make check` failed `TestLazyDriverOpenPanics` (`internal/db/lazy_test.go`). The test asserts the log never contains `secret`, the test DSN's password; the recovered panic's stack trace carries file paths, and the worktree path was `.claude/worktrees/add-secret-scan/…`. Moving the worktree to `.claude/worktrees/history-scan` made it pass. The code is right; the test's check is fragile for any checkout path containing that word. This follow-up's own worktree was moved the same way (`sync-docs-history-scan`).

The archived proposal's "Impact" named "the pinned-tools list … of `06-ARCHITECTURE.md`": no such list exists there (`grep` for `tools/`, `golangci-lint`, `gopls` in `06` finds none). Item 2 below.

## Goals / Non-Goals

**Goals:** `docs/architecture/` states that the scan exists, is clean, and runs in `make check`; the pre-push step reflects that only the first push remains.

**Non-Goals:** fixing the fragile test; CI.

## Decisions

### D1. Items

| # | File and place | Change | Design ID |
| --- | --- | --- | --- |
| 1 | `06` "Security" list, after "No secrets are needed" | a bullet: `make secret-scan` (gitleaks v8.30.1, `tools/gitleaks/go.mod`) over every commit of every ref, run by `make check`; first scan clean; triage rule; a real credential is rotated and a rewrite is the owner's | — (new) |
| 2 | `06` pinned tools | no change: `06` lists no tools | — |
| 3 | `08` phase 4 row and bullet | pre-push step: "`add-secret-scan` (done, 2026-11-27), then the first push" | phase 4 |
| 4 | `08` new note "Update 2026-11-27, `add-secret-scan`" | what was built and found; the fragile test, unassigned; no OpenAPI change; no gate moves | phase 4 |
| 5 | `09` run-log paragraph (line 3) | one sentence for `add-readme-and-license` (missed by its follow-up: lint, tests, `make check`, `make e2e` 41 checks, strict validation) and one for `add-secret-scan` | TEST-017 |
| 6 | `09` "CI/CD" | `make check` also runs the secret scan, which CI does not run yet (it needs the full history, `fetch-depth: 0`); so `make check` differs from CI in that too | — |
| 7 | `CLAUDE.md` | no change: done in `add-secret-scan` task 3.2 | — |
| 8 | `openspec/config.yaml` | no change: it names no tools | — |

### D2. Dated notes stay as written

Same rule as `sync-docs-add-readme-and-license` D1: the `add-readme-and-license` note's "planned, not applied" stays; the new note supersedes it.

## Risks / Trade-offs

- [The scan's clean result ages] → `make check` re-runs it on every check, so the docs state the rule, not a lasting result.

## Owner decisions

None. Every item follows from what was built; the fragile test is recorded, not decided.

## Open Questions

- No Q- ID is touched.
- None new.
