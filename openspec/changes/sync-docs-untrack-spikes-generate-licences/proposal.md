# Proposal

## Why

`untrack-spikes-generate-licences` was archived on 2026-11-27 (commit `e1d882b`). It untracked the spike code but kept each `spikes/<id>/RESULT.md` (owner decision O2); deleted `third_party/` and `TestThirdPartyLicences`; and generates the licence of every module linked into `vulnfeed` with go-licenses v2.0.1 (`make licences`, O3), which the image build runs, so both images carry 70 modules' licences under `/usr/share/doc/vulnfeed/third_party/<module path>/`. log15's Apache-2.0 short notice is left out of the classifier and copied as is (O5, at apply). The goval ports keep their notices; `TestCopiedFilesCarryNotice` holds the file list. `make e2e` checks the generated licences (41/41).

`docs/architecture/` still describes the committed `third_party/` bundle in CON-004 and three places in `06-ARCHITECTURE.md`, says the other linked modules' licences are not shipped, and lists "bundled LICENSE and NOTICE" in the phase 4 row as the earlier bundle.

## What Changes

- **`02-REQUIREMENTS.md`**: CON-004's note.
- **`06-ARCHITECTURE.md`**: the layout-table row for `third_party/` (now `make licences`), the "Licences" item of "Local deployment", and the "Licences are bundled" security bullet.
- **`08-IMPLEMENTATION-ROADMAP.md`**: the phase 4 row's licence item, and a dated note.
- **`09-VALIDATION-PLAN.md`**: a run-log sentence.
- **No change**: every `spikes/<id>/RESULT.md` reference (still tracked); the dated run-log text naming `TestThirdPartyLicences`.

## Design IDs

CON-004 (met more widely), the `local-deployment` licence requirements, spikes S1 to S4 (evidence kept), roadmap phase 4.

## Out of scope

Editing `RESULT.md` files, whose links into `evidence/` now point at untracked files (recorded in the note). Dated notes keep their wording.

## OpenAPI

No change.

## Capabilities

### New Capabilities

None (`skip_specs: true`).

### Modified Capabilities

None.

## Impact

`docs/architecture/02-REQUIREMENTS.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`.
