# Proposal

## Why

Nothing has been pushed yet, so the first push publishes the whole git history at once: 928 commits on `master` (2026-11-27). A credential committed by mistake, even one removed in a later commit, would then be public for good, and rotating it would be the only fix. A scan before the push is cheap, and a history rewrite is still possible only while nothing is public. The pre-push review that was to include this scan (`review-security-pass`) was withdrawn on 2026-11-27; this change takes over that one item.

## What Changes

- **A pinned secret scanner**, run through `go tool -modfile=<its own module file>`, the way golangci-lint and gopls are pinned (CLAUDE.md, "Pin everything"). The tool and its pin are chosen in design.
- **A full-history scan**, run once during apply over every ref, with secrets redacted from the output. Each finding is triaged:
  - a false positive (test fixture, example value, generated test password) is recorded in a committed ignore file, one reviewed entry per finding, with the reason;
  - a real credential stops apply: the owner rotates it and decides how to rewrite the history before the first push.
- **A standing check**: a `make` target that scans the history and fails on any finding not in the ignore file, so a credential committed between now and the first push is caught too. Whether `make check` runs it is decided in design.
- **Documentation** of the target in the Makefile's `help` text and of the triage rule in the repository (where is decided in design).

## Design IDs

- No FR, NFR, BR or CON covers repository hygiene: NFR-005 is about the network default, and CON-003 pins the upstream libraries, not tools. The tool pin follows the project's hard rule "Pin everything" (CLAUDE.md).
- New: repository tooling only. No service behaviour changes, so there is no spec delta (`skip_specs: true`).

## Roadmap

Phase 4, "Hardening and v0.1.0": the security review that precedes the first push. It moves phase 4 toward its gate, the first push.

## Out of scope

- CI: running the scan in `.github/workflows/ci.yml`. The owner deferred CI; the design notes what CI would need later (full clone depth).
- A git pre-commit hook or a Claude Code hook that scans each commit.
- Personal data that is not a credential (names, the author email in commits). A check made while planning found that no gitignored local file (`CLAUDE.local.md`, the `.env` files, `.remember/`, `.claude/settings.local.json`) appears in any commit.
- The rest of the withdrawn `review-security-pass` scope (code review, `govulncheck`, pin audit, residual risks).
- Rewriting history. If a real credential is found, the rewrite is the owner's action after apply stops.

## OpenAPI

No change to `api/openapi.yaml` or `api/openapi-3.0.yaml`; no `info.version` bump.

## Capabilities

### New Capabilities

None. Repository tooling only; `.openspec.yaml` sets `skip_specs: true`.

### Modified Capabilities

None.

## Impact

- New: the scanner's tool module file and `go.sum`, the scanner's ignore file, a `make` target.
- `Makefile`: the new target, and `check` if the owner chooses so.
- `CLAUDE.md` repository map and command list (the new tool module file and target). CLAUDE.md is not under `docs/`, so this change edits it, as earlier changes did.
- `docs/architecture/` updates for the `sync-docs-add-secret-scan` follow-up: the pinned-tools list and the security section of `06-ARCHITECTURE.md`, and the phase 4 row in `08-IMPLEMENTATION-ROADMAP.md`.
