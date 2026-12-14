# Proposal

## Why

Contract tests use a mock, so they cannot show real server behaviour: paging through real data, a source that was never loaded, or what the server actually answers for a malformed ID. This change runs every SDK against the pinned `d-bryan/vulnfeed` serve image, loaded with a snapshot this repo builds itself with the pinned ingest image, through one shared list of client scenarios (ADR-0008, ADR-0017). `vulnfeed` publishes no fixture data and loads data only from live upstream feeds, and a snapshot build is too heavy and too variable for CI, so the suite runs on a developer machine only. Milestone M3b.

## What Changes

- Add `make fixtures`: build the local snapshot (two PostgreSQL dumps and the git-ignored `test/fixtures/snapshot.json`) from `test/fixtures/vulnfeed-config.yaml` with the pinned images and the pinned role files; keep no dump when an enabled item failed to load; refuse to replace an existing snapshot without `REBUILD=1`.
- Add `make test-integration`: check that the local dumps' SHA-256 match the `snapshot:` hashes in `test/fixtures/expected.yaml`, start a local stack with the pinned serve image and the same settings file over a full and a partial database, and run the suite.
- Add the client scenarios every SDK must pass, with exact expected values in `test/fixtures/expected.yaml`.
- Add one `kb-superseded` example per SDK, run as part of the suite.

Out of scope: a CI integration job (ADR-0017), tests against a live `vulnfeed` deployment, and any change to the server.

## Capabilities

### New Capabilities
- `integration-testing`: the local snapshot, the fixture stack, and how the suite runs against it.
- `sdk-scenarios`: client behaviour every SDK must show against the fixture server.
- `sdk-examples`: the side by side `kb-superseded` example programs.

### Modified Capabilities

None.

## Impact

New: `test/compose.yaml`, `test/postgres/init/`, `test/fixtures/vulnfeed-config.yaml`, `test/fixtures/expected.yaml`, `sdktool fixtures`, `sdktool snapshot-check`, `make fixtures`, integration tests in `tests/<target>/`, `examples/<target>/kb-superseded/`, `tests/README.md`. The dumps under `test/fixtures/` are git-ignored. Building the snapshot needs network access to the upstream feeds, a machine that can run `vulnfeed`'s ingest (M0 measured about 13.5 minutes and a 4.4 GB peak for the trimmed set), and, for a release pin, a `podman login ghcr.io`, because the server's images are private. Design references: SPEC-003 sections 4.2 and 4.4 to 4.8; ADR-0008, ADR-0014, ADR-0017.
