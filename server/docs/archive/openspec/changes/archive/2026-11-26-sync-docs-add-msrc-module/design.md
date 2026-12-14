# Design

## Context

`add-msrc-module` is archived at `openspec/changes/archive/2026-11-26-add-msrc-module/`. Its doc-update list is design D16. What it built, from its commits (`git log --oneline --grep '^add-msrc-module:'`, 27 commits, a348abf to d358e87), its design, its `tasks.md` notes and `measurements.md`:

- **The `msrc` source** (`internal/source/msrc`, windows-vuln-feed `v0.0.0-20261125090156-eaf98924d2a7` in `go.mod`):
  - **Imports:** only upstream's `pkg/vulnerability/model` and `pkg/supercedence/model`. There is no upstream driver, so no linkname, and `ApplyUpstreamSettings` is a no-op (D1).
  - **The item:** one item, enabled by `sources.msrc.enabled`. Selection flags are usage errors.
  - **Fetching** (D2, O1): one anonymous `api.github.com` call resolves `sources.msrc.ref` (default `main`) to a commit SHA. Both files are then downloaded from `raw.githubusercontent.com` at that SHA. The limits are 64 MiB compressed and 1 GiB decompressed per file, and passing either is an error. `ingest.http_proxy` is honoured.
  - **The load** (D3 to D6, O7, O8):
    - `Load` first applies the module's own migrations, as the ingest role, on the `search_path=msrc` DSN;
    - when the resolved commit is the one already loaded, it records success without downloading;
    - otherwise it runs one transaction: `DELETE` both tables, then `COPY` from the streaming decoders, which check each record as it streams (as corrected at verify), then record the commit.
  - **The tables** are `vulnerabilities (cve_id, record jsonb)`, `kb_supersedence (kb_id, superseded_by text[])`, `load_meta` and `schema_migrations`.
- **The version hook** (D7, O6): `ingest.LoadedVersioner` is optional.
  - On success, `ingest.Run` records the reported data commit. On failure it passes no version, and `status.RecordFailure` keeps the stored one.
  - `cve` and `cpe` don't implement the hook and are unchanged.
  - The `upstreamVersion` field's OpenAPI description now names the data commit for `msrc` (task 3.2).
- **The operations** (D8, D10, O2 to O5):
  - `getMsrcVulnerability` and `getKbSupersedence`, tag `msrc`, both unpaged;
  - 404 for an unknown ID, a disabled source, or a never-migrated schema. The KB detail says "no supersedence recorded for KB …" (O4);
  - 422 for `cveId` outside `^CVE-\d{4}-\d{4,}$` and for `kbId` outside `^\d{5,8}$` (O5);
  - 503 while PostgreSQL is unreachable, naming no host, role or password, with recovery without a restart. `serve` reads through a lazy read-only pool.
  - DTOs: `MsrcVulnerability`, `MsrcProduct`, `MsrcScoreSet`, `MsrcKb`, `MsrcAcknowledgment`, `MsrcRevision`, `KbSupersedence` and `KbSupersededBy`.
- **Shared code:** `internal/db` now holds `IsUndefinedTable` and `IsUnreachable`. The identical copies in `cve` and `cpe` were removed (D9).
- **Also from apply and verify:** `ingest.Run` logs a single unnamed item under its source name.
- **Configuration** (D12): `sources.msrc.enabled` (default true), `sources.msrc.ref` (default `main`; a pattern check stops it from changing the URL), and `sources.msrc.stale_after` (unset by default). `deploy/config.yaml` gains a commented `msrc` block.
- **Tests:**
  - TEST-004: `TestServeMsrcReadsReadOnly`, `TestServeMsrcNeverLoaded`, `TestMigrateCreatesTables`;
  - TEST-008: two golden files, plus `TestMsrcFieldCoverage`;
  - TEST-011: `TestIngestMsrcFailsExit1`, `TestLoadFailureKeepsRows` (including an oversized file);
  - TEST-014: `TestServeMsrcDisabledWithOldRows`, `TestSpecIgnoresMsrcConfig`;
  - TEST-016: `TestIngestMsrcBusyExit1`;
  - TEST-017: `make e2e` has 30 checks, 7 of them for MSRC against live data;
  - also `TestLoadReadsDuringLoad`, `TestLoadSkipsUnchangedCommit`, `TestStoreMsrcUnavailableAfterOutage` and `TestStoreMsrcRecoversAfterOutage`.
