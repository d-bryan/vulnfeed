# Proposal

## Why

Generator defaults leave the SDKs with service endpoints clients never call, unreadable enum names, no identifying user agent, and no record of which contract they were built from. This change applies the project's customization through config, mappings and one supporting file template, in the order ADR-0007 sets. Milestone M4.

## What Changes

- Remove `service` tagged operations from the SDKs with the normalizer filter.
- Give CVSS version enum members readable names.
- Send a project user agent where the generator supports it.
- Add a spec version file to every SDK through a user defined template.

Out of scope: template overrides (none planned; any later one needs a row in the register in SPEC-002 section 4.8), the docs targets, and any change to the server spec.

## Capabilities

### New Capabilities
- `sdk-customization`: project specific shaping of the generated SDKs beyond generator defaults.

### Modified Capabilities

None.

## Impact

Changes: `config/common.yaml`, `config/sdk-common.yaml`, `config/sdk-<target>.yaml`. New: `templates/<target>/`. Regenerates every SDK. Design references: SPEC-002 sections 4.4 to 4.6; ADR-0007.
