# Design

## Context

See proposal.md (Why). The sources, in order:
1. `openspec/changes/archive/2026-11-25-add-cursor-pagination/design.md`: D9, including "Added after apply (task 12.2)", plus its Open Questions.
2. That change's `measurements.md`.
3. The code at `faba4b1`: `internal/api/page.go`, and in `internal/source/cve` the files `lists.go`, `ids.go`, `cpe.go`, `advisories.go`, `order.go`, `list_api.go` and `driver.go`.
4. The main specs `pagination` and `cve-source`, synced at archive.

## Goals / Non-Goals

**Goals:**
- Every doc item in the proposal matches the code and specs at `faba4b1`.
- The owner's recorded decisions appear where the docs keep decisions: ADR status lines, the Q tables, requirement rows.

**Non-Goals:**
- Describing `speed-up-cpe-matching`, which is planned but not built.
- Rewriting sections the change did not touch.

## Decisions

### Owner decisions taken

None in this change. Every item records something built, or a decision the owner already took in `add-cursor-pagination`: O1 (ADR-005 accepted), O2 (narrow per-feed reads), O3 (linknamed CPE helpers), O4 (Q-003 No), and the CPE-latency direction of 2026-11-25.

### D1. Writing style and placement

As in the earlier `sync-docs-*` changes:
- each row or section is edited in place;
- status lines carry the date and the change name;
- a dated update note goes under the roadmap table;
- earlier notes stay as history.

### D2. Where the linknamed helpers are recorded

In ADR-001's consequences, which already name `newDB`, and in `06-ARCHITECTURE.md` "`serve` drivers", which describes how `serve` reaches upstream. The precedent is `sync-docs-add-cve-module`, which put `newDB` in both. The invariant lines in `CLAUDE.md` and `openspec/config.yaml` list all three helpers (`newDB`, `candidates`, `filterByCpe`), so a later bump review sees them in one place.

### D3. Q-010: the large-CPE first request

A new row in `10-OPEN-QUESTIONS.md`: "Is a 114 s first request acceptable for the largest CPE lists (`cpe:/o:linux:linux_kernel`, 22,230 CVEs)?" It records:
- the evidence (`measurements.md`);
- the owner's chosen direction (SQL over the CPE rows, `speed-up-cpe-matching`, 2026-11-25);
- that it stays open until that change measures the result.

The ID is the next free one; Q-009 is the highest.

### D4. Figures

They are copied from `measurements.md` with their date and machine, rounded as written there:
- 432,430 IDs, built in about 2 s;
- EUVD: 430,284 advisories, about 2 s;
- `serve` at about 148 MB with every list cached;
- a CPE list at about 5 ms per candidate, so 114 s for `linux_kernel`;
- warm requests at about 1 ms.

The `CVE-` prefix rule on every feed's narrow read is recorded next to the reads, since upstream applies it to EUVD only.

### D5. Phase 1 status

Both phase 1 gate items are now met: the full ingest was measured (TEST-019, `add-cve-module`), and the cursor walk passes (TEST-012). The SDK compile moved to phase 4 (`sync-docs-defer-ci-gates`). The roadmap note says phase 1's gate is met, and that `speed-up-cpe-matching` follows as a phase 1 improvement that moves no gate. Phase 2 and phase 3 are next.

## Risks / Trade-offs

- [A figure drifts from `measurements.md`] → Task 6.1 checks every number against the file.
- [Q-010's status goes stale once `speed-up-cpe-matching` is measured] → That change's own `sync-docs-*` follow-up answers it.

## Migration Plan

Docs only. Rollback: revert the change's commits.

## Open Questions

None new. Q-010 is added here (D3).
