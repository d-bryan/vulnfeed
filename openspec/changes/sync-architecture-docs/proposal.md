# Proposal

## Why

Each change lists the `docs/architecture/` updates it implies but does not make them; the OpenSpec apply guidance leaves `docs/` to the owner. Those updates have piled up, and some design text no longer matches what was built. The first push should publish docs that describe the code. This change applies every pending update in one place, after the review pass, so the docs capture the review's outcome too.

## What Changes

Bring `docs/architecture/` in line with the code and the main specs, using every pending list from the archived changes and from this phase.

**Known now:**

- `06-ARCHITECTURE.md`:
  - the database settings (`database.ingest_dsn`, `database.serve_dsn`, `database.serve_role`) replace the single `dsn`;
  - the status schema is `meta`;
  - `ingest` prepares the database (`internal/db.Prepare`), and the first-run script creates only the roles;
  - the compose layout: project `vulnfeed-local`, the `vulnfeed` (serve) service, the one-shot `ingest` service holding the ingest credentials alone, PostgreSQL unpublished;
  - the `VULNFEED_PUBLISH_ADDR` and `VULNFEED_PUBLISH_PORT` variables, and the `deploy/` files.
- ADR-008: the publish variable names. ADR-002: the preparation details, if the review changes them.
- `09-VALIDATION-PLAN.md`:
  - TEST-018 to pass;
  - TEST-005 to pass after the first CI run;
  - TEST-004: role recipe done, driver half pending;
  - TEST-017 partial;
  - TEST-020 and TEST-021 as far as they are run.
- `02-REQUIREMENTS.md`: FR-013 (readiness half done); NFR-004 and NFR-005 measures, if their wording needs the compose details.
- `08-IMPLEMENTATION-ROADMAP.md`:
  - the phase 0 gate items done;
  - this final pre-push step recorded in phase 4: `harden-e2e-checks`, `review-security-pass`, this change, then the first push.
- `README.md`: the status line and the decisions table.
- The design drift recorded in `06-ARCHITECTURE.md`, not by editing archived changes. Example: `add-local-deployment`'s design predates the `ingest` compose service and the `vulnfeed-local` project name.
- `machine-readable/*.json`: regenerate it from the markdown, or keep it as a dated snapshot. `CLAUDE.md` currently says it lags. The owner decides in design.
- `CLAUDE.md` and `openspec/config.yaml`: a consistency pass against the docs.

**Collected for the owner, not edited here** (this repository never edits the SDK repository):
- the SDK repository updates: module path and image name `github.com/d-bryan/vulnfeed`, error schema `ErrorModel`, the `meta` tag with `health` and `ready`, the `/readyz` operation, and the tag and operation-ID conventions.

**Known later:** whatever `harden-e2e-checks` and `review-security-pass` change, and any modules built before this step.

The frozen package snapshot (`docs/vulnerability-feed-unified-vulnerability-api-design-package.md`) is left unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Documentation only; `.openspec.yaml` sets `skip_specs: true`.

## Impact

- **Design IDs:** the docs' own IDs listed above. No requirement, ADR decision or open question changes meaning here. A doc update that would change a decision stops and goes to the owner as a superseding ADR instead.
- **Roadmap:** phase 4, the last item of the final pre-push step, after `review-security-pass`.
- **OpenAPI output:** none.
- **Files:** `docs/architecture/` (this change is the explicit exception to "changes do not edit `docs/`"), possibly `CLAUDE.md` and `openspec/config.yaml`.
- **Out of scope:** the frozen package snapshot, and any edit to `../vulnerability-feed-sdk`.
- **Planning:** design and tasks are written when this step starts, against the docs and code as they are then.
