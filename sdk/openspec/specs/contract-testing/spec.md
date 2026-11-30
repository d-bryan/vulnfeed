# contract-testing Specification

## Purpose

Defines how every generated SDK is tested against a mock server built from the original OpenAPI 3.1 contract, and how each SDK proves it accepts response fields added after it was generated.

## Requirements

### Requirement: Mock of the original contract
`make test-contract` SHALL run the contract tests against a mock server that serves `spec/upstream/openapi.yaml` on `127.0.0.1:4010`.

#### Scenario: Mock serves the 3.1 file
- **GIVEN** `spec/upstream/openapi.yaml` and `spec/derived/openapi-3.0.yaml` both exist
- **WHEN** `make test-contract` starts the mock server
- **THEN** the mock server loads `spec/upstream/openapi.yaml`

### Requirement: Mock server is always stopped
`make test-contract` SHALL stop the mock server when the tests end, whether they pass or fail.

#### Scenario: Passing run
- **WHEN** `make test-contract` finishes with all tests passing
- **THEN** no mock server process remains

#### Scenario: Failing run
- **GIVEN** one contract test fails
- **WHEN** `make test-contract` finishes
- **THEN** it exits non-zero and no mock server process remains

### Requirement: Every operation is exercised
`make test-contract` SHALL fail when an operation in the spec has no contract test, calling it with valid inputs, in every SDK.

#### Scenario: New operation without a test
- **GIVEN** the spec gains an operation `getAdvisory` with no contract test in the Python SDK
- **WHEN** `make test-contract` is run
- **THEN** it fails and names `getAdvisory` and `python`

#### Scenario: Paged operation is called once
- **GIVEN** the mock server answers `listCveIds` with a page whose `nextCursor` is a placeholder value
- **WHEN** the contract test for `listCveIds` runs
- **THEN** it makes exactly one call and does not follow `nextCursor`

### Requirement: Responses parse into documented types
A contract test SHALL fail when the SDK cannot parse a mock response into the type the spec documents for it.

#### Scenario: Unparseable response
- **GIVEN** an SDK model that rejects a field the mock response contains
- **WHEN** the contract test for that operation runs
- **THEN** the test fails and names the operation

### Requirement: Requests conform to the contract
A contract test SHALL fail when the mock server reports that the SDK's request breaks the spec.

#### Scenario: Required parameter not sent
- **GIVEN** an SDK that sends `searchCpes` without its required query parameter `title`
- **WHEN** the contract test calls `searchCpes` with a title
- **THEN** the mock server rejects the request and the test fails

### Requirement: Errors surface as typed problems
When the mock server returns a documented `404` response, each SDK SHALL give the caller the HTTP status `404` and a typed `ErrorModel`, directly or through its typed error access (capability `sdk-generation`).

#### Scenario: Documented not found response
- **GIVEN** the test asks the mock server for the documented `404` response of `getCve`
- **WHEN** the SDK calls its method for `getCve`
- **THEN** the caller obtains, directly or through the SDK's typed error access, an `ErrorModel` whose `title` is readable
- **AND** the caller obtains the HTTP status `404`, whatever the mock body's `status` field holds

### Requirement: Added response fields are tolerated
Each SDK SHALL decode a response that carries fields the pinned spec does not declare, without error, keeping every declared field's value.

#### Scenario: Added page-level field is ignored
- **GIVEN** a `listCveIds` response whose page has one field next to `items` and `nextCursor` that the spec does not declare
- **WHEN** the SDK calls its method for `listCveIds`
- **THEN** the call succeeds and returns the page's `items` and `nextCursor`

#### Scenario: Added item-level field is ignored
- **GIVEN** a `getCve` response with one undeclared field inside an `nvd` record
- **WHEN** the SDK calls its method for `getCve`
- **THEN** the call succeeds and returns the `cveId` and the `nvd` record
