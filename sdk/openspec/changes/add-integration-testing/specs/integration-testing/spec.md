# Spec Delta

## Purpose

Defines how the local integration snapshot is built from the pinned `vulnfeed` images, the local stack that serves it, and how the integration suite runs every SDK against it on a developer machine.

## ADDED Requirements

### Requirement: Snapshot has a full and a partial database
`make fixtures` SHALL build `test/fixtures/fixtures-partial.dump` after ingesting `cve`, `cpe` and `msrc` with the ingest image recorded in `spec/spec.lock` and `test/fixtures/ingest-config.yaml`, and then `test/fixtures/fixtures.dump` after also ingesting `oval`.

#### Scenario: First build
- **GIVEN** no dump exists under `test/fixtures/`
- **WHEN** `make fixtures` is run
- **THEN** both dumps exist and `test/fixtures/sources.json` holds the full snapshot's source list

#### Scenario: Roles script changed since the pin
- **GIVEN** the server's roles script at the pinned commit does not match its hash in `spec/spec.lock`
- **WHEN** `make fixtures` is run
- **THEN** it exits non-zero before starting any ingest and prints both hashes

### Requirement: Snapshot is built once
When either dump already exists, `make fixtures` SHALL leave both dumps unchanged and exit non-zero unless `REBUILD=1` is given.

#### Scenario: Existing snapshot
- **GIVEN** both dumps exist
- **WHEN** `make fixtures` is run without `REBUILD=1`
- **THEN** it exits non-zero, prints that a snapshot exists and how to rebuild it, and changes no file

#### Scenario: Deliberate rebuild
- **GIVEN** both dumps exist
- **WHEN** `make fixtures REBUILD=1` is run
- **THEN** both dumps and `test/fixtures/sources.json` are written again

### Requirement: Fixture databases
The integration stack SHALL restore `test/fixtures/fixtures.dump` into the database `vulnfeed` and `test/fixtures/fixtures-partial.dump` into the database `vulnfeed_partial`.

#### Scenario: Partial database
- **WHEN** the integration stack starts
- **THEN** the API instance on `vulnfeed_partial` reports its OVAL release as `never-loaded` and its CVE, CPE and MSRC sources as `ok`

### Requirement: Pinned server image
The integration stack SHALL run the serve image recorded in `spec/spec.lock` for both API instances.

#### Scenario: New pin
- **GIVEN** `make pin` recorded a new serve image digest
- **WHEN** the integration stack starts
- **THEN** both API instances run the image with that digest

### Requirement: Snapshot mismatch stops the suite
If the upstream versions in the local snapshot's source list differ from `test/fixtures/sources.json`, `make test-integration` SHALL exit non-zero before any test runs, naming each differing source.

#### Scenario: Snapshot rebuilt on another day
- **GIVEN** the local snapshot's `cve` source reports an upstream version that differs from `test/fixtures/sources.json`
- **WHEN** `make test-integration` is run
- **THEN** it exits non-zero before any test, names `cve`, and prints that `expected.yaml` and `sources.json` must be refreshed together from the local snapshot

#### Scenario: Matching snapshot
- **GIVEN** the local snapshot's source list matches `test/fixtures/sources.json`
- **WHEN** `make test-integration` is run
- **THEN** the snapshot check passes and the stack starts

### Requirement: Local ports only
The integration stack SHALL publish its ports on `127.0.0.1` only: the full API on `8080` and the partial API on `8081`.

#### Scenario: Port bindings
- **WHEN** the integration stack is running
- **THEN** no service listens on an address other than `127.0.0.1`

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
