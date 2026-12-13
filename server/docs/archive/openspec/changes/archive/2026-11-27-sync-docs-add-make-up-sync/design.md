# Design

## Context

Built (`git log --oneline --grep '^add-make-up-sync:'`):
- `82e70d5`: the owner's targets, unchanged;
- `e1ee125` and `2b1c91b`: planning, then the owner's split (O3);
- `7144a75`: `make sync` with the exit rule;
- `e376e10`: `up` without a sync, `$(ENGINE)`, `xargs -r`;
- `a09e5b2`: docs;
- `e856d05`: `make e2e` 68/68 and `make check`;
- `20f602d`: archive.

Correction at apply, recorded in the archived spec and design: on a failing `ingest`, make exits 2 and prints the code as `Error N`, rather than exiting with that code.

The real runs, 21 checks on the throwaway `vulnfeed-e2e` project, covered:
- `up` without a sync;
- `sync SYNC=msrc` without recreating `serve`;
- a partial sync (alpine 3.24 and 3.99) with the warning;
- `down` keeping the volume and `clean-all` removing it;
- `clean-image` with no image present.

## Decisions

### D1. Items

| # | Place | Change | ID |
| --- | --- | --- | --- |
| 1 | `06` "Local deployment (compose)" | a paragraph: `make up`, `make sync` (`SYNC`, the exit rule), `make down`, `make clean-all`; `up` on a running stack recreates `serve` (the images are force-removed); the sync runs only on demand | NFR-004, NFR-008, FR-010, ADR-006 |
| 2 | `06` image sentence | `make image` removes the old images, then builds both with `$(ENGINE)` | NFR-004 |
| 3 | `02` NFR-004 measure | adds "`make up` starts that stack and `make sync` loads it" | NFR-004 |
| 4 | `08` phase 4 row and a dated note | "`make up` and `make sync` (done, `add-make-up-sync`, 2026-11-27)"; O1 to O3; no OpenAPI change; no gate moves | phase 4 |
| 5 | `09` run log | one sentence | — |
| 6 | `09` TEST-017, `CLAUDE.md`, ADRs, `04`, `07`, `10` | no change (proposal) | — |

## Owner decisions

None new. The change's own (O1 to O3) were taken in `add-make-up-sync`.

## Open Questions

- None.
