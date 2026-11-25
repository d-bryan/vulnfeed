# Proposal

## Why

`docs/architecture/` was last updated for `add-service-foundation` (`363ab95`). `add-local-deployment` and `add-ingest-framework` each listed the doc updates they imply, but neither got the per-change `sync-docs-<name>` follow-up:
- `add-local-deployment` was archived before the archive hook existed;
- the follow-up for `add-ingest-framework` was removed after the hook test.

The docs now describe a design the code has moved past. They still show a single `dsn`, `stale_after: TBD`, exit codes 0/1/2, and Q-001 and Q-002 open. Phase 1 (`add-cve-module`) is designed against these files next, so this catch-up change brings them back in line with the code first. Archives after this one get their own `sync-docs-<name>` follow-up from the hook.

## What Changes

Bring `docs/architecture/` in line with the code and the main specs for the two archived changes above, plus the drift found while listing them. Each item is checked against the code as built, not only against the archived design.

**From `add-local-deployment`** (its design, Migration Plan):
- `06-ARCHITECTURE.md`:
  - the database settings (`database.ingest_dsn`, `database.serve_dsn`, `database.serve_role`) replace the single `dsn`;
  - the status schema is `meta`;
  - `ingest` prepares the database (`internal/db.Prepare`), and the first-run script creates only the roles;
  - the compose layout: project `vulnfeed-local`, the `vulnfeed` (serve) service, the one-shot `ingest` service holding the ingest credentials alone, PostgreSQL unpublished;
  - the `VULNFEED_PUBLISH_ADDR` and `VULNFEED_PUBLISH_PORT` variables, and the `deploy/` files.
- ADR-008: the publish variable names.
- `09-VALIDATION-PLAN.md`:
  - TEST-018 passes (`deploy/e2e.sh`);
  - TEST-004: the role recipe is done, and the driver half waits for the first module;
  - TEST-017 is partial;
  - TEST-020 and TEST-021, as far as they have run.
- `02-REQUIREMENTS.md`: FR-013, the readiness half done (the schema-version check stays in phase 4). NFR-004 and NFR-005 measures change only if their wording needs the compose details.
- `08-IMPLEMENTATION-ROADMAP.md`: the phase 0 gate's compose item is done. TEST-005, the first CI run, stays open until the owner pushes.

**From `add-ingest-framework`** (its design, "Doc updates this change implies"):
- `06-ARCHITECTURE.md`:
  - `cmd/vulnfeed` exit codes 0/1/2/3, with 3 for partial success;
  - `internal/ingest`, `internal/status` and `internal/db` as built;
  - configuration: `stale_after: 168h`, `ingest.http_proxy`;
  - observability: upstream log15 lines are routed into the JSON log in every subcommand.
- `02-REQUIREMENTS.md`:
  - the NFR-008 default is 7 days;
  - the concurrent-ingest race note: every go-cve feed's `Insert<Feed>` runs in one transaction, not NVD only (the design's Context table);
  - FR-010: `ingest all` and the exit when a source is busy;
  - the Q-001 and Q-002 rows.
- `10-OPEN-QUESTIONS.md`: Q-001 answered (design D5: one global default of 7 days, with a per-source override) and Q-002 answered (design D2: 3 for partial success, 1 when no item succeeds).
- `09-VALIDATION-PLAN.md`: TEST-016 implemented; the framework half of TEST-011.
- `08-IMPLEMENTATION-ROADMAP.md`: skip-and-flag (ADR-006) moves from phase 2 to phase 1.

**Drift not listed by either change:**
- `04-DOMAIN-MODEL.md`: the `ok` to `stale` transition also names "the upstream file timestamp stops moving", but only the age trigger is built. The design decides whether to record that as a deferred open question or as a lifecycle note.
- `diagrams/roadmap.mmd`: phase 4 still lists "stale detection", which shipped with the ingest framework.
- `08-IMPLEMENTATION-ROADMAP.md`: record the final pre-push step in phase 4: `harden-e2e-checks`, then `review-security-pass`, then the first push.
- `README.md` (docs): the status line (dated 2026-11-24, "ready for design approval") and the decisions table.
- The design drift is recorded in `06-ARCHITECTURE.md`, not by editing archived changes. For example, `add-local-deployment`'s design predates the `ingest` compose service and the `vulnfeed-local` project name.
- `machine-readable/*.json`: regenerate it from the markdown, or keep it as a dated snapshot. `CLAUDE.md` currently says it lags. The owner decides in the design.
- `CLAUDE.md` and `openspec/config.yaml`: a consistency pass against the docs. `CLAUDE.md` already has the upstream-settings facts (`19dac0a`); `openspec/config.yaml` does not. `CLAUDE.md` 48 and `.claude/hooks/docs-sync-after-archive.sh` 12 and 42 still name `sync-architecture-docs`, which no longer exists after the rename; `sync-docs-*` already covers this change.

**Collected for the owner, not edited here** (this repository never edits the SDK repository):
- The SDK repository updates: module path and image name `github.com/d-bryan/vulnfeed`, error schema `ErrorModel`, the `meta` tag with `health` and `ready`, the `/readyz` operation, and the tag and operation-ID conventions.

The frozen package snapshot (`docs/vulnerability-feed-unified-vulnerability-api-design-package.md`) is left unchanged.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Documentation only; `.openspec.yaml` sets `skip_specs: true`.

## Impact

- **Design IDs:**
  - The docs' own IDs listed above.
  - Q-001 and Q-002 are marked answered, recording decisions the owner already made in `add-ingest-framework`.
  - No requirement, accepted ADR or other open question changes meaning here. A doc update that would change a decision stops and goes to the owner, as a superseding ADR where one applies.
  - The behaviour these updates describe is already built and specified in `openspec/specs/`. Nothing new is introduced.
- **Roadmap:** between phases 0 and 1. It runs now, before `add-cve-module`. It does not move a gate; it keeps the docs that phase 1 is designed against accurate.
- **OpenAPI output:** none.
- **Files:**
  - `docs/architecture/`: as a `sync-docs-<name>` change, this change falls under the existing exception to "changes do not edit `docs/`". It was first proposed as `sync-architecture-docs` and renamed on the owner's decision (design D1) so that the rule, the hook and `CLAUDE.md` cover it unchanged.
  - Possibly `CLAUDE.md` and `openspec/config.yaml`, and the archive hook's skip list, which still names `sync-architecture-docs`.
  - The archive hook skips this change by name, so archiving it creates no follow-up.
- **Out of scope:**
  - The frozen package snapshot.
  - Any edit to `../vulnerability-feed-sdk`.
  - The doc impact of `harden-e2e-checks` and `review-security-pass`, which goes through their own `sync-docs-*` follow-ups.
  - Owed items that need a decision the owner has not made. Those stay open questions.
