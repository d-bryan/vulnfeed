# vulnfeed architecture

Design package for a unified Go and Huma REST API over go-cve-dictionary, go-cpe-dictionary, goval-dictionary and windows-vuln-feed, which emits OpenAPI 3.0.3 for SDK generation.

Status: in implementation. Phase 0 is done. Phase 1's gate is met: the ingest framework, the CVE module (`getCve`, `getCvesBatch`, ingest for seven feeds) and its paged lists (`listCveIds`, `listCvesByCpe`, `listCveAdvisories`, `add-cursor-pagination`) are built and archived, and `speed-up-cpe-matching` builds CPE lists from the CPE rows (0.42 s instead of 114 s for the largest; Q-010 answered). Phase 2's gate is met: `add-cpe-module` adds CPE ingest and FR-006 (`listCpeVendorProducts`, `listCpes`, `searchCpes`), and compose now reads a mounted settings file (Q-009 answered); `add-oval-module` adds the OVAL source for the 18 default releases and FR-007 and FR-008 (`listOvalByPackage`, paged, `listOvalByCve` and `listOvalAdvisories`), and ADR-007 is accepted. Phase 3's gate is met: `add-msrc-module` adds the MSRC source and FR-009 (`getMsrcVulnerability`, `getKbSupersedence`, and `ingest msrc` at the commit `sources.msrc.ref` resolves to). All are built and archived. Phase 4 is next; this repository's CI checks (TEST-005, TEST-006) first run with the first push in phase 4, and the SDK checks (TEST-007, TEST-020) run in the SDK repository next to this one. The up-front validations TEST-001, TEST-002 and TEST-004 ran on 2026-11-24 and TEST-003 on 2026-11-26 (results in `09-VALIDATION-PLAN.md`). These files describe the code on `master`, and each archived change's `sync-docs-<name>` follow-up keeps them current. Date: 2026-11-26.

| File | Contents |
|---|---|
| `01-PROBLEM-STATEMENT.md` | Goal, actors, scope, review decisions, evidence |
| `02-REQUIREMENTS.md` | FR, NFR, BR, CON, assumptions, open questions, out of scope |
| `03-QUALITY-ATTRIBUTES.md` | Ranked quality scenarios and experiments |
| `04-DOMAIN-MODEL.md` | Sources, schemas, DTOs, commands, status states |
| `05-ARCHITECTURE-EVALUATION.md` | Hard-constraint gate, weighted comparison, sensitivity |
| `06-ARCHITECTURE.md` | Components, API surface, configuration, release matrix |
| `07-DESIGN-PATTERNS.md` | Selected and rejected patterns |
| `08-IMPLEMENTATION-ROADMAP.md` | Phases and gates |
| `09-VALIDATION-PLAN.md` | Up-front validations, CI checks, unverified claims |
| `10-OPEN-QUESTIONS.md` | Questions that could change a decision |
| `adr/` | ADR-001 to ADR-009 |
| `diagrams/` | Mermaid sources: container, ingest flow, source status, roadmap |
| `machine-readable/` | `requirements.json`, `decisions.json`, `architecture-evaluation.json`: a snapshot of the 2026-11-24 package, not updated since; the markdown is canonical |

## Decisions at a glance

| ADR | Decision | Status |
|---|---|---|
| ADR-001 | Embed upstream as libraries in one binary | Accepted; amended by ADR-009 (2026-12-10) |
| ADR-002 | PostgreSQL, one schema per source | Superseded by ADR-009 (2026-12-10) |
| ADR-003 | Own versioned DTOs | Accepted |
| ADR-004 | Server emits OpenAPI 3.1 and 3.0.3 | Accepted |
| ADR-005 | Cursor pagination over cached sorted sets | Accepted; amended by ADR-009 (2026-12-10) |
| ADR-006 | Skip and flag unavailable feeds | Accepted |
| ADR-007 | Pinned upstream versions; release scope in config | Accepted (`add-oval-module` O5) |
| ADR-008 | No auth in the MVP; loopback by default, configurable | Accepted |
| ADR-009 | Owned SQLite storage: one file per item, generations, read-only mount | Accepted (2026-12-10; decided 2026-12-04) |

## Checks run on this package

The skill's `validate_requirements.py` reported 32 requirements, 6 assumptions and 6 out-of-scope items, with decisions verified. `traceability_report.py` linked 29 of 32 requirements to an ADR. The three left out (CON-004 licences, CON-006 default branch, NFR-007 logging) are not architecturally significant and need no ADR.
