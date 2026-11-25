# Tasks

Each task edits one file and is committed as `sync-docs-defer-ci-gates: <step>`. "Verify" names the check that proves it.

## 1. Roadmap (D1, D2, D3, D4)

- [x] 1.1 `08-IMPLEMENTATION-ROADMAP.md` phase 0 row: the gate's "both spec files generated in CI" becomes "both spec files generated, with the spec diff passing locally (`make check`)". Verify: the gate cell no longer mentions CI (the outcome keeps "CI spec diff", the workflow phase 0 delivered).
- [x] 1.2 Phase 1 row: drop "first SDK build from 3.0.3" from the outcome and "five SDKs compile" from the gate. Verify: the phase 1 gate reads full ingest measured plus the cursor-walk test.
- [x] 1.3 Phase 4 row: the outcome adds the SDK-build change (TEST-007 job) and the first CI run of TEST-005, TEST-006, TEST-007 and TEST-020 with the first push. Leave the gate as it is. Verify: all four TEST IDs appear in the row.
- [x] 1.4 Remove the SDK-build change from "Remaining for the phase 1 gate", and add the dated update note `Update 2026-11-25, sync-docs-defer-ci-gates`: what moved, the owner's decision, and that phase 0 is done. Verify: `grep -n "SDK-build" docs/architecture/08-IMPLEMENTATION-ROADMAP.md` shows it only under phase 4 and in the note.

## 2. Roadmap diagram (D2)

- [x] 2.1 `diagrams/roadmap.mmd`: G1 reads "S1, S2, S4 pass or fallbacks chosen; both spec files generated"; G2 reads "full ingest measured; cursor-walk test passes"; P4 adds "first CI run: spec diff, breaking-change diff, SDK compile, additive fields". Verify: `grep -n "CI" docs/architecture/diagrams/roadmap.mmd` matches P0's "CI spec diff" (the job exists) and P4 only, and the node and edge lines are unchanged.

## 3. Validation plan (D4)

- [x] 3.1 `09-VALIDATION-PLAN.md` intro: one sentence saying the CI-typed tests first run with the first push in phase 4. Verify: the intro names TEST-005, TEST-006, TEST-007 and TEST-020.
- [x] 3.2 Status cells of TEST-005, TEST-006, TEST-007 and TEST-020: keep the current state and add "runs with the first push (phase 4)". Verify: four matches for that phrase.
- [x] 3.3 "Claims that are not verified": the Java and Angular compile claim says it is settled by TEST-007 at the first push. Verify: the line names TEST-007.

## 4. Docs index

- [x] 4.1 `docs/architecture/README.md` status line: phase 0 is done, and the CI checks run with the first push in phase 4. Verify: the line no longer says phase 0 waits on TEST-005.

## 5. Final checks

- [x] 5.1 Only the intended files changed: `git diff --stat master` lists the four `docs/architecture/` files and this change's directory, and `CLAUDE.md` and `openspec/config.yaml` still match the docs (neither names these gate items). Verify: the diff stat, and `grep -nE "TEST-00[57]|five SDKs" CLAUDE.md openspec/config.yaml` returns only `openspec/config.yaml` 14, which describes the separate SDK repository, not a gate (no change).
- [x] 5.2 `openspec validate --all --strict` and `make check` pass.

## Workflow follow-up

- Archive the change once the owner has reviewed the docs edits. The archive hook skips `sync-docs-*` changes, so no follow-up is created.
