# Proposal

## Why

`bound-ingest-memory` was archived on 2026-11-28 (commit `f7700dd`). On 2026-11-27 a full `make sync` was killed for memory at 10.4 GiB on the 12 GiB machine during the SLES 15 load. The change:

- gives the `ingest` container Go's soft memory limit, `GOMEMLIMIT: ${VULNFEED_INGEST_GOMEMLIMIT:-8GiB}` (O2 a), still with no hard limit (`harden-deployment-config` O1);
- has the SUSE build drop each raw file once parsed (O3 a, SUSE only), and every OVAL load drop each root once stored;
- adds an e2e check of the default;
- measured TEST-019 again (16 GiB machine): standalone `ingest oval` peak `anon` 6.84 → 4.90 GiB; a full `ingest all` exits 0 with every enabled item `ok` and a peak `anon` of 7.65 GiB.

The `local-deployment` spec dropped "The `ingest` container gets no such limit" and gained "Ingest has a soft memory limit"; `oval-source` gained "An OVAL load keeps one form of the data at a time". `docs/architecture/` still says `ingest` has no memory limit of any kind, and has no 2026-11-28 figures.

## What Changes

- **`06-ARCHITECTURE.md`**: the `ingest` row of the services table and the `ingest` and `GOMEMLIMIT` bullets in "Local deployment (compose)" (the soft limit, its variable, why, the figures); the `internal/source/oval` row of the module table (what a load releases).
- **`02-REQUIREMENTS.md`**: NFR-003 gains the 2026-11-28 figures.
- **`03-QUALITY-ATTRIBUTES.md`**: the NFR-003/NFR-004 measured-figures row gains them too.
- **`08-IMPLEMENTATION-ROADMAP.md`**: the phase 4 row and a dated note; no gate moves.
- **`09-VALIDATION-PLAN.md`**: the TEST-019 row, the TEST-017 row (the new check) and the run log.
- **`CLAUDE.md`**: the repo-map compose cell and the compose invariant, which say `ingest` has no memory limit.
- **No change**:
  - `openspec/config.yaml` (it names no memory setting);
  - the ADRs: ADR-006 is followed, and its out-of-memory gap is already described in `06` (the `ingest` bullet), which this sync keeps;
  - `04`, `05`, `07`, `10`;
  - dated notes, including the `harden-deployment-config` note in `08` that says `ingest` has no memory limit: it stays true for its date.

## Design IDs

NFR-003, NFR-004, ADR-006, TEST-017, TEST-019, roadmap phase 4.

## Out of scope

Dated notes keep their wording. No Q is touched.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`docs/architecture/02-REQUIREMENTS.md`, `03-QUALITY-ATTRIBUTES.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`; `CLAUDE.md`.
