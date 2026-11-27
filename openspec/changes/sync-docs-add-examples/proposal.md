# Proposal

## Why

`add-examples` was archived on 2026-11-27 (commit `35186b2`). It added `examples/`: five bash 3.2 + curl + jq client scripts (`check-sources.sh`, `cve-card.sh`, `cpe-exposure.sh`, `oval-package-fix.sh`, `kb-coverage.sh`) sharing `lib.sh`, and the durable capability `api-examples`. `deploy/e2e.sh` now runs every example against its loaded data, 26 new checks, and `make e2e` passed all 67. Owner decisions D1 (bash + curl + jq), D2 (checked in `make e2e`) and D3 (lookups only, OOS-001).

`docs/architecture/` does not mention `examples/`, and still says `deploy/e2e.sh` holds 41 checks.

## What Changes

- **`06-ARCHITECTURE.md`**: a components-table row for `examples/`; the `deploy/` row names the examples among what `e2e.sh` checks; the e2e sentence under "Local deployment" gets the new count, 67 (66 without a non-loopback address).
- **`09-VALIDATION-PLAN.md`**: a dated note in TEST-017's row (the examples run in e2e; 67 checks); a run-log sentence.
- **`08-IMPLEMENTATION-ROADMAP.md`**: the phase 4 row gains "client examples (done, `add-examples`)" and a dated note: no gate moves.
- **No change**:
  - `02-REQUIREMENTS.md`: the examples are clients. They change no FR or NFR, and stay inside OOS-001 (D3), OOS-003 and OOS-004.
  - The ADRs: the default `VULNFEED_URL` is the loopback IP literal, in line with ADR-008.
  - `04`, `07`, `10`: no domain type, pattern or open question is touched.
  - Dated notes keep their wording.

## Design IDs

NFR-004, TEST-017, OOS-001, roadmap phase 4.

## Out of scope

`CLAUDE.md` already gained its `examples/` row in `add-examples`, and `openspec/config.yaml` describes nothing the change altered. Dated notes keep their wording.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`docs/architecture/06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`.
