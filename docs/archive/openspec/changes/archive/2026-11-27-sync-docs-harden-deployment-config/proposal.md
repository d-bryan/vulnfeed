# Proposal

## Why

`harden-deployment-config` was archived on 2026-11-27 (commit `511bfbd`). It fixed six findings of the full code review (CR-039, CR-040, CR-042 CI part, CR-045, CR-055, CR-057):
- both vulnfeed compose services run with `no-new-privileges` and every capability dropped, and `serve` with a read-only root filesystem;
- `deploy/sql/roles.sql` reads the role passwords from the environment, so none is in psql's argv, creates only missing roles, so a re-run is safe, and keeps its own statements out of the server log;
- `serve` gets `GOMEMLIMIT` 1GiB from compose, and the CPE cache was measured with the 128 largest pair lists built;
- every CI job has `timeout-minutes`;
- the licences of the four upstreams are in `third_party/` and in both images, and every copied goval file carries an Apache-2.0 notice;
- `deploy/README.md` recommends `sslmode=verify-full` for a database on another host.

`docs/architecture/` still describes the earlier state. For example, 06's roles recipe shows a plain `CREATE ROLE` and calls the admin step a run-once step, its compose services table lists no container settings, its "Licences are bundled." names nothing, and 02's CON-004 has no evidence that it is met. This follow-up brings the documentation in line with what was built, and records the owner's three decisions taken at apply on 2026-11-27 (memory, capabilities, `log_transaction_sample_rate`).

## What Changes

Documentation, `CLAUDE.md` and one bullet of `openspec/config.yaml` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-27-harden-deployment-config/`: its design (D1 to D8, O1 to O3, Risks, the doc-update list and the "Apply notes", which hold the owner's decisions at apply), `measurements.md`, its specs and its `tasks.md`;
- its commits (`git log --oneline --grep '^harden-deployment-config:'`, tasks 1.1 to 7.5) and the archive commit `511bfbd`;
- the code on `master`, checked by `grep` for every name written.

- **`06-ARCHITECTURE.md`:**
  - **Components table** (CON-004, NFR-005): the `deploy/` and `third_party/` rows.
  - **"Configuration":** a comment in the YAML block on `sslmode`, and one sentence (CR-057, OOS-006).
  - **"Database setup", "Roles":** passwords from the environment, guarded creates, safe to re-run, the session's logging settings (CR-040).
  - **"Pagination", the `cpe` Memory bullet:** the later full-LRU figure (NFR-003).
  - **"Local deployment":** the two service rows, a "Container settings" paragraph (privileges, read-only `serve`, no `ingest` limit, `GOMEMLIMIT` with the measurement), a licence bullet under "Images", and the e2e paragraph's fourth run (CR-039, CR-045, CR-055).
  - **"Security":** a bullet for the container settings and the role script, "Licences are bundled." made specific, and a TLS sentence.
- **`02-REQUIREMENTS.md`:** NFR-003 gains the full-LRU measurement and `GOMEMLIMIT`; NFR-005 the container settings and the role script; CON-004 how it is met.
- **`03-QUALITY-ATTRIBUTES.md`:** the CPE memory sentence under the NFR table gains a pointer to the later figure (beyond the archived design's list; see design D6).
- **`08-IMPLEMENTATION-ROADMAP.md`:** phase 4's "bundled LICENSE and NOTICE" is marked done, and a dated update follows `harden-serve-http`'s.
- **`09-VALIDATION-PLAN.md`:** the header sentence, TEST-004's role half, TEST-017, TEST-018 and TEST-019.
- **`CLAUDE.md`:** the `Dockerfile, deploy/` repo-map row and one design-invariant bullet.
- **`openspec/config.yaml`:** the "serve image stays distroless" invariant gains the container settings.
- **No change needed:**
  - **`01`, `04`, `05`, `07`, `10`, `README.md` and the diagrams:** nothing they state changed.
  - **NFR-001, NFR-004, BR-001 to BR-004, FR-001 to FR-013, CON-001 to CON-003, CON-005 to CON-007:** their text holds.
  - **The OpenAPI contract:** unchanged; `api/` is untouched.
  - **ADR-001 to ADR-008:** no decision or Status changes, and no dated note is needed (see design, "ADR check").
  - **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`. The archive already synced the delta spec (`local-deployment`) into `openspec/specs/`.

## Impact

- **Design IDs:** NFR-003, NFR-005, CON-004, TEST-004, TEST-017, TEST-018, TEST-019; the phase 4 roadmap entry and its "bundled LICENSE and NOTICE" item. NFR-004, ADR-005, ADR-006 and ADR-008 are checked and need no text change. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents a finished change and moves no gate.
- **OpenAPI output:** none.
- **Files:**
  - `docs/architecture/02-REQUIREMENTS.md`, `03-QUALITY-ATTRIBUTES.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md` and `09-VALIDATION-PLAN.md`;
  - `CLAUDE.md` and `openspec/config.yaml`.

  Nothing in the frozen package snapshot or `machine-readable/`, and no ADR file.
- **Out of scope:**
  - any code, `deploy/`, `third_party/` or `api/`;
  - the sibling changes merged with it: `guard-empty-loads`, `fix-api-data-edge-cases` and `harden-serve-http` (their docs are in), and `fix-oval-read-consistency` (its follow-up is not yet);
  - the two questions the archived design leaves to the owner (the licences of the other linked Go modules; this project's own licence), which are not documented as rules or given Q IDs here.
