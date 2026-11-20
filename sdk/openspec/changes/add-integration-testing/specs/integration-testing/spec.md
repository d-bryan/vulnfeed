# Spec Delta

## Purpose

Defines the local fixture stack and how the integration suite runs every SDK against the pinned server release loaded with known data.

## ADDED Requirements

### Requirement: Fixture databases
The integration stack SHALL restore `test/fixtures/fixtures.dump` into two databases, `vulnfeed` with every feed loaded and `vulnfeed_partial` with the `oval` feed not loaded.

#### Scenario: Partial database
- **WHEN** the integration stack starts
- **THEN** the API instance on `vulnfeed_partial` reports the `oval` feed as not loaded and the other three feeds as loaded

### Requirement: Pinned server image
The integration stack SHALL run the server container image whose digest is recorded in `spec/spec.lock`.

#### Scenario: New pin
- **GIVEN** `make pin` recorded a new image digest
- **WHEN** the integration stack starts
- **THEN** both API instances run the image with that digest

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

### Requirement: Cache outage does not break clients
While Redis is unavailable, every scenario of capability `sdk-scenarios` except the cache hit scenario SHALL pass.

#### Scenario: Redis stopped
- **GIVEN** the Redis container is stopped after the stack is ready
- **WHEN** the integration suite runs
- **THEN** only the scenario titled `Second identical request is a cache hit` fails, reporting `X-Cache: bypass`