- **Measured** (`measurements.md`, 2026-11-26, Podman machine on macOS, data commit `eaf98924d2a7`):

  | What | Value |
  |---|---|
  | Full `ingest msrc` | 3.08 s item duration (3.8 s wall for `compose run`); peak 30.8 MB (cgroup `memory.peak`) |
  | Unchanged commit | 0.20 s, no download; peak 10.4 MB |
  | `msrc` schema | 80 MB: `vulnerabilities` 76 MB, `kb_supersedence` 4.9 MB; 40,496 records (574 without a CVE-form ID), 8,086 supersedence entries |
  | `getMsrcVulnerability`, largest record | CVE-2013-3129, 159 products, 67,972 bytes: median 1.4 ms, max 2.1 ms warm |
  | Not timed separately | the resolve, download and load steps (UNVERIFIED in `measurements.md`) |

- **Owner decisions taken in `add-msrc-module`:**
  - O1: the data follows `sources.msrc.ref`, and a SHA pins it;
  - O2: no MSRC paging;
  - O3: `KbSupersedence` is `kbId` plus `kbIds`;
  - O4: a KB with no entry is 404;
  - O5: the ID patterns;
  - O6: the data commit is recorded as `upstreamVersion`;
  - O7: one row per record;
  - O8: an unchanged commit is skipped.

## Goals / Non-Goals

**Goals:**
- Every `docs/architecture/` statement about MSRC, windows-vuln-feed's pin, the status version and the wiring matches `master` at d358e87.
- Each edited line cites the archived change's decision, test or measurement it comes from.

**Non-Goals:**
- No new decision about MSRC behaviour; every rule and figure comes from the archived change.
- No change to ADR-007's status, or to the diagrams, which already show the `msrc` module with its own tables and loader.

## Decisions

### Owner decisions

None needed. Every choice this change records was taken in `add-msrc-module`: O1 to O8 in planning, re-checked at the rebase on 2026-11-26. The choices below follow the precedent of `sync-docs-add-cpe-module`, or record facts.

### D1. ADR-007 gains a note; its status stays Proposed

O1 signed off ADR-007's windows-vuln-feed pin read as a code pin. ADR-007 as a whole still covers OVAL's release scope, which phase 2 decides.
- **Edits:**
  - a dated note under "Decision and rationale", Pins: the windows-vuln-feed pin is the code pin in `go.mod`. Its data comes from `sources.msrc.ref`, default `main`, resolved once per run to a commit that `/v1/sources` records; setting the ref to a SHA pins the data (owner, `add-msrc-module` O1, 2026-11-25);
  - Consequences: "pins go stale" gains the MSRC case. The code pin can stay old while the data stays fresh, because the `model` types have not changed since 2023-01-12 (`d496fd7d1c19`), and `TestMsrcFieldCoverage` catches a change at the next bump.
- *Alternative:* mark ADR-007 Accepted. Rejected: that would also accept OVAL's release scope, which nobody has decided.

### D2. ADR-005's MSRC bullet is edited in place

The MSRC bullet ("uses its own tables, so it paginates in SQL") becomes "no paged MSRC endpoint: both MSRC operations are single-key lookups (`add-msrc-module` O2)". The Status line is unchanged: the decision about how lists page did not change, and MSRC simply has no list. *Alternative:* add an amendment to the Status line, as `add-cpe-module` did. Rejected: nothing is amended, a sentence is corrected.

### D3. Figures come from `measurements.md`, memory from the cgroup

- **Memory:** NFR-003 and TEST-019 quote the cgroup `memory.peak`, 30.8 MB. The first, coarse `podman stats` sample (17 MB) appears only in `measurements.md`.
- **Times:** the item duration (3.08 s) is the load time. The 3.8 s wall time includes container start.
- **Machine:** "Podman machine on macOS", as `measurements.md` records it. Unlike CVE and CPE, the CPU and memory size were not recorded, so the docs do not state them.

### D4. Phase 3's gate is recorded as met

Phase 3's gate is "MSRC endpoints in the spec; golden tests pass" (`08-IMPLEMENTATION-ROADMAP.md`).
- **Evidence:** both operations are in `api/openapi.yaml` and `api/openapi-3.0.yaml` (task 7.3), and `TestGoldenMsrcVulnerability` and `TestGoldenKbSupersedence` pass (task 11.1).
- **Wording:** the update note says the gate is met. Phase 2's OVAL half and spike S3 are next, then phase 4.
- **Rollback:** the phase 3 row's "Re-pin the previous commit" becomes "set `sources.msrc.ref` to the previous data commit" (O1). That rollback works without a release.

This records a fact against a written gate; it is not a decision.

### D5. Two stale statements outside MSRC are fixed while their files are edited

- **The `06` Status line** says "ADR-005 and ADR-007 remain Proposed". ADR-005's own Status line has said Accepted since 2026-11-25 (`add-cursor-pagination` O1). The line becomes "ADR-007 remains Proposed".
- **The `06` wiring paragraph** says `newSources` returns only `cve`, and `moduleDeps` holds `{Ready, Sources, CVE, Logger}`. Both have been stale since `add-cpe-module`. They become `cve`, `cpe`, `msrc` and `{Ready, Sources, CVE, CPE, MSRC, Logger}`, and `newServeHandler` closes the three stores with the pool.

