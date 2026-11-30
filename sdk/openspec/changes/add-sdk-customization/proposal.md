# Proposal

## Why

Generator defaults leave the SDKs with the server's liveness and readiness probes, which clients never call, no identifying user agent, and no record of which contract they were built from. This change applies the project's customization through config and one supporting file template, in the order ADR-0007 sets. Milestone M4.

## What Changes

- Remove the operations `health` and `ready` from the SDKs. They share the tag `meta` with `listSources`, which stays, so the filter works on operation IDs: `sdktool render-config` turns the exclusion list in `config/sdk-common.yaml` into the normalizer's `operationId` filter, keeping every other operation of the pinned spec.
- Send a project user agent where the generator supports it.
- Add a spec version file to every SDK through a user defined template.

Out of scope: template overrides (none planned; any later one needs a row in the register in SPEC-002 section 4.8), enum name mappings (`vulnfeed` declares no enum that needs one), the docs targets, and any change to the server spec.

## Capabilities

### New Capabilities
- `sdk-customization`: project specific shaping of the generated SDKs beyond generator defaults.

### Modified Capabilities

None.

## Impact

Changes: `config/common.yaml`, `config/sdk-common.yaml`, `config/sdk-<target>.yaml`, `sdktool render-config`. New: `templates/<target>/`. Regenerates every SDK. Design references: SPEC-002 sections 4.4 to 4.6; ADR-0007, ADR-0015.
