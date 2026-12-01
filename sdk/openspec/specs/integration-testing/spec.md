# integration-testing Specification

## Purpose

Defines how the local integration snapshot is built from the pinned `vulnfeed` images, the local stack that serves it, and how the integration suite runs every SDK against it on a developer machine.

## Requirements

### Requirement: Snapshot has a full and a partial database
`make fixtures` SHALL build `test/fixtures/fixtures-partial.dump` after ingesting `cve`, `cpe` and `msrc` with the ingest image recorded in `spec/spec.lock` and `test/fixtures/vulnfeed-config.yaml`, and then `test/fixtures/fixtures.dump` after also ingesting `oval`.

#### Scenario: First build
- **GIVEN** no dump exists under `test/fixtures/`
- **WHEN** `make fixtures` is run
- **THEN** both dumps exist
- **AND** the git-ignored `test/fixtures/snapshot.json` holds the SHA-256 of both dumps and the full snapshot's source list

#### Scenario: Edited role file stops the build
- **GIVEN** `spec/upstream/roles/roles.sql` no longer matches its hash in `spec/spec.lock`
- **WHEN** `make fixtures` is run
- **THEN** it exits non-zero before starting any ingest and prints both hashes

#### Scenario: Local pin without an ingest image
- **GIVEN** `spec/spec.lock` records source `local` and has no ingest image entry
- **WHEN** `make fixtures` is run
- **THEN** it exits non-zero before starting any container and names the missing ingest image

#### Scenario: No registry login for a private image
- **GIVEN** `spec/spec.lock` records source `release`, the ingest image is not in the local image store, and the container engine has no login for `ghcr.io`
- **WHEN** `make fixtures` is run
- **THEN** it exits non-zero before starting any ingest, names `ghcr.io`, and prints `podman login ghcr.io` as the fix

### Requirement: Failed ingest keeps no snapshot
If any source, feed or release that `test/fixtures/vulnfeed-config.yaml` enables is not `ok` after the ingest runs, `make fixtures` SHALL exit non-zero, print those items with their status, and keep no dump.

#### Scenario: Upstream download failed
- **GIVEN** the OVAL release's download fails, so `listSources` reports it `unavailable`
- **WHEN** `make fixtures` finishes its ingest runs
- **THEN** it exits non-zero, prints the OVAL release with status `unavailable`, and no dump exists under `test/fixtures/`

### Requirement: Snapshot is built once
When either dump already exists, `make fixtures` SHALL leave both dumps unchanged and exit non-zero unless `REBUILD=1` is given.

#### Scenario: Existing snapshot
- **GIVEN** both dumps exist
- **WHEN** `make fixtures` is run without `REBUILD=1`
- **THEN** it exits non-zero, prints that a snapshot exists and how to rebuild it, and changes no file

#### Scenario: Deliberate rebuild
- **GIVEN** both dumps exist
- **WHEN** `make fixtures REBUILD=1` is run
- **THEN** both dumps and `test/fixtures/snapshot.json` are written again
- **AND** `test/fixtures/expected.yaml` is unchanged

### Requirement: Fixture databases
The integration stack SHALL restore `test/fixtures/fixtures.dump` into the database `vulnfeed` and `test/fixtures/fixtures-partial.dump` into the database `vulnfeed_partial`.

#### Scenario: Partial database
- **WHEN** the integration stack starts
- **THEN** the API instance on `vulnfeed_partial` reports its OVAL release as `never-loaded` and every CVE, CPE and MSRC item that `test/fixtures/vulnfeed-config.yaml` enables as `ok`

### Requirement: Ingest and serve share one settings file
The snapshot build's ingest runs and both API instances of the integration stack SHALL read the same settings file, `test/fixtures/vulnfeed-config.yaml`.

#### Scenario: Disabled OVAL family
- **GIVEN** `test/fixtures/vulnfeed-config.yaml` sets the OVAL family `ubuntu` to `[]`
- **WHEN** the integration stack starts
- **THEN** neither API instance lists an `ubuntu` release in `listSources`

### Requirement: Pinned server image
The integration stack SHALL run the serve image recorded in `spec/spec.lock` for both API instances.

