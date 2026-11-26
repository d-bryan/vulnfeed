# Proposal

## Why

`add-cpe-module` was archived on 2026-11-26 (commit 38d05d9). It built the CPE source and FR-006, answered Q-009 with a mounted config file, measured TEST-019 for `cpe`, and took two gate decisions in apply (O6, O7). It also settled a TBD and an unverified claim. `docs/architecture/` and `openspec/config.yaml` still describe CPE as not yet built:
- `CpeEntry.uri`'s form is still "decided in phase 2";
- Q-009 is open, and compose "keeps the defaults";
- go-cpe's transaction behaviour is unverified;
- the CPE and TEST-019 figures are missing.

This follow-up brings them in line with what was built.

## What Changes

Documentation only. Each item names its design ID. The evidence is the archived change, `openspec/changes/archive/2026-11-26-add-cpe-module/`: design D3, D5 to D10, D13 to D17, O1 to O7, and `measurements.md`.

- **ADR-005** (`adr/ADR-005-cursor-pagination.md`): an in-place amendment, as `sync-docs-speed-up-cpe-matching` made for the CPE rows.
  - The CPE module's two lists page over cached sorted sets with `\x00`-joined cursor keys.
  - Consequences: the coupling to upstream tables gains a third kind of read, the `cpe` module's narrow reads of `categorized_cpes` (`TestReadsMatchUpstream`, O1).
  - New risks: `serve` holds 379 to 424 MB with every CPE cache built, against a 512 MB budget (O6).
  - Validation: the CPE lists' first and warm latencies.
- **ADR-001** (`adr/ADR-001-embed-upstream-libraries.md`): the `cpe` module's linknamed `newDB` (TEST-021 for `cpe`); the direct reads gain `categorized_cpes`, for `serve`'s reads and `ingest`'s commit check (D3, O5); the risk line names their tests.
- **`06-ARCHITECTURE.md`:**
  - the `internal/source/cpe` component row;
  - a new "CPE operations" section (D6, D8, D9; `title` 1 to 128 characters, O7);
  - "Pagination (ADR-005)": the CPE page schemas, orders, cache and measured figures;
  - "Narrow reads": the `categorized_cpes` reads and the commit check;
  - the configuration block: `sources.cpe.stale_after`;
  - "Local deployment": the mounted settings file, replacing the Q-009 sentence, and `make e2e`'s new checks.
- **`04-DOMAIN-MODEL.md`:** `CpeEntry` and `CpeMatch` gain `formattedString` and `deprecated`, and `CpeSearchResult` is added. This closes the TBD on `uri`'s form (O2). `CpeVendorProduct` values are the escaped WFN values upstream stores.
- **`02-REQUIREMENTS.md`:**
  - FR-006's acceptance detail;
  - NFR-003's CPE figures;
  - "Concurrent ingest and serve" for go-cpe: one transaction per fetch type, `Commit` unchecked, now checked by the load;
  - A-005 held for the CPE feeds.
- **`03-QUALITY-ATTRIBUTES.md`:** CPE is measured; the cache paragraph gains the CPE figures.
- **`08-IMPLEMENTATION-ROADMAP.md`:** an update note. Phase 2's CPE half is done; Q-009 is answered; phase 2's gate items are OVAL's.
- **`09-VALIDATION-PLAN.md`:**
  - the intro adds `add-cpe-module`'s runs;
  - TEST-004, 008, 011, 012, 014, 017, 019 and 021 gain their CPE results;
  - "Claims that are not verified" loses go-cpe from two lines.
- **`10-OPEN-QUESTIONS.md` Q-009:** answered.
- **`README.md`:** the status line and date.
- **`openspec/config.yaml`:** the `serve` invariant in `context` gains the `cpe` module's reads.
- **`CLAUDE.md`:** no change. `add-cpe-module` task 14.1 already updated the repo map, the `serve` invariant and the upstream-bump checks; this change checks them against the code.

No item adds or changes behaviour: each records what is already on the branch that the archive commit sits on.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` sets `skip_specs: true`. The archive commit already synced the `cpe-source`, `service-config`, `service-cli`, `ingest-runs` and `local-deployment` specs.

## Impact

- **Design IDs:**
  - ADR-005: amended in place; status stays Accepted.
  - ADR-001: consequences.
  - FR-006; NFR-003; A-005.
  - Q-009: answered.
  - TEST-004, 008, 011, 012, 014, 017, 019, 021.
  - Roadmap phase 2: the "CPE ingest and FR-006" half. No gate moves, since phase 2's gate items are OVAL's.
- **OpenAPI output:** none. No code changes.
- **Files:**
  - in `docs/architecture/`: `02`, `03`, `04`, `06`, `08`, `09`, `10`, `README.md`, ADR-001 and ADR-005;
  - outside it: `openspec/config.yaml`.
- **Out of scope:**
  - The frozen package snapshot in `docs/` and `machine-readable/*.json`, which are never edited.
  - Any code or spec change.
  - The MSRC paging lines in `06` and `08`, which `add-msrc-module` changes.
  - ADR-007's status, which stays Proposed.
