# Proposal

## Why

`speed-up-cpe-matching` was archived on 2026-11-25 (commit 586527b). It changed how a CPE list is built, the `cve` module's linknamed helpers and the tables `serve` reads, and it answered Q-010. It also fixed a defect it found: CPE lists held advisory IDs that upstream stores in place of CVE IDs. Several parts of `docs/architecture/`, `CLAUDE.md` and `openspec/config.yaml` still describe the old path:
- the per-candidate `Get`;
- the `candidates` linkname;
- 114 s for `linux_kernel`;
- Q-010 open.

This follow-up brings them in line with what was built.

## What Changes

Documentation only. Each item names its design ID, and the evidence is the archived change: `openspec/changes/archive/2026-11-25-speed-up-cpe-matching/` (design D3, D6, D7; `measurements.md`).

- **ADR-005** (`adr/ADR-005-cursor-pagination.md`): an in-place amendment, as `sync-docs-add-cursor-pagination` made for the masking reads.
  - CPE lists are matched from the CPE rows of the six CPE-bearing tables, read as the read-only role, with upstream's row helpers. Paging, the cache and the cursor are unchanged.
  - Option 3, keyset SQL, is used for matching only.
  - Consequences: the upstream-table coupling now also covers the six CPE child tables and their parents.
  - The validation figures: 0.42 s for the first `linux_kernel` request (114 s before); about 156 MB with every list cached.
  - The trigger is not met on memory or on latency.
- **ADR-001** (`adr/ADR-001-embed-upstream-libraries.md`):
  - the linknamed helpers are now `filterByCpe`, `matchRow` (`db.match`) and `samePVP` (`db.isSamePartVendorProduct`); `candidates` is removed;
  - the direct table reads gain the CPE rows;
  - the risk line names `TestCpeRowsMatchPerCVEPath` and `TestCpeTableQueries`.
- **`06-ARCHITECTURE.md`:**
  - list operations: CPE lists hold CVE IDs only;
  - "Pagination (ADR-005)": the "CPE lists" bullet describes the row path, and the "Measured" bullet gets the new figures;
  - "`serve` drivers": the linkname list;
  - "Narrow reads": the CPE-row reads.
- **`02-REQUIREMENTS.md`:**
  - FR-004 acceptance: an advisory's own ID is never listed;
  - NFR-003: `serve`'s figure, about 156 MB.
- **`03-QUALITY-ATTRIBUTES.md`:** the cache paragraph's CPE figures.
- **`08-IMPLEMENTATION-ROADMAP.md`:** a phase 1 update note; `speed-up-cpe-matching` is done, Q-010 is answered, and phases 2 and 3 are next.
- **`09-VALIDATION-PLAN.md`:**
  - TEST-012: `TestCpeListsKeepOnlyCveIDs`;
  - TEST-019: the CPE figures;
  - the intro: what this change ran.
- **`10-OPEN-QUESTIONS.md` Q-010:** answered.
- **`README.md`:** the status line.
- **`CLAUDE.md`:** the `serve` invariant's linkname list and CPE-row reads, and the repo map (`cpe_rows.go`).
- **`openspec/config.yaml`:** the same invariant in `context`.

No item adds or changes behaviour: each records behaviour that is already on the branch the archive commit sits on.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` sets `skip_specs: true`. The `cve-source` requirements already say "the IDs of the CVEs", which D7 brought the code in line with.

## Impact

- **Design IDs:**
  - ADR-005: amended in place; status stays Accepted.
  - ADR-001: consequences.
  - FR-004, NFR-003.
  - Q-010: answered.
  - TEST-012, TEST-019.
  - Roadmap phase 1. No gate moves: phase 1's gate was already met.
- **OpenAPI output:** none. No code changes.
- **Files:**
  - in `docs/architecture/`: `02`, `03`, `06`, `08`, `09`, `10`, `README.md`, ADR-001 and ADR-005;
  - outside it: `CLAUDE.md` and `openspec/config.yaml`.
- **Out of scope:**
  - The frozen package snapshot in `docs/` and `machine-readable/*.json`, which are never edited.
  - Any code or spec change.
  - CPE and OVAL figures, which wait for phase 2.
