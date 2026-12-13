# Proposal

## Why

`add-msrc-module` was archived on 2026-11-26 (commit d358e87). It built the MSRC source and FR-009, settled six owner decisions (O1 to O6), measured TEST-019 for `msrc`, and met phase 3's gate. `docs/architecture/` still describes MSRC as planned:
- a data pin compiled into the binary;
- "MSRC paginates in SQL";
- a `KbSupersedence` with fields upstream never fills;
- MSRC's transaction behaviour unverified;
- no MSRC figures.

This follow-up brings the documentation in line with what was built.

## What Changes

Documentation only. Each item names its design ID. The evidence is the archived change, `openspec/changes/archive/2026-11-26-add-msrc-module/`:
- its design: O1 to O8, D1 to D16, the rebase review, and the corrections recorded at verify (D1's file table, D6's in-transaction checks);
- its `tasks.md` notes;
- its `measurements.md`.

- **ADR-007** (`adr/ADR-007-pinned-upstream-and-config-release-scope.md`): a note on the windows-vuln-feed pin. The owner signed it off as a code pin, with the data fetched at `sources.msrc.ref` (default `main`), resolved to a commit and recorded with each load (O1). The Status stays Proposed: OVAL's release scope is not decided here.
- **ADR-005** (`adr/ADR-005-cursor-pagination.md`): its MSRC bullet becomes "no paged MSRC endpoint" (O2).
- **ADR-001** (`adr/ADR-001-embed-upstream-libraries.md`): a consequence for the `msrc` module. It imports only windows-vuln-feed's two `model` packages, so it has no driver and no linkname; it owns its tables and migrations, which only `ingest` applies.
- **`06-ARCHITECTURE.md`:**
  - the `internal/source/msrc` component row (D1);
  - the `internal/ingest` row: the optional `LoadedVersioner` hook (D7);
  - the `internal/db` row: the shared error checks `IsUndefinedTable` and `IsUnreachable` (D9);
  - wiring: `newSources` and `moduleDeps` now hold `cve`, `cpe` and `msrc`. The paragraph still says "Today that is `cve`", which has been stale since `add-cpe-module`;
  - trust boundary 1: the code pin and the recorded data commit (O1);
  - a new "MSRC operations" section: 404, 422 (O5), 503 and the disabled source (D8);
  - "Pagination (ADR-005)": drop "MSRC paginates in SQL" (O2);
  - the configuration block: `enabled`, `ref: main`, `stale_after` (D12);
  - "Database setup": `msrc`'s own migrations, applied by `ingest` only (D5);
  - the status table's version column: the data commit for `msrc`, kept on failure (D7, O6);
  - "Local deployment": `make e2e` grows from 22 to 30 checks, with the MSRC part (D14);
  - "Consistency": the MSRC one-transaction replace, and an unchanged commit is not reloaded (D6, O8);
  - "Observability": a single unnamed item is logged under its source name;
  - an incidental fix: the Status line says ADR-005 remains Proposed. It has been Accepted since 2026-11-25.
- **`04-DOMAIN-MODEL.md`:**
  - the MSRC source row: the two `model` packages; data at the configured ref (O1);
  - the DTOs: `MsrcVulnerability` in full and the six `Msrc*` types (D10); `KbSupersedence` as `kbId` plus `supersededBy.kbIds` (O3);
  - `SourceStatus.upstreamVersion`: the data commit for `msrc` (O6);
  - the `ingest msrc` row: the ref resolved to a commit; an unchanged commit is skipped (O8).
- **`02-REQUIREMENTS.md`:**
  - FR-009's acceptance detail: 404 rules and O4's detail, 422 formats (O5), disabled source, before the first load, 503;
  - CON-003: windows-vuln-feed's code at a pinned commit; its data at `sources.msrc.ref` (O1);
  - "Concurrent ingest and serve": MSRC is verified as one transaction (D6);
  - A-005: anonymous `api.github.com` and `raw.githubusercontent.com` reads held;
  - NFR-003: the MSRC figures.
- **`03-QUALITY-ATTRIBUTES.md`:** MSRC is measured.
- **`08-IMPLEMENTATION-ROADMAP.md`:**
  - the phase 3 row: drop "SQL keyset pagination" (O2); "at the pinned commit" becomes "at the configured ref"; the rollback becomes "set `sources.msrc.ref` to the previous data commit" (O1);
  - an update note. Phase 3's gate is met: the MSRC endpoints are in the spec, and the golden tests pass.
- **`09-VALIDATION-PLAN.md`:**
  - the intro adds `add-msrc-module`'s runs;
  - TEST-004, 008, 011, 014, 016, 017 and 019 gain their MSRC results;
  - the trust-boundary line on pinning (O1);
  - "Claims that are not verified" drops MSRC from the delete-then-insert line.
- **`10-OPEN-QUESTIONS.md`:** Q-001 gains `msrc`'s per-source override (no value set). Q-008 gains a note: the recorded data commit makes an upstream that stops publishing visible in `/v1/sources`, though `msrc` stays `ok`. Q-008 stays open.
- **`README.md`:** the status line and date.
- **`openspec/config.yaml`:** the invariants in `context` gain the `msrc` module: no driver or linkname, its own tables migrated by `ingest` only, read by `serve` as the read-only role.
- **`CLAUDE.md`:** no change. `add-msrc-module` task 8.1 already added the repo-map row, the `LoadedVersioner` and `internal/db` notes, and the MSRC invariant. This change checks them against the code.

No item adds or changes behaviour: each records what is already on `master` at d358e87.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` sets `skip_specs: true`. The archive commit already synced `msrc-source`, `service-config` and `source-status`.

## Impact

- **Design IDs:**
  - FR-009 (implemented), CON-003 (reworded), NFR-003 (MSRC figures), A-005 (held for MSRC).
  - ADR-001 (consequence), ADR-005 (MSRC bullet), ADR-007 (note; status stays Proposed).
  - Q-001 (per-source override, no value), Q-008 (note; stays open).
  - TEST-004, 008, 011, 014, 016, 017, 019.
- **Roadmap:** phase 3, "MSRC module". Its gate is met: the MSRC endpoints are in the spec, and the golden tests pass. Phase 2 (OVAL with spike S3) is next, then phase 4.
- **OpenAPI output:** none. No code changes.
- **Files:**
  - in `docs/architecture/`: `02`, `03`, `04`, `06`, `08`, `09`, `10`, `README.md`, ADR-001, ADR-005 and ADR-007;
  - outside it: `openspec/config.yaml`.
- **Out of scope:**
  - The frozen package snapshot in `docs/` and `machine-readable/*.json`, which are never edited.
  - The diagrams: `container.mmd` and `roadmap.mmd` already match what was built.
  - Any code or spec change.
  - ADR-007's status, which stays Proposed until OVAL's release scope is decided.
  - A merged cross-source view (OOS-003) and authentication (OOS-002).
