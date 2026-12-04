# Proposal

## Why

`add-make-up-sync` was archived on 2026-11-27 (commit `20f602d`). The `Makefile` now has entry points for the `vulnfeed-local` stack:

- `make up` rebuilds both images and starts the stack (`up -d --wait`), loading no data;
- `make sync` runs the full synchronization from the feeds (`compose run --rm ingest $(SYNC)`, default `all`); exit 3 warns and passes, other failures fail (O1, O3);
- `make down` keeps the data volume; `make clean-all` deletes it and `bin/`;
- `make image` and `make clean-image` use `$(ENGINE)`, and `clean-image` works with no image present.

The `local-deployment` spec gained five requirements. `docs/architecture/` names none of these targets, and says `make image` simply "builds both".

## What Changes

- **`06-ARCHITECTURE.md`**: a paragraph on the `make` entry points in "Local deployment (compose)"; the `make image` sentence (it removes the old images first and builds with `$(ENGINE)`).
- **`02-REQUIREMENTS.md`**: NFR-004's measure names `make up` and `make sync` next to `docker compose up`.
- **`08-IMPLEMENTATION-ROADMAP.md`**: the phase 4 row and a dated note; no gate moves.
- **`09-VALIDATION-PLAN.md`**: a run-log sentence. TEST-017 itself is unchanged: e2e has its own compose project, and passed 68/68.
- **No change**:
  - `CLAUDE.md`, which gained the targets in `add-make-up-sync`;
  - `openspec/config.yaml`;
  - the ADRs: ADR-006 is followed, and nothing new is published (ADR-008);
  - `04`, `07`, `10`;
  - dated notes.

## Design IDs

NFR-004, NFR-008, FR-010, ADR-006, roadmap phase 4.

## Out of scope

Dated notes keep their wording.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`docs/architecture/02-REQUIREMENTS.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`.
