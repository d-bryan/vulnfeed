# Tasks

Every task is one commit, and each message starts with `sync-docs-lift-shared-module-code:`. Only the files named below are edited. The frozen package snapshot, `machine-readable/` and the review report stay untouched. The edits start only after the owner has reviewed this planning (`CLAUDE.md`, Workflow).

## 1. `06-ARCHITECTURE.md` (design D1)

- [ ] 1.1 Components table:
  - the `cmd/vulnfeed` row names the `sourceModules` table (`Mount` for `serve`, `Register` for `spec`);
  - the `internal/api` row gains `ReadError`/`Unavailable` and `Mount`;
  - the `internal/db` row gains `LazyDriver`, `LazyPool`, `ReadFailure` and `OpenCause`;
  - new rows for `internal/buildinfo`, `internal/cache` and `internal/cveid` after `internal/db`, in the existing columns.

  Verify:
  - each name added exists in the code at `16132e2` (`grep`);
  - the table still renders, with the same column count on every row.
- [ ] 1.2 Rewrite the boundary paragraph and the wiring bullets (design D1).
  - **Boundary paragraph:** shared packages, every `internal/` directory except `internal/source`, import no module; only modules import upstream; archtest and depguard enforce all three.
  - **Wiring bullets:**
    - `sourceModules`;
    - `moduleDeps{Ready, Sources, Mounted, Logger}`;
    - mount in order, a failed mount as a usage error naming the module, closing in reverse, then the pool.

  Verify that `grep -n 'CVE, CPE, OVAL, MSRC, Logger\|each later module adds a field\|closes the four stores' docs/architecture/06-ARCHITECTURE.md` finds nothing.
- [ ] 1.3 In the Pagination cache bullet, replace "copied rather than shared, `add-cpe-module` D16" with the shared `internal/cache.Lists` (`cve`: `cpe:`/128; `cpe`: `pair:`/128) and the D16 reversal by `lift-shared-module-code`. Keep the behaviour text. Verify:
  - `grep -c 'copied rather than shared' docs/architecture/06-ARCHITECTURE.md` prints 0;
  - the OVAL bullet is unchanged.

## 2. ADRs (design D2)

- [ ] 2.1 ADR-005:
  - the cache bullet's "Built as `internal/source/cve/lists.go`" names `internal/cache.Lists`, configured by the `cve` module;
  - the CPE module bullet names the same shared type, configured by `cpe`;
  - both are marked "amended 2026-11-26, `lift-shared-module-code` D4".

  Verify: the Status line is unchanged, and the decision text is unchanged (`git diff` shows only those bullets).
- [ ] 2.2 ADR-003 Consequences gains one line: archtest and depguard reject any upstream import outside `internal/source/<x>` in non-test files (`lift-shared-module-code` D7). Verify: the Status line is unchanged, and `git diff` shows one added line.

## 3. `07`, `09`, `08` (design D3 to D5)

- [ ] 3.1 `07-DESIGN-PATTERNS.md`, modular-monolith row:
  - the placement cell adds where shared code lives (outside `internal/source`, importing no upstream and no module) and what stays per module;
  - the validation cell names archtest's three rules.

  Verify: the row keeps its column count.
- [ ] 3.2 `09-VALIDATION-PLAN.md`, TEST-010: the method and the pass criterion cover the three rules, and the status gains the 2026-11-26 run (the fixture catches six violations and allows a test file's upstream import). Keep the 2026-11-25 entry. Verify:
  - the row keeps its column count;
  - `go test ./internal/archtest/` still passes, since the doc's claim is checked against the code.
- [ ] 3.3 `08-IMPLEMENTATION-ROADMAP.md`: add "Update 2026-11-26, `lift-shared-module-code`" after the phase 4 start note: shared code lifted, D16 reversed, `bound-serve-database-access` next as ordered, no gate moved. Verify: `git diff` shows only added lines.

## 4. `openspec/config.yaml` (design D6)

- [ ] 4.1 Update the module-boundary invariant in the context block:
  - shared packages import no module;
  - only modules import upstream;
  - the forbidigo ban covers every package-level viper call except `viper.New`, outside the one file that sets the upstream globals.

  Keep it short; no package list. Verify:
  - `openspec validate --all --strict` loads the config. The proposal-only hardening changes still fail validation for missing deltas; that is expected and not this change's to fix.
  - `make hooks-test` passes.

## 5. Final checks

- [ ] 5.1 Each verified by the command exiting 0:
  - `make check`;
  - `openspec validate sync-docs-lift-shared-module-code --strict`.

  Also verify that `git diff --stat master...HEAD` lists only the files named above and this change's directory.

## Workflow follow-up

- `/openspec-verify-change sync-docs-lift-shared-module-code`, then archive. The archive hook skips `sync-docs-*` archives.
- The owner merges `sync-docs-lift-shared-module-code` into `master`.
