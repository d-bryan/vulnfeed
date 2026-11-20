# Proposal

## Why

openapi-generator supports OpenAPI 3.1 only in beta, and known 3.1 defects break generated SDKs. The server keeps 3.1 as its contract, so this repo converts the pinned spec to 3.0.3 and generates from that, while making every piece of lost information visible (ADR-0002). Milestone M1, third of three changes.

## What Changes

- Add `make spec`: verify the pinned spec, convert it to OpenAPI 3.0.3, validate the result, refuse leftover 3.1 constructs, and write `spec/derived/openapi-3.0.yaml`.
- Write a loss report in Markdown and AsciiDoc listing everything the conversion dropped.
- Add the spec drift check to `make check`.

Out of scope: choosing between the pinned converter and an own converter. ADR-0003 starts with openapi-down-convert; switching is a separate change with a superseding ADR if M0 shows it is needed.

## Capabilities

### New Capabilities
- `spec-conversion`: producing the OpenAPI 3.0 document and its loss report from the pinned 3.1 spec.

### Modified Capabilities

None.

## Impact

New: `make spec`, `spec/derived/`, `sdktool check30`, `sdktool loss-report`. Design references: SPEC-001 sections 4.3 to 4.7; ADR-0002, ADR-0003.
