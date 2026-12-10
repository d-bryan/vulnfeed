# ADR-001: Embed upstream as libraries in one binary

- Status: Accepted
- Date: 2026-11-24
- Requirement IDs: CON-003, FR-010, FR-012, NFR-004, CON-001, CON-007
- Supersedes: none

## Context

There are four upstream projects [explicit, from code]:
- go-cve-dictionary, go-cpe-dictionary and goval-dictionary are Apache-2.0 and pre-1.0, and each exposes a public `db.DB` interface.
- windows-vuln-feed (MIT) publishes only two gzipped JSON files.

Part of goval's fetch logic lives in unexported cobra commands (`commands/fetch-*.go`); for example, Oracle's filter by release. The upstream packages also read global viper keys. TEST-004 listed every key library code reads at the pinned tags: `batch-size`, `log-json`, `http-proxy`, `threads`, `wait`, `full`, `without-jvncert`, `no-details`. `debug-sql`, named here originally, is not a viper key but `OpenDB`'s `debugSQL` argument.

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
- Negative: goval's command glue has to be ported per distro, and the CVE and CPE modules port the body of each upstream `commands/fetch<feed>.go` (`add-cve-module` D3, `add-cpe-module` D3); the global viper keys and each upstream's `config.Revision` are set only in `ingest`; `serve` must skip `MigrateDB()`.
- *Note, 2026-11-26 (owner, after TEST-003, and `add-oval-module` O8):* the `oval` module also ports two pieces of goval beyond command glue, each because upstream as pinned cannot read a vendor's current feed: the non-modular half of `fetcher/fedora` (goval's fetcher requires Fedora's retired Modular repository) and the `models/ubuntu` converter (goval's recognises none of the phrases Canonical's OVAL generator v2 writes, so it loads no Ubuntu packages). `TestFedoraPortMatchesUpstream` and `TestUbuntuPortMatchesUpstream` flag any upstream change to them on a bump. The decision is unchanged.
- The upstream fetchers run the `git` binary to unpack GHCR feeds (CON-007), so ingest needs `git` at run time. The compose deployment therefore has a separate ingest image with `git`, while `serve` stays distroless (`06-ARCHITECTURE.md`, "Local deployment"; `add-cve-module` D15).
- `serve` builds drivers through each upstream's unexported `db.newDB` (go:linkname), then calls `OpenDB()` only (owner, 2026-11-24, after TEST-004). Upstream's only exported constructor, `NewDB`, always runs `MigrateDB`. The linkname is permanent: the project does not propose upstream changes. The `cve`, `cpe` and `oval` modules each linkname their upstream's `newDB`, and each has its TEST-021 (`TestNewDBName`; `cpe` since `add-cpe-module` D4, `oval` since `add-oval-module` D7).
- The CVE module linknames three more go-cve helpers for its CPE lists, each pinned by a test:

  | Helper | Upstream function | Test |
  |---|---|---|
  | `filterByCpe` | `filterCveDetailByCpeURI` | `TestFilterByCpeLinkname` |
  | `matchRow` | `match` | `TestMatchRowLinkname` |
  | `samePVP` | `isSamePartVendorProduct` | `TestSamePVPLinkname` |

  `filterByCpe` came with `add-cursor-pagination` (O3, D4); `matchRow` and `samePVP` with `speed-up-cpe-matching` (D3). `candidates`, the method `(*RDBDriver).getCveIDsByPartVendorProduct`, was linknamed by `add-cursor-pagination` and removed by `speed-up-cpe-matching` once nothing used it.
