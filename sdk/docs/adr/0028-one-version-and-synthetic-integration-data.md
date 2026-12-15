# ADR-0028: One version for the monorepo, and integration tests on generated data

- Status: Accepted. The integration part is in force with this ADR, including its amendment of ADR-0025 (the published-image default and `FROM_SOURCE`). The version and release part takes effect when its pull request (the version and release pull request of the CI and release revamp, MONO-08) lands.
- Date: 2026-12-15
- Supersedes: ADR-0017 (the SDK-built ingest snapshot and local-only integration tests), ADR-0022 (the snapshot as SQLite data directories). It supersedes ADR-0027 when the version and release pull request lands, and ADR-0027's status line stays as it is until then.
- Amends: ADR-0025 in two parts. In force now: the published images are no longer the default for the integration stack and `FROM_SOURCE=1` is removed, because the stack always builds the server image from this checkout. When the version and release pull request lands: what `spec/spec.lock` records.
- Related: monorepo ADR-M003, ADR-M008, `design/specs/2026-12-15-ci-and-release-revamp-design.md` sections 6 to 8

## Context

Two decisions of the SDK's history no longer fit the monorepo.

**Integration data.** ADR-0017 and ADR-0022 built a snapshot on the owner's machine: the pinned ingest image against live feeds (13 minutes or more, a 7.5 GB data set), or a copy of a server export. The snapshot was git-ignored, every rebuild differed, so `expected.yaml` held the snapshot's identity and the suite refused to run on any other. It could not run in CI. The Palo Alto records in it also fall under terms that `server/DATA-SOURCES.md` says forbid redistribution. The result: five integration suites that only one machine could run, and a pull request that broke an SDK against the real server was found, if at all, before a release.

The server now has `server/cmd/synthdata`. It runs each source module's real load code with hand-written invented records and writes a `storage.dir` in a second, so no feed is contacted, no production code changes, and the files always match the schema of the checkout. It writes a full directory and a partial one without OVAL.

**One version.** The SDK versions itself through release-please (ADR-0027) with `sdk/v*` tags, while the server, web client and charts have their own. The monorepo moves to one version for everything, held in a root `VERSION` file (design section 6), released from one `v*` tag (design section 8).

## Options

For the integration data:

1. **Keep the snapshot, and add a CI job that builds it.** A 13 minute ingest against live feeds on every run, with redistribution terms still unmet.
2. **Commit a small real snapshot.** It would go stale at every schema change and holds data that may not be redistributed.
3. **Generate invented data from this checkout on every run.** Always the current schema, no network, small, and it can be committed as a recipe instead of as bytes.

For the version: the SDK keeps its own line (status quo), or one version for the monorepo. The owner chose one version (design section 6).

## Decision

**Integration data: option 3.**

- `make -C sdk dataset` removes `sdk/build/dataset` and runs `go -C ../server run ./cmd/synthdata --config sdk/test/fixtures/vulnfeed-config.yaml --out sdk/build/dataset`, which writes `full/` and `partial/`.
- `make -C sdk server-image` builds only the `serve` target of `server/Dockerfile` as `SERVER_IMAGE` (default `localhost/vulnfeed:local`). The ingest image is not needed.
- `make -C sdk test-integration` depends on both, starts `sdk/test/compose.yaml` (two API instances of that image, each on its directory read-only, on `127.0.0.1` only) through `test/stack.sh`, runs the five suites and examples, and stops the stack on every exit path.
- `test/fixtures/expected.yaml` describes the invented records, with no `snapshot:` identity. It changes only when a record in `server/` changes, in the same commit.
- The integration suite is not in `make check`, which needs no container engine for it. CI runs it as a job of its own, named `integration-sdk` in the root `ci.yml`, that calls `make test-integration`.
- Amends ADR-0025 now: its last bullet (the lock records the index digests of the server version's published images for the integration stack, and `FROM_SOURCE=1` builds them from source) no longer holds. The stack uses the image built from this checkout and nothing else. The lock still records the digests until the version and release pull request lands.
- Removed: `make fixtures`, `sdktool fixtures`, `sdktool snapshot-check`, `sdktool lock image`, `FROM_SOURCE`, `SERVER_INGEST_IMAGE`, `make server-images` and the published-image path.
- Unchanged from ADR-0022: `make pin` reads only the two spec files.

**One version, when its pull request lands.**

- The root `VERSION` is the version. `make version VERSION=X.Y.Z` writes `sdk/VERSION` and what derives from it. The first version is 0.4.0. The SDK, server, web client and charts share it, and a `v*` tag releases them together, with `sdk/go/vX.Y.Z` pushed beside it for the Go module. `sdk/v*` tags and release-please for the SDK end.
- `spec/spec.lock` takes the server version from `VERSION`: the label is `v<VERSION>`, plus `+<short commit>` when the tag `v<VERSION>` exists and its spec differs. The lock stops recording the server's image digests, which nothing uses after this ADR. `make pin` for old releases is unchanged.
- `bump-check` stays and compares with the newest `v*` tag from 0.4.0 on, and with `sdk/v0.1.4` until that tag exists. `changelog` and `release-pr` go.

## Consequences

- Every pull request can run all five SDKs against a real server built from the same commit. A server change that breaks a client scenario fails the pull request that makes it.
- The records are invented, so nothing here is subject to a feed's terms, and a record never goes stale. The dataset covers what the scenarios need (one CVE in two feeds, one CPE matched by four CVEs, a Debian package with definitions, a KB with two successors) and no more. A scenario that needs a record the dataset lacks adds it in `server/`, and the expected value here.
- Each run builds the server image and the dataset. With a warm image cache on the owner's machine the whole `make test-integration` takes about 40 seconds, of which the dataset is under one second; a cold image build takes longer. It replaces a 13 minute ingest that only one machine could run.
- `sdktool` loses two internal packages, three subcommands and the image-pull helper they used. `spec/spec.lock` keeps its `images:` block until the version and release pull request lands.
- Requirements: capability `integration-testing` is rewritten (SPEC-003 sections 4.4, 4.4a and 4.5 follow). ADR-0017 and ADR-0022 read `Superseded by ADR-0028`; ADR-0027 reads `Superseded by ADR-0028` when the version and release pull request lands.
