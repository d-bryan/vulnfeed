# Proposal

## Why

Every later milestone depends on a CI workflow and on the checks that hold planning and generated output to account. Building them first means each later change is validated the moment it is opened. Milestone M1, first of three changes.

## What Changes

- Add the CI workflow for `master`: triggers, pinned actions, the OpenSpec checks, and the rule that regenerated files must match what is committed.
- Add `make check`, the single local entry point that runs what CI runs.
- Add the `sdktool` helper with its shared output and error conventions.
- Add `tools/versions.env` with the OpenSpec CLI pinned, plus `Makefile`, `LICENSE` (Apache-2.0), `VERSION` at `0.1.0` and a README skeleton.

Out of scope: any spec pipeline, generation, test or docs job. Those arrive with the changes that create them.

## Capabilities

### New Capabilities
- `ci-pipeline`: when CI runs, what it always checks, and what it must never do.
- `repo-tooling`: output and error conventions shared by every `sdktool` subcommand.

### Modified Capabilities

None.

## Impact

New files: `.github/workflows/ci.yml`, `Makefile`, `tools/versions.env`, `tools/sdktool/`, `LICENSE`, `VERSION`, `README.md`. Design references: SPEC-005 sections 4.1, 4.2 and 4.5; ADR-0004, ADR-0005, ADR-0010, ADR-0013.
