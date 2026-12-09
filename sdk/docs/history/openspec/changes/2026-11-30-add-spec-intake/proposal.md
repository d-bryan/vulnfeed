# Proposal

## Why

openapi-generator supports OpenAPI 3.1 only in beta, and known 3.1 defects break generated SDKs, so the SDKs and docs are generated from OpenAPI 3.0 (ADR-0002). `d-bryan/vulnfeed` publishes its own 3.0.3 document next to its 3.1 contract, generated from the same operations and golden-tested in its CI, so this repo takes that file instead of converting (ADR-0016). It still has to prove the file is intact, valid 3.0, free of 3.1 leftovers, and in step with the 3.1 contract before anything is generated from it. Milestone M1, third of three changes.

## What Changes

- Add `make spec`: check both pinned spec files against `spec/spec.lock`, validate the 3.0 file as OpenAPI 3.0, refuse leftover 3.1 constructs, check that the 3.0 and 3.1 files declare the same operations and schemas, and write `spec/derived/openapi-3.0.yaml` with a header naming its source.
- Add the spec drift check to `make check`.

Out of scope: converting anything (ADR-0016 drops the converter and the loss report), the subset rules on the 3.1 file (`add-spec-pinning`), and generation (`add-sdk-generation`).

## Capabilities

### New Capabilities
- `spec-intake`: taking the server's OpenAPI 3.0 document as the generation input, and the checks it must pass.

### Modified Capabilities

None.

## Impact

New: `make spec`, `spec/derived/openapi-3.0.yaml`, `sdktool check30`, `sdktool parity`. Design references: SPEC-001 sections 4.3 to 4.7; ADR-0002, ADR-0016.
