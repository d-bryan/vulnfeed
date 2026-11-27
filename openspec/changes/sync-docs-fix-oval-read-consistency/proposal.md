# Proposal

## Why

`fix-oval-read-consistency` was archived on 2026-11-27 (commit `d61c5d3`). It made every OVAL answer come from one load of each root it reads, enforced the package cursor's premise at load, and stopped reloads from leaving orphan rows (review CR-012, CR-014, CR-044):
- **CR-012:** a package page and a CVE lookup read in one read-only REPEATABLE READ snapshot (D1). `listOvalByCve` is now our own read of goval's tables in that snapshot instead of goval's `GetByCveID` (owner decision O1 a, D2), so it runs on the oval read pool, not the driver. An advisory build is kept only under a stamp read before and after it; a moved stamp builds once more, and a second move answers 503 with a warning (D3).
- **CR-044:** a load fails before any write when one root repeats a definition ID (D4).
- **CR-014:** a reload of a Red Hat release left its old `components` rows behind, confirmed by test (4 of 4 per fixture reload). Each OVAL load now deletes, as the ingest role, the `components` rows whose `resolutions` row is gone (owner decision O2 A, D6). That is a new bounded write in goval's tables outside goval's API.

`docs/architecture/` still says the module reads goval's tables "in two places", that `listOvalByCve` goes through goval, that "Readers see a root either old or new" because `InsertOval` is one transaction, and that `definitionId` is unique within a root with nothing enforcing it. ADR-001 lists no write in upstream tables, ADR-005 counts five kinds of read, and `CLAUDE.md` and `openspec/config.yaml` state the old OVAL invariants. This follow-up brings them in line with what was built.

## What Changes

Documentation, `CLAUDE.md` and `openspec/config.yaml` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-27-fix-oval-read-consistency/`: its design (D1 to D8, O1, O2, the doc-update list and the "Apply notes") and `tasks.md`;
- its commits (`git log --oneline --grep '^fix-oval-read-consistency:'`, tasks 1.1 to 7.5) and the archive commit;
- the code on `master`, checked by symbol, because the archived design's line numbers for the docs are stale.

- **`06-ARCHITECTURE.md`:**
  - **Components table, the `internal/source/oval` row** (ADR-006, NFR-006): the reads run in one snapshot; a repeated definition ID fails before any write; each load deletes orphan components.
  - **OVAL operations:** `listOvalByCve` reads in one snapshot; nested lists come in no fixed order, in goval and ours alike (FR-007).
  - **Cache, the OVAL bullet:** a build is kept only under a stamp read again after it (FR-008, ADR-005).
  - **"Narrow reads", the `oval` paragraph:** three reads (the CVE lookup added, both page and CVE reads in one snapshot) and one ingest-side write, the orphan cleanup (ADR-001).
  - **"Serve's connection bounds":** the oval snapshot transaction runs on the oval pool, not a driver's gorm pool; oval's measured peak is now 4.
  - **"Consistency":** how a reader sees a root whole (D1 to D3), the definition-ID check and the orphan delete.
- **`02-REQUIREMENTS.md`, "Concurrent ingest and serve":** "Readers see a root either old or new" now states how our reads make it true, plus the definition-ID failure and the orphan delete.
- **`04-DOMAIN-MODEL.md`:** the `ingest oval` failure cell gains the repeated-ID failure; the `OvalDefinition` row says its nested lists come in no fixed order.
- **ADR-001:** a dated amendment of the bounded-coupling list: the OVAL CVE lookup read, and the OVAL orphan cleanup, a write as the migrating role. The risks and validation lists name the new guard tests. The decision and the Status stay unchanged.
- **ADR-005:** the OVAL premise "`definitionId` is unique within a root" is enforced at load; the advisory stamp check; six kinds of read in Consequences; the new tests in Validation; the Status line amended under the project convention.
- **`09-VALIDATION-PLAN.md`:** the header gains one sentence for this change (with CR-014 confirmed and fixed); TEST-011 gains the repeated-ID case; TEST-012 gains the read-during-reload tests and `TestCveLookupMatchesUpstream`.
- **`08-IMPLEMENTATION-ROADMAP.md`:** "Update 2026-11-27, `fix-oval-read-consistency`" after the `harden-deployment-config` note.
- **`CLAUDE.md`:** the `internal/source/oval/` repo-map row, and the `oval` design invariants and goval bump checklist (three reads, one write, the snapshot, the stamp premise, the definition-ID check, and the new guard tests).
- **`openspec/config.yaml`:** the `oval` sentence of the context's first invariant.
- **No change needed:** `01`, `03`, `05`, `07`, `10`, the diagrams and `README.md`. FR-001 to FR-012, BR-001 to BR-004 and CON-003 keep their text. The OpenAPI contract is unchanged. The review report, the frozen package snapshot and `machine-readable/` are never edited. Each item is in the design.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`. The archive already synced the `oval-source` delta ("OVAL reads see each root from one load", "An OVAL load with a repeated definition ID fails", "Reload leaves no orphan rows", "Same as upstream" for the CVE lookup) into `openspec/specs/oval-source/spec.md`.

## Impact

- **Design IDs:** ADR-001 (dated amendment: one read, one write), ADR-005 (premise enforced, sixth read, Status amended), ADR-006 (unchanged; the repeated-ID failure is a skip-and-flag case), FR-007, FR-008, NFR-006 (unchanged text), TEST-011, TEST-012; the phase 4 roadmap entry. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents a finished change and moves no gate.
- **OpenAPI output:** none.
- **Files:**
  - `docs/architecture/02-REQUIREMENTS.md`, `04-DOMAIN-MODEL.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md` and `09-VALIDATION-PLAN.md`;
  - `adr/ADR-001-embed-upstream-libraries.md` and `adr/ADR-005-cursor-pagination.md`;
  - `CLAUDE.md` and `openspec/config.yaml`.

  Nothing in the frozen package snapshot, `machine-readable/` or `docs/reviews/`.
- **Out of scope:**
  - any code;
  - the effects of the other changes merged on 2026-11-27, including `harden-ingest-fetch`, whose follow-up is still to come; where an edited row or paragraph holds their text, it stays as it is;
  - whether nested OVAL lists should get a fixed order: the archived change recorded the instability and left it out of scope, and this follow-up only documents it;
  - the archived change's own artifacts, which are never edited.
