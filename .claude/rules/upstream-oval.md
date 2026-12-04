---
paths:
  - "internal/source/oval/**"
  - "go.mod"
---

# The `oval` module and goval-dictionary

Loaded when you touch `internal/source/oval/` or `go.mod`. The shared rules (read-only `serve`, no upstream globals in `serve`) are in CLAUDE.md.

## Layout

The OVAL source module (goval-dictionary v0.15.3), on `storage.dir` since owned-sqlite-storage phase 2: an `ingest.FileSource` with one item per configured family and release (`source.go`, the family table in `families.go`). It has no PostgreSQL schema, table, driver or linkname, and `go list -deps ./cmd/vulnfeed` shows no goval `db` package. goval is linked for its fetchers and models only.

- **Fetch and build.** Each family has a fetch step, upstream's fetcher call (`fetch.go`), and a pure build step, the ported body of goval's `commands/fetch-<distro>.go` (`glue_<distro>.go`). Two ports go further: the non-modular half of goval's Fedora fetcher (`fedora.go`, S3 D1) and goval's Ubuntu converter with Canonical's current phrases (`ubuntu.go`, O8).
- **Write side.** `LoadFile` (`load.go`) fetches and builds a release, runs the empty-load, package-floor and definition-ID checks before any write, and writes every root of the release into one `store.Build`, which ingest publishes as one generation under `<storage.dir>/oval/<family>-<release>/` (owner decision O4: a failure on any root keeps every root's earlier load; `TestLoadFileFailingRootKeepsEveryRoot`). The schema is `sql/schema.sql` (four `STRICT`, `WITHOUT ROWID` tables, `definition`, `package`, `cve` and `advisory`; foreign keys enforced in every build), with queries in `sql/query.sql` and the sqlc output in `sqlitedb/` (`make sqlc`, `make sqlc-check`); `storeSchemaVersion` is in `sqlite.go`. `TestSchemaChecks` and `TestQueryPlans` hold the CHECKs and the plans.
  - A definition row holds goval's model as zstd JSON and, for Red Hat, Oracle, Debian, Ubuntu and SUSE, the definition's source element as published, with its SHA-256 (`sources.go`); alpine, amazon and fedora store NULL. A feed file whose definitions cannot be captured as published (`errNoSource`: a declared non-UTF-8 encoding, or a definition without an id) loads with NULL sources for the item and a warning; it never fails the item. Any other capture error does.
  - The CVE-ID form check applies to the `cve` lookup table only (a non-form ID is skipped and counted). The `advisory` table keeps non-form IDs, so `listOvalAdvisories` still lists them, sorted last, as on PostgreSQL.
  - Arrays whose order the converter varies are sorted at write time, and only those: Red Hat and Fedora `AffectedPacks`, and Fedora `Advisory.Cves` (`canonicalOrder`; `TestCanonicalOrder`, `TestWriteRootsKeepsConverterOrder`, `TestBuildDeterministic`).
  - PostgreSQL's `varchar(255)`, NUL and invalid-UTF-8 failures are not reproduced: a value PostgreSQL refused now loads (owner default A).
- **Read side.** `store.go` is one `store.Reader` per configured item, following its published generation. `resolve` maps a family and release to an item; an unconfigured release is a `NotConfiguredError` (404, nothing read). `reads.go` has the three reads (package page, CVE lookup, advisories), each on one handle; `rules.go` is the goval read rules applied to stored definitions; `lists.go` and `order.go` are the advisory cache and order; `api.go` has `listOvalByPackage`, `listOvalByCve` and `listOvalAdvisories`; `dto.go` and `map.go` are the DTOs and mapper. `ErrUnavailable` still says "database", so the API answers as it did on PostgreSQL. `version.go` sets goval's `config.Revision`.
- **Overlap rule (spec section 5).** A configured release reads its own item. Otherwise a SUSE service pack (`<base>.<n>`) of a configured dotless base reads the base's item, so a service pack configured on its own answers from its own item only (`TestResolve`, `TestOverlappingServicePackItem`).
- **Parity.** `testdata/parity/` holds goldens recorded from the PostgreSQL implementation, one file per configured item. `TestParity` loads every parity release through `LoadFile`, publishes it and replays every line through the full API, with the arrays whose order is unspecified compared as sets. Keep it passing. `TestParityGoldens` and `TestParityEqual` keep the goldens and the comparison in step.

The ports of goval code keep their Apache-2.0 notices; `TestCopiedFilesCarryNotice` holds the list of copied files and fails when a goval bump leaves a header's version stale. Trimmed real feeds are in `testdata/feeds/` (sources in its `README.md`); the build goldens are in `testdata/build/` and the DTO goldens in `testdata/dto-*.golden.json`.

## What it relies on upstream

It reads no goval table and writes none. What it takes from goval:

- The fetchers and models, and the converters its glue calls.
- `rules.go`, which copies and restates goval's `db/db.go` and `db/rdb.go`: `filterByRedHatMajor`, the release rules of `formatFamilyAndOSVer`, and the per-definition rules of `GetByPackName`, `GetByCveID` and `GetAdvisories` (`applyReadRules`, `advisoryRows`). `TestReadRulesMatchUpstream` and `TestReleaseRulesMatchUpstream` hash the upstream functions.
- Red Hat's two skip rules in `models/redhat`'s `ConvertToModel`, restated for the source records (`sources.go`, `TestCaptureSourcesCoverBuild`).
- It ports two pieces beyond command glue, because goval as pinned cannot read a vendor's current feed: `fetcher/fedora` (Fedora retired Modular) and the `models/ubuntu` converter.

A load fails before any write when one root repeats a definition ID, which keeps the package cursor's key unique within a root (`TestUniqueDefinitionIDs`, `TestLoadFileRepeatedDefinitionIDFails`).

## On a goval bump

Check:

- `TestReadRulesMatchUpstream` and `TestReleaseRulesMatchUpstream`, which hash the goval code `rules.go` restates;
- `TestFedoraPortMatchesUpstream` and `TestUbuntuPortMatchesUpstream`, which hash the upstream code each port copies; `TestCopiedFilesCarryNotice`;
- `TestParity`: a goval model or converter change shows there, with `TestOvalFieldCoverage`;
- `TestPackageReadsMatchUpstream` and `TestCveReadsMatchUpstream`, which compare every fixture package and CVE read with goval's own `GetByPackName` and `GetByCveID` on goval's SQLite driver (the test binary links goval's `db` package; the `serve` binary does not). Phase 4's switch to `modernc.org/sqlite` makes goval's `db` package unlinkable beside it, so these two must become recorded goldens before that switch;
- `TestBuildDeterministic` and `TestCaptureSourcesCoverBuild`;
- `TestHTTPPathsMatchUpstream`, which hashes `fetchFileWithUA` and lists every HTTP client site (`harden-ingest-fetch` D8);
- the TEST-009 build goldens, which also show whether Canonical changed its phrasing again.

Sources: `add-oval-module` D4, D7, D9, D10, D14, D15; owned-sqlite-storage spec sections 3, 5 and 6.