- Our code also reads upstream tables directly, with names from upstream's model types:
  - **ID masking** (`serve`, read-only role): the CVE module reads each enabled feed's CVE-ID column, the eight columns go-cve's `GetCveIDs` reads, to list CVE IDs with disabled feeds masked (`add-cursor-pagination` O2, D3).
  - **CPE lists** (`serve`, read-only role): the CVE module reads the CPE rows of the six CPE-bearing tables, joined to their parents, to build CPE lists (`speed-up-cpe-matching` O1, D2).
  - **CPE operations** (`serve`, read-only role): the CPE module reads go-cpe's `categorized_cpes` for the pairs, the CPEs of one pair, the titles and the CPEs of chosen titles. Each read is filtered by the enabled feeds' `fetch_type` and matched with `=`, because upstream's reads neither filter by feed nor match literally (`add-cpe-module` O1, D5). *Amended 2026-11-27 (`fix-api-data-edge-cases` O4, D4):* the module also reads `MAX(id)` of `categorized_cpes`, named from the same model (`table.go`; `TestCpeTableName`), as the list cache's stamp; no new linkname.
  - **Debian advisories** (`serve`, read-only role): the OVAL module reads `debians.dsa` and `cves.cve_id` for a Debian release itself, because goval's `GetAdvisories` writes `dsa != ""`, which PostgreSQL reads as an identifier, so it fails there (`db/rdb.go:318` at v0.15.3; `add-oval-module` O4, D9).
  - **OVAL package pages** (`serve`, read-only role): the OVAL module reads the IDs of the definitions affecting a package, then one page of them with goval's models and preloads, because goval's `GetByPackName` returns every match unpaged (up to 215.6 MB measured; `add-oval-module` O9, D16). *Amended 2026-11-27 (`fix-oval-read-consistency` D1):* both reads run in one read-only REPEATABLE READ transaction, so a reload never shows half a root.
  - **OVAL CVE lookup** (`serve`, read-only role), *added 2026-11-27 (`fix-oval-read-consistency` O1 a, D2)*: the OVAL module reads the IDs of a release's definitions whose advisory names the CVE, then those definitions with goval's models and preloads, in one read-only REPEATABLE READ transaction (`pages.go`, `cveDefinitions`, names from `table.go`). It replaces goval's `GetByCveID`, whose `Find` and preloads ran as separate statements, so a reload committing between them could return definitions without packages or CVEs (review CR-012).
  - **Commit check** (`ingest`, migrating role): after each CPE insert, the CPE module reads `id` and `fetch_type` of `categorized_cpes`, because go-cpe ignores its transaction's `Commit` result (`db/rdb.go:304` at v0.10.0; `add-cpe-module` D3, O5).
