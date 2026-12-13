# ADR-009: Owned SQLite storage, one file per item, generations

- Status: Accepted (owner, 2026-12-10)
- Date: 2026-12-10. Decided on 2026-12-04 in `docs/superpowers/specs/2026-12-04-owned-sqlite-storage-design.md` (owner decisions O1 to O5), built in four phases from 2026-12-04 to 2026-12-05, and recorded as this ADR on 2026-12-10.
- Requirement IDs: CON-002, NFR-003, NFR-004, NFR-005, NFR-006, FR-011, FR-013, BR-004
- Supersedes: ADR-002. Amends ADR-001 (no upstream `db` package, linkname or table read) and ADR-005 (the cache stamp and the reads behind the lists).

## Context

ADR-002 put each source in its own PostgreSQL schema, because the three dictionaries' `fetch_meta` tables collide. The tables in those schemas were upstream's GORM tables, written by upstream's `Insert*` and read through linknamed upstream drivers (ADR-001). A code review of `internal/source` and `internal/db` on 2026-12-04 found that this layout belonged to the upstream libraries, not to this service [explicit, from code; the spec's "Why"]:

- About 104 of the 110 tables in a full dump were upstream GORM tables, 94 of them in `cve`.
- Roughly 1,900 production lines existed only to work around that layout (`cve` about 860, `oval` about 715, `cpe` about 330, plus `LazyDriver` and part of `internal/ingest/upstream.go`), and about 4,000 test lines held that code equal to upstream.
- Defects came from the layout: `getCve` read upstream across up to about 92 statements with no snapshot, so a reload could tear a record; one query per NVD CPE row; no index on `cve.euvd_aliases.alias` or `oval.cves.cve_id`; list caches that went stale after a committed load whose stamp write failed.
- Fidelity was lost before storage: go-cve v0.16.2 `fetcher/nvd/nvd.go:170-228` flattens NVD's configurations and, with `full=false`, drops every non-vulnerable CPE; goval v0.15.3's `models.Definition` keeps no criteria tree.

Spike s5 measured owned SQLite files, built from the same fetchers, on the same data: NVD write 47 s against about 217 s, `getCve` p50 0.29 ms against 1.19 ms, `getCve` with 8 workers about 9,000/s against about 900/s, an OVAL package page p50 0.53 ms against 2.5 ms. Its result file left the repository with the spikes (SRV-12, 2026-12-10); the figures are in the spec and in git history.

## Decision drivers

- Own the storage: a schema this service writes, and typed queries generated from it.
- Never expose half a load, and never let a failed or empty load replace good data (BR-004, ADR-006, NFR-006).
- `serve` reads with no server, role or connection budget, and only `ingest` writes (NFR-005).
- The contract does not change (NFR-001): no `make spec` diff except the `/readyz` description (O5), and responses equal to the PostgreSQL build's for the same data.
- Tests that need data run on temporary files, so CI runs them with no database.
- Run on one developer machine (NFR-003, NFR-004).

## Options considered

