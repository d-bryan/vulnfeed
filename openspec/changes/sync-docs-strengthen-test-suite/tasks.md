# Tasks

Every task is one commit, and each message starts with `sync-docs-strengthen-test-suite:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/`, the review report, code, `deploy/`, `.claude/hooks/` and `api/` stay untouched; of the ADR files, only ADR-001 changes. The owner waived the review stop between this planning and the edits for this run (`CLAUDE.md`, Workflow). Documentation only: no test is written, so each task's check is the one named below. Each edit appends to a cell or adds a sentence, bullet, row or paragraph; it rewrites text only where the design says it is now wrong (TEST-021's expected cell). Table rows keep their column count: compare the row's unescaped `|` count with `git show master:<file>` through a small Python script that reads stdin. Test names are checked with `grep -rn 'func <name>(' internal cmd`.

## 1. `06-ARCHITECTURE.md` and `07-DESIGN-PATTERNS.md` (design D1, D2)

- [x] 1.1 `06`: the new `internal/linkcheck` component row, the shared-package list, the "`serve` drivers" sentence and the store-recovery sentence (design D1). Verify:
  - the new row has the table's five columns (six pipes), and every other row of the components table keeps its pipe count;
  - `Signatures`, `ModuleDir`, `TestLinknameSignatures`, `TestStoreCveRecoversAfterOutage`, `TestStoreCpeRecoversAfterOutage` and `TestServeReadyzRecovers` exist on `master`, and "run go mod download" is in `internal/linkcheck/linkcheck.go`;
  - `git diff` shows one added row and three changed lines (44, 352, 395), each with only text added.
- [x] 1.2 `07`: `internal/linkcheck` in the modular-monolith row (design D2). Verify the row keeps its pipe count and `git diff` changes only that row.

## 2. `08-IMPLEMENTATION-ROADMAP.md` (design D3)

- [x] 2.1 "Update 2026-11-27, `strengthen-test-suite`" after `harden-ingest-fetch`'s. Verify:
  - `git diff` shows only added lines, and the closing estimates paragraph stays last;
  - the decision IDs (O1 B, O2 B) and the review IDs agree with the archived design;
  - the eleven review changes listed in `08` are all under `openspec/changes/archive/`, and `openspec list --json` shows only `harden-e2e-checks` and `review-security-pass` besides this change.

## 3. `09-VALIDATION-PLAN.md` (design D4)

- [x] 3.1 The header: the "database back" clause and the `strengthen-test-suite` sentence. Verify:
  - every test name written exists on `master`;
  - the hook count, 175, matches `make hooks-test`;
  - `git diff` shows only added text on line 3.
- [x] 3.2 TEST-004, TEST-008, TEST-011, TEST-014, TEST-016, TEST-021 and the CI/CD bullet. Verify:
  - each changed row keeps its pipe count, and its status keeps its leading text;
  - `grep -n 'a rename or signature change fails the bump PR' docs/architecture/09-VALIDATION-PLAN.md` finds nothing;
  - every test name written exists on `master`, and the linkname counts (4, 1, 1) match the `//go:linkname` lines in the three `driver.go` files;
  - the other TEST rows are unchanged in `git diff`.

## 4. ADR-001 (design D6)

- [x] 4.1 The "New risks" clause and the "Validation and reversal trigger" sentence. Verify:
  - `git diff` changes only lines 60 and 65, each with only text added;
  - the Status line is unchanged (`git diff` on `- Status:` is empty).

## 5. `CLAUDE.md` and `openspec/config.yaml` (design D7)

- [x] 5.1 `CLAUDE.md`: the hooks row and the "Local environment" bullet with the residual limits, the two from the fourth review included. Verify:
  - the hooks row keeps two columns;
  - `git diff` touches only that row and adds one bullet with its sub-bullets after line 154;
  - each guard behaviour written matches `.claude/hooks/bash-guard.sh` and `lib.sh` (`re_wrapper`, `re_cd`, `ours_args`, `segments`);
  - `make hooks-test` passes.
- [x] 5.2 `openspec/config.yaml`: the sentence in the linkname invariant. Verify that `git diff` shows only that addition and the file still parses (`python3 -I -c` with `yaml.safe_load`, or by eye if PyYAML is absent).

## 6. Final checks

- [ ] 6.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-strengthen-test-suite --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory, and that no other ADR file, `deploy/`, `.claude/hooks/`, `api/` or code file appears.

## Workflow follow-up

- Archive with `openspec archive sync-docs-strengthen-test-suite --yes`, then `openspec validate --specs --strict`. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-strengthen-test-suite` into `master`.