Both are corrections of fact. The ADR's own Status line governs (CLAUDE.md), and `cmd/vulnfeed/modules.go` shows the wiring. *Alternative:* leave them for a separate change. Rejected: they sit in the same paragraphs as MSRC edits, and leaving them would keep `06` wrong.

### D6. FR-009's status column stays "Draft"

FR-003 to FR-008 are built, and their status column still says Draft: earlier follow-ups never changed it. FR-009 gets its acceptance detail but keeps Draft, so the table stays consistent. Changing the column's meaning for every FR is a separate question; this change does not raise it.

### D7. `openspec/config.yaml` and `CLAUDE.md`

- **`openspec/config.yaml`:** the first invariant gains one sentence. "The msrc module imports only windows-vuln-feed's model packages: no driver, no linkname. Its own tables are migrated by ingest only and read by serve as the read-only role."
- **`CLAUDE.md`:** checked against the code, and it needs no change.
  - the repo-map rows for `internal/ingest` (`LoadedVersioner`), `internal/source/msrc` (with `msrctest/`) and `internal/db` (`pgerr.go`) match the files;
  - the MSRC invariant paragraph and the no-op `ApplyUpstreamSettings` note match `source.go` and `load.go`.

### Module ownership and DB roles

No code changes. The docs record:
- **`msrc` module:** owns `internal/source/msrc` and the `msrc` schema's four tables.
- **`ingest`:** migrates and writes the tables, as the migrating ingest role.
- **`serve`:** reads `vulnerabilities` and `kb_supersedence` as the read-only role.
- **No upstream functions are called:** only the `model` types are decoded (`pkg/vulnerability/model/types.go` and `pkg/supercedence/model/types.go` at the pinned commit).

### ADR check

| ADR | Status | This change |
|---|---|---|
| ADR-001 embed upstream libraries | Accepted | A consequence is added for the `msrc` module (no driver); no conflict |
| ADR-002 schema per source | Accepted | Unchanged; `msrc` uses `search_path=msrc` as designed |
| ADR-003 own versioned DTOs | Accepted | Unchanged; the `Msrc*` DTOs are recorded in `04` |
| ADR-004 server emits 3.0 | Accepted | Unchanged |
| ADR-005 cursor pagination | Accepted | MSRC bullet corrected (D2) |
| ADR-006 skip and flag | Accepted | Unchanged; the whole-feed MSRC failure keeps the rows |
| ADR-007 pinned upstream, config release scope | Proposed | A note records O1; the status stays Proposed (D1) |
| ADR-008 no auth, loopback default | Accepted | Unchanged |

No conflict, so no superseding ADR is needed.

### Sources for versions, names and keys

| Item | Source |
|---|---|
| windows-vuln-feed `v0.0.0-20261125090156-eaf98924d2a7` | `go.mod` at d358e87; proxy.golang.org `.info` 200 on 2026-11-26 (archived design, Context) |
| `sources.msrc.enabled`, `ref`, `stale_after`; `VULNFEED_SOURCES_MSRC_*` | `internal/config/config.go` (`MSRCSource`), spec `service-config` |
| Operation IDs, paths, DTO names | `api/openapi.yaml` at d358e87 |
| `LoadedVersioner`, `IsUndefinedTable`, `IsUnreachable` | `internal/ingest/source.go`, `internal/db/pgerr.go` at d358e87 |
| Figures | `openspec/changes/archive/2026-11-26-add-msrc-module/measurements.md` |
| `make e2e` count (30) | `deploy/e2e.sh` run of 2026-11-26 (archived task 11.1 commit message) |

## Risks / Trade-offs

- **[The README status line grows long]** → Phase 3 replaces the "MSRC module (phase 3) is next" clause, rather than adding a sentence.
- **[MSRC figures come from one run on a machine whose size was not recorded]** → Stated as such (D3). The figures are small enough (3 s, 31 MB) that the machine size does not change NFR-003's conclusion.

## Migration Plan

None: documentation only. To undo, revert the follow-up's commits.

## Open Questions

- **Q-001:** touched. `msrc` has its own optional `stale_after`, unset. Its value waits on observing the cadence (upstream publishes daily).
- **Q-005:** related, not answered. windows-vuln-feed's daily publishing continues (`update.yml`), unlike the go-cve and goval CI that Q-005 asks about.
- **Q-008:** touched, not answered. An upstream that stops committing leaves `msrc` `ok`, though `/v1/sources` shows the unchanged commit.
- **New:** none.
