# Proposal

## Why

`simplify-ci-release` was archived on 2026-11-27 (commit `65e3fac`). CI no longer starts a database: it runs `lint`, then `test` (unit tests), and `spec` (TEST-005), `breaking-change` (TEST-006, now on every event, with `HEAD^1` as the base for pushes to `master` and tags) and `secret-scan`. A pushed `v*` tag on `master` (job `tag-on-master`, added at apply after an automated security review) then publishes multi-arch images to GHCR and goreleaser's GitHub release. `integration`, `e2e` and `openspec` left CI for `make test-integration`, `make e2e` and `make check`, which gained `api-breaking`. The build stage cross-compiles for the target platform. Owner decisions O1 to O5.

`docs/architecture/` still lists the old eight jobs, says TEST-006 skips on pushes to `master`, says the CI `e2e` job runs `deploy/e2e.sh`, and says goreleaser never publishes.

## What Changes

- **`09-VALIDATION-PLAN.md`**: the "CI/CD" paragraph; TEST-006's events; TEST-018's "CI job `e2e`"; a run-log sentence.
- **`06-ARCHITECTURE.md`**: the goreleaser layout row (publishes from Actions on a tag); the images paragraph (cross-compiling build stage, GHCR publishing); the licence item's "the CI `e2e` job sets up Go".
- **`02-REQUIREMENTS.md`**: NFR-001's measure (TEST-006 events), CON-006 (tags publish).
- **`08-IMPLEMENTATION-ROADMAP.md`**: the phase 4 row and a dated note.
- **No change**: `07`'s import-boundary test (a unit test, still in CI's `test` job); dated notes.

## Design IDs

NFR-001, CON-006, TEST-005, TEST-006, TEST-017, TEST-018, roadmap phase 4.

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

`docs/architecture/02-REQUIREMENTS.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`.
