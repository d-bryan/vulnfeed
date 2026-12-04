---
paths:
  - "internal/source/oval/**"
  - "go.mod"
---

# The `oval` module and goval-dictionary

Loaded when you touch `internal/source/oval/` or `go.mod`. The shared rules (linkname drivers, `TestLinknameSignatures`, read-only `serve`) are in CLAUDE.md.

## Layout

The OVAL source module (goval-dictionary v0.15.3): `ingest.Source` with one item per configured family and release (`source.go`, the family table in `families.go`). Each family has a fetch step, upstream's fetcher call (`fetch.go`), and a pure build step, the ported body of goval's `commands/fetch-<distro>.go` (`glue_<distro>.go`). Two ports go further: the non-modular half of goval's Fedora fetcher (`fedora.go`, S3 D1) and goval's Ubuntu converter with Canonical's current phrases (`ubuntu.go`, O8). The shared load with the empty-load, package-floor and definition-ID checks and the orphan-components delete (`load.go`), the linkname read driver (`driver.go`), the store with configured-release resolution and the CVE lookup (`store.go`), the paged package reads and the CVE lookup's reads, each in one read-only snapshot (`pages.go`), Debian's own advisory read (`debian_advisories.go`; both name goval's tables from `table.go`), the advisory cache and order (`lists.go`, `order.go`), DTOs and mapper, `listOvalByPackage`/`listOvalByCve`/`listOvalAdvisories` (`api.go`); `version.go` sets `config.Revision`. Trimmed real feeds in `testdata/feeds/` (sources in its `README.md`).

The ports of goval code keep their Apache-2.0 notices; `TestCopiedFilesCarryNotice` holds the list of copied files and fails when a goval bump leaves a header's version stale.

## What it relies on upstream

The module links goval's `newDB` (`driver.go`; `TestNewDBName`). It reads goval's tables itself in three places, as the read-only role, and writes them in one, as the ingest role, with names from `table.go` (`TestOvalTableNames`, which also names `resolutions` and `components`):

- Debian's DSA-to-CVE map, because goval's own rule (`dsa != ""`) fails on PostgreSQL (`debian_advisories.go`; `TestDebianAdvisoriesMatchUpstream`, which compares with goval on SQLite).
- The paged package reads behind `listOvalByPackage`: the matching definition IDs, then one page with goval's preloads (`pages.go`; `add-oval-module` O9, D16). `TestPackagePagesMatchUpstream` holds every page walk equal to goval's `GetByPackName`, and `TestReleaseRulesMatchUpstream` hashes the two goval functions it copies, `formatFamilyAndOSVer`'s release rules and `filterByRedHatMajor`. Both steps run in one read-only REPEATABLE READ transaction (`snapshot`; `fix-oval-read-consistency` D1; `TestPackagePageDuringReload`).
- The CVE lookup behind `listOvalByCve`: the IDs of the definitions whose advisory names the CVE, then those definitions with the same preloads, in the same kind of snapshot, in place of goval's `GetByCveID` (`pages.go`, `cveDefinitions`; `fix-oval-read-consistency` O1 a, D2). `TestCveLookupMatchesUpstream` holds every fixture CVE equal to `GetByCveID`, and `TestCveLookupDuringReload` holds the snapshot. It runs on the oval read pool, so goval's driver serves only the advisory stamps (`GetLastModified`) and `GetAdvisories`.
- The one write, in `ingest`: after a load's last `InsertOval`, `deleteOrphanComponents` deletes the `components` rows whose `resolutions` row is gone, because gorm v1.25.7's `DeleteBeforeAssociations` skips the nested has-many delete under `InsertOval`'s `Select(clause.Associations)`. A failure fails the item (`load.go`; `fix-oval-read-consistency` O2 A, D6; `TestReloadOrphans`, `TestReloadKeepsReachableComponents`).

It also ports two pieces of goval beyond command glue, because goval as pinned cannot read a vendor's current feed: the non-modular half of `fetcher/fedora` (`fedora.go`; Fedora retired Modular) and the `models/ubuntu` converter (`ubuntu.go`; goval knows none of Canonical's current status phrases).

Three upstream behaviours it relies on:

- `InsertOval`'s one transaction per root with a checked commit (a SUSE release is several roots);
- each load giving its root a new `Timestamp`, which the advisory builds' stamp check needs (`fix-oval-read-consistency` D3; `TestLoadStampsEachReload`);
- `formatFamilyAndOSVer`'s release rules, for the configured-release check.

A load fails before any write when one root repeats a definition ID, which keeps the package cursor's key unique within a root (`fix-oval-read-consistency` D4; `TestUniqueDefinitionIDs`, `TestLoadRepeatedDefinitionIDFails`).

## On a goval (or gorm) bump

Check:

- `TestNewDBName` and `TestLinknameSignatures`; `TestOvalTableNames`;
- `TestFedoraPortMatchesUpstream` and `TestUbuntuPortMatchesUpstream`, which hash the upstream code each port copies; `TestCopiedFilesCarryNotice`;
- the two Debian-read tests; `TestPackagePagesMatchUpstream` and `TestReleaseRulesMatchUpstream`; `TestCveLookupMatchesUpstream`;
- the read-during-reload tests (`TestPackagePageDuringReload`, `TestCveLookupDuringReload`, `TestAdvisoriesDuringReload`) and `TestLoadStampsEachReload`;
- `TestReloadOrphans`, which shows whether the nested delete still skips components after a goval or gorm bump, and `TestReloadKeepsReachableComponents`;
- `TestOvalFieldCoverage`;
- `TestHTTPPathsMatchUpstream`, which hashes `fetchFileWithUA` and lists every HTTP client site (`harden-ingest-fetch` D8);
- the TEST-009 build goldens, which also show whether Canonical changed its phrasing again;
- the three upstream behaviours above.

Sources: `add-oval-module` D4, D7, D9, D10, D14, D15; `fix-oval-read-consistency` D3.
