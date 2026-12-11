# ADR-001: Embed upstream as libraries in one binary

- Status: Accepted. Amended by ADR-009 (2026-12-10): no module uses an upstream `db` package, linkname or table; the fetchers, converters and models stay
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

- Positive: one deployable; versions can't drift; upstream fixes in `fetcher/` and `models/` arrive with version bumps (since ADR-009, fixes in `db/` reach the ported code only through the hash tests below).
- Negative: goval's command glue has to be ported per distro, and the CVE and CPE modules port the body of each upstream `commands/fetch<feed>.go` (`add-cve-module` D3, `add-cpe-module` D3); the global viper keys, and goval's `config.Revision`, are set only in `ingest` (go-cve and go-cpe read theirs only in their `db` packages, which are no longer linked, so their `ApplyUpstreamSettings` is a no-op). *Amended 2026-12-10 (ADR-009):* `serve` opens no upstream driver, so there is no `MigrateDB()` to skip.
- *Note, 2026-11-26 (owner, after TEST-003, and `add-oval-module` O8):* the `oval` module also ports two pieces of goval beyond command glue, each because upstream as pinned cannot read a vendor's current feed: the non-modular half of `fetcher/fedora` (goval's fetcher requires Fedora's retired Modular repository) and the `models/ubuntu` converter (goval's recognises none of the phrases Canonical's OVAL generator v2 writes, so it loads no Ubuntu packages). `TestFedoraPortMatchesUpstream` and `TestUbuntuPortMatchesUpstream` flag any upstream change to them on a bump. The decision is unchanged.
- The upstream fetchers run the `git` binary to unpack GHCR feeds (CON-007), so ingest needs `git` at run time. The compose deployment therefore has a separate ingest image with `git`, while `serve` stays distroless (`06-ARCHITECTURE.md`, "Local deployment"; `add-cve-module` D15).
- *Amended 2026-12-10 (ADR-009):* no module uses an upstream `db` package, `NewDB`, `newDB`, `OpenDB`, `MigrateDB`, `Insert*`, `fetch_meta`, a linkname or an upstream table. Each source writes and reads its own SQLite generations under `storage.dir`; the upstream fetchers, converters and models stay. Until `owned-sqlite-storage` phase 4 (2026-12-05), `serve` built upstream drivers through the unexported `db.newDB` (go:linkname, TEST-021), the CVE module linknamed three go-cve helpers for its CPE lists, our code read upstream tables directly in six places (ID masking, CPE rows, `categorized_cpes`, Debian advisories, OVAL package pages, the OVAL CVE lookup) and checked go-cpe's commit, and the OVAL module deleted orphaned `components` rows after each load. The earlier text of this list is in git history.
- Upstream behaviour that came from those packages is ported, each copied file with its Apache-2.0 notice (`TestCopiedFilesCarryNotice` in `cve`, `cpe` and `oval`), and held to upstream in one of two ways:
  - hash tests over the upstream source each port restates, which fail on a bump that changes it: `TestPortMatchesUpstream` (`cve`: go-cve's CPE matching, `match`, `isSamePartVendorProduct` and `filterCveDetailByCpeURI` among them, the `GetAdvisories*` rules, `GetCveIDs`, and the `Insert*` bodies whose NVD and MITRE year loops and JVN merge loop the load ports), `TestReadRulesMatchUpstream` and `TestReleaseRulesMatchUpstream` (`oval`: goval's read and advisory rules, `formatFamilyAndOSVer` and `filterByRedHatMajor`), and `TestConvertMatchesUpstream` (`cpe`: the conversion and insert loop);
  - goldens recorded through upstream's own code before it became unlinkable: `match.golden` (`TestMatchGrid`) and `filter.golden` (`TestFilterGolden`) for go-cve, and the `reads.golden` of `oval` (`TestPackageReadsMatchRecorded`, `TestCveReadsMatchRecorded`) and `cpe` (`TestReadsMatchRecorded`). Re-recording one on a bump needs a throwaway worktree or module (`.claude/rules/upstream-{oval,cpe,cve}.md`).
- No test binary may link an upstream `db` package either: each brings glebarez's driver, which registers `sqlite` beside `modernc.org/sqlite` and panics. `go list -deps ./cmd/vulnfeed` lists no upstream `db` package, pgx or glebarez (ADR-009).
- *Note, 2026-11-27 (owner, `harden-ingest-fetch` O1 b; D1, D5, D8):* `ingest` also sets two process-wide settings the upstream fetchers inherit, at the same start as the viper keys, and `serve` and `spec` set neither: `http.DefaultTransport`, replaced by a bounded clone that carries `ingest.http_proxy`, with upstream's `http-proxy` key set empty so every fetch path takes its no-proxy branch; and the ingest image's git environment, for the `git restore` the GHCR fetchers run. This relies on each upstream fetch path using `http.DefaultTransport` when `http-proxy` is empty. `TestHTTPPathsMatchUpstream`, in each module that owns an upstream, hashes those functions and lists every upstream site that builds an HTTP client or reads `http-proxy`, so a bump that changes or adds one fails. The decision is unchanged.
- The MSRC module embeds no driver. It imports only windows-vuln-feed's `pkg/vulnerability/model` and `pkg/supercedence/model` to decode the two published files. So it has no linkname and no upstream globals: `ApplyUpstreamSettings` is a no-op. Its tables are its own, in its SQLite generation, written only by `ingest` (`add-msrc-module` D1, D5; *amended 2026-12-10*, ADR-009: until then its own tables and migrations in PostgreSQL).
- New risks: the copied glue and the ported `db` logic drift from upstream fixes (caught at a bump by the hash tests above, `TestFedoraPortMatchesUpstream` and `TestUbuntuPortMatchesUpstream`); upstream runs `git` on artifacts fetched by tag, so a tampered artifact could make git run a command. The ingest image's git hardening covers fsmonitor and hooks; a filter driver named by the artifact is an accepted residual risk (`06-ARCHITECTURE.md`, "Security"), with no review assigned since `review-security-pass` was withdrawn on 2026-11-27. (Until 2026-12-05 the risks also named a renamed `newDB` or linknamed helper and a renamed upstream table; ADR-009 removed both.)

## Validation and reversal trigger

- Golden tests for each ported glue path against sample feed files (TEST-009).
- TEST-004 (2026-11-24) showed reads through linknamed drivers succeed under a read-only role with zero writes, and TEST-021 then kept each module's `newDB` linkname honest on every bump, with `TestLinknameSignatures` holding the signatures to upstream's source (`strengthen-test-suite` D1). Both were retired with the last linkname (ADR-009, 2026-12-05). Since then the hash tests and recorded goldens above hold the ported reads and loads to upstream, and the parity goldens hold every response to the PostgreSQL build's (`09-VALIDATION-PLAN.md`).
- On each bump PR, diff upstream `commands/fetch-*.go`, `fetcher/fedora` and `models/ubuntu`. `TestFedoraPortMatchesUpstream` and `TestUbuntuPortMatchesUpstream` hash the copied functions and fail when a bump changes them; `TestOvalFieldCoverage` fails when a goval model gains or loses a field.
- Revisit if the copied glue grows larger than the rest of the service, or if upstream makes the glue unusable as a library.
