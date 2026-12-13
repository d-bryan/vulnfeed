# ADR-0014: Local pin mode for development

- Status: Accepted, amended by ADR-0022 and ADR-0025
- Date: 2026-11-22
- Revised: 2026-11-30 (retargeted to `d-bryan/vulnfeed`, ADR-0015)
- Amends: ADR-0015 (a pin may also come from a tag in a local server checkout, for local development only)

## Context

ADR-0015 pins the SDK repo to one GitHub release of `d-bryan/vulnfeed`: its two spec files and two role files read at the tagged commit, and the digests of its `ghcr.io` serve and ingest images (SPEC-001 section 4.1).

During development both repositories live on one machine. The server's next contract may exist only as a local tag, and its `make image` builds `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local`. Waiting for a release to try that contract blocks work for no technical reason. A release pin still matters for CI, for anyone else who clones the repo, and for releases, because a published release and a registry digest cannot change while a local tag can be moved and a local image has no registry digest.

## Options

**A. Pin only published releases.** Keeps one source, but every server change must be released before this repo can try it.

**B. Commit a copy of the server spec by hand.** Breaks the rule that `spec/upstream/` and `spec/spec.lock` change only through `make pin`, and records no source.

**C. A local pin mode in `make pin`, limited to development.** `make pin TAG=<tag> SERVER_REPO=<path>` reads the files as committed at the tag and records where they came from. Guards keep a local pin out of CI and releases.

## Decision

Option C.

- `make pin TAG=<tag> SERVER_REPO=<path>` reads `api/openapi.yaml`, `api/openapi-3.0.yaml`, `deploy/initdb/10-roles.sh` and `deploy/sql/roles.sql` at `<tag>` from the git repository at `<path>`, ignoring uncommitted edits, and runs the same subset rules, version check and spec pipeline as a release pin.
- `spec/spec.lock` records `source: local` and the full commit SHA of the tag. Release pins record `source: release`. The local path is not recorded, because it differs per machine.
- If the container engine holds `SERVER_IMAGE` (default `localhost/vulnfeed:local`) or `SERVER_INGEST_IMAGE` (default `localhost/vulnfeed-ingest:local`), the lock records each one's name and local image ID. An image that is missing has no entry.
- A local pin builds its integration snapshot (ADR-0017) with the local ingest image, so `make fixtures` and `make test-integration` work from a local pin when that image is present.
- With `CI=true`, `make check` fails on a local lock. `make release-prep` refuses a local lock.
- Release pins, as ADR-0015 defines them, remain the only pins CI and releases accept.

## Consequences

- A server contract can be tried here before it is released, for example `make pin TAG=v0.2.0 SERVER_REPO=../vulnfeed`.
- A commit with a local lock can sit on a development branch, but CI fails on it, and no SDK release is prepared from it.
- The local images are built from the server's working tree, not necessarily from the pinned tag. The lock records the image IDs it found, not a guarantee that the images match the tag.
- Requirements: capability `spec-pinning` (change `add-spec-pinning`) and capability `changelog` (change `add-release-tooling`).
