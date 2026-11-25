# ADR-005: Cursor pagination over cached sorted sets

- Status: Accepted (page sizes 2026-11-24; mechanism signed off by the owner 2026-11-25, `add-cursor-pagination` O1)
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
- **Defaults:** 50 for ID lists and 25 for full objects, and the default is also the maximum.
- **MSRC:** uses its own tables, so it paginates in SQL.

Offset pages shift during a re-ingest. Option 3 would couple us to upstream table layouts, which ADR-003 is meant to avoid.

## Consequences

- Positive: stable pages; coupling to upstream tables limited to the eight CVE-ID columns of the masking reads, named from upstream's models and tested against upstream's own read.
- Negative: memory grows with the largest set (all CVE IDs); the first request after an ingest pays the sort cost.
- New risks: memory on small machines. Measured 2026-11-25 (`add-cursor-pagination` `measurements.md`): about 148 MB in `serve` with every CVE list and two CPE lists cached, against 6.3 GiB for the ingest itself. First-page latency of large CPE lists is the open point (Q-010).

## Validation and reversal trigger

- Cursor-walk test (TEST-012): passes (`TestCursorWalk`, `TestCursorAcrossReload`, 2026-11-25).
- Set sizes after a full ingest (TEST-019), 2026-11-25:
  - 432,430 CVE IDs and 430,284 EUVD advisories, each built in about 2 s on its first request after a load;
  - warm pages in about 1 ms;
  - a CPE list at about 5 ms per candidate CVE, 114 s for `cpe:/o:linux:linux_kernel`.
- Status of the trigger: not met on memory. The large-CPE latency is Q-010; the owner chose SQL over the CPE rows for it (`speed-up-cpe-matching`).
- Switch hot endpoints to option 3 if memory or first-page latency is unacceptable on a laptop.
