# Proposal

## Why

`add-staging-branch-flow` was archived on 2026-11-27 (commit `0cef79e`). It made `master` a protected branch that receives only `staging` (owner, 2026-11-27): CI runs on pull requests into `staging` and on pushes to `staging` and `master`, and a promotion reuses `staging`'s push-run checks (owner decision O4). It added the `secret-scan` job and the `breaking-change` job, which implements TEST-006 with oasdiff (O3), bumped the OpenSpec CLI in CI to 2.2.0, and added pre-commit rules in `.githooks/` (O1, O2) and `CONTRIBUTING.md`. The owner also moved the SDK checks, TEST-007 and TEST-020, to a separate SDK repository next to this one.

`docs/architecture/` still says CI triggers on `master` (CON-006), that a breaking-change check runs on every PR to `master` (NFR-001) with no tool chosen (TEST-006), that TEST-007 and TEST-020 run with this repository's first push, and that CI does not run the secret scan.

## What Changes

Doc edits only, after the owner has reviewed this planning:

- **`02-REQUIREMENTS.md`**: CON-006 (the staging flow) and NFR-001's measure (the breaking-change check's events and rule; TEST-020 in the SDK repository).
- **`09-VALIDATION-PLAN.md`**: the opening sentence on CI gates and the run log (this change's run; which CI-typed tests run here); the TEST-006 row (implemented); the TEST-007 and TEST-020 rows (moved to the SDK repository); the "CI/CD" paragraph.
- **`06-ARCHITECTURE.md`**: the secret-scan bullet (CI runs it).
- **`08-IMPLEMENTATION-ROADMAP.md`**: the phase 4 row (TEST-007 and TEST-020 in the SDK repository; the first push brings the first run of TEST-005 and TEST-006 here), and a dated note.
- **`docs/architecture/README.md`**: the status sentence on the CI checks.
- **`CLAUDE.md`, `openspec/config.yaml`**: no change; `add-staging-branch-flow` task 4.2 updated both.

## Design IDs

CON-006 (changed), NFR-001, TEST-005, TEST-006 (implemented), TEST-007 and TEST-020 (moved), roadmap phase 4.

## Roadmap

Phase 4: the gate ("All CI checks in `09-VALIDATION-PLAN.md` green; tag v0.1.0") does not move; TEST-007 and TEST-020 count toward it in the SDK repository where they now run.

## Out of scope

Dated notes keep their wording. The SDK repository's own documentation. The frozen snapshot and `machine-readable/`.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`docs/architecture/02-REQUIREMENTS.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`, `README.md`.
