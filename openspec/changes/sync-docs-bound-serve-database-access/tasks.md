# Tasks

Every task is one commit, and each message starts with `sync-docs-bound-serve-database-access:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/` and the review report stay untouched. The edits start only after the owner has reviewed this planning (`CLAUDE.md`, Workflow). Documentation only: no test is written, so each task's check is the one named below.

## 1. `06-ARCHITECTURE.md` (design D1 to D5)

- [x] 1.1 Update the `internal/db`, `internal/api` and `internal/source/cve` component rows (design D1). Verify:
  - every name added (`IsOverloaded`, `ServeDSN`, `Do`, `DriverCalls`, `PoolConfig`, `PoolConns`, `recovered`) exists in the code at `149d387` (`grep -rn` over `internal`);
  - each row keeps its column count.
- [x] 1.2 Add the overload (503, WARN) and cancelled-request (499, DEBUG) lines to the CVE, CPE, MSRC and OVAL error lists. Add the stamp rule for a missing table after the first load to the CVE and CPE lists (design D2). Verify:
  - `git diff` touches only those lists;
  - the MSRC and OVAL 42P01 lines are unchanged.
- [x] 1.3 Add the `connect_timeout` comment to the `database:` block (design D3). Verify that the YAML block still parses: `python3 -I -c` with `yaml.safe_load` on the extracted block, or by eye if PyYAML is absent.
- [x] 1.4 In "Database setup", append the two `ALTER ROLE` statements and their sentence to the roles recipe, and rewrite the store paragraph's bound sentence (design D4). Verify:
  - `grep -n 'no connection limit' docs/architecture/06-ARCHITECTURE.md` finds nothing;
  - the two statements match `deploy/sql/roles.sql:34-35` character for character.
- [x] 1.5 "Local deployment": add the role-limits sentence and update the e2e date and commit. In the closing section, add the Security and Observability lines (design D5). Verify that the e2e line names `5be0e54` and 2026-11-27, and that the check count is unchanged.

## 2. ADR-002, `02` and `04` (design D6)

- [x] 2.1 ADR-002 Consequences: add the dated implementation note on the bounded pools. Verify that the Status line and the Decision section are unchanged and that `git diff` shows one added line.
- [x] 2.2 `02-REQUIREMENTS.md`: add the "Concurrent serve load" bullet to the race cases. Verify that no table row changes in `git diff`.
- [ ] 2.3 `04-DOMAIN-MODEL.md`: the `serve` request row's failure cell (design D6). Verify that the row keeps its column count.

## 3. `09` and `08` (design D7)

- [ ] 3.1 `09-VALIDATION-PLAN.md`: add the header sentence for `bound-serve-database-access` and the TEST-004 status addition. Verify:
  - `grep -rn 'func TestRolesScript' internal` finds the test;
  - the row keeps its column count;
  - the TEST-017 row is unchanged.
- [ ] 3.2 `08-IMPLEMENTATION-ROADMAP.md`: add "Update 2026-11-27, `bound-serve-database-access`" after the `harden-ingest-runs` note. Verify that `git diff` shows only added lines and that the closing estimates paragraph stays last.

## 4. `CLAUDE.md` (design D8)

- [ ] 4.1 Update the repo-map rows for `internal/db/`, `internal/api/` and `internal/source/cve/`. Verify:
  - the table keeps two columns per row;
  - the design-invariants bullet from task 9.1 of the archived change is unchanged;
  - `make hooks-test` passes.

## 5. Final checks

- [ ] 5.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-bound-serve-database-access --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory.

## Workflow follow-up

- `/openspec-verify-change sync-docs-bound-serve-database-access`, then archive. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-bound-serve-database-access` into `master`.
