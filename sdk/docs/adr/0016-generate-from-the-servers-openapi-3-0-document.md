# ADR-0016: Generate from the server's published OpenAPI 3.0.3 document

- Status: Proposed
- Date: 2026-11-30
- Supersedes: ADR-0003
- Amends: ADR-0002, ADR-0005

## Context

ADR-0002 generates the SDKs and docs from an OpenAPI 3.0 document converted down from the server's 3.1 contract, because openapi-generator's 3.1 support is beta. ADR-0003 chose openapi-down-convert 0.14.2 for that conversion, with an own converter as fallback, and SPEC-001 listed the conversion rules and a loss report.

`vulnfeed` (ADR-0015) writes both documents itself: `vulnfeed spec` generates `api/openapi.yaml` (3.1.0) and `api/openapi-3.0.yaml` (3.0.3) from the same registered operations, both are committed, and the server's CI fails when either is stale. The owner had already chosen this direction for the old server on 2026-11-24 (decision D7).

## Decision

- Generation runs on `api/openapi-3.0.yaml` of the pinned tag. ADR-0002's decision to generate from 3.0 stands; the server does the conversion.
- This repo runs no converter: openapi-down-convert, the conversion rules C1 to C9, `sdktool convert` and the loss report are dropped.
- `make spec` checks the pinned 3.0 file instead: hash against `spec/spec.lock`, OpenAPI 3.0 validation, the residual check for 3.1 constructs, and a parity check that the 3.0 and 3.1 files declare the same paths, methods, operations, tags, parameters and component schema names. It then writes `spec/derived/openapi-3.0.yaml` as the server's file with the derived-file header.
- The change that builds this is renamed from `add-spec-conversion` to `add-spec-intake`, and its capability from `spec-conversion` to `spec-intake`.

## Consequences

- One fewer tool to pin and maintain, and no unmaintained converter in the pipeline.
- What the 3.1 contract says that 3.0 cannot is no longer reported as a separate file. It is visible by comparing the two pinned files; the parity check covers the parts generation depends on.
- ADR-0005's list of generated files no longer includes `spec/derived/LOSS_REPORT.md` and `.adoc`.
- Contract tests still run against the 3.1 contract (ADR-0008).
- Requirements: capability `spec-intake` (change `add-spec-intake`).
