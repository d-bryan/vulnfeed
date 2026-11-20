# Spec Delta

## Purpose

Defines how the generated SDKs are shaped beyond generator defaults: which operations they expose, how enums are named, how they identify themselves, and how they record their source contract.

## ADDED Requirements

### Requirement: Service endpoints excluded
The SDKs SHALL NOT expose the operations tagged `service`: `/healthz`, `/readyz` and `/metrics`.

#### Scenario: Health endpoint absent
- **WHEN** the SDKs are generated
- **THEN** no SDK contains an operation for `/healthz`, `/readyz` or `/metrics`

### Requirement: Readable CVSS version names
Each SDK SHALL name the CVSS version enum members `V4_0`, `V3_1`, `V3_0` and `V2_0`, adjusted only to the language's naming convention.

#### Scenario: Version 3.1 in Python
- **WHEN** the Python SDK is generated
- **THEN** its CVSS version enum has a member named `V3_1` whose value is `3.1`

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
