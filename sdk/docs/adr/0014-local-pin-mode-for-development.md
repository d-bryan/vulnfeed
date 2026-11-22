# ADR-0014: Local pin mode for development

- Status: Proposed
- Date: 2026-11-22
- Amends: ADR-0001 (a pin may also come from a tag in a local server checkout, for local development only)

## Context

ADR-0001 pins the SDK repo to three assets of one GitHub release of `d-bryan/vulnerability-feed`: `openapi.yaml`, `fixtures.dump` and the `ghcr.io` image. `make pin` fetches them with `gh release download` (SPEC-001 section 4.1).

During development both repositories live on one machine, and the server has no GitHub remote and no releases yet (`DECISIONS_NEEDED.md` D1). Its tags and its contract exist in the local checkout, and its `make image` builds `localhost/vulnfeed:dev`. Waiting for a remote blocks M0 and M1 for no technical reason. A release pin still matters for CI, for anyone else who clones the repo, and for releases, because a published asset and a registry digest cannot change while a local tag can be moved and a local image has no registry digest.

## Options

**A. Wait for the server remote and its first release.** Keeps one source, but blocks the pipeline until the server is published.

**B. Commit a copy of the server spec by hand.** Breaks the rule that `spec/upstream/` and `spec/spec.lock` change only through `make pin`, and records no source.

**C. A local pin mode in `make pin`, limited to development.** `make pin TAG=<tag> SERVER_REPO=<path>` reads `api/openapi.yaml` as committed at the tag and records where it came from. Guards keep a local pin out of CI and releases.

## Decision

Option C.

- `make pin TAG=<tag> SERVER_REPO=<path>` reads `api/openapi.yaml` at `<tag>` from the git repository at `<path>`, ignoring uncommitted edits, and runs the same subset rules, reports and spec pipeline as a release pin.
- `spec/spec.lock` records `source: local` and the full commit SHA of the tag. Release pins record `source: release`. The local path is not recorded, because it differs per machine.
- If the container engine holds `SERVER_IMAGE` (default `localhost/vulnfeed:dev`), the lock records its name and local image ID. Otherwise the lock has no image.
- A local lock has no fixture dump, and `make fixtures` refuses it, until `DECISIONS_NEEDED.md` D3 decides who builds the dump.
- With `CI=true`, `make check` fails on a local lock. `make release-prep` refuses a local lock.
- Release pins, as ADR-0001 defines them, remain the only pins CI and releases accept.

## Consequences

- M0 and M1 can run from a local server tag, for example `make pin TAG=v0.3.0 SERVER_REPO=../vulnerability-feed`.
- A commit with a local lock can sit on a development branch or on `master` while no CI runs, but CI fails on it once a remote exists, and no SDK release is prepared from it.
- The integration tests (M3b) still need a fixture dump, so they cannot run from a local pin until D3 is decided.
- The local image is built from the server's working tree, not necessarily from the pinned tag. The lock records the image ID it found, not a guarantee that the image matches the tag.
- Requirements: capability `spec-pinning` (change `add-spec-pinning`) and capability `changelog` (change `add-release-tooling`).
