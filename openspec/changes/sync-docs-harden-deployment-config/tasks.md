# Tasks

Every task is one commit, and each message starts with `sync-docs-harden-deployment-config:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/`, the review report, every ADR file, code, `deploy/`, `third_party/` and `api/` stay untouched. The owner waived the review stop between this planning and the edits for this run (`CLAUDE.md`, Workflow). Documentation only: no test is written, so each task's check is the one named below. Each edit appends to a cell or adds a sentence or bullet; it rewrites a sentence only where the design says it is now wrong (none is). Table rows keep their column count: compare the row's unescaped `|` count with `git show master:<file>` through a small Python script that reads stdin.

## 1. `06-ARCHITECTURE.md` (design D1 to D6)

- [x] 1.1 Append the clauses to the `deploy/` and `third_party/` component rows (design D1). Verify:
  - every name written (`TestThirdPartyLicences`, `TestCopiedFilesCarryNotice`, `/usr/share/doc/vulnfeed/third_party`) exists on `master` (`grep -rn` over `internal` and `Dockerfile`);
  - each row keeps its column count;
  - `git diff` touches only those two rows.
- [x] 1.2 The "Roles" additions: the clause at the end of the paragraph at line 290 and the new "Passwords and re-runs" paragraph (design D2). Verify:
  - the five `SET` names, `\getenv`, both variable names and the three test names match `deploy/sql/roles.sql` and `internal/db/roles_integration_test.go` (`grep -n`);
  - `git diff` shows only added text there, and the SQL block and line 278 are unchanged.
- [x] 1.3 The `sslmode` comment in the "Configuration" YAML block (design D3). Verify:
  - `git diff` shows one added comment line, and the block's keys and values are unchanged;
  - the sentence agrees with `deploy/README.md` ("With your own PostgreSQL 18", step 2).
- [ ] 1.4 The `cpe` "Memory" bullet under "Pagination" (design D4). Verify:
  - the figures 169, 177, 504, 528 match `openspec/changes/archive/2026-11-27-harden-deployment-config/measurements.md`;
  - `git diff` shows only added text on that bullet.
- [ ] 1.5 "Local deployment": the two service rows, the "Container settings" paragraph, the "Licences" bullet under "Images" and the e2e paragraph's fourth run (design D5). Verify:
  - `GOMEMLIMIT`, `VULNFEED_SERVE_GOMEMLIMIT`, `read_only`, `security_opt` and `cap_drop` match `deploy/compose.yaml`, and the two `COPY` lines match `Dockerfile:30,57` (`grep -n`);
  - each service row keeps its column count;
  - `grep -n '39 checks in all (38 when' docs/architecture/06-ARCHITECTURE.md` matches (the correction, D10, is committed first), and no other count is changed;
  - `git diff` touches only the two rows, one new paragraph, one new bullet and the e2e sentence.
- [ ] 1.6 "Security": the three new bullets and the "Licences are bundled." sentence (design D6). Verify:
  - `git diff` shows only added text in that list;
  - the paths and the licence statement agree with `third_party/` and `Dockerfile`.

## 2. `02`, `03` (design D7, D8)

- [ ] 2.1 `02-REQUIREMENTS.md`: the NFR-003, NFR-005 and CON-004 additions (design D7). Verify:
  - each row keeps its column count;
  - the NFR-003 figures match `measurements.md`;
  - `git diff` touches only those three rows, and NFR-004 is unchanged.
- [ ] 2.2 `03-QUALITY-ATTRIBUTES.md`: the pointer sentence on line 25 (design D8). Verify that `git diff` shows one added sentence and the NFR table rows are unchanged.

## 3. `08` and `09` (design D9)

- [ ] 3.1 `08-IMPLEMENTATION-ROADMAP.md`: the phase 4 row's "(done ...)" and "Update 2026-11-27, `harden-deployment-config`" after `harden-serve-http`'s. Verify:
  - the phase 4 row keeps its column count;
  - the timeouts written (20, 20, 30, 45, 15, 10) match `.github/workflows/ci.yml`;
  - `git diff` shows only added lines apart from the row's one clause, and the closing estimates paragraph stays last.
- [ ] 3.2 `09-VALIDATION-PLAN.md`: the header sentence, and the TEST-004, TEST-017, TEST-018 and TEST-019 additions. Verify:
  - every test name written exists on `master` (`grep -rn 'func <name>(' internal cmd`);
  - each changed row keeps its column count;
  - TEST-017's "39 checks, 38 when the host has no non-loopback address" (D10) is unchanged by this task, and TEST-019 still ends with a status that begins with the earlier text;
  - the other TEST rows are unchanged in `git diff`.

## 4. `CLAUDE.md` and `openspec/config.yaml` (design D9)

- [ ] 4.1 `CLAUDE.md`: the `Dockerfile, deploy/` row and the new design-invariant bullet. Verify:
  - the table keeps two columns per row;
  - the other design-invariant bullets are unchanged in `git diff`;
  - `make hooks-test` passes.
- [ ] 4.2 `openspec/config.yaml`: the sentence in the distroless invariant. Verify that `git diff` shows only that addition and the file still parses (`python3 -I -c` with `yaml.safe_load`, or by eye if PyYAML is absent).

## 5. Final checks

- [ ] 5.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-harden-deployment-config --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory, and that no ADR file, `deploy/`, `third_party/` or `api/` file appears.

## Workflow follow-up

- Archive with `openspec archive sync-docs-harden-deployment-config --yes`, then `openspec validate --specs --strict`. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-harden-deployment-config` into `master`.
