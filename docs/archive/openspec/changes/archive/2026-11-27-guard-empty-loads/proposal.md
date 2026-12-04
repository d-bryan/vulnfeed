# Proposal

## Why

An upstream fetch that returns nothing is treated as valid content in the `cve` and `cpe` modules. Upstream deletes the feed's rows, inserts none and commits, and the item is recorded `ok` (CR-002, high). This can happen in several ways:
- a changed GHCR artifact layout;
- a `.json` extension that becomes `.json.zst`;
- an empty `vuls.json`.

In each case one run can wipe 2.1M NVD CPE rows, or a whole CVE feed, while `/v1/sources` looks healthy. The `oval` module already refuses this (`add-oval-module` D6, "Empty loads fail"). Its check counts definitions only, though, so a change in Canonical's phrasing would still empty every Ubuntu package and record `ok` (CR-013). ADR-006's driver is "Data must never be lost to a vendor outage" ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md)).

## What Changes

- **CR-002, CPE:** a feed whose fetch yields no CPE fails before `InsertCpes` runs, so the old rows stay and the item is flagged `unavailable`.
- **CR-002, CVE feeds fetched through an iterator or slice** (vulncheck, euvd, cisco, paloalto, fortinet): the yields are counted, and an empty fetch ends with an error, so upstream never commits.
- **CR-002, CVE feeds fetched inside `Insert*`** (nvd, mitre, jvn): the parent rows are counted after the load. A count that drops to zero fails the item. The data cannot be saved in that case, but the status is truthful.
- **CR-013, OVAL:** the D6 check gains a package floor per family. A release whose roots hold definitions but no affected package fails before any write. The per-criterion "Failed to detect patch status" warning is summarised.
- **CR-035, CPE:** the commit check also compares the inserted row count with the fetched count for `nvd` and `vuls`, reporting "inserted X of Y". Its error text is corrected for the case where every row is dropped.
- **CR-030:** the record of the four go-cve `Insert*` functions that do not roll back on a mid-stream error (EUVD, Cisco, Palo Alto, Fortinet) is corrected: the `load.go` comment, the go-cve bump checklist in `CLAUDE.md`, and the archive summary for `sync-docs`. The empty-fetch wrapper yields its error so that this path still never commits.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cve-source`: an empty fetch fails the feed and keeps its rows. For feeds that fetch inside upstream's insert, it fails the feed with a truthful status.
- `cpe-source`: an empty fetch fails the feed and keeps its rows; a partial insert is reported.
- `oval-source`: a release with definitions but no packages fails before any write.
- `msrc-source`: a load in which either file stores no record fails inside MSRC's own transaction and keeps the rows (added by owner decision O3, 2026-11-26).

## Impact

- **Design IDs:** ADR-006, BR-004, NFR-006, FR-010; `add-oval-module` D6 (the precedent), D15 (Ubuntu phrases), O8; `add-cpe-module` D3 and its Risks entry "vuls titles repeated"; `add-cve-module` design (the rollback claim); TEST-011.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), ahead of the final pre-push step. It moves toward "All CI checks green". Its `docs/architecture/` updates go through `sync-docs-guard-empty-loads`.
- **OpenAPI output:** none.
- **Code:** `internal/source/cve/load.go`, `internal/source/cpe/load.go`, `internal/source/oval/{load.go,ubuntu.go}`, `internal/source/msrc/load.go`, their integration tests, and `CLAUDE.md` (the bump checklist).
- **Out of scope:**
  - Saving data for feeds whose fetch happens inside upstream's own insert (nvd, mitre, jvn): this would need an upstream change, which the project does not seek. The status becomes truthful instead.
  - A per-feed minimum-size heuristic beyond "zero" and "fewer than fetched".
- **Owner decisions:**
  - **Decided 2026-11-26:** "empty loads fail" is adopted for `cve` and `cpe`, as D6 did for `oval`. The `cpe-source` wording "replace with the feed's current content" changes accordingly.
  - **Decided 2026-11-26 (design O1 to O3, all as recommended):** CR-013 uses a package floor of "at least one package per release" plus a counted warning, with no threshold. nvd, mitre and jvn get a truthful status only. MSRC is included.
- **Planning:** specs, design and tasks are written when this change starts.
