---
paths:
  - "server/internal/source/cve/**"
  - "server/go.mod"
---

# The `cve` module and go-cve-dictionary

Loaded when you touch `internal/source/cve/` or `go.mod`. The shared rules (no upstream `db` package in any binary, no upstream globals in `serve`) are in CLAUDE.md.

## Layout

The CVE source module (go-cve-dictionary v0.16.2), on `storage.dir` since owned-sqlite-storage phase 4: an `ingest.FileSource` with eight feeds, `nvd`, `vulncheck`, `euvd`, `cisco`, `paloalto`, `mitre`, `fortinet` and `jvn` (`source.go`; `jvn` is off by default). It has no PostgreSQL schema, linkname or upstream table read, and `go list -deps ./cmd/vulnfeed` shows no go-cve `db` package. go-cve is linked for its fetchers, converters and models only. `ApplyUpstreamSettings` does nothing: go-cve reads `config.Revision` only in its `db` package and `version` command.

- **Items.** One item per feed, `StoreItem(it) = it.Feed`, so each feed is its own SQLite generation under `<storage.dir>/cve/<feed>/`; a reload of one never touches another. The status key stays (`cve`, feed). `meta` records go-cve's version and an empty `upstream_revision` (the GHCR fetch returns only a directory; the MITRE and Fortinet archives expose no commit).
- **Schema.** `sql/schema.sql`, three `STRICT`, `WITHOUT ROWID` tables; `storeSchemaVersion` is in `sqlite.go`, queries in `sql/query.sql`, sqlc output in `sqlitedb/` (`make sqlc`, `make sqlc-check`). `TestSchemaIsStrict`, `TestSchemaChecks`, `TestSchemaVersionMatchesSchema` and `TestQueryPlans` hold them.
  - `record (cve_id PK, model, source, source_sha256)`: one row per CVE, holding the feed's whole array for that CVE as zstd JSON, in `recordOrder` (the order is unspecified upstream). `cve_id` carries a GLOB CHECK of the CVE form. `source` is the NVD API item as published (zstd) with its SHA-256, for a CVE that got exactly one `nvd` record with a tree file; NULL otherwise and for every other feed.
  - `cpe_row`, keyed (`part`, `vendor`, `product`, `cve_id`, `seq`): one row per `models.CpeBase` of the six CPE-bearing feeds (`nvd`, `fortinet`, `paloalto`, `cisco`, `vulncheck`, `jvn`), keyed by the row's own part, vendor and product, never re-parsed from its URI. `seq` is a per-build counter in emit order; `cpe_update` is `Update` (a reserved word); `env` is the NVD row's `EnvCpes` as JSON, empty with `full=false`. `part` is CHECKed to `a`, `o` or `h`.
  - `advisory (advisory_id, cve_id)` PK, for `euvd`, `fortinet`, `paloalto` and `cisco`; `cve_id` carries the CVE-form CHECK.
