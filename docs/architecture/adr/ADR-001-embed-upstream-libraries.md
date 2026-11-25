# ADR-001: Embed upstream as libraries in one binary

- Status: Accepted
- Date: 2026-11-24
- Requirement IDs: CON-003, FR-010, FR-012, NFR-004, CON-001, CON-007
- Supersedes: none

## Context

There are four upstream projects [explicit, from code]:
- go-cve-dictionary, go-cpe-dictionary and goval-dictionary are Apache-2.0 and pre-1.0, and each exposes a public `db.DB` interface.
- windows-vuln-feed (MIT) publishes only two gzipped JSON files.

Part of goval's fetch logic lives in unexported cobra commands (`commands/fetch-*.go`); for example, Oracle's filter by release. The upstream packages also read global viper keys. Spike S4 listed every key library code reads at the pinned tags: `batch-size`, `log-json`, `http-proxy`, `threads`, `wait`, `full`, `without-jvncert`, `no-details`. `debug-sql`, named here originally, is not a viper key but `OpenDB`'s `debugSQL` argument.

## Decision drivers

- Keep upstream's API out of our contract (NFR-001).
- Run with one command locally (NFR-004).
- Use the same upstream version to write and to read.

## Options considered

1. A modular monolith embedding the upstream fetchers and `db` packages (the simplest feasible baseline).
2. Upstream CLIs build the databases; our API only reads them.
3. Proxy the three upstream echo servers.
4. One microservice per source.

## Decision and rationale

Option 1. One binary with `serve`, `ingest` and `spec`. It was chosen explicitly in review. It is the only option that passes CON-003 and keeps writer and reader on one pinned version. See `05-ARCHITECTURE-EVALUATION.md`.

## Consequences

- Positive: one deployable; versions can't drift; upstream fixes in `fetcher/` and `db/` arrive with version bumps.
- Negative: goval's command glue has to be ported per distro, and the CVE module ports the body of each go-cve `commands/fetch<feed>.go` (`add-cve-module` D3); the global viper keys and each upstream's `config.Revision` are set only in `ingest`; `serve` must skip `MigrateDB()`.
- The upstream fetchers run the `git` binary to unpack GHCR feeds (CON-007), so ingest needs `git` at run time. The compose deployment therefore has a separate ingest image with `git`, while `serve` stays distroless (`06-ARCHITECTURE.md`, "Local deployment"; `add-cve-module` D15).
- `serve` builds drivers through each upstream's unexported `db.newDB` (go:linkname), then calls `OpenDB()` only (spike S4, decision D1). Upstream's only exported constructor, `NewDB`, always runs `MigrateDB`. The linkname is permanent: the project does not propose upstream changes.
- The CVE module linknames three more go-cve helpers for its CPE lists, each pinned by a test:

  | Helper | Upstream function | Test |
  |---|---|---|
  | `filterByCpe` | `filterCveDetailByCpeURI` | `TestFilterByCpeLinkname` |
  | `matchRow` | `match` | `TestMatchRowLinkname` |
  | `samePVP` | `isSamePartVendorProduct` | `TestSamePVPLinkname` |

  `filterByCpe` came with `add-cursor-pagination` (O3, D4); `matchRow` and `samePVP` with `speed-up-cpe-matching` (D3). `candidates`, the method `(*RDBDriver).getCveIDsByPartVendorProduct`, was linknamed by `add-cursor-pagination` and removed by `speed-up-cpe-matching` once nothing used it.
- `serve` also reads upstream tables directly in two places, as the read-only role, with names from upstream's model types:
  - **ID masking:** the CVE module reads each enabled feed's CVE-ID column, the eight columns go-cve's `GetCveIDs` reads, to list CVE IDs with disabled feeds masked (`add-cursor-pagination` O2, D3).
  - **CPE lists:** it reads the CPE rows of the six CPE-bearing tables, joined to their parents, to build CPE lists (`speed-up-cpe-matching` O1, D2).
- New risks: the copied glue drifts from upstream fixes in `commands/`; an upstream bump renames `newDB` or a linknamed helper, or changes its signature (caught at build time and by TEST-021 and the helpers' tests); a bump renames a table the narrow reads use. That is caught by `TestFeedIDReadsMatchUpstream`, which compares them with `GetCveIDs`, and, for the CPE tables, by `TestCpeTableQueries` and `TestCpeRowsMatchPerCVEPath`, which compares the row-built lists with upstream's per-CVE filter; upstream runs `git` on artifacts fetched by tag, so a tampered artifact could make git run a command. The ingest image's git hardening covers fsmonitor and hooks; a filter driver named by the artifact is an accepted residual risk, carried into phase 4's `review-security-pass` (`06-ARCHITECTURE.md`, "Security").

## Validation and reversal trigger

- Golden tests for each ported glue path against sample feed files (TEST-009).
- Spike S4 (TEST-004, 2026-11-24): reads through linknamed drivers succeed under the read-only role with zero writes. TEST-021 keeps the `newDB` linkname honest on every bump; `TestCandidatesLinkname`, `TestFilterByCpeLinkname` and `TestFeedIDReadsMatchUpstream` do the same for the CPE helpers and the narrow reads.
- On each bump PR, diff upstream `commands/fetch-*.go`.
- Revisit if the copied glue grows larger than the rest of the service, or if upstream makes the glue unusable as a library.
