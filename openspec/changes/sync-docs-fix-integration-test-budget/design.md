# Design

## Context

`fix-integration-test-budget` is archived at `openspec/changes/archive/2026-11-26-fix-integration-test-budget/`. Its design ends with the doc-update list: the `09-VALIDATION-PLAN.md` note. What it built, from its commits (`git log --oneline --grep '^fix-integration-test-budget:'`: two planning commits, then seven task commits `c50d17d` to `ea085cf`, archived in `6328c97`):

- **D1:** `msrc.Source` carries the decompressed cap. It defaults to the 1 GiB constant, and only the package's tests lower it, through the unexported `withMaxDecompressed`. `openGzip(path, limit)` takes it, and production behaviour is unchanged. Tests: `TestNewSourceDecompressedCap`, `TestOpenGzipLimit`; `TestDownloadLimits` still drives 1 GiB.
- **D2:** the "oversized file" case of `TestLoadFailureKeepsRows` runs at a 1 MiB cap and takes 0.94 s under `-race`. It was about 1,274 s (09) and timed out at 10 minutes in the review baseline.
- **D3:** `make test-integration` and the CI `integration` job pass `-timeout 15m`.
- **D4:** `dbtest.Start` calls `testcontainers.CleanupContainer` before the error check and bounds the start at 3 minutes. A forced start failure left no container.
  - Apply added one risk to the design: teardown is stricter, because a real terminate error now fails the test.
- **Measured** (archive commit `6328c97`): `make test-integration` passes in 55 s of wall time.

  | Package | Time |
  |---|---|
  | `cmd/vulnfeed` | 53.6 s |
  | `internal/api` | 3.2 s |
  | `archtest` | 1.2 s |
  | `config` | 1.3 s |
  | `db` | 13.0 s |
  | `ingest` | 17.1 s |
  | `ingesttest` | 2.6 s |
  | `source/cpe` | 20.2 s |
  | `source/cve` | 33.5 s |
  | `source/msrc` | 35.8 s |
  | `source/oval` | 32.5 s |
  | `status` | 8.7 s |

**The docs as they stand at `6328c97`:**
- **`09-VALIDATION-PLAN.md` intro paragraph:** it ends its `add-oval-module` sentence with "A full `make test-integration` stops at `internal/source/msrc`, whose `TestLoadFailureKeepsRows/oversized_file` alone takes about 1,274 s under `-race`, … that is a test-budget defect for its own change. Nothing else here has been run yet." It then has the CI-typed-tests sentence.
- **`09`, TEST-011 row:** it lists "an oversized file" among MSRC failures that keep the earlier rows (`TestLoadFailureKeepsRows`).
- **`09`, trust-boundary line:** "MSRC files are size-capped (64 MiB compressed, 1 GiB decompressed)".
- **`08-IMPLEMENTATION-ROADMAP.md`:** the phase 4 row (line 11) lists:
  - the SDK-build change;
  - the final pre-push step (`harden-e2e-checks`, then `review-security-pass`, then the first push);
  - the `/readyz` schema-version check, the README, the bundled LICENSE and NOTICE, the SDK repo switch, and the weekly bump PRs.

  Its last update note (`add-oval-module`) ends: "Next: phase 4, `harden-e2e-checks` and `review-security-pass`." That predates the 2026-11-26 full code review (`docs/reviews/2026-11-26-full-code-review.md`), which `master` carries since `cddb5b5` together with its eleven changes.

## Goals / Non-Goals

**Goals:**
- `09` no longer reports a broken integration run, and records the run that passes.
- `08` records that phase 4 has started and how its work is now split, without changing the phase row or its gate.

**Non-Goals:**
- Documenting the other phase 4 changes' content beyond naming them. Each one's `sync-docs-*` follow-up does that.
- Restating the review's findings in `docs/architecture/`. The report is the reference, and it is not part of the canonical design.
- Touching `CLAUDE.md`'s "same as CI" line (CR-042, `strengthen-test-suite`).

