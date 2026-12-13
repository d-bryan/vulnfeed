# Proposal

## Why

`fix-api-data-edge-cases` was archived on 2026-11-27 (commit `31aa727`). It fixed six findings of the full code review (CR-015, CR-016, CR-031, CR-034, CR-036, CR-037):
- every CVE list holds well-formed CVE IDs only, and an advisory with no CVE is left out of `listCveAdvisories`;
- `GET /v1/sources` answers 200 on a fresh deployment, logs the read errors it reports, and still answers a cancelled request 503;
- the CPE list cache follows every committed insert, because its stamp is `LastFetchedAt` plus `MAX(categorized_cpes.id)`, and no cache ever moves back to a stamp it has replaced;
- the MSRC load skips only when the commit, the code pin and the schema version all match (migration 2);
- `kbIds` are in numeric order, each once, and never the KB itself.

`docs/architecture/` still describes the earlier behaviour. For example, ADR-005 says the CPE cache "is dropped when `cpe.fetch_meta.LastFetchedAt` changes", `04` says `kbIds` come "in ascending order" (which upstream's byte order did not give), 06 says nothing of `/v1/sources` before the first ingest, and its "MSRC migrations" list stops at version 1. This follow-up brings the documentation in line with what was built.

## What Changes

Documentation and `CLAUDE.md` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-27-fix-api-data-edge-cases/`: its design (D1 to D7, O1 to O4, Risks, the doc-update list and the "Apply notes", above all note 6 and note 11), its specs and its `tasks.md`;
- its commits (`git log --oneline --grep '^fix-api-data-edge-cases:'`, tasks 1.1 to 10.2) and the archive commit `31aa727`;
- the code on `master`, checked by `grep` for every name written.

- **`06-ARCHITECTURE.md`:**
  - **Components table** (FR-003, FR-005, FR-009, FR-011, ADR-005):
    - **`internal/status`:** `GET /v1/sources` before the first ingest, and the logged read error;
    - **`internal/cache`:** the `Stamp` pair and the forward-only rule;
    - **`internal/source/cve`:** IDs and advisory `cveIds` hold CVE IDs only;
    - **`internal/source/cpe`:** the list stamp includes `MAX(id)`;
    - **`internal/source/msrc`:** the skip rule and `kbIds` order.
  - **"CVE operations":** `listCveIds` filters with the full pattern; `listCveAdvisories` lists CVE IDs only and leaves out an advisory with none (O1).
  - **"CPE operations":** the never-loaded rule names the `MAX(id)` read (apply note 6).
  - **"MSRC operations":** `getKbSupersedence` order, once each, never the KB, and an entry naming only the KB is 404 (O3, D6).
  - **New "Source status operation" block:** the 200 on a fresh deployment, the 503 on any other read error, and its logging (D3).
  - **"Pagination", Cache bullet:** the stamp, the `MAX(id)` read, the forward-only rule (D4, O4).
  - **"MSRC migrations":** version 2, the skip rule, and the first rollback note a migration needs (D5, O2).
  - **"Database setup", "Never loaded" bullet, and "Consistency", "The cache stamp" and MSRC clauses:** the same facts where those paragraphs already speak of them.
- **ADR-005 and ADR-001:** the owner's O4 amends the CPE stamp text, so ADR-005's cache bullets say so, as dated notes. ADR-001's "CPE operations" bullet gains the `MAX(id)` read in a dated note. Neither decision changes. ADR-005's Status line is left as it is (see design, "ADR check").
- **`02-REQUIREMENTS.md`:** FR-003, FR-004, FR-005, FR-009 and FR-011 rows gain the new rules, appended to their measure cells.
- **`04-DOMAIN-MODEL.md`:** the `AdvisoryCves` and `KbSupersedence` rows, the `ingest msrc` row's skip clause, and the `never-loaded` lifecycle row.
- **`09-VALIDATION-PLAN.md`:** a header sentence for `fix-api-data-edge-cases`, and TEST-012's status gains the malformed-ID walk tests.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the phase 3 note's "an unchanged commit is not reloaded" gains the code pin and schema version, and a dated note after `guard-empty-loads`'s.
- **`openspec/config.yaml`:** the `cpe` invariant gains the `MAX(id)` read of `serve` (design D9).
- **`CLAUDE.md`, repo map:** the `internal/cache`, `internal/status`, `internal/source/cve`, `cpe` and `msrc` rows. The two design-invariant notes were added by tasks 6.2 and 7.3 of the archived change.
- **No change needed:**
  - **`03`, `05`, `07`, `10`, `README.md` and the diagrams:** nothing they state changed.
  - **BR-001, BR-002, BR-004, NFR-008, CON-003:** their text holds.
  - **`openspec/config.yaml`, beyond the one clause above:** its context states no skip, list or status rule.
  - **The OpenAPI contract and `info.version`:** description text only; `info.version` stays `0.1.0` (the archived design, D7).
  - **ADR-002, 003, 004, 006, 007, 008:** unchanged.
  - **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`. The archive already synced the four delta specs (`cve-source`, `cpe-source`, `msrc-source`, `source-status`) into `openspec/specs/`.

## Impact

- **Design IDs:** FR-003, FR-004, FR-005, FR-009, FR-011, ADR-005 (dated amendment notes), ADR-001 (dated note), TEST-012; the phase 4 roadmap entry and the phase 3 note. FR-006 and FR-007 need no text change. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents a finished change and moves no gate.
- **OpenAPI output:** none. The archived change changed description text only.
- **Files:**
  - `docs/architecture/02-REQUIREMENTS.md`, `04-DOMAIN-MODEL.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md` and `09-VALIDATION-PLAN.md`;
  - `docs/architecture/adr/ADR-001-embed-upstream-libraries.md` and `adr/ADR-005-cursor-pagination.md`;
  - `CLAUDE.md` and `openspec/config.yaml`.

  Nothing in the frozen package snapshot or `machine-readable/`.
- **Out of scope:**
  - any code;
  - the sibling changes merged with it (`guard-empty-loads`, `bound-serve-database-access`, `harden-serve-http`, `harden-deployment-config`, `fix-oval-read-consistency`): their effects are documented by their own follow-ups, or by none yet;
  - the CVE cache's own stamp gap, which the archived design lists as a non-goal.
