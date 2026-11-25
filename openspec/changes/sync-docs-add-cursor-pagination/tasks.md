# Tasks

Each task edits one file and is committed as `sync-docs-add-cursor-pagination: <step>`. "Verify" names the check that proves it.

## 1. Requirements and questions

- [x] 1.1 `02-REQUIREMENTS.md`:
  - FR-003: numeric order; reference `add-cursor-pagination` and spec `cve-source`.
  - FR-004: CPE 2.2 URI input, 422 otherwise; details keep only the matching records.
  - FR-005: the four feeds; `jvn` and unknown feeds are 404.
  - Q-003: answered No.
  - NFR-003: `serve`'s cache memory.

  Verify: `grep -n "jvn, euvd" docs/architecture/02-REQUIREMENTS.md` returns nothing, and the FR-003 to FR-005 rows name `add-cursor-pagination`.
- [x] 1.2 `10-OPEN-QUESTIONS.md`: Q-003 answered No (2026-11-25); add Q-010 (D3). Verify: Q-010 names `measurements.md` and `speed-up-cpe-matching`.
- [x] 1.3 `03-QUALITY-ATTRIBUTES.md` line 19: the measured cache figures replace the estimate (D4). Verify: the line no longer says "Estimate only".

## 2. ADRs (D2)

- [x] 2.1 `adr/ADR-005-cursor-pagination.md`:
  - Status Accepted, 2026-11-25, `add-cursor-pagination` O1;
  - masking reads, singleflight, LRU of 128 CPE lists;
  - `PageCveDetail`;
  - the validation figures, and the size TBD answered.

  Verify: the Status line reads Accepted, and `grep -c PageCve\\b` finds no example left.
- [ ] 2.2 `adr/ADR-001-embed-upstream-libraries.md`: `candidates` and `filterByCpe` next to `newDB`, with their tests; the narrow per-feed reads under the read-only role. Verify: the consequences name all three helpers.

## 3. Architecture and domain model

- [ ] 3.1 `06-ARCHITECTURE.md`:
  - the `internal/api` row;
  - "CVE operations" for the three list operations;
  - "Pagination (ADR-005)": cursor, order, `limit`, cache, invalidation, CPE matching, JVN;
  - "`serve` drivers": the helpers, and the narrow reads with the `CVE-` rule.

  Verify: each statement is checked against the code at `faba4b1` (`page.go`, `lists.go`, `ids.go`, `cpe.go`, `advisories.go`, `list_api.go`).
- [ ] 3.2 `04-DOMAIN-MODEL.md`: the `Page[T]` example `PageCveDetail`; `AdvisoryCves` ordered by `advisoryId`, with `cveIds` sorted numerically and listed once. Verify: matches `advisories.go`.

## 4. Status files

- [ ] 4.1 `09-VALIDATION-PLAN.md`:
  - the intro line;
  - TEST-012 pass (`TestCursorWalk`, `TestCursorAcrossReload`);
  - TEST-014's list cases;
  - TEST-019's cache figures;
  - the cache-memory unverified claim settled;
  - "database back" for the list operations at unit level.

  Verify: the TEST-012 row says pass, with the test names.
- [ ] 4.2 `08-IMPLEMENTATION-ROADMAP.md`: the update note (D5). Verify: the note says the phase 1 gate is met, and names `speed-up-cpe-matching` as moving no gate.
- [ ] 4.3 `docs/architecture/README.md`: the status line; ADR-005's row Accepted. Verify: no "Proposed" left in the ADR-005 row.

## 5. Repository guidance (D2)

- [ ] 5.1 `CLAUDE.md`: the repo-map rows for `internal/api` and `internal/source/cve`; the invariants on linknamed helpers and the narrow reads. Verify: the repo map names `lists.go`, `ids.go` and `cpe.go`.
- [ ] 5.2 `openspec/config.yaml`: the invariant line on linknamed helpers and the narrow reads. Verify: `openspec validate --all --strict` passes.

## 6. Final checks

- [ ] 6.1 Every figure matches `measurements.md`; only the intended files changed (`git diff --stat master..HEAD` lists the files above and this change's directory). Verify: the diff stat, and a figure-by-figure read.
- [ ] 6.2 `openspec validate --all --strict` and `make check` pass.

## Workflow follow-up

- Archive the change after the owner reviews the docs edits. The archive hook skips `sync-docs-*` changes.
