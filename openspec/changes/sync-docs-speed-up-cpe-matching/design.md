# Design

## Context

`speed-up-cpe-matching` is archived at `openspec/changes/archive/2026-11-25-speed-up-cpe-matching/`. What it built, from its commits (`git log --oneline --grep '^speed-up-cpe-matching:'`) and its design:

- **CPE lists from the CPE rows** (D2, D3):
  - `internal/source/cve/cpe_rows.go` reads, as the read-only `serve` role, the rows with the requested part, vendor and product from six child tables: `nvd_cpes`, `fortinet_cpes`, `paloalto_products`, `cisco_products`, `vulncheck_cpes` and `jvn_cpes`, each joined to its parent for the CVE ID.
  - Names come from upstream's models through `gorm.io/gorm/schema`.
  - Verified feeds come first. A CVE with any verified row ignores its VulnCheck and JVN rows. Otherwise VulnCheck counts on upstream's `match`, and JVN on `isSamePartVendorProduct`.
  - The rows are streamed, and only per-CVE flags are held.
- **Linknames:**
  - `matchRow` (`db.match`) and `samePVP` (`db.isSamePartVendorProduct`) are added;
  - `candidates` (`(*RDBDriver).getCveIDsByPartVendorProduct`) is removed, with its test;
  - `newDB` and `filterByCpe` stay.

  Verified at go-cve-dictionary v0.16.2, `db/db.go`: `isSamePartVendorProduct` line 139, `match` line 158, `filterCveDetailByCpeURI` line 544.
- **Pages unchanged:** `listCvesByCpe` pages still use `Get` and `filterByCpe` (`eachMatch`), which is also the test oracle (D4).
- **Only CVE IDs in CPE lists** (D7, owner decision O2, taken at apply):
  - upstream's `paloaltos.cve_id` holds an advisory ID in 111 of 601 rows, and `ciscos.cve_id` in 267 of 7,132;
  - CPE lists now skip non-`CVE-` IDs, as the full list already did;
  - the `pan-os` list went from 330 IDs, which broke the cursor walk at page 7, to 299 CVEs walked to the end.
- **Tests:**
  - `TestMatchRowLinkname`, `TestSamePVPLinkname` and `BenchmarkMatchRow` (`driver_test.go`);
  - `TestCpeTableQueries` (`cpe_rows_test.go`);
  - `TestCpeRowsMatchPerCVEPath` and `TestCpeListsKeepOnlyCveIDs` (`cpe_rows_integration_test.go`).
- **Measured** (`measurements.md`, the run after the fix, on an 8-vCPU, 12 GiB Podman machine after a full default `ingest cve` of 1,268 s):

  | Request | First request | Warm | IDs |
  |---|---|---|---|
  | `cpe:/o:linux:linux_kernel` | 0.42 s (114 s before) | 3 ms | 22,230 |
  | `cpe:/o:linux:linux_kernel:6.1.10` | 0.89 s (114 s before) | | 9,998 |
  | `cpe:/o:paloaltonetworks:pan-os` | 0.023 s | | 299 |
  | few-hundred-CVE products | 20 to 40 ms (about 2 s before) | | |

  - **`listCvesByCpe` pages:** 0.18 to 0.19 s warm, unchanged.
  - **`serve` memory:** 6.4 MB fresh, 15.0 MB after seven CPE builds, about 156 MB with every list cached (148 MB before, with two CPE lists).
  - **Equivalence:** every list walked equals the old path's, except the advisory IDs D7 removes.

The docs as they stand on the archive commit are read in full in the proposal's inventory. None of them mentions the `pan-os` count of 330, so D7 changes no figure already in the docs; it adds one fact, to FR-004 and `06`.

## Goals / Non-Goals

**Goals:**
- Every statement in `docs/architecture/`, `CLAUDE.md` and `openspec/config.yaml` about CPE lists, the `cve` module's linknames, its direct table reads, Q-010 and the CPE figures matches the code and `measurements.md`.

**Non-Goals:**
- Code or spec changes.
- The frozen package snapshot and `machine-readable/*.json`.
- CPE and OVAL figures, which come in phase 2.

