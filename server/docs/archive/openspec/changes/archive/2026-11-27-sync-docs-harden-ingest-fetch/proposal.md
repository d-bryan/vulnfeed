# Proposal

## Why

`harden-ingest-fetch` was archived on 2026-11-27 (commit `8c25d77`). It fixed six findings of the full code review (CR-008, CR-009, CR-010, CR-038, CR-043, CR-053):
- `ingest` installs a bounded default HTTP transport at start, so a stalled fetch fails its item instead of holding the source lock, and `ingest.http_proxy` rides on that transport, so it reaches every fetch, the GHCR ones included; upstream's `http-proxy` key is now empty;
- each module that owns an upstream has a bump guard on the upstream HTTP paths (`TestHTTPPathsMatchUpstream`);
- the binary refuses archive entries whose names are not local (`tarinsecurepath=0`, `zipinsecurepath=0`), and a full real `ingest cve` and `ingest cpe` confirmed the real artifacts load with it;
- `ingest` sets the git environment of the ingest image itself, so a host binary run has it too;
- MSRC records have a 16 MiB budget each, and MSRC redirects stay on the first request's scheme and host;
- configuration refuses Amazon Linux `1`.

It also added, with the owner's approval, a third compose project, `vulnfeed-test` (`deploy/tests/`), for full real ingests.

`docs/architecture/` still describes the earlier state. For example, 06 says `http-proxy` is "`ingest.http_proxy`" for "all three fetchers", its `ingest.http_proxy` comment says the value is "passed to the upstreams' http-proxy key", trust boundary 1 knows nothing of fetch limits or archive names, and "Local deployment" names two compose projects. This follow-up brings the documentation in line with what was built, and records the owner's decisions O1 to O4 (2026-11-26) and the task 4.3 scope addition (2026-11-27) where the design states what they changed.

## What Changes

Documentation, `CLAUDE.md` and one bullet of `openspec/config.yaml` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-27-harden-ingest-fetch/`: its design (D1 to D10, O1 to O4, Risks, the doc-update list and the "Apply notes"), `measurements.md`, its specs and its `tasks.md`;
- its commits (`git log --oneline --grep '^harden-ingest-fetch:'`, tasks 1.1 to 9.4) and the archive commit `8c25d77`;
- the code on `master`, and the pinned upstream sources in the module cache, checked by `grep` for every name written.

- **`06-ARCHITECTURE.md`:**
  - **Components table:** the `cmd/vulnfeed` (`//go:debug`), `internal/config` (Amazon `1`), `internal/ingest` (transport, git environment), `internal/source/msrc` (record budget, redirects) and `deploy/` (`tests/`) rows (CON-007, ADR-006, ADR-007).
  - **Trust boundary 1:** fetch limits, the proxy, archive names, MSRC's budget and redirects, the AL1 refusal and the AL2 catalog's missing cap.
  - **"Configuration":** the `ingest.http_proxy` comment (now wrong) and the `amazon` line.
  - **Release matrix, Amazon row:** `1` is refused (ADR-007, CON-005).
  - **"Database setup", upstream globals:** the intro, the `http-proxy` row (its value is now wrong), two new rows (the default transport, the git environment) and the owner-decisions sentence (now wrong in part).
  - **"Local deployment":** the `ingest` bullet's figures, the e2e paragraph's fifth run, and a "Full real ingests" paragraph naming `vulnfeed-test` as the third compose project (NFR-003, TEST-019).
  - **"Security":** fetch limits, archive names, MSRC; the git bullet's host route; the Amazon exception bullet.
- **`02-REQUIREMENTS.md`:** NFR-003 (the 2026-11-27 full ingest figures and how the method differs) and NFR-006 (a stalled fetch is a failed item).
- **`03-QUALITY-ATTRIBUTES.md`:** a pointer from the NFR-003, NFR-004 row to the new figures (beyond the archived design's list; see design D6).
- **`04-DOMAIN-MODEL.md`:** the `ingest msrc` failure cell gains the record budget (beyond the list; design D6).
- **`08-IMPLEMENTATION-ROADMAP.md`:** an "Update 2026-11-27, `harden-ingest-fetch`" after `fix-oval-read-consistency`'s.
- **`09-VALIDATION-PLAN.md`:** the header sentence, the trust-boundary bullet, TEST-011, TEST-016, TEST-017, TEST-018, TEST-019, and one "not verified" claim (the oldest host git).
- **ADR-001 and ADR-007:** a dated note each in the body; no decision or Status line changes.
- **`CLAUDE.md`:** four repo-map rows (`cmd/vulnfeed/`, `internal/api/, internal/config/, internal/archtest/`, `internal/ingest/`, `internal/source/msrc/`). The archived change already updated its invariants, bump checklists, the `deploy/` and hooks rows, the command list and "Local environment".
- **`openspec/config.yaml`:** the upstream-globals invariant gains the default transport and the git environment.
- **No change needed:**
  - **`01`, `05`, `07`, `10`, `README.md` and the diagrams:** nothing they state changed.
  - **FR-001 to FR-013, BR-001 to BR-004, NFR-001, NFR-002, NFR-004, NFR-005, NFR-007, NFR-008, CON-001 to CON-007:** their text holds (design, "Items checked").
  - **The OpenAPI contract:** unchanged; `api/` is untouched.
  - **ADR-002 to ADR-006 and ADR-008:** no decision or Status changes (design, "ADR check").
  - **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`. The archive already synced the delta specs (`ingest-runs`, `service-config`, `msrc-source`) into `openspec/specs/`.

## Impact

- **Design IDs:** NFR-003, NFR-006, CON-005, CON-007, ADR-001, ADR-006, ADR-007, TEST-011, TEST-016, TEST-017, TEST-018, TEST-019; the phase 4 roadmap entry. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents a finished change and moves no gate.
- **OpenAPI output:** none.
- **Files:**
  - `docs/architecture/02-REQUIREMENTS.md`, `03-QUALITY-ATTRIBUTES.md`, `04-DOMAIN-MODEL.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`, `adr/ADR-001-embed-upstream-libraries.md` and `adr/ADR-007-pinned-upstream-and-config-release-scope.md`;
  - `CLAUDE.md` and `openspec/config.yaml`.

  Nothing in the frozen package snapshot or `machine-readable/`.
- **Out of scope:**
  - any code, `deploy/`, `.claude/hooks/` or `api/`;
  - the sibling changes merged with it (`bound-serve-database-access`, `guard-empty-loads`, `fix-api-data-edge-cases`, `harden-serve-http`, `harden-deployment-config`, `fix-oval-read-consistency`), whose docs are in;
  - the residuals the archived design leaves to `review-security-pass` (trickle feeds, body-size caps on HTTPS vendor feeds, a lazy fetch by a tampered artifact, an old host git), which are recorded, not resolved.
