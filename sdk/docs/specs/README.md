# Specs and design

Durable design lives in `docs/specs/SPEC-001` to `SPEC-005`. Requirements live in `docs/requirements/`, one file per capability, with the capability map and the rules for writing them in [`docs/requirements/README.md`](../requirements/README.md). Work runs through the superpowers workflow in `CLAUDE.md`. ADR-0021 records the decision; until 2026-12-08 the repo used OpenSpec (ADR-0013).

## Where things live

| Path | Holds | Changed by |
|---|---|---|
| `docs/requirements/<capability>.md` | Requirements of record | The pull request that changes the behaviour, before its tests and code |
| `docs/superpowers/specs/` | Design docs, `YYYY-MM-DD-<topic>-design.md` | `superpowers:brainstorming`; the owner approves each before work starts |
| `docs/superpowers/plans/` | Implementation plans, `YYYY-MM-DD-<topic>.md` | `superpowers:writing-plans` |
| `docs/specs/SPEC-001` to `SPEC-005` | Durable design: formats, layouts, settings, tool choices. No requirements. | People, by review |
| `docs/adr/` | Decisions | New ADRs only; old ones are superseded, never edited |
| `docs/history/openspec/` | The OpenSpec changes and config used until ADR-0021 | Nothing; history |

## Milestone changes

History. The milestone plan was written as OpenSpec changes and built in this order, each assuming the earlier ones archived. All nine are in `docs/history/openspec/changes/`.

| Order | Change | Milestone | Creates capabilities |
|---|---|---|---|
| 1 | `add-ci-foundation` | M1 | `ci-pipeline`, `repo-tooling` |
| 2 | `add-spec-pinning` | M1 | `spec-pinning`, `spec-subset-rules` |
| 3 | `add-spec-intake` | M1 | `spec-intake` |
| 4 | `add-sdk-generation` | M2 | `sdk-generation`, `sdk-build-gates` |
| 5 | `add-contract-testing` | M3 | `contract-testing`, `scenario-coverage` |
| 6 | `add-integration-testing` | M3b | `integration-testing`, `sdk-scenarios`, `sdk-examples` |
| 7 | `add-sdk-customization` | M4 | `sdk-customization` |
| 8 | `add-api-docs` | M5 | `api-docs` |
| 9 | `add-release-tooling` | M6 | `release-versioning`, `changelog`, `compatibility-table` |

## Follow-up changes

History. OpenSpec changes made after M6, in the order they were archived, all in `docs/history/openspec/changes/`. Each modifies capabilities that a milestone change created; none creates one. Work after ADR-0021 is recorded by its design doc and plan in `docs/superpowers/`, not here.

| Archived | Change | Follows | Modifies capabilities |
|---|---|---|---|
| 2026-12-01 | `fix-asciidoc-xrefs` | M5 | `api-docs` |
| 2026-12-01 | `add-staging-branch` | M1 | `ci-pipeline` |
| 2026-12-01 | `switch-to-pnpm` | M2 | `sdk-build-gates` |
| 2026-12-01 | `fix-drift-review-high` | M1 | `repo-tooling` |
| 2026-12-01 | `fix-drift-review-medium-docs` | M6 | `repo-tooling` |
| 2026-12-01 | `fix-drift-review-medium-tests` | M3, M3b, M6 | `integration-testing`, `changelog` |
| 2026-12-01 | `fix-multiarch-image-pins` | M1 | `repo-tooling` |
| never (moved to history 2026-12-08) | `accept-adrs-0014-0020` | M0 | none (docs only: ADR-0014 to ADR-0020 Accepted) |

## Checks

| Check | Where it runs |
|---|---|
| `make scenarios-check` | CI job `scenarios`, `make check` |
| `make workflow-check` | CI job `workflows`, `make check` |
| `superpowers:verification-before-completion` and `make check` | Before a pull request is opened |
