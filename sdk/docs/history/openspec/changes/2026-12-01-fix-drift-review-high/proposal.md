# Proposal

## Why

The drift review of 2026-12-01 found three high-severity items. `switch-to-pnpm` closed the third (floating TypeScript build dependencies). This change closes the other two:

1. **Go formatting is not checked.** `make sdktool-check` runs golangci-lint 2.15.0 with no configuration file. Its formatters, `gofmt` among them, are off by default, so `tools/sdktool/internal/intake/check30.go` was committed unformatted and no check noticed.
2. **SPEC-005 misdescribes the tooling:**
   - **§4.1** copies a `tools/versions.env` that was never filled in and now disagrees with the real file.
   - **§4.2** leaves out three `sdktool` subcommands.
   - **§4.5** lists CI job dependencies that do not exist and commands the jobs do not run.

   Someone debugging CI from that table is misled.

Follow-up to milestone M1 (`add-ci-foundation`, which created capability `repo-tooling` and wrote SPEC-005).

## What Changes

- `tools/sdktool/.golangci.yml` (golangci-lint configuration version 2) enables the `gofmt` formatter, so `make sdktool-check` and the CI job `sdktool` fail on an unformatted Go file. `check30.go` is formatted.
- SPEC-005 section 4.1 becomes a table of the keys in `tools/versions.env` and what reads them; the values live only in that file.
- SPEC-005 section 4.2 lists every `sdktool` subcommand, and corrects where the repository checks run.
- SPEC-005 section 4.5 is rewritten from `.github/workflows/ci.yml`: no dependency column (the jobs run in parallel), the `make` target and tool setup of each job, and the right capability per job. The stale Related line and section 2 paths are also corrected.
- A repository check keeps SPEC-005 complete: every `tools/versions.env` key, every `sdktool` subcommand and every CI job with its `make` target must appear in sections 4.1, 4.2 and 4.5.

Out of scope: the medium and low items of the drift review (another change), and pinning golangci-lint in `tools/versions.env` (it stays pinned in `tools/golangci-lint/go.mod`).

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `repo-tooling`: adds "Go code is formatted" and "The tooling design reference is complete".

## Impact

New: `tools/sdktool/.golangci.yml`, `tools/sdktool/repocheck/spec005_test.go`. Changed: `tools/sdktool/internal/intake/check30.go` (formatting only), `docs/specs/SPEC-005-release-tooling-and-ci.md`, `docs/PROJECT_STRUCTURE.md`. Design references: SPEC-005 sections 4.1, 4.2 and 4.5.
