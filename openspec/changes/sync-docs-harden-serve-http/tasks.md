# Tasks

Every task is one commit, and each message starts with `sync-docs-harden-serve-http:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/`, the review report, code, `deploy/` and `api/` stay untouched. The owner waived the review stop between this planning and the edits for this run (`CLAUDE.md`, Workflow). Documentation only: no test is written, so each task's check is the one named below. Each edit appends to a cell or adds a sentence or bullet; it rewrites a sentence only where the design says it is now wrong (the e2e count in 1.5). Table rows keep their column count: compare the row's unescaped `|` count with `git show master:<file>` through a small Python script that reads stdin.

## 1. `06-ARCHITECTURE.md` (design D1 to D5)

- [x] 1.1 Append the clauses to the `cmd/vulnfeed`, `internal/api`, `internal/config` and `internal/source/cpe` component rows (design D1). Verify:
  - every name written (`CheckHost`, `host.go`, `hostList`, `searchSlots`, `errNoEntries`, `limits`) exists on `master` (`grep -rn` over `cmd` and `internal`);
  - each row keeps its column count;
  - `git diff` touches only those four rows.
- [x] 1.2 Trust boundary 2, the Security bullet and the Observability list (design D2). Verify:
  - the log strings written (`refused a request for an unlisted host`, `shutdown ran out of time; closing the remaining connections`, `shutdown forced by a second signal; closing the remaining connections`) match `internal/api/host.go` and `cmd/vulnfeed/serve.go` exactly;
  - the 120 s, 60 s, 64 KiB and 10 s values match `serve.go`;
  - `git diff` touches only boundary 2, one new bullet in Security and the `serve` list of Observability.
- [x] 1.3 The `getCvesBatch`, `listCpes` and `searchCpes` clauses of the operation blocks (design D3). Verify:
  - `searchSlots` 2, `searchWait` 2 s, `retryAfter` "1", `maxLength` 255 and `rankCheckEvery` 4096 match `internal/source/cpe`;
  - the four statuses match `internal/source/cve/api.go` and `api/openapi-3.0.yaml`;
  - `git diff` touches only those three bullets and the one new paragraph, and "Huma settings" is unchanged.
- [x] 1.4 The "Configuration" sentence and YAML line, and the "Search gate" bullet in "Serve's connection bounds" (design D4). Verify:
  - `allowed_hosts` and `VULNFEED_SERVER_ALLOWED_HOSTS` match `internal/config/config.go` and `deploy/config.yaml`;
  - 4 matches `db.PoolConns` (`grep -rn 'PoolConns' internal/db`) and the 44 ceiling is unchanged;
  - `git diff` shows only added text in those places.
- [x] 1.5 "Local deployment": the Host check bullet under "Settings file", and the e2e paragraph (design D5). Verify:
  - `grep -c '^\s*check ' deploy/e2e.sh` prints 39 and the address check is the one under `if [ -n "$addr" ]`;
  - `grep -n '38 checks in all' docs/architecture/06-ARCHITECTURE.md` finds nothing;
  - `git diff` touches only the new bullet, the count sentence, the commit clause and the settings-file bullet of the e2e list.

## 2. ADR-008, ADR-005, `02` and `04` (design D6, D7)

- [x] 2.1 ADR-008: the dated implementation note in Consequences (design D6). Verify that the Status line, the Decision heading and every other line are unchanged in `git diff`, which shows one added bullet.
- [x] 2.2 ADR-005: the dated note on the `cpe` module "Entries" bullet (design D6). Verify:
  - the Status line, the Decision heading and every untouched bullet are unchanged in `git diff`;
  - `TestEmptyPairListNotCached` exists in `internal/source/cpe/lists_test.go`.
- [x] 2.3 `02-REQUIREMENTS.md`: the FR-002, FR-006, FR-013 and NFR-005 additions and the "Concurrent serve load" clause (design D7). Verify:
  - each row keeps its column count;
  - `git diff` touches only those four rows and one bullet.
- [x] 2.4 `04-DOMAIN-MODEL.md`: the `CpeVendorProduct` and `serve` request rows (design D7). Verify that each row keeps its column count and `git diff` touches only those two rows.

## 3. `09` and `08` (design D8)

- [x] 3.1 `09-VALIDATION-PLAN.md`: the header sentence, and the TEST-005, TEST-006, TEST-017 and TEST-018 additions. Verify:
  - every test name written exists on `master` (`grep -rn 'func <name>(' internal cmd`);
  - each changed row keeps its column count;
  - TEST-006's status still begins `not-run`;
  - the other TEST rows are unchanged in `git diff`.
- [x] 3.2 `08-IMPLEMENTATION-ROADMAP.md`: "Update 2026-11-27, `harden-serve-http`" after the `fix-api-data-edge-cases` note. Verify that `git diff` shows only added lines and that the closing estimates paragraph stays last.

## 4. `CLAUDE.md` and `openspec/config.yaml` (design D9)

- [ ] 4.1 Update the repo-map rows for `cmd/vulnfeed/`, `internal/api/…`, `internal/source/cpe/` and `Dockerfile, deploy/`, and the loopback design invariant. Verify:
  - the table keeps two columns per row;
  - every file named (`serve.go`, `host.go`, `api.go`, `lists.go`) exists in its place;
  - the other design-invariant bullets are unchanged in `git diff`;
  - `make hooks-test` passes.
- [ ] 4.2 `openspec/config.yaml`: the Host check clause in the loopback invariant. Verify that `git diff` shows one changed sentence and that the file still parses (`python3 -I -c` with `yaml.safe_load`, or by eye if PyYAML is absent).

## 5. Final checks

- [ ] 5.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-harden-serve-http --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory.

## Workflow follow-up

- Archive with `openspec archive sync-docs-harden-serve-http --yes`, then `openspec validate --specs --strict`. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-harden-serve-http` into `master`.
