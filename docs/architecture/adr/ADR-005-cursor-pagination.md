# ADR-005: Cursor pagination over cached sorted sets

- Status: Accepted (page sizes 2026-11-24; mechanism signed off by the owner 2026-11-25, `add-cursor-pagination` O1; CPE matching amended 2026-11-25, `speed-up-cpe-matching` O1; CPE module reads amended 2026-11-26, `add-cpe-module` O1)
- Date: 2026-11-24
- Requirement IDs: FR-003, FR-004, FR-005, FR-006, FR-008, NFR-003
- Supersedes: none

## Context

Page sizes of 25 to 50, depending on payload size, were requested [explicit]. The upstream `db.DB` interfaces return complete sets: all CVE IDs, whole advisory maps, all vendor/product pairs [explicit, from code]. There is one user and no SLA.

## Decision drivers

- Pages that stay stable across a re-ingest.
- No dependency on upstream table layouts.
- A simple cursor for the SDKs.

## Options considered

1. Sort each set once per source, cache it in memory, and use a keyset cursor over it.
2. Offset pagination.
3. Query the upstream tables directly with keyset SQL.

## Decision and rationale

Option 1:
- **Requests and responses:** requests take `limit` and `cursor`; responses return `{ "items": [...], "nextCursor": "..." }`. The generic `Page[T]` is named `Page<T>` in the spec, for example `PageCveDetail` (spike S2). `nextCursor` is absent on the last page. `items` is required but may be `null`, because arrays stay nullable (ADR-004).
- **Cursor:** the last sort key, base64url-encoded without padding. The next page starts at the first item whose key sorts strictly after it, so a cursor still resumes when its own key is gone. A cursor that does not decode to a valid key is 422.
- **Cache:** each sorted set is built on its first request and shared by concurrent first requests (singleflight). Every paged request reads `fetch_meta.LastFetchedAt` (one row); when it changes, the whole cache is dropped. Nothing refreshes on a timer. Per-CPE lists are kept in an LRU of 128 and hold IDs only. Built as `internal/source/cve/lists.go` (`add-cursor-pagination` D1).
- **Masking (BR-002):** the CVE ID set excludes IDs whose only records are in disabled feeds. Upstream's `GetCveIDs` returns one unmasked union, so the `cve` module reads each enabled feed's CVE-ID column itself, the eight columns `GetCveIDs` reads, named from upstream's model types and tested against `GetCveIDs` (`add-cursor-pagination` O2, D3).
- **CPE lists** (amended 2026-11-25, `speed-up-cpe-matching` O1, D2, D3, D7):
  - **Reads:** a CPE list is matched from the CPE rows with the requested part, vendor and product, in the six CPE-bearing tables of the enabled feeds, read as the read-only role.
  - **Decision per CVE:** verified feeds (NVD, Fortinet, Palo Alto, Cisco) decide first. VulnCheck and JVN rows count only where the CVE has no verified row. Each row is decided with upstream's own `match` and `isSamePartVendorProduct` (go:linkname).
  - **IDs:** only `CVE-` IDs are kept, because upstream's Palo Alto and Cisco tables hold an advisory's own ID where it has no CVE.
  - **Unchanged:** the result is a sorted set like the others, cached, invalidated and paged as above.
- **CPE module lists** (amended 2026-11-26, `add-cpe-module` O1, D5, D6): `listCpeVendorProducts` and `listCpes` page the same way over the `cpe` module's own cache (`internal/source/cpe/lists.go`):
  - **Entries:** the pair set as a fixed entry, and per-pair CPE lists in an LRU of 128. The cache is dropped when `cpe.fetch_meta.LastFetchedAt` changes.
  - **Order:** sorted in Go in byte order: pairs by vendor, then product; CPE entries by `uri`, current before deprecated.
  - **Cursor keys:** join the parts with `\x00`, which PostgreSQL text cannot hold, so key order is tuple order.
  - **Reads:** the sets come from the `cpe` module's narrow reads of go-cpe's `categorized_cpes`, filtered by the enabled feeds' `fetch_type` and matched with `=`. Upstream's own reads do not filter by feed, and match with `LIKE`, where `%`, `_` and `\` are special.
- **Defaults:** 50 for ID lists and 25 for full objects, and the default is also the maximum.
- **MSRC:** no paged endpoint. Both MSRC operations are single-key lookups (`add-msrc-module` O2).

Offset pages shift during a re-ingest. Option 3 would couple us to upstream table layouts, which ADR-003 is meant to avoid.

Option 3's SQL is now used for matching only, not for paging. Matching a large CPE through upstream's per-CVE `Get` took 114 s for `cpe:/o:linux:linux_kernel`. The owner chose SQL over the CPE rows (`speed-up-cpe-matching` O1), which takes 0.42 s. The coupling is bounded:
- the names come from upstream's model types;
- an equivalence test holds the rows to upstream's per-CVE filter (`TestCpeRowsMatchPerCVEPath`).

## Consequences

- Positive: stable pages. Coupling to upstream tables is limited to three kinds of read, each named from upstream's models and each pinned by a test:
  - the eight CVE-ID columns of the masking reads, tested against upstream's own read;
  - the six CPE tables of the CPE lists (`TestCpeTableQueries`, `TestCpeRowsMatchPerCVEPath`);
  - the `cpe` module's reads of go-cpe's `categorized_cpes`: the pairs, the CPEs of one pair, the titles and the CPEs of chosen titles (`TestReadsMatchUpstream`, `TestCpeTableName`; `add-cpe-module` O1).
- Negative: memory grows with the largest set (all CVE IDs); the first request after an ingest pays the sort cost.
- New risks: memory on small machines. Measured 2026-11-25 (`speed-up-cpe-matching` `measurements.md`): about 156 MB in `serve` with every CVE list and seven CPE lists cached, against 6.3 GiB for the ingest itself. First-page latency of large CPE lists is no longer open (Q-010, answered).

  The `cpe` module's caches hold more (`add-cpe-module` `measurements.md`, 2026-11-25): `serve` reaches 379 to 424 MB with every CPE cache built, mostly the 2,093,696 distinct titles that `searchCpes` scores. That is within the owner's 512 MB budget for the CPE caches (`add-cpe-module` O6).

## Validation and reversal trigger

- Cursor-walk test (TEST-012): passes (`TestCursorWalk`, `TestCursorAcrossReload`, 2026-11-25).
- Set sizes after a full ingest (TEST-019), 2026-11-25:
  - 432,430 CVE IDs and 430,284 EUVD advisories, each built in about 2 s on its first request after a load;
  - warm pages in about 1 ms;
  - CPE lists, measured after `speed-up-cpe-matching`:
    - 0.42 s for `cpe:/o:linux:linux_kernel` (22,230 CVEs), which took 114 s on the old per-CVE path;
    - 0.89 s for `cpe:/o:linux:linux_kernel:6.1.10`;
    - 20 to 40 ms for products with a few hundred CVEs.
- The `cpe` module's lists after a full `ingest cpe` (TEST-019, `add-cpe-module` `measurements.md`), 204,421 pairs:
  - `listCpeVendorProducts`: 0.42 s on its first request after a load, about 1 ms warm;
  - `listCpes`: 33 ms first for `linux/linux_kernel`, 111 ms for `vim/vim`, about 1 ms warm.
- Status of the trigger: met neither on memory nor on first-page latency. Q-010 is answered.
- Switch hot endpoints to option 3 if memory or first-page latency is unacceptable on a laptop.