1. Keep upstream's GORM tables in PostgreSQL, one schema per source (ADR-002). Keeps every workaround, the defects and the lost trees.
2. Owned bbolt files. Fastest point reads in spike s5 (0.036 ms), but weak on scans (3.7 s for every NVD ID) and on unsorted index writes (23 s for OVAL against SQLite's 3 s), with hand-written key encodings. Its point-read lead is invisible behind HTTP.
3. Owned SQLite files with sqlc. Spike s5: NVD write 47 s, `getCve` p50 0.29 ms, the best scans and the smallest uncompressed file. Keeps SQL, `EXPLAIN` and typed queries.
4. The owner's canonical cross-source model, in PostgreSQL. Its schema was checked on invented data only; it reopens OOS-001 and OOS-003, replaces all four upstreams and would likely break the API.
5. Upstream's GORM tables on SQLite through `glebarez/sqlite`. Possible with `CGO_ENABLED=0`, not measured; keeps every upstream workaround and the lost trees.

## Decision and rationale

Option 3, chosen by the owner (O1, 2026-12-04). From option 4 it adopts each source's own record for NVD and OVAL, natural keys, closed vocabularies as CHECK constraints and load provenance, and nothing else. It was built one source at a time, `msrc`, `oval`, `cpe`, then `cve`, with the API unchanged at every phase and PostgreSQL removed in the last (O2).

- **Data directory:** `storage.dir` (environment `VULNFEED_STORAGE_DIR`, default `./data`; compose sets `/var/lib/vulnfeed` on the named volume `vfdata`). It holds `<source>/<item>/` per item: `cve/<feed>` (8 feeds), `cpe/<feed>` (`nvd`, `vuls`, `jvn`), `oval/<family>-<release>` (one per configured release) and `msrc/msrc`; `<source>/.lock`; and `status/<source>.json`, one file per source holding that source's item records (`internal/store`, `internal/status` `Files`). It must be on a local filesystem, because file locks and SQLite's locking are unreliable on network filesystems.
- **Generations:** each load builds a new file, named `<UTC yyyymmddThhmmssZ>-<8 hex>.sqlite` (`store.newGeneration`), under a temporary name, with `journal_mode=OFF`, `synchronous=OFF` and foreign keys on, then fills its `meta` row, runs `ANALYZE`, closes and syncs it, renames it into place, syncs the directory, and points the item's `CURRENT` file at it through `CURRENT.tmp`, a sync and a rename (`store.Build`). A failed build is discarded and `CURRENT` is unchanged (`TestDiscardKeepsCurrent`). After a publish, generations older than the previous one are deleted, so a reader still on the previous one finishes (`TestGCKeepsCurrentAndPrevious`, `TestHandleSurvivesGC`). No file is ever replaced while open.
- **File format:** STRICT tables, `WITHOUT ROWID` where the key is natural. Every file has a one-row `meta` table: `module`, `item`, `schema_version`, `code_version`, `upstream_version`, `upstream_revision`, `generation`, `loaded_at` and `records` (`internal/store/meta.go`). Records are the upstream model each DTO maps from, as zstd-compressed JSON; indexed fields are plain columns. NVD records and the OVAL-format families' definitions also keep the bytes their publisher wrote (`source`, `source_sha256`) (O3: stored, not yet served). CHECK constraints hold the forms the API already requires: the CVE ID form, `cpe_row.part` in `('a','o','h')`, all-digit KB numbers. Each module's tables are in its `sql/schema.sql`, and sqlc v1.31.1 (`tools/sqlc/go.mod`) generates its `sqlitedb/` package, which `make sqlc-check` and the CI job `sqlc` hold to the committed code.
- **Reads:** `serve` holds one `store.Reader` per item. It opens the generation `CURRENT` names read-only and immutable (`mode=ro&immutable=1`), with a pool of 4 connections opened up front (`store.readConns`), so it writes nothing and suits a read-only mount. A request holds one handle per item it reads to its end, so it sees one generation of each; a replaced generation closes when its last handle is released. An item with nothing published reads as empty or not found; an unreadable generation, a schema version this build does not read, or a `CURRENT` naming a missing file is the module's 503; a request whose client left is 499 (`store.ReadOutcome`).
- **Writes:** only `ingest` writes, and only under `storage.dir`. A non-blocking exclusive file lock on `<storage.dir>/<source>/.lock` (`flock` on Linux and macOS, `LockFileEx` on Windows) replaces the PostgreSQL advisory lock, so a second concurrent run of a source is refused (FR-010); a crash releases it. Linux is the supported runtime; the macOS and Windows builds compile and are not tested. Every module loads through `ingest.FileSource`; the guards that existed (empty fetch, empty load, the OVAL package floor and repeated definition IDs, MSRC's record checks, the CPE count check) now run before publish.
- **Upstream code:** the modules link upstream's fetchers, converters and models only. Logic that came from upstream `db` packages is ported with its Apache-2.0 notice and held to upstream by hash tests (`TestPortMatchesUpstream`, `TestReleaseRulesMatchUpstream`) or by goldens recorded through upstream's own code before it became unlinkable (`match.golden`, `filter.golden`, the `oval` and `cpe` `reads.golden`).
- **Driver:** `modernc.org/sqlite` v1.63.0, bundling SQLite 3.54.1, pure Go, so both images build with `CGO_ENABLED=0` (owner decision D2, 2026-12-05). `go list -deps ./cmd/vulnfeed` lists no upstream `db` package, pgx or glebarez.
- **Configuration:** `database.*` is gone. A `database.*` key, a bare `database` key, or a non-empty `VULNFEED_DATABASE_INGEST_DSN`, `VULNFEED_DATABASE_SERVE_DSN` or `VULNFEED_DATABASE_SERVE_ROLE` is refused at load with exit 2, naming the key and never its value (owner decision D1; `internal/config` `refuseDatabase`).
- **Upgrades:** PostgreSQL data is not migrated. After an upgrade each source reads as `never-loaded`, or `unavailable` with "the data now lives in storage.dir; run vulnfeed ingest <source>", until `ingest <source>` runs (`deploy/README.md`).

Where the build departs from the spec's design sections, the spec records each departure per phase. The ones that change a fact above or in the canonical design:

- **Status files:** one per source, `status/<source>.json`, a JSON array of that source's item records, rewritten through a temporary name under the source's lock; not one file per item (phase 1).
- **`msrc` meta:** `upstream_version` holds the windows-vuln-feed code pin and `upstream_revision` the data commit; the skip rule compares both with the schema version (phase 1).
- **OVAL items are published whole** (O4): a configured release with all its roots is one generation, published only when every root loaded. A SUSE reload failing on one root keeps every root's earlier load. This supersedes the archived scenario "SUSE service pack fails part way".
- **Overlapping OVAL releases:** a SUSE service pack configured on its own (`15.3` beside `15`) reads its own item; the broader item answers only for roots with no item of their own.
- **Rows that cannot be stored are skipped and counted, never stored:** a CVE ID outside the form in the `cve`, `oval` `cve` and `msrc` tables, and a CPE row with a NUL byte or invalid UTF-8 (owner decision, 2026-12-05). The count goes to the load log only.
- **`cve`'s `record` table** has no `year` or `number` column; `cveid.Sort` orders the keys in Go (phase 4).

## Consequences

- Positive: no database service, role, password or connection budget; `serve`'s data mount is read-only. A reader never sees half a load, and a failed or empty load never replaces published data, for every feed: `nvd`, `mitre` and `jvn` no longer download inside a transaction that has already deleted their rows (ADR-006's 2026-11-27 note). The tests that need data run on temporary files, so CI runs them. Measured on 2026-12-05 on an 8-vCPU, 14.9 GiB Podman machine (TEST-019, `deploy/tests/README.md`): `ingest cve` 476 s against about 22 min, `ingest all` 1,158 s with a 5.70 GiB `anon` peak against 7.65 GiB, `storage.dir` 11,986 MiB against 12,071 MiB in the four schemas, `getCve` p95 3.57 ms and `listOvalByPackage` p95 7.57 ms against a 10 ms target.
- Positive: every response is equal to the PostgreSQL build's for the same data, by the parity goldens and the real-data comparisons below, except where an owner decision changed what loads (the skipped rows above).
- Negative: `serve`'s memory missed its target, under 195 MB (the 156 MB baseline plus 25 %): 294 MB on a fresh `serve` after the CVE lists and both latency runs, 737 MB with every CPE list too. SQLite's page cache is per connection, and about 30 items at 4 connections each are open. The owner accepted it on 2026-12-05; a smaller `cache_size` on the read-only open is the specified follow-up for a deployment with a hard memory limit.
- Negative: a reload briefly holds two generations of an item, so plan `storage.dir` for up to twice the figures above.
- Negative: this service now owns four schemas and the ported upstream code. No test binary may link an upstream `db` package, because each brings glebarez's driver, which registers `sqlite` beside `modernc.org/sqlite` and panics; re-recording an upstream oracle on a bump needs a throwaway worktree or module (`.claude/rules/upstream-{oval,cpe,cve}.md`).
- ADR-003 is unchanged: upstream types still stop at the mapper, and its field-coverage tests (`TestFieldCoverage`, `TestOvalFieldCoverage`, `TestMsrcFieldCoverage`) still run.
- New risks: ported code drifts from upstream (the hash tests fail on a bump that changes it); Windows file semantics are unverified, so a failed delete of an old generation is retried by the next publish, never fatal.

## Validation and reversal trigger

- Parity goldens, recorded from the PostgreSQL build before each phase changed any code and replayed by `TestParity` through `LoadFile` and the API: `msrc` 34 files, `oval` 13 files (419 requests), `cpe` 5 files (624 requests), `cve` 6 scenarios (1,104 requests), each under `internal/source/<module>/testdata/parity/`.
- Real-data comparisons, `deploy/tests/compare.sh <old-git-ref> <source>` against live feeds (`deploy/tests/README.md`): `msrc` 0 of 4,000 requests differ (against `960d501`, and again against `dc6c406`); `oval` 0 of 12,892 (against `d10a3f3`) and 0 of 12,157 (against `dc6c406`); `cpe` 0 of 6 (against `64b8220`), and against `dc6c406` 4 of 6, all from the owner's skip-and-count decision; `cve` 1 of 2,816 against `dc6c406`, `mitre` drift between the two ingests.
- Generation safety: `internal/store` `TestReadsDuringRepublish`, `TestHandleSurvivesGC`, `TestReaderOrphanWaitsForLastHandle`, and each module's reads during a republish (`TestPackagePageDuringRepublish`, `TestCveLookupDuringRepublish`, `TestSearchDuringRepublish`, `TestCursorAcrossRepublish`).
- Read-only reads: `TestReadOnlyOpenRefusesWrites` (`internal/store`) and `TestStoreWritesNothing` (`cve`, `cpe`). Query plans: `TestQueryPlans` fails on a `SCAN` of a table the query filters.
- Revisit if `storage.dir` must live on a network filesystem, if more than one writer per source is needed, or if a hosted, multi-user deployment comes into scope (OOS-006).