## Decisions

### Owner decisions

None. Every item follows from what was built, or from orders the owner already gave on 2026-11-26: lift the shared code before the database fixes; `harden-e2e-checks` and then `review-security-pass` stay the final step.

### D1. `09`'s defect sentence is replaced in place, keeping the intro's run-log style

The intro paragraph is a dated log of which change ran what, so the stale sentence is replaced rather than amended. The new text says:
- `fix-integration-test-budget` (2026-11-26) fixed the budget (review CR-011, CR-028);
- `make test-integration`, now with an explicit `-timeout 15m`, passes in 55 s;
- `TestLoadFailureKeepsRows/oversized_file` takes 0.94 s under `-race`, against about 1,274 s, because it runs at a 1 MiB test cap;
- a failed container start no longer leaks the container.

"Nothing else here has been run yet" is dropped: it described the state before this run. The CI-typed-tests sentence stays unchanged.

Alternative: append a new sentence and keep the old one. Rejected, because the paragraph would then say both that the run stops and that it passes.

### D2. The TEST-011 MSRC clause gains how the oversized case runs

"… and an oversized file each keep the earlier rows (`internal/source/msrc` `TestLoadFailureKeepsRows`)" stays. A short addition follows it: the oversized case runs at a 1 MiB test cap, and the unit test `TestDownloadLimits` still drives the 1 GiB production cap.

The status cell is unchanged, since TEST-011 still passes. Without the addition, a reader would assume an integration test reads 1 GiB.

### D3. `08` gains a dated update note; the phase 4 row stays as written

Earlier notes are dated history, so the `add-oval-module` note's "Next" line stays as it was written. A new note, "Update 2026-11-26, phase 4 starts (full code review, `fix-integration-test-budget`)", records:
- **The review:** the full code review at `master` `d2caf74` (`docs/reviews/2026-11-26-full-code-review.md`) found 57 findings (2 high, 20 medium), and no accepted ADR is contradicted.
- **The split:**
  - eleven changes run before the final pre-push step;
  - `harden-e2e-checks` gains the review's e2e findings;
  - `review-security-pass` now cites the review for its code-review part;
  - both remain the final step, in that order.
- **Order:** `fix-integration-test-budget` first (done), then `lift-shared-module-code` before `bound-serve-database-access` (owner, 2026-11-26).
- **Done:** `fix-integration-test-budget`. `make test-integration` passes again (55 s).
- **Overlap with the phase row:** `harden-deployment-config` covers the row's "bundled LICENSE and NOTICE" item (CR-045, CON-004). The SDK-build change, the `/readyz` schema-version check and the README are not among the review's changes and remain to be proposed.
- **No gate moves.**

Alternative: rewrite the phase 4 row to list every change. Rejected: the row states the phase's outcome and gate, and a list of eleven change names would go stale with each archive.

### D4. Items checked that need no change

- **`09`'s trust-boundary caps:** production still uses 64 MiB and 1 GiB.
- **`CLAUDE.md`:** the `make test-integration` and `dbtest/` lines stay accurate.
- **`openspec/config.yaml`, the ADRs, `02`, `04`, `06`, `10`:** nothing they state changed.
- **The review report:** dated, and never updated.

### ADR check

No ADR is touched. The change edits two documents' status and roadmap text only.

### Sources

- The change's commits and archive commit message (`6328c97`), which carry the timings, and its archived design and tasks.
- `docs/reviews/2026-11-26-full-code-review.md` §1 and §8, for the counts and the finding-to-proposal map.
- `openspec list --json` on `master` (`6328c97`): 12 changes in flight.

## Risks / Trade-offs

- **Naming in-flight changes in `08` can go stale as they are archived or renamed.** → The note is dated and names them as of 2026-11-26. Each later `sync-docs-*` note records its own change's completion, as phases 1 to 3 did.

## Migration Plan

None: documentation only.

## Open Questions

None. No Q ID is touched.
