# Tasks

Every task is one commit, and each message starts with `sync-docs-fix-api-data-edge-cases:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/` and the review report stay untouched. The owner waived the review stop between this planning and the edits for this run (`CLAUDE.md`, Workflow). Documentation only: no test is written, so each task's check is the one named below. Each edit appends to a cell or adds a sentence; it does not rewrite what other changes' follow-ups also touch. Table rows keep their column count: compare the row's unescaped `|` count with `git show master:<file>` through a small Python script that reads stdin.

## 1. `06-ARCHITECTURE.md` (design D1 to D4)

- [x] 1.1 Append the clauses to the `internal/status`, `internal/cache`, `internal/source/cve`, `cpe` and `msrc` component rows (design D1). Verify:
  - every name written (`Stamp`, `cveid.Valid`, `MAX(id)`) exists on `master` (`grep -rn` over `internal`);
  - each row keeps its column count;
  - `git diff` touches only those five rows.
- [x] 1.2 Add the CVE, CPE and MSRC operation clauses and the new "Source status operation" block (design D2). Verify:
  - the new block sits between the OVAL block and "Huma settings", in the form of the other blocks;
  - `git diff` touches only `listCveIds`, `listCveAdvisories`, the CPE never-loaded bullet, `getKbSupersedence` and the new block;
  - `grep -n 'ascending order (O3)' docs/architecture/06-ARCHITECTURE.md` finds nothing.
- [x] 1.3 In "Pagination", extend the Cache bullet; then the "Never loaded" bullet and "The cache stamp" bullet (design D3). Verify:
  - `grep -n 'dropped when `cpe.fetch_meta.LastFetchedAt` changes' docs/architecture/06-ARCHITECTURE.md` finds nothing;
  - the number 8 matches `replacedMax` in `internal/cache/lists.go`;
  - `git diff` touches only those three bullets.
- [x] 1.4 In "MSRC migrations", add the version 2, skip-rule and rollback bullets; append the Consistency clause (design D4). Verify:
  - the migration column names (`code_version`, `schema_version`) match `internal/source/msrc/migrate.go`, and "use a newer vulnfeed" matches its error text;
  - `buildinfo.Unknown` is `"unknown"` (`internal/buildinfo/buildinfo.go`);
  - `git diff` shows only added lines in "MSRC migrations" and one added clause in the Consistency bullet.

## 2. ADR-005, ADR-001, `02` and `04` (design D5, D6)

- [x] 2.1 ADR-005: the dated notes on the Cache, CPE "IDs" and CPE module "Entries" bullets, and the Consequences bullet (design D5). Verify:
  - the Status line, the Decision heading and every untouched bullet are unchanged in `git diff`;
  - `TestListsFollowCommittedInsertOfFailedLoad` exists in `internal/source/cpe`.
- [x] 2.2 ADR-001: the dated parenthetical on the "CPE operations" bullet (design D5). Verify that the Status line and the Decision are unchanged and that `git diff` shows one changed line.
- [x] 2.3 `02-REQUIREMENTS.md`: the FR-003, FR-004, FR-005, FR-009 and FR-011 additions (design D6). Verify:
  - each row keeps its column count;
  - `git diff` touches only those five rows.
- [x] 2.4 `04-DOMAIN-MODEL.md`: the `AdvisoryCves`, `KbSupersedence`, `ingest msrc` and `never-loaded` rows (design D6). Verify:
  - each row keeps its column count;
  - `grep -n 'in ascending order' docs/architecture/04-DOMAIN-MODEL.md` finds nothing in the `KbSupersedence` row.

## 3. `09` and `08` (design D7)

- [x] 3.1 `09-VALIDATION-PLAN.md`: the header sentence and the TEST-012 addition. Verify:
  - every test name written exists on `master` (`grep -rn 'func <name>(' internal cmd`);
  - the TEST-012 row keeps its column count;
  - the TEST-008, TEST-011 and TEST-017 rows are unchanged in `git diff`.
- [x] 3.2 `08-IMPLEMENTATION-ROADMAP.md`: the phase 3 note clause, and "Update 2026-11-27, `fix-api-data-edge-cases`" after the `guard-empty-loads` note. Verify that `git diff` shows only the one appended clause and added lines, and that the closing estimates paragraph stays last.

## 4. `CLAUDE.md` and `openspec/config.yaml` (design D8, D9)

- [ ] 4.1 Update the repo-map rows for the shared-code row, `internal/source/cve/`, `cpe/`, `msrc/` and `internal/status/` (design D8). Verify:
  - the table keeps two columns per row;
  - the design-invariants bullets from tasks 6.2 and 7.3 of the archived change are unchanged;
  - every file named (`map.go`, `migrate.go`, `lists.go`) exists in its module;
  - `make hooks-test` passes.
- [ ] 4.2 `openspec/config.yaml`: the `MAX(id)` clause in the `cpe` invariant (design D9). Verify that `git diff` shows one changed sentence, that the file still parses (`python3 -I -c` with `yaml.safe_load`, or by eye if PyYAML is absent), and that `TestListsFollowCommittedInsertOfFailedLoad` exists.

## 5. Final checks

- [ ] 5.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-fix-api-data-edge-cases --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory.

## Workflow follow-up

- Archive with `openspec archive sync-docs-fix-api-data-edge-cases --yes`, then `openspec validate --specs --strict`. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-fix-api-data-edge-cases` into `master`.
