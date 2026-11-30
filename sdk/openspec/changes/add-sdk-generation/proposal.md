# Proposal

## Why

The repo exists to produce client SDKs for `d-bryan/vulnfeed`. This change generates all five from the derived 3.0 spec with the pinned generator, shapes their packaging, and proves each one builds. The build gates are also `vulnfeed`'s TEST-007 ("the five SDKs compile from `openapi-3.0.yaml`"), which its validation plan hands to this repo (ADR-0015). Milestone M2.

## What Changes

- Add `make generate` for the five SDK targets (`typescript-fetch`, `typescript-angular`, `go`, `java`, `python`), with the layered config in `config/` and one ignore file per SDK.
- Add `make build`, running each target's build gate.
- Add the SDK drift check to `make check`, and the CI `generate` and `build` jobs.

Out of scope: the operation filter, enum names, user agent and spec version file (`add-sdk-customization`), docs targets (`add-api-docs`), and any test beyond build gates.

## Capabilities

### New Capabilities
- `sdk-generation`: generating the five SDKs and what each generated SDK contains.
- `sdk-build-gates`: proving each generated SDK compiles and packages.

### Modified Capabilities

None.

## Impact

New: `config/`, `sdks/<target>/`, `sdktool render-config`, `make generate`, `make build`. The Go SDK's module path is `github.com/d-bryan/vulnfeed-sdk/sdks/go`. Design references: SPEC-002 sections 4.1 to 4.5 and 4.7, SPEC-003 section 4.1; ADR-0004 to ADR-0007, ADR-0015.
