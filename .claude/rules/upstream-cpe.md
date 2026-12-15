---
paths:
  - "server/internal/source/cpe/**"
  - "server/go.mod"
---

# The `cpe` module and go-cpe-dictionary

Loaded when you touch `internal/source/cpe/` or `go.mod`. The shared rules (read-only `serve`, no upstream globals in `serve`) are in CLAUDE.md.

## Layout

The CPE source module (go-cpe-dictionary v0.10.0), on `storage.dir` since owned-sqlite-storage phase 3: an `ingest.FileSource` with three feeds, `nvd`, `vuls` and `jvn` (`source.go`; `jvn` is off by default). It has no PostgreSQL schema, table, driver or linkname, and `go list -deps ./cmd/vulnfeed` shows no go-cpe `db` package. go-cpe is linked for its fetchers and models only. `ApplyUpstreamSettings` does nothing: go-cpe reads `config.Revision` only in its `db` package and `version` command.

- **Items.** One item per feed, `StoreItem(it) = it.Feed`, so each feed is its own SQLite generation under `<storage.dir>/cpe/<feed>/`; a reload of one never touches another. The status key stays (`cpe`, feed). `meta` records go-cpe's version and an empty `upstream_revision` (the fetchers expose no snapshot digest or commit).
- **Schema.** `sql/schema.sql`: one `STRICT` rowid table `cpe` (`vendor`, `product`, `cpe_uri`, `cpe_fs`, `title`, `deprecated` with `CHECK (deprecated IN (0, 1))`), with no natural key, since one URI can carry several titles. Indexes `cpe_vendor_product (vendor, product)` and `cpe_title (title)`. There is no `part` column (`cve`'s `cpe_row` has one; this table lists parts outside `a`, `o` and `h` too). Queries in `sql/query.sql` (`InsertCpe`, `ListPairs`, `ListEntries`, `ListTitles`, `ListTitleCpes`), sqlc output in `sqlitedb/` (`make sqlc`, `make sqlc-check`); `storeSchemaVersion` is in `sqlite.go`. `ListTitles` filters `title > ''`, which returns what `title <> ''` does but searches the title index instead of scanning it. `TestSchemaIsStrict`, `TestSchemaChecks`, `TestSchemaNotNull`, `TestSchemaIndexes` and `TestQueryPlans` hold the table and the plans.
- **Write side.** `LoadFile` (`load.go`) checks the context, fetches the feed through its `FetchStep` (upstream's fetcher; `WithFetchSteps` in tests), fails an empty fetch (`errNoCPEs`), creates the table and calls `writeFeed`, which:
  - counts the fetched CPE strings, then refuses the feed before any conversion when an entry does not hold exactly one CPE string or holds one the converter's parser cannot unbind (`checkConvertible`, `convert.go`). The converter crashes the process on the first and hangs or crashes on the second, today as on PostgreSQL, so no such load ever succeeded; refused here, the item fails and other items go on (owner default A, ADR-006);
  - converts in chunks of `convertChunk` (5,000) entries through upstream's `ConvertToModels` (`convertChunks`), zeroing each chunk's fetched entries once written, and fails a chunk that converts to no rows, as gorm's `ErrEmptySlice` fails upstream's `tx.Create`;
  - never stores a row with a NUL byte or invalid UTF-8 in any column (`checkStorable`): the cursor keys join columns with a NUL separator. Such a row is skipped and counted (owner decision 2026-12-05, skip and count): one warning per load with the count and up to three examples, and `skipped_unstorable` in the `cpe rows stored` summary line; the count goes to the load log only, never to the status record or `/v1/sources`; a status field for every source's skip counts is a follow-up the owner deferred on 2026-12-05. A load that skips every row fails (`errNoStorableCPEs`). Today's `nvd` feed holds one such row, `hucommerce`'s product, which go-cpe escapes byte by byte (`TestHucommerceConvertsUnstorable`, `TestLoadFileSkipsUnstorableRows`, `TestLoadFileOnlyUnstorableFails`; spec, phase 3 notes). go-cpe's `varchar(255)` limit is not reproduced (phase 2 ruling A);
  - inserts through `store.Batcher` (`insertBatch = store.DefaultBatch`), then applies the count guard: `nvd` and `vuls` need every fetched string converted, `jvn` at least one (`shortConvertError`). With `checkConvertible` in front, the guard and the empty-chunk rule are defence against an upstream change.

  Any failure discards the build, so the feed keeps its published generation.
- **Read side.** `store.go` holds one `store.Reader` per enabled feed, in feed order; a disabled feed's file is never opened (BR-002). Each request acquires a `view`, one handle per enabled, published feed, and holds it to the end, so one response comes from one generation per feed. Its stamp is the generation tuple (`Gen: nvd="…";vuls="…";jvn="…"`, each name quoted), which the list cache takes through `GetAt` (`lists.go`). The stamp's `Order` holds each feed's install number (`store.Handle.Installed`, 0 when unpublished), and `cache.OlderByOrder` keeps a view behind the cache's tuple, such as the one taken between two feeds' publishes in one `ingest cpe` run, from resetting it (`TestListsIgnoreIntermediateView`). `reads.go` has the four reads over every handle; `store.ReadOutcome` maps their errors (not published reads as empty; anything else 503 with `ErrUnavailable`, whose "database" text stays byte for byte). `Ready` is the first failing `Check` of an enabled feed, which `/readyz` runs.
- **Order and duplicates.** Every array is sorted in Go by a full key (`order.go`, `search.go`): pairs by `pairOrder`, entries by `entryOrder`, matches by score, then title, then entry key, so no CPE array has unspecified order. A duplicate (uri, deprecated), or (title, uri, deprecated) in a search, keeps the `formattedString` of the first feed in feed order (`nvd`, `vuls`, `jvn`), then the smallest `cpe_fs` in byte order (`TestEntriesDuplicateKeyIsFixed`, `TestFlattenDuplicateKeyIsFixed`).
- **Search.** Title search runs behind a two-slot gate (`search.go`, `api.go`). When the cached titles were built under another generation than the request's view (`GetAt`'s `built` stamp), `Search` ranks the view's own titles uncached (`TestSearchRanksOwnGeneration`).
- **Parity.** `testdata/parity/` holds goldens recorded from the PostgreSQL implementation, one file per scenario (`all`, `nvd-jvn`, `vuls-only`, `never`, `none`). `TestParity` publishes each scenario's feeds through `LoadFile` and replays every line through the full API byte for byte. Keep it passing. `TestParityGoldens` keeps the goldens and the scenarios in step. The DTO goldens are `testdata/*.golden.json`.

## What it relies on upstream

It reads no go-cpe table and writes none. What it takes from go-cpe:

- **The three fetchers** (`fetchers`, `load.go`): `nvd.FetchNVD` (GHCR `vuls-data-db:vuls-data-raw-nvd-api-cpe` and `…-cpematch`), `vuls.FetchVuls` (`annotation/vuls.json` on `master`) and `jvn.FetchJVN` (jvndb RSS, one file per year from 2002). Each returns the whole feed before anything is written. `fetchTypes` gives each feed the fetch type the converter is given (`vuls` is `vls`), which picks the parser: `naming.UnbindURI` for `jvn`, `naming.UnbindFS` for the others. `TestEveryItemHasAStep` holds each feed's default step to upstream's fetcher and its fetch type.
- **`ConvertToModels`** (`models/models.go`), called unchanged: one result per `FetchedCPE`, read by a collector that returns after as many results as entries, so it needs exactly one CPE string per entry (`checkConvertible` enforces it), and its worker count comes from the `threads` viper key, which `ingest.SetUpstreamSettings` must set (unset, it deadlocks). Every test that converts calls `upstreamSettings(t)` first.
- **The ported insert loop.** `convert.go` restates `db/rdb.go` `RDBDriver.deleteAndInsertCpes` with the changes its header lists, and keeps go-cpe's Apache-2.0 notice. `convertHashes` holds the SHA-256 of `deleteAndInsertCpes` and `ConvertToModels`; `TestConvertMatchesUpstream` fails when either changes. `checkConvertible` calls the converter's own parser functions from the same pinned `knqyf263/go-cpe`, so it cannot drift from them; a change of which parser the converter calls shows in `ConvertToModels`' sum. `TestCopiedFilesCarryNotice` holds the notice.
- **`models.CategorizedCpe`**, through `insertParams`. `TestFieldCoverage` fails when it gains or loses a field.

The oracle is recorded. `testdata/upstream/reads.golden` (60 requests) holds go-cpe's own `GetVendorProducts`, `GetCpesByVendorProduct` and `GetSimilarCpesByTitle` answers over the parity feeds, per feed and for all three, as go-cpe's SQLite driver (`db.NewDB("sqlite3", …)` and `InsertCpes`) gave them. `TestReadsMatchRecorded` (`recorded_reads_test.go`) compares every pair, every pair's CPEs and every title's best match from our published generations with it, and fails on a case, pair or title the golden lacks. No test links go-cpe's `db` package: it pulls in a second `sqlite` driver beside `modernc.org/sqlite`, which panics.

`TestHTTPPathsMatchUpstream` hashes upstream's HTTP fetch functions and lists every site that builds an HTTP client or reads `http-proxy`, because `ingest` relies on each fetch path using `http.DefaultTransport` when `http-proxy` is empty (`harden-ingest-fetch` D8).

## On a go-cpe-dictionary bump

Check:

- `TestConvertMatchesUpstream` (review the upstream diff, carry it into `convertChunks`, `checkConvertible` and the count guard, then update `convertHashes`) and `TestCopiedFilesCarryNotice`;
- `TestReadsMatchRecorded`, after re-recording `testdata/upstream/reads.golden` at the new go-cpe (below), and whenever the parity feeds change;
- `TestLoadFileStoresConvertedRows`, which holds the stored rows to `ConvertToModels` over every parity feed, and `TestParity`;
- `TestEveryItemHasAStep` and `TestFieldCoverage`;
- `TestHTTPPathsMatchUpstream`;
- the `go-edlib` version go-cpe requires: `go.mod` stays at the same one, because title scores depend on it, and `.github/dependabot.yml` ignores newer ones.

**Re-recording `reads.golden`.** The recorder needs go-cpe's `db` package, so it cannot run in this tree. Use a throwaway worktree at `ab8406a`, the last commit with the recorder (`upstream_reads_test.go`, on glebarez's driver): bump go-cpe there, bring over any fixture change, run `VULNFEED_RECORD_UPSTREAM=1 go test ./internal/source/cpe/ -run '^TestRecordUpstreamReads$'`, and copy `internal/source/cpe/testdata/upstream/reads.golden` back. A throwaway module that links go-cpe's `db` and copies that recorder works too. Its lists are sorted, so two recordings must be identical.

Sources: `add-cpe-module` D3, D10, D17; `guard-empty-loads` D2, D3; `harden-ingest-fetch` D8; owned-sqlite-storage spec sections 3 to 6 and the phase 3 notes.