## Decisions

### Owner decisions

None in this planning.
- The two decisions behind the archived change were taken there: O1, SQL over the CPE rows, and O2, only CVE IDs in CPE lists.
- The ADR-005 amendment was stated in that change's proposal, which the owner reviewed before apply.

### D1. ADR-005 is amended in place, not superseded

- **Checked against every accepted ADR:**
  - **ADR-005:** its decision is option 1, sorted sets cached in memory with a keyset cursor, and that still holds. The CPE rows decide which IDs go into a set; the set is still built once, cached in the LRU, invalidated on `fetch_meta` and paged by cursor.
  - **ADR-005's coupling:** its rationale rejected option 3 for coupling to upstream table layouts. `add-cursor-pagination` O2 already accepted narrow reads of eight columns for masking, and `sync-docs-add-cursor-pagination` recorded that as an in-place amendment. This change extends the same kind of read to the CPE tables, which the owner chose (O1). The amendment says plainly that option 3 is now used for matching only, and what the coupling covers.
  - **ADR-003:** about our DTOs and the contract. Not touched: no upstream struct leaves the module, and the OpenAPI output is unchanged.
  - **ADR-001:** linknames inside the owning module, pinned by tests. Kept: `matchRow` and `samePVP` follow the `filterByCpe` pattern.
  - **ADR-002, ADR-004, ADR-006, ADR-008:** not touched.
  - **ADR-007:** proposed, not touched.
- **Why not a superseding ADR:** no accepted ADR is contradicted, so none is needed. ADR-005's Status line stays "Accepted", and the amendment cites `speed-up-cpe-matching` O1, D2, D3 and D7.

### D2. Figures come from the post-fix run

Every figure is taken from `measurements.md`, section "After the fix (task 3.3)", rounded as the existing docs round:
- 0.42 s for `linux_kernel`;
- under 1 s for its versioned request;
- tens of milliseconds for small products;
- about 156 MB with every list cached.

The old figures (114 s, 5 ms per candidate) stay only where a sentence compares the two.

### D3. Q-010 is answered

- Q-010 moves to the answered form the other rows use: **Answered 2026-11-25** (`speed-up-cpe-matching`).
- The answer: 114 s was not acceptable. The first request for `linux_kernel` now takes 0.42 s and versioned requests under 1 s, so the question no longer arises.
- ADR-005's "Validation and reversal trigger" says the trigger is met neither on memory nor on latency.

### D4. Wording of the linkname and table-read invariants

The same facts go into `CLAUDE.md` (the `serve` invariant and the repo map row for `internal/source/cve/`), `openspec/config.yaml` (`context`), ADR-001 and `06-ARCHITECTURE.md`:
- the `cve` module linknames `newDB`, `filterByCpe`, `matchRow` and `samePVP`, each with its own test;
- it reads upstream tables directly in two places:
  - the CVE-ID columns of `GetCveIDs` (`ids.go`);
  - the six CPE tables (`cpe_rows.go`; `TestCpeTableQueries`, `TestCpeRowsMatchPerCVEPath`);
- check both on every upstream bump.

### D5. Items that need no change

- `04-DOMAIN-MODEL.md`: no DTO changed.
- FR-003 and FR-005: the full ID list and the advisory lists are unchanged.
- BR-002: disabled feeds are still masked; their tables are simply not read.
- TEST-014: its list cases are unchanged; `TestCpeListsOnFixtures` still passes.
- `machine-readable/*.json`: never updated (`sync-docs-catch-up` D7).

## Risks / Trade-offs

- [Figures copied wrongly from `measurements.md`] → Each task names its source line, and the final task greps the changed files for the old figures (`114 s`, `5 ms per`, `candidates`) outside comparisons.
- [The amendment reads as a quiet reversal of ADR-005's rejection of option 3] → The amendment states the scope (matching only), the reason (owner decision O1), and the tests that catch upstream table renames.

## Open Questions

- Q-010: answered by this documentation update (D3).
- No new questions.
