# Proposal

## Why

`fix-integration-test-budget` was archived on 2026-11-26 (commit 6328c97). It is the first phase 4 hardening change: it fixes review findings CR-011 and CR-028, so a full `make test-integration` passes again. `docs/architecture/` still describes the run as broken, saying it "stops at `internal/source/msrc`" and is "a test-budget defect for its own change". The roadmap's "Next" line also predates the 2026-11-26 full code review, which split phase 4 into eleven more changes. This follow-up brings both in line with what was built and planned.

## What Changes

Documentation only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-26-fix-integration-test-budget/`: its design (D1 to D4, plus the teardown risk added during apply), its `tasks.md`, and the archive commit's timings;
- the change's commits (`git log --grep '^fix-integration-test-budget:'`);
- the review report `docs/reviews/2026-11-26-full-code-review.md` for phase 4's content.

- **`09-VALIDATION-PLAN.md`, intro paragraph** (TEST-005 to TEST-020, the integration suite): replace the sentence that says a full `make test-integration` stops at `internal/source/msrc`. Instead, record that `fix-integration-test-budget` (2026-11-26) made the run pass:
  - `make test-integration`, now with an explicit `-timeout 15m`, passes in 55 s of wall time;
  - `TestLoadFailureKeepsRows/oversized_file` passes in 0.94 s under `-race`, against about 1,274 s;
  - no test container is left behind.

  The sentence on the CI-typed tests (TEST-005, TEST-006, TEST-007, TEST-020), which first run with the first push, stays as it is.
- **`09-VALIDATION-PLAN.md`, TEST-011 row** (ADR-006, NFR-006, BR-004): the MSRC clause "an oversized file … keep the earlier rows (`TestLoadFailureKeepsRows`)" stays true. Add how the case now runs: at a 1 MiB test cap. The 1 GiB production cap is still exercised by the unit test `TestDownloadLimits`.
- **`08-IMPLEMENTATION-ROADMAP.md`** (phase 4, "Hardening and v0.1.0"): a dated update note.
  - Phase 4 has begun with a full code review (`docs/reviews/2026-11-26-full-code-review.md`: 57 findings, 2 high, no ADR contradicted).
  - Its findings are split into eleven changes that run before the final pre-push step. `harden-e2e-checks` and `review-security-pass` were extended, and remain that step, in that order.
  - `fix-integration-test-budget` is done.
  - The order the owner set is `lift-shared-module-code` before `bound-serve-database-access`.
  - The phase row and its gate are unchanged.
- **No change needed:**
  - **`09`'s trust-boundary line** ("MSRC files are size-capped (64 MiB compressed, 1 GiB decompressed)"): the production caps did not change; only tests can lower the decompressed one (design D1).
  - **`CLAUDE.md`:** its `make test-integration` line stays accurate, and the `dbtest/` description needs no detail on cleanup. The claim that `make check` is "same as CI" is CR-042's, for `strengthen-test-suite`.
  - **`openspec/config.yaml`:** no invariant or rule changed.
  - **ADRs, `02`, `04`, `06`, `10`:** no requirement, decision, component, setting or open question changed.
  - **The review report:** a dated snapshot, never updated.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`.

## Impact

- **Design IDs:** TEST-005 to TEST-020 (the intro note on the integration suite; no TEST status changes); TEST-011 (MSRC clause); the phase 4 roadmap entry. No FR, NFR, BR, CON, ADR, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). Documents its start and its first finished change. It moves no gate: the gate ("All CI checks in `09-VALIDATION-PLAN.md` green; tag v0.1.0") waits for the first push.
- **OpenAPI output:** none.
- **Files:** `docs/architecture/09-VALIDATION-PLAN.md`, `docs/architecture/08-IMPLEMENTATION-ROADMAP.md`. Nothing in the frozen package snapshot or `machine-readable/`.
- **Out of scope:**
  - The other phase 4 changes' documentation (their own `sync-docs-*` follow-ups).
  - The CR-042 wording in `CLAUDE.md` (`strengthen-test-suite`).
  - Any code.
