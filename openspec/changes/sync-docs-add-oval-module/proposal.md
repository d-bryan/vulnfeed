# Proposal

## Why

`add-oval-module` was archived on 2026-11-26 (commit 1fc6c36). It built the OVAL source, FR-007 and FR-008. It settled ten owner decisions (O1 to O10, three of them raised at apply), measured TEST-019 for `oval`, and met phase 2's gate. `docs/architecture/` still describes OVAL as planned:
- `listOvalByPackage` unpaged;
- OVAL's figures `TBD`;
- `OvalDefinition` with "Package fields TBD";
- Fedora "data unverified" and SLES 12 "unverified";
- AL2 "will show `stale`";
- ADR-007 Proposed;
- goval's transaction behaviour unverified;
- `make e2e` at 30 checks.

This follow-up brings the documentation in line with what was built.

## What Changes

Documentation only. Each item names its design ID. The evidence is the archived change, `openspec/changes/archive/2026-11-26-add-oval-module/`:
- its design: O1 to O10 and D1 to D16, including the parts found at apply: the pre-1970 stamp rule in D9, YAML floats in D12, and D15 and D16 themselves;
- its `tasks.md`;
- its `measurements.md`, before and after O9/O10.

- **ADR-007:** Status becomes Accepted (owner decision O5, 2026-11-26). The windows-vuln-feed note's "stays Proposed" clause goes.
- **ADR-001:** the amendment note for the two ports beyond command glue (S3 D1, O8; wording in the archived design D4). `oval` joins the modules that linkname `newDB`; its two direct table reads and their tests; the bump check also diffs `fetcher/fedora` and `models/ubuntu`.
- **ADR-005:** an OVAL amendment in the Status line and FR-007 in its IDs. An "OVAL" bullet covers the advisory cache (per family and release, stamped by the root's load time, LRU of 64) and the paged package reads (O9, D16). The coupling list gains the Debian read and the package reads (O4, D16). The "SQL used for matching only" sentence is corrected, and the OVAL memory figures are added (O10).
- **`06-ARCHITECTURE.md`:**
  - the Status line (ADR-007);
  - the `internal/source/oval` component row (D1, D4, D6, D15, D16);
  - wiring: `newSources` order `cve`, `cpe`, `oval`, `msrc`; `moduleDeps.OVAL`; four stores closed (D12);
  - trust boundaries: the AL2 plain-HTTP exception (D5, O6);
  - the API table: `listOvalByPackage` paged, 25 (O9);
  - a new "OVAL operations" section (D7, D8, D11, D16; O1);
  - pagination: the two page schemas, the OVAL orders and caches (D9, D16);
  - performance: the OVAL serve figures;
  - configuration: all sources exist; `-` maps to `_`; the oval `stale_after`, the release rule, quoted YAML numbers (D12);
  - the release-matrix evidence: Ubuntu via the ported converter (O8); Fedora via the ported fetcher (S3 D1); SLES 12 verified and the service packs (O1); AL2 and Leap 15.6 stay `ok` while they load (O6);
  - upstream globals: `cpe` and `oval` set their own `config.Revision` (D2);
  - "Narrow reads": the Debian advisory read and the paged package reads (O4, O9);
  - the `serve` store paragraph and a goval bump checklist (D14);
  - `make e2e`: 38 checks and the OVAL part (D12);
  - "Consistency": per-root transactions, a part-applied SUSE release, per-key cache invalidation (D3, D9);
  - "Security": the AL2 exception (D5).
- **`04-DOMAIN-MODEL.md`:** OVAL integrations (the two ports); `OvalDefinition` gains `debian` and closes "Package fields TBD"; rows for the nine other `Oval*` types; the page examples; the `ingest oval` row: per-root transactions, an empty load fails before any write (D3, D6, D10; O3).
- **`02-REQUIREMENTS.md`:**
  - FR-007 and FR-008 acceptance detail (D7 to D11, D16);
  - NFR-003: OVAL measured;
  - "Concurrent ingest and serve" for goval: one transaction per root, commit checked; a SUSE release is several;
  - A-003: split by S3, Fedora met through the port.
- **`03-QUALITY-ATTRIBUTES.md`:** OVAL measured; the NFR-008 AL2 row corrected (O6); the OVAL cache size; EXP-003's result (S3).
- **`08-IMPLEMENTATION-ROADMAP.md`:** an update note. Phase 2's gate is met: all 18 releases load `ok`, and TEST-011's missing-URL case passes. Phase 4 is next.
- **`09-VALIDATION-PLAN.md`:**
  - the intro, with `add-oval-module`'s runs and 38 checks;
  - TEST-003, 004, 008, 009, 011, 012, 014, 015, 017, 019 and 021 gain their OVAL results;
  - the AL2 trust-boundary exception;
  - "Claims that are not verified" drops the SUSE/Fedora load line, the OVAL timing line and goval's transaction line.
- **`10-OPEN-QUESTIONS.md`:** Q-006 answered (S3, S3 D1). Q-001 gains `sources.oval.stale_after`, and its AL2 sentence is corrected (O6). Q-008 gains the end-of-life note (O6) and stays open. Q-005 and Q-007 are unchanged.
- **`01-PROBLEM-STATEMENT.md`:** A-003's row matches `02`'s (split by S3). *Corrected at apply:* left unchanged, because `01` has no A-003 row, only a claims ledger that keeps each spike as the planned confirmation (design D7, task 5.3).
- **`README.md`:** the Status line (phase 2 done, phase 4 next) and ADR-007's row.
- **`openspec/config.yaml`:** the `serve` invariants in `context` gain `oval`: the linknamed `newDB`, the Debian read, the paged package reads and the two ports.
- **`CLAUDE.md`:**
  - `add-oval-module` task 12.3 wrote the oval rows before O9, so three gaps remain: the repo map lacks `pages.go`; "reads goval's tables itself in one place" is now two places, and the bump list lacks `TestPackagePagesMatchUpstream` and `TestReleaseRulesMatchUpstream`;
  - "`cve` and `cpe` set it in their `version.go`" should name `oval` too.

No item adds or changes behaviour: each records what is on branch `add-oval-module` at 1fc6c36.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. `.openspec.yaml` sets `skip_specs: true`. The archive commit already synced `oval-source`, `service-config`, `service-cli`, `ingest-runs` and `local-deployment`.

## Impact

- **Design IDs:**
  - FR-007, FR-008 (implemented); NFR-003 (OVAL figures); NFR-008 (AL2 row); A-003 (split by S3).
  - ADR-001 (amendment note), ADR-005 (OVAL amendment), ADR-007 (Accepted).
  - Q-001 (OVAL override, no value), Q-006 (answered), Q-008 (note; stays open).
  - TEST-003, 004, 008, 009, 011, 012, 014, 015, 017, 019, 021.
- **Roadmap:** phase 2, "CPE and OVAL modules". Its gate is met: every configured release loads or shows `unavailable`, and TEST-011's missing-URL test passes. That completes phases 1 to 3, so phase 4 (`harden-e2e-checks`, `review-security-pass`) is next.
- **OpenAPI output:** none. No code changes.
- **Files:**
  - in `docs/architecture/`: `02`, `03`, `04`, `06`, `08`, `09`, `10`, `README.md`, ADR-001, ADR-005 and ADR-007;
  - outside it: `openspec/config.yaml` and `CLAUDE.md`.
- **Out of scope:**
  - The frozen package snapshot in `docs/` and `machine-readable/*.json`, which are never edited.
  - The diagrams: `container.mmd`, `ingest-flow.mmd` and `roadmap.mmd` already match what was built.
  - `05-ARCHITECTURE-EVALUATION.md`: its "copied goval fetch glue" reversal trigger still stands.
  - Any code or spec change, including the msrc integration-test timeout found while verifying `add-oval-module`, which is a separate fix.
  - The releases that stay out (OOS-005, Q-007), a merged cross-source view (OOS-003) and authentication (OOS-002).
