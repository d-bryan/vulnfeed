---
paths:
  - "internal/source/cpe/**"
  - "go.mod"
---

# The `cpe` module and go-cpe-dictionary

Loaded when you touch `internal/source/cpe/` or `go.mod`. The shared rules (linkname drivers, `TestLinknameSignatures`, read-only `serve`) are in CLAUDE.md.

## Layout

The CPE source module (go-cpe-dictionary v0.10.0): `ingest.Source` with three feeds (`nvd`, `vuls`, `jvn`), per-feed loads with the empty-fetch and commit checks (`load.go`), the linkname read driver (`driver.go`), store, the narrow reads of `categorized_cpes` (`rows.go`, names from `table.go`), the list cache, stamped by `LastFetchedAt` and `MAX(id)` (`lists.go`), and orders (`order.go`), title search behind a two-slot gate (`search.go`, `api.go`), DTOs and mappers, `listCpeVendorProducts`/`listCpes`/`searchCpes` (`api.go`; an unknown pair's empty list is not cached, `lists.go`); `version.go` sets `config.Revision`.

## What it relies on upstream

The module reads go-cpe's `categorized_cpes` itself, with names from `models.CategorizedCpe` (`table.go`; `TestCpeTableName`):

- `serve`, as the read-only role: the pairs, the CPEs of one exact pair, the titles and the CPEs of chosen titles, each filtered by the enabled feeds' `fetch_type` and matched with `=`, never `LIKE` (`rows.go`; `TestReadsMatchUpstream`); and `MAX(id)`, which with `LastFetchedAt` is the list cache's stamp, so the lists follow every committed insert, even one whose load then failed (`lists.go`; `TestListsFollowCommittedInsertOfFailedLoad`; `fix-api-data-edge-cases` D4).
- `ingest`, after each insert: `id` and `fetch_type`, because upstream ignores `Commit`'s result, and the row count, which must equal the fetched count for `nvd` and `vuls` and be above zero for `jvn` (`load.go`; `TestLoadDetectsUncommittedInsert`, `TestLoadDetectsShortInsert`). An empty fetch fails before `InsertCpes`, which would delete the feed's rows (`TestFetchStepEmptyFails`, `TestLoadEmptyFetchKeepsRows`; `guard-empty-loads` D2, D3).

It also relies on upstream's insert: one transaction per fetch type, the ignored `Commit` result, and one result per `FetchedCPE` in `ConvertToModels`. `TestFieldCoverage` fails when `CategorizedCpe` gains or loses a field.

`TestHTTPPathsMatchUpstream` hashes upstream's HTTP fetch functions and lists every site that builds an HTTP client or reads `http-proxy`, because `ingest` relies on each fetch path using `http.DefaultTransport` when `http-proxy` is empty (`harden-ingest-fetch` D8).

## On a go-cpe-dictionary bump

Check every test named above, plus `TestNewDBName` and `TestLinknameSignatures` (`add-cpe-module` D3, D5, D10, D17; `guard-empty-loads` D2, D3; `harden-ingest-fetch` D8).