- **Write side.** `LoadFile` (`load.go`) runs the feed's `FetchStep` (`fetch.go`; `WithFetchSteps` in tests) with the record writer's `Add` as its emit, then the guards: `no <feed> records fetched` when nothing was emitted, `<feed> holds no records after the load` when no `record` row was written. The writer (`writer.go`) merges each CVE's records across flushes through `store.Batcher` (`insertBatch = store.DefaultBatch`), reading and writing on the one batch-bound `Queries`.
  - Keys, CPE rows and advisory pairs come from `rules.go` (`recordKeys`, `cpeRows`, `advisoryPairs`). An EUVD record is stored under each alias in the CVE form, so one record can sit under several CVEs.
  - A record key, CPE row or advisory pair outside the API's forms (`cveid.Valid`; `part` not `a`, `o` or `h`) is skipped and counted, never stored: one WARN, `skipped records and CPE rows outside the API's forms`, with `records`, `cpeRows` and `advisories`. Every non-CVE EUVD alias counts, so `records` is large on real data. `nvd records stored without their source` counts NVD CVEs stored with a NULL `source`. The counts go to the load log only (owner decision 2026-12-05; a status field for every source's skip counts is a deferred follow-up).
  - Memory: `nvd` and `mitre` convert and write one year at a time, each record is zeroed once emitted, and the writer holds at most `insertBatch` records (`bound-ingest-memory` D3).
  - Any failure discards the build, so the feed keeps its published generation.
- **Read side.** `store.go` holds one `store.Reader` per enabled feed, in feed order; a disabled feed's file is never opened (BR-002). A request acquires a `view`, one handle per enabled, published feed, held to its end. `Get` and `Batch` read one `record` per feed and map it (`reads.go`, `map.go`); `Batch` reads at most 8 at once (`batchConcurrency`). The list cache (`lists.go`: `ids`, `advisories:<feed>`, `cpe:<uri>`) is stamped with the view's generation tuple and `Order`, with `cache.OlderByOrder` (`TestListsIgnoreIntermediateView`, `TestViewStampOrder`); `cpeList` (`cpe.go`) recomputes uncached on the request's view when the cache was built under another (`TestByCpeRebuiltOnStaleStamp`). `listCvesByCpe` takes CVE IDs from `cpe_row` by the request's part, vendor and product, then filters each detail (`CpePage`). `recover.go` turns a batch or by-CPE worker panic into a 500 (`TestBatchRecoversWorkerPanic`, `TestCpePageRecoversWorkerPanic`, `TestBatchPanicIsA500`). `store.ReadOutcome` maps read errors; `ErrUnavailable` keeps its "database" text byte for byte. `Ready`, which `/readyz` runs, checks the enabled feeds.
- **Parity.** `testdata/parity/` holds six scenario goldens (1,104 requests) recorded from the PostgreSQL implementation. `TestParity` publishes each scenario's feeds through `LoadFile` and replays every line through the full API, comparing each feed array of a CVE, and every array inside one, as a multiset. Keep it passing. `TestParityGoldens`, `TestParityEqual` and `TestParityRecordsAreFresh` keep the goldens, the comparison and the fixtures in step. The DTO goldens are `testdata/*.golden.json`.

## What it relies on upstream

It reads no go-cve table and writes none. What it takes from go-cve:

- **The fetchers and converters**, called unchanged: `nvd.Fetch` and `nvd.Convert`, `mitre.Fetch` and `mitre.Convert`, `jvn.FetchConvert`, the `FetchConvert` iterators of `vulncheck`, `euvd`, `cisco` and `paloalto`, and `fortinet.FetchConvert`. `TestDefaultStepsAreUpstream` and `TestDefaultStepsMapFeedToSeam` hold each feed's default step to them. `nvd.Convert` and `mitre.Convert` run workers upstream starts; a panic there, or their ten-minute timeout, still ends the process, as it did on PostgreSQL (ruling F13, `fetch.go`'s header).
- **The ported loops** (`fetch.go`): the NVD and MITRE year loops of `InsertNvd` and `InsertMitre`, the JVN merge of `InsertJvn`, and the record loops of `InsertVulncheck`, `InsertEuvd`, `InsertCisco`, `InsertPaloalto` (`seqStep`: every record kept, the first error the iterator yields fails the step) and `InsertFortinet` (`fortinetAll`).
- **The ported matching** (`match.go`): `match`, `isSamePartVendorProduct` and `filterCveDetailByCpeURI` with their helpers, renamed `cpeMatch`, `samePartVendorProduct` and `filterByCpeURI`. `TestMatchGrid` replays `testdata/match.golden` and `TestFilterGolden` replays `testdata/filter.golden`, go-cve's own answers recorded through the linknames before phase 4 removed them.
- **The ported read rules.** `rules.go` restates, as data for the writer, which records `Get` returns per feed, the IDs of `GetCveIDs`, the CPE rows `getCveIDsByPartVendorProduct` selects, and the pairs of the four `GetAdvisories*`. `reads.go` restates `GetByCpeURI`: candidates by part, vendor and product, then `filterByCpeURI` and its keep rule (`cpeIDs`, `cpeDetail`; `TestCpePathMatchesPerCVEPath`).
- **`TestPortMatchesUpstream`** hashes every copied declaration, and `insertNvd`, `insertJvn` and `insertMitre` too, whose row shapes the parity goldens record (`portHashes`, keyed `<file>:<func>` or `<file>:<Recv>.<func>`; `portHashKeys` must match). `TestPortCoversMatchGo` fails when `match.go` declares a function no hash holds. `TestCopiedFilesCarryNotice` holds the Apache-2.0 notice of `fetch.go`, `match.go` and `rules.go` (`copiedFromGoCVE`).
- **The models.** `TestFieldCoverage` fails when a feed's model gains or loses a field.
- `TestHTTPPathsMatchUpstream` hashes upstream's HTTP fetch functions and lists every site that builds an HTTP client or reads `http-proxy`, because `ingest` relies on each fetch path using `http.DefaultTransport` when `http-proxy` is empty (`harden-ingest-fetch` D8).

Two upstream behaviours are kept on purpose: `listCvesByCpe` returns MITRE and EUVD records unfiltered (spec section 6), and go-cve's MITRE fetcher reads a KEV entry's date from `date_added` (`fetcher/mitre/types.go`) while the records carry `dateAdded`, so that date falls back to `1000-01-01` (recorded in the goldens, not fixed).

## On a go-cve-dictionary bump

Check:

- `TestPortMatchesUpstream`: review the upstream diff, carry it into the port, then update `portHashes`; and `TestCopiedFilesCarryNotice`;
- `TestMatchGrid` and `TestFilterGolden`. Re-recording `match.golden` or `filter.golden` needs go-cve's unexported `match`, `isSamePartVendorProduct` and `filterCveDetailByCpeURI`, which only a linkname reaches, and a linkname needs go-cve's `db` package, which cannot link beside `modernc.org/sqlite`. So re-derive them in a throwaway module that requires the new go-cve, linknames those three, and regenerates the goldens from `matchGrid` and `filterLines`. The recorders to copy are `TestMatchGridMatchesLinkname` (`VULNFEED_RECORD_MATCH=1`) and `TestFilterGoldenMatchesLinkname` (`VULNFEED_RECORD_FILTER=<path>`) at commit `2169981`, the last that has them;
- `TestDefaultStepsAreUpstream`, `TestLoadFileStoresRecords` and `TestParity`: a model or converter change shows there, with `TestFieldCoverage`;
- `TestHTTPPathsMatchUpstream`.

Sources: `add-cve-module`; `speed-up-cpe-matching`; `harden-ingest-fetch` D8; owned-sqlite-storage spec sections 3 to 6 and the phase 4 notes.
