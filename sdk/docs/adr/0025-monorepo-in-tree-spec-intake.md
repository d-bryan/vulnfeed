# ADR-0025: In-tree spec intake in the monorepo

- Status: Accepted, amended by ADR-0028
- Date: 2026-12-13
- Supersedes: ADR-0001 (the SDK is no longer a separate repo pinned to a server release), ADR-0015 (the server is taken from the same commit, not as published)
- Amends: ADR-0014 (in CI the workspace is the required source; release and local pins are refused, and the local pin mode is removed)

## Context

The SDK now lives in `sdk/` of the monorepo `d-bryan/vulnfeed`, beside the server in `server/` (monorepo decisions D5 and D6). The server's two spec files are at `server/api/openapi.yaml` and `server/api/openapi-3.0.yaml` in the same checkout.

Three ADRs assume two repositories:

- ADR-0001 made the SDK a separate repo that consumes a tagged server release.
- ADR-0015 pins one GitHub release of `d-bryan/vulnfeed`, "taken as published": its spec files read at the tag through `gh`, and its image digests.
- ADR-0014 adds a local pin for development, from a tag in a sibling server checkout (`SERVER_REPO=<path>`), and refuses it in CI and in `make release-prep`.

With the server in the same tree, a release pin makes the SDK lag the server by one release, and a contract change that breaks a generator is found only after the server is released. A sibling checkout no longer exists.

## Options

**A. Keep release pins.** The SDK stays reproducible from published artifacts, but every server spec change must be released before the SDK can be generated from it, and CI cannot check a spec change and its SDKs in one pull request.

**B. In-tree intake from `../server/api/`.** The SDK is generated from the spec in the same commit. A spec change, its regenerated SDKs and their tests land in one pull request, and CI can fail that pull request when the SDKs break.

**C. Both, with CI accepting either.** Two ways to produce the lock in CI, so a commit's SDKs may come from a spec that is not the one in the tree.

## Decision

Option B.

- `make spec-intake` (`sdktool pin --workspace ../server/api`) reads both spec files from the working tree, or as committed at `HEAD` with `FROM_HEAD=1`, and runs every check a release pin runs: the Spectral subset rules (`spec/rules/`), oasdiff (`build/breaking.txt` and the API changes block of `CHANGELOG.md`), and `spec/spec.lock` with the SHA-256 of both files. `make spec` runs after it, unchanged.
- The lock records `source: workspace`; `commit`, the last commit that changed either spec file; `version`, the highest server release tag merged into `HEAD` (`server/vX.Y.Z`, or the server's legacy `vX.Y.Z` tags until the first monorepo release); `tag`, the value every SDK reports as `SERVER_TAG`: the version when the spec at its tag is the spec at `commit`, else `<version>+<short commit>`; and `dirty: true`, with `-dirty` on the tag, for uncommitted spec edits. The commit is not `HEAD`, because a committed lock cannot name the commit that contains it (DEV-32). SPEC-001 section 4.1 has the details.
- **CI accepts only the workspace.** `make lock-source` with `CI=true` fails on a lock whose source is `release` or `local`, and on a dirty workspace lock. `make release-prep` refuses the same locks.
- **The local pin mode of ADR-0014 is removed** (monorepo requirement MR-SDK-022, default applied): `SERVER_REPO`, `sdktool pin --server-repo` and the local image IDs it recorded. The server is in the same checkout, so there is no other checkout to point at.
- **Release pins stay only for rebuilding an old SDK.** `make pin TAG=vX.Y.Z` still reads a published `d-bryan/vulnfeed` release (`api/` at the top of the server's pre-monorepo layout), so an SDK generated from an old server release can be reproduced. It is the explicit flag (`TAG=`) for that one purpose; CI and releases refuse its lock.
- The lock still records the index digests of the server version's published images, for the local integration stack (ADR-0017); `FROM_SOURCE=1` builds the images from `../server/Dockerfile` instead (MR-SDK-025).

## Consequences

- A pull request that changes the server's spec also carries the regenerated SDKs; the root contract workflow (Phase 4) runs the intake and fails on drift.
- `SERVER_TAG` names a server version plus a commit, such as `v0.1.3+0a3515d`, not only a release tag. Web and docs display it as a string.
- An intake of an unchanged spec rewrites nothing, so CI can run it and check for drift. After a server release whose spec is the workspace's, the next intake changes `tag` to the release.
- The intake needs the server's tags: a shallow CI checkout must fetch them (`fetch-depth: 0`).
- ADR-0001 and ADR-0015 describe how the SDK worked before the monorepo; their bodies stay as written. What remains of ADR-0014 after this amendment is its rule that CI and releases accept only one kind of lock.
- Requirements: capability `spec-pinning` (workspace intake, CI source check) and capability `changelog` (release preparation).
