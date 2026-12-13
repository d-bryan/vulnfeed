# Tasks

Every task is one commit, and each message starts with `sync-docs-fix-integration-test-budget:`. Only the two `docs/architecture/` files named below are edited. The frozen package snapshot, `machine-readable/` and the review report stay untouched. The edits start only after the owner has reviewed this planning (`CLAUDE.md`, Workflow).

## 1. `09-VALIDATION-PLAN.md`

- [x] 1.1 In the intro paragraph, replace the sentence that begins "A full `make test-integration` stops at `internal/source/msrc`", together with the "Nothing else here has been run yet." that follows it, as design D1 says. Name:
  - `fix-integration-test-budget` (2026-11-26; review CR-011, CR-028);
  - the explicit `-timeout 15m`;
  - the 55 s pass;
  - `oversized_file` at 0.94 s under `-race` (about 1,274 s before) at a 1 MiB test cap;
  - no leaked container on a failed start.

  Leave the CI-typed-tests sentence unchanged. Verify:
  - `grep -c 'test-budget defect' docs/architecture/09-VALIDATION-PLAN.md` prints 0;
  - the new sentence names `fix-integration-test-budget` and `-timeout 15m`;
  - the CI-typed-tests sentence is byte-identical to before (`git diff` shows it only as context).
- [x] 1.2 In the TEST-011 row, after the MSRC clause that ends "(`internal/source/msrc` `TestLoadFailureKeepsRows`)", add that the oversized case runs at a 1 MiB test cap and that `TestDownloadLimits` still drives the 1 GiB production cap (design D2). Verify:
  - the row's status cell is unchanged;
  - `git diff` shows only that clause added in the row;
  - the trust-boundary line ("64 MiB compressed, 1 GiB decompressed") is untouched.

## 2. `08-IMPLEMENTATION-ROADMAP.md`

- [x] 2.1 After the `add-oval-module` update note, add "Update 2026-11-26, phase 4 starts (full code review, `fix-integration-test-budget`):", with the bullets of design D3:
  - the review and its counts;
  - the eleven changes, with the extended `harden-e2e-checks` and `review-security-pass` still the final step, in that order;
  - the owner's order;
  - `fix-integration-test-budget` done, with `make test-integration` passing in 55 s;
  - the LICENSE/NOTICE overlap with `harden-deployment-config`, and the phase-row items not yet proposed;
  - no gate moved.

  Leave the phase 4 row and earlier notes unchanged. Verify:
  - `git diff` shows only added lines in `08`;
  - every change name in the note appears in `openspec list --json` on `master`, or is `fix-integration-test-budget` (archived);
  - the counts match the review report §1 (57; 2 high, 20 medium).

## 3. Final checks

- [x] 3.1 Final checks, verified by each command exiting 0:
  - `make check` (the `protected-paths` hook allows `docs/architecture/` on this `sync-docs-*` branch);
  - `openspec validate sync-docs-fix-integration-test-budget --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the two `docs/architecture/` files and this change's directory. As with the feature change, `validate --all --strict` also reports the proposal-only hardening changes, whose specs are not written yet; that is expected.

## Workflow follow-up

- `/openspec-verify-change sync-docs-fix-integration-test-budget`, then archive. The archive hook skips `sync-docs-*` archives, so no further follow-up is created.
- The owner merges `sync-docs-fix-integration-test-budget` into `master`.
