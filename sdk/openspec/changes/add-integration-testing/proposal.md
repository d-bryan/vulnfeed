# Proposal

## Why

Contract tests use a mock, so they cannot show real server behaviour: pagination, cache headers, `304` revalidation, or a feed that is not loaded. This change runs every SDK against the pinned server image loaded with the release's fixture data, through one shared list of client scenarios (ADR-0008). Milestone M3b.

## What Changes

- Add `make test-integration`: a local stack with the pinned server image, PostgreSQL restored from `fixtures.dump` into a full and a partial database, and Redis.
- Add the client scenarios every SDK must pass, with expected values in `test/fixtures/expected.yaml`.
- Add one `kb-superseded` example per SDK, run as part of the suite.
- Add the CI `integration` job.

Out of scope: tests against live upstream vulnerability data (the server repo's weekly smoke test), and any change to the server's fixture content, which is a prerequisite in `DEPENDENCIES.md`.

## Capabilities

### New Capabilities
- `integration-testing`: the fixture stack and how the suite runs against it.
- `sdk-scenarios`: client behaviour every SDK must show against the fixture server.
- `sdk-examples`: the side by side `kb-superseded` example programs.

### Modified Capabilities

None.

## Impact

New: `test/compose.yaml`, `test/postgres/init/`, `test/fixtures/expected.yaml`, integration tests in `tests/<target>/`, `examples/<target>/kb-superseded/`, `tests/README.md`. Needs the server image and `fixtures.dump` per release (`DEPENDENCIES.md`). Design references: SPEC-003 sections 4.2 and 4.4 to 4.7; ADR-0008.
