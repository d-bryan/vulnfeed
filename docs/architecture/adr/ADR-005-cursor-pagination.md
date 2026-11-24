# ADR-005: Cursor pagination over cached sorted sets

- Status: Proposed (page sizes accepted; mechanism needs sign-off)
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
- **Requests and responses:** requests take `limit` and `cursor`; responses return `{ "items": [...], "nextCursor": "..." }`. The generic `Page[T]` is named `Page<T>` in the spec, for example `PageCve` (spike S2). `nextCursor` is absent on the last page. `items` is required but may be `null`, because arrays stay nullable (ADR-004).
- **Cursor:** the last sort key, base64url-encoded.
- **Cache:** invalidated when the source's `fetch_meta.LastFetchedAt` changes.
- **Defaults:** 50 for ID lists and 25 for full objects, and the default is also the maximum.
- **MSRC:** uses its own tables, so it paginates in SQL.

Offset pages shift during a re-ingest. Option 3 would couple us to upstream table layouts, which ADR-003 is meant to avoid.

## Consequences

- Positive: stable pages; no upstream schema coupling.
- Negative: memory grows with the largest set (all CVE IDs); the first request after an ingest pays the sort cost.
- New risks: memory on small machines (size TBD).

## Validation and reversal trigger

- Cursor-walk test (TEST-012); measure set sizes after a full ingest (TEST-019).
- Switch hot endpoints to option 3 if memory or first-page latency is unacceptable on a laptop.
