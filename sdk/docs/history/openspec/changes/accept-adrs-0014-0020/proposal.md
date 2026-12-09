# Proposal

## Why

ADR-0014 to ADR-0020 still say `Proposed`, but every one of them describes behaviour that is built, archived and released in `v0.1.0`:

- the pin of one `d-bryan/vulnfeed` release, exposed in every SDK as `SERVER_TAG`, with a local pin mode for development (ADR-0014, ADR-0015);
- generation from the server's OpenAPI 3.0.3 document (ADR-0016);
- the SDK-built ingest snapshot behind `make fixtures` and the local integration tests (ADR-0017);
- Prism from npm, managed with pnpm (ADR-0018, ADR-0020);
- the staging-to-master flow that CI job `branch-flow` enforces (ADR-0019).

The status lines only catch up with that. Follow-up to milestone M6.

## What Changes

- The `- Status:` line of each of the seven ADR files changes from `Proposed` to `Accepted`. ADR-0018 becomes `Accepted, amended by ADR-0020`, the form ADR-0002 uses and the one its row in `docs/adr/README.md` already carries.
- The status column of rows 0014 to 0020 in `docs/adr/README.md` changes the same way.
- No other line in any ADR body changes.

Out of scope: any edit to an ADR body; the documents that record history and keep saying "Proposed" (`docs/history/DECISIONS_NEEDED.md`, `docs/superpowers/specs/2026-11-30-retarget-to-vulnfeed-design.md`, `docs/superpowers/plans/2026-11-30-retarget-to-vulnfeed.md`, `openspec/config.yaml`, `openspec/changes/archive/`); any requirement, code or generated output.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. No requirement changes, so the change sets `skip_specs: true`.

## Impact

Changed: `docs/adr/0014-local-pin-mode-for-development.md`, `docs/adr/0015-server-is-vulnfeed-taken-as-published.md`, `docs/adr/0016-generate-from-the-servers-openapi-3-0-document.md`, `docs/adr/0017-sdk-built-ingest-snapshot-and-local-integration-tests.md`, `docs/adr/0018-prism-from-npm-pinned-by-lockfile.md`, `docs/adr/0019-staging-branch-before-master.md`, `docs/adr/0020-pnpm-instead-of-npm.md` and `docs/adr/README.md`: 14 lines in 8 files. At archive, `docs/specs/README.md` gets this change's row in "Follow-up changes", as that table requires.
