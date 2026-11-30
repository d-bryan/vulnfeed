# sdk-customization Specification

## Purpose

Defines how the generated SDKs are shaped beyond generator defaults: which operations they expose, how they identify themselves, and how they record their source contract.

## Requirements

### Requirement: SDKs omit the probe operations
The SDKs SHALL NOT expose the operations `health` and `ready`.

#### Scenario: Probes absent
- **WHEN** the SDKs are generated
- **THEN** no SDK contains an operation for `/healthz` or `/readyz`

#### Scenario: Source listing kept
- **GIVEN** `listSources` shares the tag `meta` with `health` and `ready`
- **WHEN** the SDKs are generated
- **THEN** every SDK contains an operation for `listSources`

### Requirement: A newly pinned operation is kept
Each SDK SHALL expose every operation of the pinned spec that the exclusion list in `config/sdk-common.yaml` does not name.

#### Scenario: Operation added by a new pin
- **GIVEN** a newly pinned spec adds the operation `listMsrcKbs`, which the exclusion list does not name
- **WHEN** the SDKs are generated
- **THEN** every SDK contains an operation for `listMsrcKbs`

#### Scenario: Exclusion names an unknown operation
- **GIVEN** the exclusion list names `getMetrics`, which the pinned spec does not declare
- **WHEN** `make generate` is run
- **THEN** it exits non-zero and names `getMetrics`

### Requirement: Unknown enum values are accepted
Each SDK whose generator offers an unknown enum default case SHALL decode a response carrying an enum value the pinned spec does not list, without error. An SDK whose generator has no such option is listed in `tests/README.md` with that reason.

#### Scenario: New source status
- **GIVEN** a `listSources` response with an item whose `status` is `paused`, a value the pinned spec does not list
- **WHEN** the Java SDK decodes it
- **THEN** the call succeeds and the item's status is the SDK's unknown value

#### Scenario: Generator without the option
- **GIVEN** the Python generator offers no unknown enum default case
- **WHEN** `tests/README.md` is read
- **THEN** it lists `python` as rejecting unknown enum values, with that reason

### Requirement: Project user agent
Each SDK whose generator supports a user agent option SHALL send `vulnfeed-sdk-<target>/<VERSION>` as its `User-Agent` header. An SDK whose generator has no such option is listed in `tests/README.md` with that reason.

#### Scenario: Go SDK request
- **GIVEN** `VERSION` is `0.1.0` and the Go generator supports a user agent option
- **WHEN** the Go SDK calls the mock server
- **THEN** the request carries `User-Agent: vulnfeed-sdk-go/0.1.0`

### Requirement: Spec version constants
Each SDK SHALL expose the constants `SERVER_TAG`, `SPEC_SHA256`, `SDK_VERSION` and `GENERATOR_VERSION`, equal to the values in `spec/spec.lock`, `VERSION` and `tools/versions.env` at generation time.

#### Scenario: Constants after a pin
- **GIVEN** server tag `v0.1.0` is pinned and `VERSION` is `0.1.0`
- **WHEN** the SDKs are generated
- **THEN** each SDK's `SERVER_TAG` is `v0.1.0` and `SDK_VERSION` is `0.1.0`
