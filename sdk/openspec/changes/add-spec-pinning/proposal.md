# Proposal

## Why

The SDKs and docs must be built from one exact server release, and that release's spec must stay within what the converter and generators handle. Pinning makes every later output traceable to a server tag and rejects specs that would break generation before anything changes. Milestone M1, second of three changes.

## What Changes

- Add `make pin TAG=<server tag>`: download the release's `openapi.yaml`, check it against the subset rules, record the release in `spec/spec.lock`, report breaking changes and API changelog entries, then run the spec pipeline.
- Add `make fixtures`: download and verify the release's fixture database dump.
- Add the subset rules for the server spec (`spec/rules/`), with one fixture spec per rule.

Out of scope: the conversion itself (`add-spec-conversion`), version bump enforcement (`add-release-tooling`), and any change to the server repo, whose prerequisites are listed in `DEPENDENCIES.md`.

## Capabilities

### New Capabilities
- `spec-pinning`: pinning a server release and its fixture data, and what the pin records.
- `spec-subset-rules`: the rules a server spec must meet before it is accepted.

### Modified Capabilities

None.

## Impact

New: `spec/spec.lock`, `spec/upstream/openapi.yaml`, `spec/rules/`, `make pin`, `make fixtures`, `sdktool lock`. Needs the server release assets listed in `DEPENDENCIES.md`. Design references: SPEC-001 sections 4.1 and 4.2; ADR-0001.
