# Tasks

Every task is one commit, and each message starts with `sync-docs-guard-empty-loads:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/` and the review report stay untouched. The owner waived the review stop between this planning and the edits for this run (`CLAUDE.md`, Workflow). Documentation only: no test is written, so each task's check is the one named below. Each edit appends to a cell or adds a sentence; it does not rewrite what other changes' follow-ups also touch.

## 1. `06-ARCHITECTURE.md` (design D1 to D3)

- [x] 1.1 Append the empty-load clauses to the `internal/source/cve`, `cpe`, `oval` and `msrc` component rows (design D1). Verify:
  - every test and symbol named exists on `master` (`grep -rn 'func TestPackagesFor(' internal`, and the same for each test name written);
  - each row keeps its column count: compare the row's unescaped `|` count with `git show master:docs/architecture/06-ARCHITECTURE.md` through a small Python script that reads stdin;
  - `git diff` touches only those four rows.
- [x] 1.2 In "Database setup", rewrite the `cpe` commit-check sentences (design D2). Verify:
  - `grep -n 'although the fetch returned CPEs' docs/architecture/06-ARCHITECTURE.md` finds nothing;
  - `TestLoadDetectsShortInsert`, `TestFetchStepEmptyFails` and `TestLoadEmptyFetchKeepsRows` exist in `internal/source/cpe`;
  - the two error texts quoted ("no CPEs fetched", "inserted X of Y CPEs") match `errNoCPEs` and `shortInsertError`.
- [x] 1.3 In "Consistency, recovery, security and observability", add the MSRC clause and the new "Empty loads" bullet with its sub-bullets (design D3). Verify:
  - the new bullet sits between the Consistency sub-bullets and Recovery, and the panic sub-bullets are unchanged in `git diff`;
  - the error texts quoted ("no records", "holds no records after the load", "no affected packages loaded") appear in the code (`grep -rn`);
  - `TestLoadIteratorErrorKeepsRows`, `TestLoadEmptyAfterInsertFails`, `TestNonEmpty`, `TestPackagesFor` and `TestUbuntuConvertUnknownPhrase` exist;
  - the four line numbers (`db/rdb.go:916`, `:1428`, `:1523`, `:1185`) match the code's own comment in `internal/source/cve/load.go`.

## 2. ADR-006, `04` and `02` (design D4 to D6)

- [x] 2.1 ADR-006 Consequences: add the dated implementation note (design D6). Verify that the Status line, the Decision and the earlier note are unchanged and that `git diff` shows one added line.
- [x] 2.2 `04-DOMAIN-MODEL.md`: append to the failure cells of the four `ingest` rows and to the BR-004 invariant (design D4). Verify:
  - each table row keeps its column count (stdin script against `git show master:`);
  - `git diff` touches only lines 70 to 73 and the invariant line.
- [x] 2.3 `02-REQUIREMENTS.md`: the NFR-006 measure, the three additions to "Concurrent ingest and serve" and the "Vendor feed missing or frozen" bullet (design D5). Verify:
  - the NFR-006 row keeps its column count;
  - `grep -n 'tx.Rollback' docs/architecture/02-REQUIREMENTS.md` finds the one new sentence;
  - `git diff` touches only NFR-006 and those two bullets.

## 3. `09` and `08` (design D7)

- [x] 3.1 `09-VALIDATION-PLAN.md`: the header sentence, the TEST-011 sentence and the TEST-009 addition. Verify:
  - every test name written exists on `master` (`grep -rn 'func <name>(' internal cmd`);
  - the TEST-009 and TEST-011 rows keep their column counts;
  - the TEST-004 and TEST-017 rows are unchanged in `git diff`.
- [x] 3.2 `08-IMPLEMENTATION-ROADMAP.md`: add "Update 2026-11-27, `guard-empty-loads`" after the `bound-serve-database-access` note. Verify that `git diff` shows only added lines and that the closing estimates paragraph stays last.

## 4. `CLAUDE.md` (design D8)

- [x] 4.1 Append the empty-load checks to the `internal/source/cve/`, `cpe/`, `oval/` and `msrc/` repo-map rows. Verify:
  - each table row keeps two columns (stdin script against `git show master:CLAUDE.md`);
  - the design-invariant paragraphs and the bump checklist are unchanged in `git diff`;
  - `make hooks-test` passes.

## 5. Final checks

- [x] 5.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-guard-empty-loads --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory, and that `git diff master...HEAD -- docs/vulnerability-feed-unified-vulnerability-api-design-package.md docs/architecture/machine-readable docs/reviews` is empty.

## Workflow follow-up

- `/openspec-verify-change sync-docs-guard-empty-loads` if the owner wants it, then archive. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-guard-empty-loads` into `master`.
