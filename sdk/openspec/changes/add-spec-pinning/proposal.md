# Proposal

## Why

The SDKs and docs must be built from one exact server release, and that release's spec must stay within what the converter and generators handle. Pinning makes every later output traceable to a server tag and rejects specs that would break generation before anything changes. Milestone M1, second of three changes.

During local development the server repository has no GitHub remote and no releases, but its tags exist in a checkout on the same machine. A local pin mode lets the pipeline run from such a tag, without letting a local pin reach CI or a release.

## What Changes

- Add `make pin TAG=<server tag>`: download the release's `openapi.yaml`, check it against the subset rules, record the release in `spec/spec.lock`, report breaking changes and API changelog entries, then run the spec pipeline.
- Add the local pin mode, `make pin TAG=<server tag> SERVER_REPO=<path>`: read `api/openapi.yaml` at that tag from a local server checkout, record source `local` and the commit SHA in `spec/spec.lock`, and record a locally built server image when one exists. `make check` refuses a local lock when `CI` is `true`. This departs from ADR-0001, which allows only GitHub release assets; ADR-0014 (Proposed) amends it.
- Add `make fixtures`: download and verify the release's fixture database dump. It refuses a local pin, which has no dump.
- Add the subset rules for the server spec (`spec/rules/`), with one fixture spec per rule.

Out of scope: the conversion itself (`add-spec-conversion`), version bump enforcement (`add-release-tooling`), a fixture dump for local pins (waits on `DECISIONS_NEEDED.md` D3), and any change to the server repo, whose prerequisites are listed in `DEPENDENCIES.md`.

## Capabilities

### New Capabilities
- `spec-pinning`: pinning a server release, or a local server tag for development, and its fixture data, and what the pin records.
- `spec-subset-rules`: the rules a server spec must meet before it is accepted.

### Modified Capabilities

None.

## Impact

New: `spec/spec.lock`, `spec/upstream/openapi.yaml`, `spec/rules/`, `make pin`, `make fixtures`, `sdktool lock`, `docs/adr/0014-local-pin-mode-for-development.md`. Needs the server release assets listed in `DEPENDENCIES.md` for release pins; local pins need only a server checkout with tags. Design references: SPEC-001 sections 4.1 and 4.2; ADR-0001; ADR-0014.
