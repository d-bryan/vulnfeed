# ADR-0017: Integration data from an SDK-built ingest snapshot, integration tests run locally

- Status: Accepted, amended by ADR-0022
- Date: 2026-11-30
- Amends: ADR-0008

## Context

ADR-0008 runs integration tests against the pinned server image loaded with known data. The plan was for the server to attach a `fixtures.dump` to each release. `vulnfeed` (ADR-0015) has no fixture dump and no offline mode: data reaches its database only through `vulnfeed ingest`, from live upstream sources. Its settings can disable CVE and CPE feeds, list OVAL releases per family, and pin MSRC data to a commit SHA, but CVE, CPE and OVAL data always come from rolling upstream artifacts. A full ingest is heavy: `vulnfeed` measured about 8.7 GiB peak memory and 8.7 GiB of `/tmp` for the NVD CPE feed alone (its NFR-003).

## Options

Where the data comes from:

1. **This repo builds its own snapshot** with the pinned ingest image and a trimmed config.
2. **The server attaches a fixture dump** to each release.
3. **Live ingest on every run**, with shape-only assertions.

Where the tests run, given that every rebuild differs:

- (i) **Property assertions, CI rebuilds the snapshot when needed.**
- (ii) **Build once by hand, store the dump outside git, CI downloads it.**
- (iii) **Integration tests run locally only**, with exact values against the developer's snapshot.

## Decision

Options 1 and (iii) (owner, 2026-11-30).

- `make fixtures` starts PostgreSQL 18 with the server's role files (copied to `spec/upstream/roles/` and hashed in `spec/spec.lock` by `make pin`), runs the pinned `vulnfeed-ingest` image with `test/fixtures/vulnfeed-config.yaml` for `cve`, `cpe` and `msrc`, dumps `test/fixtures/fixtures-partial.dump`, then ingests `oval`, checks that every enabled item is `ok`, and dumps `test/fixtures/fixtures.dump`. The stack's API instances read the same settings file, because serve derives the source list and disabled-feed answers from its own settings.
- The dumps, and `test/fixtures/snapshot.json` with their SHA-256, are git-ignored and stay on the developer's machine. `make fixtures` refuses to replace existing dumps unless `REBUILD=1` is given.
- `test/fixtures/expected.yaml` holds exact values and records under `snapshot:` the SHA-256 of the dumps it was written from. `make test-integration` stops before any test when the local dumps' hashes differ. The dump hashes are the snapshot's identity because every rebuild differs, while the `upstreamVersion` that `listSources` reports for CVE, CPE and OVAL is the linked library's version, which only a new pin changes. `make fixtures` never writes `expected.yaml`.
- CI runs no integration job and builds no snapshot. It runs the build gates, the contract tests and the scenario coverage check. `make check` does not include `make fixtures` or `make test-integration`.
- `make release-prep` prints a reminder to run `make test-integration`; it does not run it.

## Consequences

- No server work is needed for integration testing, and CI never needs a large runner or network access to upstream feeds.
- CI does not exercise the SDKs against a real server. That evidence comes from the owner's local runs.
- Every rebuild, and every developer's first build, gives a snapshot the committed `expected.yaml` does not describe. Whoever runs the suite on a new snapshot refreshes `expected.yaml`, values and `snapshot:` together, in one commit; a mismatch is reported once, not as scattered scenario failures.
- Requirements: capabilities `integration-testing`, `sdk-scenarios` and `sdk-examples` (change `add-integration-testing`).
