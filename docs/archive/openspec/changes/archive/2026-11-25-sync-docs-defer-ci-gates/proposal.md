# Proposal

## Why

Two phase gates in `08-IMPLEMENTATION-ROADMAP.md` wait on CI, which cannot run before the owner's first push, and the roadmap puts that push at the end of phase 4. Phase 0 stays formally open on the first CI run on `master` (TEST-005). Phase 1 cannot close without "five SDKs compile" (TEST-007). On 2026-11-25 the owner decided to finish the app locally first and run every CI-typed check after it, with the first push.

## What Changes

The CI-typed tests in `09-VALIDATION-PLAN.md` (TEST-005, TEST-006, TEST-007, TEST-020) move out of the phase 0 and phase 1 gates and into phase 4. They first run with the first push, where the phase 4 gate ("All CI checks in `09-VALIDATION-PLAN.md` green") already expects them.

- `08-IMPLEMENTATION-ROADMAP.md`:
  - Phase 0 gate: "both spec files generated in CI" becomes "both spec files generated, with the spec diff passing locally (`make check`)". The first CI run (TEST-005) moves to phase 4, so phase 0 is done.
  - Phase 1: the outcome loses "first SDK build from 3.0.3", and the gate loses "five SDKs compile". The phase 1 gate becomes the full ingest measurement (done for CVE) and the cursor-walk test (TEST-012). The "Remaining for the phase 1 gate" list drops the SDK-build change.
  - Phase 4: the outcome gains the SDK-build change and the first CI run of TEST-005, TEST-006, TEST-007 and TEST-020 with the first push. The gate is unchanged.
  - A dated update note records the move and the owner's decision.
- `diagrams/roadmap.mmd`: the gate labels G1 and G2 and the phase 4 box, to match.
- `09-VALIDATION-PLAN.md`: the intro, the status cells of TEST-005, TEST-006, TEST-007 and TEST-020 ("runs with the first push, phase 4"), and the unverified claim on the Java and Angular SDKs, which is now settled at the first push.
- `docs/architecture/README.md`: the status line, which still says phase 0 waits on TEST-005.

The frozen package snapshot is left unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Documentation only; `.openspec.yaml` sets `skip_specs: true`. The `api-contract` requirement that CI regenerates the spec on every pull request to `master` (TEST-005) is unchanged: it takes effect once there is a remote to open pull requests against.

## Impact

- **Design IDs:**
  - TEST-005, TEST-006, TEST-007, TEST-020: same tests and pass criteria, new phase.
  - NFR-001 and NFR-002: the measures are unchanged; they are first measured in CI at phase 4.
  - ADR-004: no edit. Its validation names TEST-007 and TEST-020 without a phase, so nothing in it changes.
  - No requirement, accepted ADR or open question changes meaning.
- **Roadmap:** written in phase 1, before `add-cursor-pagination`. It closes the phase 0 gate and narrows the phase 1 gate. It adds nothing new to phase 4: the CI checks were already part of its gate.
- **OpenAPI output:** none.
- **Files:** `docs/architecture/08-IMPLEMENTATION-ROADMAP.md`, `diagrams/roadmap.mmd`, `09-VALIDATION-PLAN.md`, `README.md`. As a `sync-docs-<name>` change it falls under the exception to "changes do not edit `docs/`". The archive hook skips `sync-docs-*` archives, so archiving it creates no follow-up.
- **Out of scope:**
  - The CI workflow itself (`.github/workflows/ci.yml`) and the SDK-build change, which is still to be written.
  - Any edit to `../vulnerability-feed-sdk`.
  - `machine-readable/*.json`, a dated snapshot that is not updated (`sync-docs-catch-up` D7).
  - The frozen package snapshot.
