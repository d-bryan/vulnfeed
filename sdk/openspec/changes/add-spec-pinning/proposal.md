# Proposal

## Why

The SDKs and docs must be built from one exact `d-bryan/vulnfeed` release, and that release's spec must stay within what the generators handle. Pinning makes every later output traceable to a server tag and rejects specs that would break generation before anything changes. Milestone M1, second of three changes.

During local development a server contract may exist only as a tag in a checkout on the same machine. A local pin mode lets the pipeline run from such a tag, without letting a local pin reach CI or a release.

## What Changes

- Add `make pin TAG=<server tag>`: check that the GitHub release exists, read `api/openapi.yaml` and `api/openapi-3.0.yaml` from the tagged commit, check the 3.1 file against the subset rules and its `info.version` against the tag, copy the server's two database role files to `spec/upstream/roles/`, record the tag, commit, file hashes and both image digests in `spec/spec.lock`, report breaking changes and API changelog entries, then run the spec pipeline. ADR-0015 (Proposed) supersedes ADR-0001 for the new server.
- Add the local pin mode, `make pin TAG=<server tag> SERVER_REPO=<path>`: read the same files at that tag from a local server checkout, record source `local` and the commit SHA, and record the locally built serve and ingest images when they exist. `make check` refuses a local lock when `CI` is `true`. ADR-0014 (Proposed) amends ADR-0015.
- Add the subset rules for the server spec (`spec/rules/`), with one fixture spec per rule, worded so that `vulnfeed` v0.1.0 passes.

Out of scope: the checks on the 3.0 file and the derived file (`add-spec-intake`), the integration snapshot (`add-integration-testing`, ADR-0017), version bump enforcement (`add-release-tooling`), and any change to the server repo; recommended server work is listed in `DEPENDENCIES.md`.

## Capabilities

### New Capabilities
- `spec-pinning`: pinning a `d-bryan/vulnfeed` release, or a local server tag for development, and what the pin records.
- `spec-subset-rules`: the rules a server spec must meet before it is accepted.

### Modified Capabilities

None.

## Impact

New: `spec/spec.lock`, `spec/upstream/openapi.yaml`, `spec/upstream/openapi-3.0.yaml`, `spec/rules/`, `make pin`, `sdktool lock`, `docs/adr/0014-local-pin-mode-for-development.md`, `docs/adr/0015-server-is-vulnfeed-taken-as-published.md`. Release pins need a `vulnfeed` GitHub release and its published images, which are private (owner decision 2026-11-30), so `make pin` needs a `podman login ghcr.io` with a token that can read the packages; local pins need only a server checkout with tags. CI never runs `make pin`. Design references: SPEC-001 sections 4.1 and 4.2; ADR-0014; ADR-0015.