#### Scenario: New pin
- **GIVEN** `make pin` recorded a new serve image digest
- **WHEN** the integration stack starts
- **THEN** both API instances run the image with that digest

### Requirement: Snapshot mismatch stops the suite
If the SHA-256 of the local dumps differs from the `snapshot:` hashes in `test/fixtures/expected.yaml`, or no dump exists, `make test-integration` SHALL exit non-zero before starting the stack.

#### Scenario: Snapshot rebuilt since expected values were written
- **GIVEN** `test/fixtures/fixtures.dump` was rebuilt, so its SHA-256 differs from the one under `snapshot:` in `expected.yaml`
- **WHEN** `make test-integration` is run
- **THEN** it exits non-zero before any test, prints both hashes, and prints that `expected.yaml` must be refreshed, values and `snapshot:` together, from the local snapshot

#### Scenario: No snapshot yet
- **GIVEN** no dump exists under `test/fixtures/`
- **WHEN** `make test-integration` is run
- **THEN** it exits non-zero before any test and prints that `make fixtures` builds the snapshot

#### Scenario: Matching snapshot
- **GIVEN** the SHA-256 of both local dumps match the `snapshot:` hashes in `expected.yaml`
- **WHEN** `make test-integration` is run
- **THEN** the snapshot check passes and the stack starts

### Requirement: Local ports only
The integration stack SHALL publish its ports on `127.0.0.1` only: the full API on `8080` and the partial API on `8081`, or on the ports `VULNFEED_FULL_PORT` and `VULNFEED_PARTIAL_PORT` name when they are set.

#### Scenario: Port bindings
- **WHEN** the integration stack is running
- **THEN** no service listens on an address other than `127.0.0.1`

#### Scenario: Moved ports
- **GIVEN** `VULNFEED_FULL_PORT=18080` and `VULNFEED_PARTIAL_PORT=18081`
- **WHEN** `make test-integration` starts the stack
- **THEN** the APIs are published on `127.0.0.1:18080` and `127.0.0.1:18081`, and the tests receive `VULNFEED_URL` and `VULNFEED_PARTIAL_URL` for those ports

### Requirement: Wait for readiness
`make test-integration` SHALL start tests only after `/readyz` returns `200` on both API instances.

#### Scenario: Healthy stack
- **WHEN** both instances report ready
- **THEN** the tests start

#### Scenario: One instance still starting
- **GIVEN** the full API is ready and the partial API is not
- **WHEN** `make test-integration` checks readiness
- **THEN** no test has started yet

### Requirement: Readiness timeout
If both API instances are not ready within 120 seconds, `make test-integration` SHALL print every service log, stop the stack and exit non-zero.

#### Scenario: Broken database connection
- **GIVEN** the partial API cannot reach its database
- **WHEN** 120 seconds pass without both instances ready
- **THEN** every service log is printed, the stack is stopped and the command exits non-zero

### Requirement: Every SDK runs every scenario
`make test-integration` SHALL run every scenario of capability `sdk-scenarios` against each of the five SDKs and run the five examples.

#### Scenario: Single target
- **WHEN** `make test-integration LANG=python` is run
- **THEN** every scenario runs against the Python SDK and the Python example runs

### Requirement: Shared expected values
Integration tests SHALL take fixture identifiers and expected values only from `test/fixtures/expected.yaml`.

#### Scenario: Hardcoded CVE identifier
- **GIVEN** a test contains the literal CVE identifier that `expected.yaml` names as the known CVE
- **WHEN** `make scenarios-check` is run
- **THEN** it fails and prints the test file and line

### Requirement: Stack is always stopped
`make test-integration` SHALL stop the integration stack when the tests end, whether they pass or fail.

#### Scenario: Failing test
- **GIVEN** one integration test fails
- **WHEN** the run ends
- **THEN** no container from the stack is running

### Requirement: Integration suite stays out of CI
`make check` SHALL NOT run `make fixtures` or `make test-integration`.

#### Scenario: Check without a snapshot
- **GIVEN** a checkout with no dump under `test/fixtures/`
- **WHEN** `make check` is run
- **THEN** it builds no snapshot, starts no integration stack, and its result does not depend on the missing dumps
