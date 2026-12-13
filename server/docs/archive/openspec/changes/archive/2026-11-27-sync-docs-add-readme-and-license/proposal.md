# Proposal

## Why

`add-readme-and-license` was archived on 2026-11-27 (commit `4c60e23`). It added:
- an Apache-2.0 `LICENSE` at the repository root, unmodified from apache.org (owner decision D1);
- the project licence in both images at `/usr/share/doc/vulnfeed/LICENSE`, with `LICENSE` added to the `.dockerignore` allowlist (a new `local-deployment` requirement, "Images carry the project licence");
- two `deploy/e2e.sh` checks that copy `/usr/share/doc/vulnfeed/` out of a created, never-started container of each image and compare the project and upstream licences with the repository's copies, so the script now holds 41 checks (40 when the host has no non-loopback address);
- a root `README.md` (overview, architecture diagram, quick start checked as written, API table, security, development, design links, licence; design-only per owner decision D6).

`docs/architecture/` still says that no licence of the project's own is shipped, still counts 39 e2e checks, and still lists the README as open. It also names `harden-e2e-checks` and `review-security-pass` as phase 4's pre-push step, and says that three accepted risks are "carried into" `review-security-pass`. The owner withdrew both changes on 2026-11-27 (commit `38af918`), before either was planned past its proposal. The owner decided on 2026-11-27 that this follow-up rewrites those references too (design O1).

## What Changes

Doc edits only, after the owner has reviewed this planning:

- **`06-ARCHITECTURE.md`**: a repository-layout row for the root `README.md` and `LICENSE`; the "Licences" item of "Local deployment" (the project licence, the `.dockerignore` entry, the new e2e check); the e2e count (41, or 40 without a non-loopback address) with a record of the run; the "Licences are bundled" security bullet; and the four places that carry an accepted risk into `review-security-pass` (trust boundary 1; the filter-driver and promisor-remote residuals; the Amazon Linux 2 exception).
- **`02-REQUIREMENTS.md`**: CON-004's note (the project licence is now shipped).
- **`08-IMPLEMENTATION-ROADMAP.md`**: the phase 4 row and the phase 4 bullet (README and project licence done; the pre-push step becomes `add-secret-scan`, then the first push), and a dated note for this change that records the withdrawal and lists what the two withdrawn changes covered and is now unassigned.
- **`09-VALIDATION-PLAN.md`**: the TEST-017 status (the licence check, the count, and that the container-settings assertions are no longer assigned), and the security note that named `review-security-pass` for Amazon Linux 2.
- **`adr/ADR-001-embed-upstream-libraries.md`**: the filter-driver residual's "carried into `review-security-pass`".
- **`CLAUDE.md`**: a repository-map row for `README.md` and `LICENSE`, and the image-licence and e2e descriptions.

## Design IDs

CON-004 (licences shipped), NFR-004 (single binary and compose deployment, documented by the README), TEST-017 (e2e progress), ADR-001 and ADR-008 (cited, unchanged decisions), roadmap phase 4.

## Roadmap

Phase 4, "Hardening and v0.1.0": the row's "README" item is done. The gate (all CI checks green, tag v0.1.0) does not move.

## Out of scope

- The dated "Update" notes already in `08-IMPLEMENTATION-ROADMAP.md` and the dated entries in `09-VALIDATION-PLAN.md` keep their wording: they record what was true on their date (design D1).
- `docs/reviews/2026-11-26-full-code-review.md`, a dated report, and `.claude/hooks/bash-guard.sh`, whose message about the retired `hardening-proposals` worktree names the withdrawn changes; neither is under `docs/architecture/`.
- The frozen design package snapshot and `machine-readable/`.
- Assigning the withdrawn work to new changes; the dated note only lists it.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`docs/architecture/02-REQUIREMENTS.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`, `adr/ADR-001-embed-upstream-libraries.md`; `CLAUDE.md`.
