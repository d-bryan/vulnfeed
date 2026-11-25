# Design

## Context

See proposal.md (Why). The repository has no remote yet. The first push comes after `harden-e2e-checks` and `review-security-pass` at the end of phase 4. `make check` already runs the lint, test, hooks-test and spec-diff jobs of `.github/workflows/ci.yml` locally. The SDK-compile (TEST-007), breaking-change (TEST-006) and additive-field (TEST-020) checks have no implementation yet. Spike S2 generated all five SDK targets from the 3.0.3 file but compiled only Go, TypeScript fetch and Python.

## Goals / Non-Goals

**Goals:**
- No phase gate waits on CI before the first push.
- Every CI-typed check stays in the plan, with the same pass criterion, in the phase where it can run.

**Non-Goals:**
- Changing any test's method or pass criterion, or adding local substitutes for the CI checks.
- Writing the CI jobs for TEST-006, TEST-007 and TEST-020.

## Decisions

### Owner decisions taken

One, asked on 2026-11-25: whether the phase 1 SDK-compile gate (TEST-007) runs locally in phase 1 or moves with the other CI checks. **Moves.** The recommended default was to run it locally in phase 1; the owner chose to move it after the local app. The cost is recorded under Risks.

### D1. Which gate items move

The tests whose method in `09-VALIDATION-PLAN.md` is "CI": TEST-005, TEST-006, TEST-007 and TEST-020. Only TEST-005 and TEST-007 currently sit in a gate before phase 4. TEST-006 and TEST-020 are named so that the plan states where every CI check runs. Settled by the owner's request; no alternative was considered.

### D2. Where they go: phase 4, with the first push

Phase 4 already ends with the first push, and its gate already requires all CI checks green, so the CI checks join that step. A separate phase 5 for "CI and first push" was rejected. It would renumber the roadmap and the diagram, and split the push from the hardening steps that come before it. The roadmap already settles this, so it is not a stop.

### D3. The SDK-build change

The SDK-build change moves from "remaining for phase 1" into phase 4, ahead of `harden-e2e-checks`. It writes the TEST-007 job, which first runs with the push. This follows from the owner decision.

### D4. How the docs record it

Following the earlier `sync-docs-*` changes, the gate cells are edited in place and a dated update note under the table says what moved and why. The phase 0 update notes, which say TEST-005 is "the one item left", are kept as history; the new note supersedes them. In `09-VALIDATION-PLAN.md` the status cells keep their current state and add "runs with the first push (phase 4)".

## Risks / Trade-offs

- [An SDK break, such as a Java or Angular compile failure, first surfaces at the first push, after phases 2 and 3 have added CPE, OVAL and MSRC endpoints] → ADR-004's `additionalProperties: true` and nullable arrays are already in both spec files, and S2 generated all five targets. Any break is fixed before the v0.1.0 tag, which the phase 4 gate still guards. The owner can still run TEST-007 locally at any point.
- [`ci.yml` has never run; pinned action SHAs or runner differences may fail it at the first push] → `make check` mirrors its jobs locally, and the first push is a phase 4 step with room to fix CI before tagging.
- [Phase 1 closes with no contract check beyond the local spec diff] → TEST-005's spec diff still runs locally in `make check` and blocks every commit that changes `api/` by accident.

## Migration Plan

Docs only. Rollback: revert the change's commits.

## Open Questions

None. No Q ID is touched.
