# Tasks

Every task is one commit, and each message starts with `sync-docs-harden-ingest-runs:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/` and the review report stay untouched. The edits start only after the owner has reviewed this planning (`CLAUDE.md`, Workflow).

## 1. `06-ARCHITECTURE.md` and the ingest diagram (design D1, D2)

- [x] 1.1 Update the `ingest` subcommand row and the `internal/ingest` and `internal/db` component rows (design D1). Verify:
  - `grep -n 'keeps the stored one when a load fails' docs/architecture/06-ARCHITECTURE.md` finds nothing;
  - every name added (`Result.Stopped`, `PrepareLockKeys`, `AdvisoryLockNamespace`, `idle_session_timeout`, `newRedactors`) exists in the code at `ba0b67d` (`grep`);
  - each table row keeps its column count.
- [x] 1.2 In "Database setup", add the preparation lock to the `Prepare` paragraph. Rewrite the status-table paragraph: the version is kept on every failure and absent before the first success (O2), and the last error is stored without the database location (O1). Verify:
  - `grep -n 'for `msrc`, the data commit it loaded, kept when a load fails' docs/architecture/06-ARCHITECTURE.md` finds nothing;
  - the SQL block is unchanged.
- [x] 1.3 In "Consistency, recovery, security and observability" (design D1), add:
  - the two panic caveats to Consistency, with the pinned go-cpe and goval citations;
  - the `lastError` redaction to Security;
  - the `stack` attribute and the stopped-source ERROR line to Observability.

  Verify that the cited upstream lines match the pinned module source: `sed -n '296,304p'` of go-cpe-dictionary v0.10.0 `db/rdb.go` and `sed -n '421p'` of goval-dictionary v0.15.3 `db/rdb.go` in the module cache.
- [x] 1.4 Update `diagrams/ingest-flow.mmd` as design D2 describes. Verify that it parses as Mermaid `flowchart TD`: every node id is defined once and every edge names defined nodes. Check by eye, or with `npx -y @mermaid-js/mermaid-cli@11.4.2 -i docs/architecture/diagrams/ingest-flow.mmd -o /tmp/ingest-flow.svg` if that runs locally (11.4.2 is published on npm, checked with `npm view` on 2026-11-26).

## 2. `04` and `02` (design D3)

- [x] 2.1 `04-DOMAIN-MODEL.md`: the `SourceStatus` note (O2, O1) and the `ingest all` failure cell. Verify:
  - both rows keep their column count;
  - `grep -n 'kept when a load fails, and the upstream library version for the other sources' docs/architecture/04-DOMAIN-MODEL.md` finds nothing.
- [ ] 2.2 `02-REQUIREMENTS.md`: FR-010 notes (no configured item; stopped source), the NFR-006 measure (panic), and the concurrent-ingest race bullet. Verify:
  - the FR-010 and NFR-006 rows keep their column count, and their Status and Source columns are unchanged;
  - `git diff` touches only those three places.

## 3. `09`, `10`, ADR-006, `08` (design D4 to D6)

- [ ] 3.1 `09-VALIDATION-PLAN.md`: the header sentence for `harden-ingest-runs`, and the TEST-011 and TEST-016 status additions (test names, CR-006 and CR-027 reproduced, the go-cpe caveat). Verify:
  - each test name exists: `grep -rn 'func TestRunRecoversPanic\|func TestIngestPanicExit3\|func TestRunUnrecordedOutcomeContinues\|func TestLockSurvivesIdleSessionTimeout\|func TestRunStopsWhenSessionLost\|func TestIngestAllSourceStopsOthersRun\|func TestPrepareConcurrent' internal cmd` finds all seven;
  - both rows keep their column count.
- [ ] 3.2 `10-OPEN-QUESTIONS.md` Q-002: append the stopped-source note. Verify that the answer's values (3, 1) and the row's other cells are unchanged in `git diff`.
- [ ] 3.3 ADR-006 Consequences: add the dated implementation note (panic is an item failure; upstream goroutines stay fatal; the go-cpe partial-commit caveat). Verify that the Status line and the Decision section are unchanged and that `git diff` shows one added line.
- [ ] 3.4 `08-IMPLEMENTATION-ROADMAP.md`: add "Update 2026-11-26, `harden-ingest-runs`" after the `lift-shared-module-code` note (design D6). Verify that `git diff` shows only added lines and that the closing estimates paragraph stays last.

## 4. `CLAUDE.md` (design D7)

- [ ] 4.1 Update the repo-map rows for `internal/ingest/` and `internal/db/`. Verify:
  - `grep -n 'keeps it on failure (`msrc`)' CLAUDE.md` finds nothing;
  - the table keeps two columns per row;
  - `make hooks-test` passes.

## 5. Final checks

- [ ] 5.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-harden-ingest-runs --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory.

## Workflow follow-up

- `/openspec-verify-change sync-docs-harden-ingest-runs`, then archive. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-harden-ingest-runs` into `master`.
