# Proposal

## Why

`add-cursor-pagination` measured the first request for a large CPE list at 114 s: `listCveIds?cpe=cpe:/o:linux:linux_kernel`, 22,230 matching CVEs (`openspec/changes/archive/2026-11-25-add-cursor-pagination/measurements.md`). The time goes into reading every candidate CVE's full record, about 60 upstream queries each, only to decide whether one of its CPE rows matches.

On 2026-11-25 the owner compared four fixes and chose this one:
- Redis;
- a higher CPE concurrency;
- warming chosen CPEs after each ingest;
- SQL over the CPE rows.

Redis would not shorten the computation. Concurrency gives about 2× at best, because PostgreSQL is already busy at 8. Warming only hides chosen CPEs.

## What Changes

- **How a CPE list is built.** It reads only the CPE rows with the requested part, vendor and product from the six CPE-bearing tables, joined to their CVE IDs, as the read-only role. It then decides each CVE with upstream's own row-level helpers: `match` (version-aware) and `isSamePartVendorProduct`, reached through `//go:linkname` like `filterByCpe`. Upstream's cross-feed rule is kept: VulnCheck and JVN rows are ignored where a verified feed (NVD, Fortinet, Palo Alto, Cisco) has the same part, vendor and product.
- **Only CVE IDs in CPE lists** (added at apply, owner decision O2): upstream's Palo Alto and Cisco tables keep an advisory's own ID (`PAN-SA-…`, `cisco-sa-…`) in `cve_id` when the advisory has no CVE. Today's CPE lists pass those through: 31 of the 330 `pan-os` IDs. A page that ends on one has a cursor that the CVE-ID check refuses, so the walk stops with 422. CPE lists now keep only `CVE-` IDs, the rule the full `listCveIds` already applies (`ids.go`). The spec already says "the IDs of the CVEs", so this brings the code into line with it.
- **Unchanged:** apart from those non-CVE IDs, which CVEs a CPE lists, their order, `listCvesByCpe`'s details (still `Get` and upstream's filter for the 25 IDs of a page), the cache, and the API. An equivalence test keeps the current per-CVE path as the reference and fails if the two ever differ.
- **Measurement first:** before the new path is built, a task measures the row counts and the per-row `match` cost on a fully loaded database. The change proceeds only if the projected first request is at least 10× faster than 114 s; otherwise it stops for the owner.
- **Measurement after:** the first request for `linux_kernel` and `pan-os` again, with the same result sets as before.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. The CPE lists keep their specified behaviour (`cve-source`, "List CVE IDs by CPE" and "List CVEs by CPE"); only their cost changes. `.openspec.yaml` sets `skip_specs: true`.

## Impact

- **Design IDs:**
  - ADR-005: amended. CPE matching reads upstream's CPE tables, extending the narrow reads the owner accepted for ID masking (`add-cursor-pagination` O2). Option 3, keyset SQL, is used for matching only; paging stays on the cached sorted sets.
  - ADR-001 and spike S4 D1: two more linknamed upstream helpers, each pinned by a test.
  - FR-004: unchanged in behaviour.
  - NFR-003: the `serve` figures.
  - TEST-019: the CPE figures.
- **Roadmap:** phase 1, after its gate items. It moves no gate.
- **OpenAPI output:** none.
- **Code:** `internal/source/cve` (CPE row reads, linknames, matching) and integration tests.
- **Out of scope:**
  - Changing which CVEs match, beyond dropping the non-CVE IDs.
  - Exposing the match method.
  - CPE 2.3 input.
  - Paging for the other sources.
  - Any `docs/` edit. Its `sync-docs-speed-up-cpe-matching` follow-up applies the ADR-005 amendment.
