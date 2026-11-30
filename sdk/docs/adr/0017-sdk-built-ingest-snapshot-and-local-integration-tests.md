# ADR-0017: Integration data from an SDK-built ingest snapshot, integration tests run locally

- Status: Proposed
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

- `make fixtures` starts PostgreSQL 18 with the server's roles script (pinned by hash in `spec/spec.lock`), runs the pinned `vulnfeed-ingest` image with `test/fixtures/ingest-config.yaml` for `cve`, `cpe` and `msrc`, dumps `test/fixtures/fixtures-partial.dump`, then ingests `oval` and dumps `test/fixtures/fixtures.dump`. It writes `test/fixtures/sources.json`, the `listSources` answer of the full snapshot.
- The dumps are git-ignored and stay on the developer's machine. `make fixtures` refuses to replace existing dumps unless `REBUILD=1` is given.
- `test/fixtures/expected.yaml` holds exact values and is committed together with `sources.json`; both describe one snapshot. `make test-integration` stops before any test when the local snapshot's upstream versions differ from `sources.json`.
- CI runs no integration job and builds no snapshot. It runs the build gates, the contract tests and the scenario coverage check. `make check` does not include `make fixtures` or `make test-integration`.
- `make release-prep` prints a reminder to run `make test-integration`; it does not run it.

## Consequences

- No server work is needed for integration testing, and CI never needs a large runner or network access to upstream feeds.
- CI does not exercise the SDKs against a real server. That evidence comes from the owner's local runs.
- Two developers with snapshots built on different days get different data. Whoever rebuilds refreshes `expected.yaml` and `sources.json` in one commit; a mismatch is reported once, not as scattered scenario failures.
- Requirements: capabilities `integration-testing`, `sdk-scenarios` and `sdk-examples` (change `add-integration-testing`).
