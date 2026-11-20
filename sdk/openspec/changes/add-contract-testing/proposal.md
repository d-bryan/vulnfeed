# Proposal

## Why

A generated SDK can compile and still encode parameters wrongly or fail to parse responses. Contract tests against a mock server built from the original 3.1 spec catch that cheaply for every operation in every language, and prove that conversion to 3.0 lost nothing the SDKs rely on (ADR-0008). Milestone M3.

## What Changes

- Add `make test-contract`: a mock server from `spec/upstream/openapi.yaml`, and contract tests for every operation of each SDK under `tests/<target>/`.
- Add `make scenarios-check`, which proves every client scenario is implemented by all five SDKs.
- Add the CI `contract` and `scenarios` jobs.

Out of scope: tests against the real server (`add-integration-testing`, which also writes the client scenarios themselves).

## Capabilities

### New Capabilities
- `contract-testing`: testing each SDK against a mock of the original 3.1 contract.
- `scenario-coverage`: proving every client scenario has a test in every SDK.

### Modified Capabilities

None.

## Impact

New: `tests/<target>/` contract tests, `test/prism/`, `make test-contract`, `sdktool scenarios-check`, `make scenarios-check`. Design references: SPEC-003 sections 4.2 and 4.3; ADR-0008.
