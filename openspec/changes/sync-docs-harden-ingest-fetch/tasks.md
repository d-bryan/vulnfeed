# Tasks

Every task is one commit, and each message starts with `sync-docs-harden-ingest-fetch:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/`, the review report, code, `deploy/`, `.claude/hooks/` and `api/` stay untouched; of the ADR files, only ADR-001 and ADR-007 get a dated note. The owner waived the review stop between this planning and the edits for this run (`CLAUDE.md`, Workflow). Documentation only: no test is written, so each task's check is the one named below. Each edit appends to a cell or adds a sentence, bullet, row or paragraph; it rewrites a sentence only where the design says it is now wrong (the `ingest.http_proxy` comment, the `http-proxy` row's value and the owner-decisions sentence's last clause). Table rows keep their column count: compare the row's unescaped `|` count with `git show master:<file>` through a small Python script that reads stdin.

## 1. `06-ARCHITECTURE.md` (design D1 to D8)

- [x] 1.1 Append the clauses to the `cmd/vulnfeed`, `internal/config`, `internal/ingest`, `internal/source/msrc` and `deploy/` component rows (design D1). Verify:
  - every name written (`TestDefaultGODEBUG`, `tarinsecurepath`, `zipinsecurepath`, `recordBudget`'s 16 MiB, `checkRedirect`, `deploy/tests/full-ingest.sh`) exists on `master` (`grep -rn` over `cmd`, `internal` and `deploy`);
  - each row keeps its column count;
  - `git diff` touches only those five rows.
- [x] 1.2 Trust boundary 1: the four sub-bullets (design D2). Verify:
  - goval's plain-HTTP mirror list for release `1` and the uncapped `io.Copy` in `fetchFileWithUA` are where D2 says, in the module cache at v0.15.3;
  - `git diff` shows only added lines under boundary 1, and boundaries 2 and 3 are unchanged.
- [ ] 1.3 "Configuration" and the release matrix: the rewritten `http_proxy` comment, the `amazon` comment and the Amazon row's addition (design D3, D4). Verify:
  - `grep -n "passed to the upstreams' http-proxy key" docs/architecture/06-ARCHITECTURE.md` finds nothing;
  - the YAML block's keys and values are unchanged in `git diff` (only comments differ);
  - the Amazon row keeps its column count.
- [ ] 1.4 "Database setup": the intro sentence, the `http-proxy` row, the two new rows and the owner-decisions sentence (design D5). Verify:
  - `grep -n 'with `http-proxy` from our config' docs/architecture/06-ARCHITECTURE.md` finds nothing;
  - the `http-proxy` row and both new rows have the table's four columns;
  - the hashed functions named (`fetchFileWithUA`, `fetchFile`, `FetchFromGHCR`, `collectCertLinks`, `fetch`) match the keys in `internal/source/{cve,cpe,oval}/httppaths_test.go`, and the eight git variables match `internal/ingest/upstream.go` `gitEnv` and `Dockerfile:41-48`;
  - `transport_test.go` and `gitenv_test.go` exist in `internal/ingest`.
- [ ] 1.5 "Local deployment": the intro sentence, the `ingest` bullet's figures, the e2e paragraph's fifth run and the "Full real ingests" paragraph (design D7). Verify:
  - the figures (10.17, 8.66, 6.53, 8.71 GiB) match `openspec/changes/archive/2026-11-27-harden-ingest-fetch/measurements.md`;
  - the image tags, the port expression, the volume name, `--keep`, `--down`, `--interval`, the 5 s default and the refusals match `deploy/tests/compose.yaml` and `deploy/tests/full-ingest.sh` (`grep -n`);
  - `grep -n '39 checks in all (38 when' docs/architecture/06-ARCHITECTURE.md` still matches, and no count is changed;
  - `git diff` touches only the intro, the bullet, the e2e sentence and one new paragraph.
- [ ] 1.6 "Security": the three new bullets, the git bullet's addition and the Amazon bullet's addition (design D8). Verify:
  - `git diff` shows only added text in that list;
  - `TestOVALAmazonLinux1Refused`, `TestAmazonLinux1InFileExit2` and `TestDefaultGODEBUG` exist (`grep -rn 'func <name>('`), and the MSRC caps match `internal/source/msrc/fetch.go`.

## 2. `02`, `03`, `04` (design D6)

- [ ] 2.1 `02-REQUIREMENTS.md`: the NFR-003 and NFR-006 additions. Verify:
  - each row keeps its column count;
  - the NFR-003 figures match `measurements.md`;
  - `git diff` touches only those two rows.
- [ ] 2.2 `03-QUALITY-ATTRIBUTES.md` line 10 and `04-DOMAIN-MODEL.md` line 73. Verify:
  - each row keeps its column count;
  - `git diff` shows one added clause in each, and the status column of `03` is unchanged.

## 3. `08` and `09` (design D9)

- [ ] 3.1 `08-IMPLEMENTATION-ROADMAP.md`: "Update 2026-11-27, `harden-ingest-fetch`" after `fix-oval-read-consistency`'s. Verify:
  - `git diff` shows only added lines, and the closing estimates paragraph stays last;
  - the figures and decision IDs agree with the archived design and `measurements.md`.
- [ ] 3.2 `09-VALIDATION-PLAN.md`: the header sentence, TEST-011, TEST-016, TEST-017, TEST-018, TEST-019, the trust-boundary bullet and the "not verified" claim. Verify:
  - every test name written exists on `master` (`grep -rn 'func <name>(' internal cmd`);
  - each changed row keeps its column count, and the statuses keep their leading text;
  - TEST-017's "the script now holds 39 checks, 38 when the host has no non-loopback address" is unchanged;
  - the other TEST rows are unchanged in `git diff`.

## 4. ADRs (design D10)

- [ ] 4.1 The dated notes in ADR-001 (Consequences, after the `fix-oval-read-consistency` note) and ADR-007 (under "**Releases:** listed in config."). Verify:
  - `git diff` shows one added bullet in each file and no other line;
  - neither Status line changes (`git diff` on the `- Status:` lines is empty).

## 5. `CLAUDE.md` and `openspec/config.yaml` (design D11)

- [ ] 5.1 `CLAUDE.md`: the four repo-map rows. Verify:
  - each row keeps two columns;
  - `git diff` touches only those four rows;
  - `make hooks-test` passes.
- [ ] 5.2 `openspec/config.yaml`: the sentence in the upstream-globals invariant. Verify that `git diff` shows only that addition and the file still parses (`python3 -I -c` with `yaml.safe_load`, or by eye if PyYAML is absent).

## 6. Final checks

- [ ] 6.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-harden-ingest-fetch --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory, and that no other ADR file, `deploy/`, `.claude/hooks/` or `api/` file appears.

## Workflow follow-up

- Archive with `openspec archive sync-docs-harden-ingest-fetch --yes`, then `openspec validate --specs --strict`. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-harden-ingest-fetch` into `master`.
