# Proposal

## Why

Phase 1 has the CVE module without its paged endpoints. FR-003 to FR-005 and the cursor-walk test TEST-012 are the last items of the phase 1 gate (`08-IMPLEMENTATION-ROADMAP.md`, after `sync-docs-defer-ci-gates`). ADR-005, whose page sizes are accepted, has been waiting on this change for the sign-off of its mechanism. The owner gave that sign-off on 2026-11-25 (design, owner decisions).

## What Changes

- **Pagination, shared by every paged operation** (ADR-005, accepted here):
  - requests take `limit` and `cursor`, and responses are `Page<T>` (`items`, `nextCursor`);
  - each operation has a page size that is both the default and the maximum, and a `limit` below 1 or above it is 422;
  - the cursor is opaque, and a malformed cursor is 422;
  - a full walk returns each item once, in a fixed order;
  - a cursor stays usable across a re-ingest;
  - a list reflects the latest load without restarting `serve`.
- **`GET /v1/cves/ids`, `listCveIds`** (FR-003, FR-004): CVE IDs, 50 per page, in numeric order (year, then number). Without `cpe`, it lists every CVE an enabled feed has. With `cpe=<CPE 2.2 URI>`, it lists the CVEs whose enabled-feed records match that CPE.
- **`GET /v1/cves/by-cpe?cpe=`, `listCvesByCpe`** (FR-004): the matching CVEs' details, 25 per page. Each detail keeps only the records that match the CPE.
- **`GET /v1/cves/advisories/{feed}`, `listCveAdvisories`** (FR-005): advisory-to-CVE mappings, 25 per page, for `euvd`, `fortinet`, `paloalto` and `cisco`. A disabled feed answers an empty page. `jvn` and any other value answer 404. That is the owner's answer to Q-003: the JVN advisory list is dropped from the contract, whatever the configuration.
- **The existing CVE rules apply to the new operations**: empty results before the first load (never 5xx), 503 while the database is unreachable, and disabled feeds look empty (BR-002).
- **Measurement:** cache memory and first-request latency after a full ingest, recorded against ADR-005's reversal trigger (TEST-019).

The new list endpoints are listed as new behaviour where `docs/architecture/` does not describe them:
- the CPE format (CPE 2.2 URI);
- the numeric order of CVE IDs;
- the details keeping only the matching records.

## Capabilities

### New Capabilities

- `pagination`: how every paged operation takes `limit` and `cursor`, answers `Page<T>`, walks a set once, and keeps cursors usable across re-ingests. It is cross-cutting: CPE and OVAL reuse it in phase 2.

### Modified Capabilities

- `cve-source`: adds the three CVE list operations, and extends "CVE endpoints before the first load" and "CVE endpoints need the database" to cover them.

## Impact

- **Design IDs:**
  - Implemented: FR-003, FR-004, FR-005 (the feed list changes: JVN is dropped).
  - Kept: BR-002, ADR-003 (own DTOs: `AdvisoryCves`, and `PageString`, `PageCveDetail`, `PageAdvisoryCves`), ADR-004 (nullable arrays, `additionalProperties: true`).
  - Decided: ADR-005 (from Proposed to Accepted), Q-003 (answered No).
  - Run: TEST-012 (implemented); TEST-019 (CVE cache figures added).
  - Pinned: ADR-001 and spike S4 D1 (two more `//go:linkname` upstream helpers, each with a test).
- **Roadmap:** phase 1. This change closes the phase 1 gate's cursor-walk item. The ingest measurement is already done.
- **OpenAPI output:** three new operations and four new schemas (`PageString`, `PageCveDetail`, `PageAdvisoryCves`, `AdvisoryCves`). It is additive: SDKs generated from the current spec keep working. `info.version` stays `0.1.0` until the v0.1.0 tag (`06-ARCHITECTURE.md`).
- **Code:**
  - `internal/source/cve`: store, operations, DTO, linknames.
  - `internal/api`: cursor and `limit` helpers next to `Page[T]`.
  - `api/` regenerated.
  - Integration tests through testcontainers.
- **Out of scope:**
  - CPE 2.3 formatted strings as `cpe` input. They are 422 here; accepting them could be added later without breaking anything.
  - Exposing upstream's per-record match method (exact, rough or vendor-product).
  - Paging for CPE, OVAL and MSRC (phases 2 and 3).
  - Any `docs/` edit. The doc updates this change implies are listed in design.md for its `sync-docs-add-cursor-pagination` follow-up.