- *Note, 2026-11-27 (owner, `fix-oval-read-consistency` O2 A, D6):* our code also writes goval's tables in one place outside goval's API. **OVAL orphan cleanup** (`ingest`, migrating role): after each load's `InsertOval` loop and before its final `UpsertFetchMeta`, the OVAL module deletes the `components` rows whose `resolutions` row is gone (`load.go`, `deleteOrphanComponents`, names from `table.go`). `InsertOval` deletes a root's old advisories with `Select(clause.Associations)`, and gorm v1.25.7's `DeleteBeforeAssociations` skips the nested has-many delete of `Resolution.Components`, so every reload of a release with components left them behind (review CR-014; 4 of 4 per reload of the Red Hat fixture). A failure fails the item. It is guarded by `TestReloadOrphans`, `TestReloadKeepsReachableComponents` and `TestOvalTableNames`, which now names `resolutions` and `components`. This amends the bounded-coupling list; the decision is unchanged.
- *Note, 2026-11-27 (owner, `harden-ingest-fetch` O1 b; D1, D5, D8):* `ingest` also sets two process-wide settings the upstream fetchers inherit, at the same start as the viper keys, and `serve` and `spec` set neither: `http.DefaultTransport`, replaced by a bounded clone that carries `ingest.http_proxy`, with upstream's `http-proxy` key set empty so every fetch path takes its no-proxy branch; and the ingest image's git environment, for the `git restore` the GHCR fetchers run. This relies on each upstream fetch path using `http.DefaultTransport` when `http-proxy` is empty. `TestHTTPPathsMatchUpstream`, in each module that owns an upstream, hashes those functions and lists every upstream site that builds an HTTP client or reads `http-proxy`, so a bump that changes or adds one fails. The decision is unchanged.
- The MSRC module embeds no driver. It imports only windows-vuln-feed's `pkg/vulnerability/model` and `pkg/supercedence/model` to decode the two published files. So it has no linkname and no upstream globals: `ApplyUpstreamSettings` is a no-op. It owns its tables and migrations, which only `ingest` applies, as the migrating role; `serve` reads them as the read-only role (`add-msrc-module` D1, D5).
- New risks: the copied glue drifts from upstream fixes in `commands/`; an upstream bump renames `newDB` or a linknamed helper, or changes its signature (caught at build time and by TEST-021 and the helpers' tests; since 2026-11-27 a rename fails the build, while a changed signature still links and fails `TestLinknameSignatures`, `strengthen-test-suite` D1); a bump renames a table the narrow reads use. That is caught by `TestFeedIDReadsMatchUpstream`, which compares them with `GetCveIDs`, and, for the CPE tables, by `TestCpeTableQueries` and `TestCpeRowsMatchPerCVEPath`, which compares the row-built lists with upstream's per-CVE filter; for go-cpe's `categorized_cpes`, by `TestCpeTableName`, `TestReadsMatchUpstream` (our reads against upstream's), `TestLoadDetectsUncommittedInsert` and `TestFieldCoverage`; for goval's tables, by `TestOvalTableNames`, `TestDebianAdvisoriesMatchUpstream` (our Debian read against upstream's rule on SQLite), `TestPackagePagesMatchUpstream` (every page walk against `GetByPackName`), `TestCveLookupMatchesUpstream` (every fixture CVE lookup against `GetByCveID`), `TestReloadOrphans` and `TestReloadKeepsReachableComponents` (the orphan cleanup), `TestReleaseRulesMatchUpstream` and `TestOvalFieldCoverage`; upstream runs `git` on artifacts fetched by tag, so a tampered artifact could make git run a command. The ingest image's git hardening covers fsmonitor and hooks; a filter driver named by the artifact is an accepted residual risk (`06-ARCHITECTURE.md`, "Security"), with no review assigned since `review-security-pass` was withdrawn on 2026-11-27.

## Validation and reversal trigger

- Golden tests for each ported glue path against sample feed files (TEST-009).
- TEST-004 (2026-11-24): reads through linknamed drivers succeed under the read-only role with zero writes. TEST-021 keeps each module's `newDB` linkname honest on every bump; `TestFilterByCpeLinkname`, `TestMatchRowLinkname`, `TestSamePVPLinkname`, `TestFeedIDReadsMatchUpstream` and `TestReadsMatchUpstream` do the same for the CVE module's CPE helpers and the narrow reads of both modules, and `TestDebianAdvisoriesMatchUpstream` and `TestPackagePagesMatchUpstream` for the OVAL module's reads. Since 2026-11-27 (`fix-oval-read-consistency`), `TestCveLookupMatchesUpstream` does the same for the OVAL CVE lookup, and `TestReloadOrphans` and `TestReloadKeepsReachableComponents` for the orphan cleanup. Since 2026-11-27 (`strengthen-test-suite` D1), `TestLinknameSignatures` in `cve`, `cpe` and `oval` holds every linkname's parameter and result types to upstream's source at the pinned version, through the shared test helper `internal/linkcheck`.
- On each bump PR, diff upstream `commands/fetch-*.go`, `fetcher/fedora` and `models/ubuntu`. `TestFedoraPortMatchesUpstream` and `TestUbuntuPortMatchesUpstream` hash the copied functions and fail when a bump changes them; `TestOvalFieldCoverage` fails when a goval model gains or loses a field.
- Revisit if the copied glue grows larger than the rest of the service, or if upstream makes the glue unusable as a library.
