# Proposal

## Why

Several endpoints answer wrongly in edge cases that real data or a fresh deployment reaches ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md)):
- CVE advisory lists return advisory IDs inside `cveIds`: 267 Cisco and 111 Palo Alto rows (CR-015).
- `/v1/sources` answers 503 on a fresh deployment instead of listing every item `never-loaded`, and it logs nothing (CR-016).
- MSRC `kbIds` are documented "ascending" but sorted as strings (CR-037).
- MSRC's unchanged-commit skip ignores our own code version, so a model bump never reaches stored data while the data commit is unchanged (CR-036).

Two smaller cache and cursor issues are also covered (CR-031, CR-034).

## What Changes

- **CR-015:** `listCveAdvisories` keeps only IDs that match the CVE pattern in `cveIds`, the rule the ID and CPE lists already use. An advisory with no CVE left is either dropped or listed with an empty `cveIds`, per the owner's decision.
- **CR-016:** `/v1/sources` treats a missing status table as "no records", so every item is `never-loaded` or `disabled`, and logs any other read error.
- **CR-031:** the CVE ID and CPE lists filter with the full CVE pattern, so every listed ID is a valid cursor.
- **CR-034:** the CPE cache stamp changes with every committed insert, not only with a fully successful load, and a request holding an older stamp never discards a newer cache.
- **CR-036:** MSRC records the code pin and the schema version next to the data commit, and skips a load only when all three match.
- **CR-037:** MSRC `kbIds` are either sorted numerically or documented as upstream's order. A KB is never listed as superseding itself.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cve-source`: advisory `cveIds` hold CVE IDs only; listed IDs always match the CVE pattern.
- `cpe-source`: the cache follows every committed insert.
- `source-status`: `/v1/sources` before the first ingest.
- `msrc-source`: `kbIds` order and self-exclusion; the skip rule covers the code version.

## Impact

- **Design IDs:** FR-003, FR-005, FR-006, FR-009, FR-011, BR-001, NFR-008, ADR-005; `speed-up-cpe-matching` D7 (which left the advisory lists untouched); `add-msrc-module` O8 (the skip rule, questioned); TEST-012.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), ahead of the final pre-push step. Its `docs/architecture/` updates go through `sync-docs-fix-api-data-edge-cases`.
- **OpenAPI output:** description text only. The `kbIds` and advisory `cveIds` descriptions may be reworded; no schema changes; not breaking. The `info.version` bump is set in design (patch recommended).
- **Code:** `internal/source/cve/{advisories.go,ids.go,cpe_rows.go}`, `internal/status/{endpoint.go,store.go}`, `internal/source/cpe/{lists.go,load.go}`, `internal/source/msrc/{load.go,migrate.go,map.go,dto.go}`, `api/`, tests.
- **Out of scope:** merging data across sources (OOS-003, BR-001); changes to upstream's own sort (none sought).
- **Owner decisions (raised here, settled in design):**
  - CR-015: drop advisories that have no CVE from `listCveAdvisories` (recommended, since the operation maps advisories to CVEs), or list them with an empty `cveIds`.
  - CR-036: extend the MSRC skip rule to the code pin and schema version (recommended); this amends `add-msrc-module` O8.
  - CR-037: sort `kbIds` numerically (recommended), or reword the description to "upstream's order".
- **Planning:** specs, design and tasks are written when this change starts.
