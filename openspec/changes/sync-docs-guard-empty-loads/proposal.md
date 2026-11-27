# Proposal

## Why

`guard-empty-loads` was archived on 2026-11-27 (commit `4b3bf9d`). It made a load that yields nothing a failed load in all four sources, where before the `cve` and `cpe` modules deleted a feed's rows and recorded `ok` (review CR-002, high):
- **`cpe`:** a fetch with no CPE fails before `InsertCpes`, so the earlier rows stay. The commit check also compares the inserted count with the fetched count, and reports "inserted X of Y CPEs" (CR-035);
- **`cve`:** the iterator and slice feeds (`vulncheck`, `euvd`, `cisco`, `paloalto`, `fortinet`) are peeked before their insert. For `nvd`, `mitre` and `jvn`, which download inside upstream's transaction, the parent rows are counted after the load, and zero fails the item. The data cannot be kept there, but the status is truthful (owner decision O2). A failed check after a commit still moves `fetch_meta.LastFetchedAt`, so the list caches follow the stored data;
- **`oval`:** a release whose definitions name no affected package fails before any write, and the unrecognised Ubuntu phrases are counted and warned once per file (CR-013, O1);
- **`msrc`:** a file that stores no record fails the load inside MSRC's own transaction (O3);
- **CR-030:** four go-cve `Insert*` functions return on a mid-stream error without `tx.Rollback()`. The record of this in code and in `CLAUDE.md` is corrected.

`docs/architecture/` still describes the earlier behaviour. 04 says a failed feed keeps its old rows with no exception, 06 describes the CPE commit check as catching a lost commit only, and the OVAL check as the definitions check alone. The BR-004 invariant has no exception for `nvd`, `mitre` and `jvn`. This follow-up brings the documentation in line with what was built.

## What Changes

Documentation and `CLAUDE.md` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-27-guard-empty-loads/`: its design (D1 to D10, O1 to O3, Risks, the doc-update list and the "Apply notes") and `tasks.md`;
- its commits (`git log --oneline --grep '^guard-empty-loads:'`, tasks 1.1 to 9.2), the apply-notes commit and the archive commit;
- the code on `master`, checked by symbol, because the archived design's line numbers are stale.

- **`06-ARCHITECTURE.md`:**
  - **Components table**, the failure-handling cells of four rows (ADR-006, BR-004, NFR-006):
    - `internal/source/cve`: an empty load fails, before any write for the iterator and slice feeds and after it for `nvd`, `mitre` and `jvn`;
    - `internal/source/cpe`: an empty fetch fails before any write, and a short insert is a failed load;
    - `internal/source/oval`: the empty-load check includes the package floor;
    - `internal/source/msrc`: a file that stores no record fails the load.
  - **"Database setup", the `cpe` paragraph on the commit check:** the check now also reports a short insert, and the fetch step refuses an empty fetch first.
  - **"Consistency, recovery, security and observability":** a new top-level bullet, "Empty loads", after the Consistency bullet. It gives the rule, the four modules' mechanisms, the exception for `nvd`, `mitre` and `jvn` with its truthful status, the `LastFetchedAt` stamp rule, and the CR-030 correction. The MSRC sentence in Consistency gains "an empty file fails the load".
- **`04-DOMAIN-MODEL.md`, Commands table and invariant:** the failure cells of `ingest cve`, `ingest cpe`, `ingest oval` and `ingest msrc` name the new failure cases. The BR-004 invariant gains the exception for `nvd`, `mitre` and `jvn`.
- **`02-REQUIREMENTS.md`:**
  - **NFR-006 measure:** an empty load counts as a failed item;
  - **"Concurrent ingest and serve":** the CR-030 correction (four inserts do not roll back on error; the rows survive because the transaction never commits), the CPE count check and the MSRC empty-file check;
  - **"Vendor feed missing or frozen":** an empty fetch counts as a missing feed, and the exception for `nvd`, `mitre` and `jvn`.
- **ADR-006 Consequences:** a dated implementation note: an empty fetch is a skip-and-flag case, with the rows kept wherever our code sees the fetch and a truthful status where upstream fetches inside its insert. The decision and the Status are unchanged.
- **`09-VALIDATION-PLAN.md`:**
  - **Header paragraph:** one sentence on `guard-empty-loads` and the checks that passed (`make e2e` was not run);
  - **TEST-011 status:** the new CVE, CPE, OVAL and MSRC cases with their test names;
  - **TEST-009 status:** the Ubuntu converter's tally and its one warning per file, with the goldens unchanged.
- **`08-IMPLEMENTATION-ROADMAP.md`:** a dated note after `bound-serve-database-access`. `guard-empty-loads` is done (review CR-002, CR-013, CR-030, CR-035), with O1 to O3 as decided, no OpenAPI change and no gate moved.
- **`CLAUDE.md`, repo map:** the `cve`, `cpe`, `oval` and `msrc` rows name the empty-load checks next to the loads. The design invariants and the go-cve bump checklist were already edited by tasks 2.4 and 5.2.
- **No change needed:**
  - **`01`, `03`, `05`, `07`, `10`:** nothing they state changed, and no Q is touched. `03`'s NFR-006 scenario (a missing file keeps its rows) still holds.
  - **FR-001 to FR-010, BR-004's own text, CON-003:** unchanged. The behaviour is an ingest-side refinement under FR-010, NFR-006 and ADR-006.
  - **The diagrams:** `ingest-flow.mmd` shows the general "keep old rows" outcome; the exception for three feeds is written in 04 and 06.
  - **`README.md`:** its status paragraph names no hardening change.
  - **`openspec/config.yaml`:** its context states no empty-load rule.
  - **The OpenAPI contract:** unchanged; only the text of `lastError` changes, not its type.
  - **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`. The archive already synced the delta specs of `cve-source`, `cpe-source`, `oval-source` and `msrc-source` into `openspec/specs/`.

## Impact

- **Design IDs:** ADR-006 (implementation note), BR-004 (exception recorded in 04 and 02), NFR-006, FR-010 (no change), ADR-001 (unchanged), TEST-009, TEST-011; the phase 4 roadmap entry. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents a finished change and moves no gate.
- **OpenAPI output:** none.
- **Files:**
  - `docs/architecture/02-REQUIREMENTS.md`, `04-DOMAIN-MODEL.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md` and `09-VALIDATION-PLAN.md`;
  - `adr/ADR-006-skip-and-flag-unavailable-feeds.md`;
  - `CLAUDE.md`.

  Nothing in the frozen package snapshot or `machine-readable/`.
- **Out of scope:**
  - any code;
  - the effects of the other changes merged on 2026-11-27 (`fix-api-data-edge-cases`, `harden-serve-http`, `harden-deployment-config`, `fix-oval-read-consistency`, `bound-serve-database-access`), which have their own follow-ups;
  - the routes the archived design left open for the three in-insert feeds (a pre-flight fetch, or porting the insert bodies; O2), and an Ubuntu phrase-share threshold (O1 (b));
  - the archived `add-cve-module` design's wrong rollback claim: an archived change is not edited, so `02` and `06` carry the correction.
