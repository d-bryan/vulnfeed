# Spec Delta

## Purpose

Defines how every generated SDK is tested against a mock server built from the original OpenAPI 3.1 contract.

## ADDED Requirements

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

### Requirement: Responses parse into documented types
A contract test SHALL fail when the SDK cannot parse a mock response into the type the spec documents for it.

#### Scenario: Unparseable response
- **GIVEN** an SDK model that rejects a field the spec's example contains
- **WHEN** the contract test for that operation runs
- **THEN** the test fails and names the operation

### Requirement: Requests conform to the contract
A contract test SHALL fail when the mock server reports that the SDK's request breaks the spec.

#### Scenario: Wrongly encoded parameter
- **GIVEN** an SDK that sends the boolean query parameter `include_rejected` of `listCVEs` in a form the spec does not allow
- **WHEN** the contract test calls `listCVEs`
- **THEN** the mock server rejects the request and the test fails

### Requirement: Errors surface as typed problems
When the mock server returns a documented `404` response, each SDK SHALL surface it as a typed `Problem` with its `type` field readable.

#### Scenario: Documented not found example
- **GIVEN** the test asks the mock server for the documented `404` example of `getCVE`
- **WHEN** the SDK calls its method for `getCVE`
- **THEN** the SDK raises or returns a `Problem` whose `type` is readable by the caller
