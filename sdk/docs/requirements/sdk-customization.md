# sdk-customization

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
Each SDK SHALL expose every operation of the pinned spec that the exclusion list in `codegen/config/sdk-common.yaml` does not name.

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
Each SDK SHALL expose the constants `SERVER_TAG`, `SPEC_SHA256`, `SDK_VERSION` and `GENERATOR_VERSION`, equal to the values in `spec/spec.lock`, `VERSION` and `tools/versions.env` at generation time. `SERVER_TAG` is the server version: `vX.Y.Z` when the spec is that server release's, else `vX.Y.Z+<short commit>` of the last commit that changed the spec.

#### Scenario: Constants after a pin
- **GIVEN** server tag `v0.1.0` is pinned and `VERSION` is `0.1.0`
- **WHEN** the SDKs are generated
- **THEN** each SDK's `SERVER_TAG` is `v0.1.0` and `SDK_VERSION` is `0.1.0`

#### Scenario: Constants after a workspace intake of an unreleased spec
- **GIVEN** the latest server release is `v0.1.3` and the spec was last changed by commit `0a3515d…`, after that release
- **WHEN** `make spec-intake` runs and the SDKs are generated
- **THEN** each SDK's `SERVER_TAG` is `v0.1.3+0a3515d`

### Requirement: Readable Go error text
When a Go SDK call fails with a status the operation declares and the body is a problem document, `err.Error()` SHALL read `<status> <title> (<detail>)`, leaving out a member the body lacks, and SHALL hold no Go format error (`%!`) and no pointer address. The stock 7.25.0 template prints `ErrorModel`'s `*string` fields with `%s`; the fix is the template override `codegen/templates/go/client.mustache` (SPEC-002 section 4.8).

#### Scenario: Title and detail
- **GIVEN** a call to `getCve` answered `422` with a problem whose `title` is `Invalid CVE ID` and whose `detail` is `cveId must look like CVE-2024-1234`
- **WHEN** the caller reads `err.Error()`
- **THEN** it is `422 Unprocessable Entity Invalid CVE ID (cveId must look like CVE-2024-1234)`

#### Scenario: Members missing
- **GIVEN** a call to `getCve` answered `422` with a problem that has neither `title` nor `detail`
- **WHEN** the caller reads `err.Error()`
- **THEN** it is `422 Unprocessable Entity`

### Requirement: Template overrides are registered and pinned
`make check` SHALL fail when a template under a config's `templateDir` that the config does not list under `files` (so it replaces a stock template) has no row in the template override register of SPEC-002 section 4.8, or when a register row names an openapi-generator version other than the one `tools/versions.env` pins.

#### Scenario: Unregistered override
- **GIVEN** `codegen/templates/go/client.mustache` exists, `codegen/config/sdk-go.yaml` does not list it under `files`, and the register has no row for it
- **WHEN** `make check` is run
- **THEN** it fails and names `codegen/templates/go/client.mustache`

#### Scenario: Generator upgrade
- **GIVEN** `tools/versions.env` pins openapi-generator `7.26.0` and a register row says its template was copied from openapi-generator `7.25.0`
- **WHEN** `make check` is run
- **THEN** it fails and names the template and both versions
