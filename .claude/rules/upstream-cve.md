---
paths:
  - "internal/source/cve/**"
  - "go.mod"
---

# The `cve` module and go-cve-dictionary

Loaded when you touch `internal/source/cve/` or `go.mod`. The shared rules (linkname drivers, `TestLinknameSignatures`, read-only `serve`) are in CLAUDE.md.

## Layout

The CVE source module (go-cve-dictionary v0.16.2): `ingest.Source` with eight feeds, per-feed loads with the empty-load checks (`load.go`), the linkname read driver and CPE helpers (`driver.go`), store, DTOs and mappers, `getCve`/`getCvesBatch`; the list operations (`list_api.go`) over the list cache (`lists.go`), the narrow per-feed ID reads (`ids.go`), CPE lists from the CPE rows (`cpe_rows.go`), CPE details (`cpe.go`), advisories (`advisories.go`) and CVE order (`order.go`), where every listed ID and every advisory `cveIds` entry passes `cveid.Valid` and an advisory left with none is not listed; worker panic recovery for batch and by-CPE reads (`recover.go`); `version.go` sets `config.Revision`.

## What it relies on upstream

- Besides `newDB`, the module linknames three CPE helpers, each with its own test: `filterByCpe` (`filterCveDetailByCpeURI`; `TestFilterByCpeLinkname`), `matchRow` (`match`; `TestMatchRowLinkname`) and `samePVP` (`isSamePartVendorProduct`; `TestSamePVPLinkname`).
- It reads upstream tables itself in two places, as the read-only role, with names from upstream's models:
  - the eight CVE-ID columns of `GetCveIDs`, to mask disabled feeds (`ids.go`; `TestFeedIDReadsMatchUpstream`);
  - the six CPE tables, to build CPE lists (`cpe_rows.go`; `TestCpeTableQueries`, `TestCpeRowsMatchPerCVEPath`).
- The loads rely on how upstream's `Insert*` behave. Each deletes the feed's rows and inserts in one transaction, but `InsertEuvd`, `InsertCisco`, `InsertPaloalto` and `InsertFortinet` return on a mid-stream error without `tx.Rollback()`; the earlier rows survive because that transaction never commits (`TestLoadIteratorErrorKeepsRows`, `TestLoadFailureKeepsRows`).
- An empty fetch is refused before any `Insert*`: `nonEmpty` peeks at the iterator feeds and `fortinet` checks its slice (`TestLoadEmptyFetchKeepsRows`).
- `nvd`, `mitre` and `jvn` download inside their `Insert*`, so after every load `loadWith` calls the feed's `Count*`, and zero fails the item and still stamps `LastFetchedAt` (`TestLoadEmptyAfterInsertFails`, `TestListsFollowEmptiedFeed`). Source: `guard-empty-loads` D4, D5, D9.
- `TestHTTPPathsMatchUpstream` hashes upstream's HTTP fetch functions and lists every site that builds an HTTP client or reads `http-proxy`, because `ingest` relies on each fetch path using `http.DefaultTransport` when `http-proxy` is empty (`harden-ingest-fetch` D8).

## On a go-cve-dictionary bump

Check every test named above, plus `TestNewDBName` and `TestLinknameSignatures` (`add-cursor-pagination` D3, D4; `speed-up-cpe-matching` D2, D3; `guard-empty-loads` D4, D5, D9; `harden-ingest-fetch` D8).
