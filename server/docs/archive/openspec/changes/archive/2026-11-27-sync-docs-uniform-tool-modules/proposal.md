# Proposal

## Why

`uniform-tool-modules` was archived on 2026-11-27 (commit `090f926`). golangci-lint moved from `tools/go.mod` to `tools/golangci-lint/go.mod` (same graph), so every tool is `tools/<name>/go.mod`; `tools/README.md` records why no tool joins the main `go.mod` (they do not build in one graph, and a tool there changes the binary's modules; owner decision O1). `CLAUDE.md` was updated by the change itself.

## What Changes

- **`08-IMPLEMENTATION-ROADMAP.md`**: a dated note for the change.
- **`09-VALIDATION-PLAN.md`**: one run-log sentence.
- **No other change**: `docs/architecture/` never named `tools/go.mod`; its two tool paths (`tools/gitleaks/go.mod` in `06`, `tools/oasdiff/go.mod` in TEST-006) are unchanged and correct.

## Design IDs

Roadmap phase 4. No FR, NFR, BR, CON, ADR or TEST changes.

## Out of scope

Dated notes keep their wording.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`docs/architecture/08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`.
