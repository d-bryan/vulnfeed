# ADR-0021: The superpowers workflow, with requirements as plain documents

- Status: Accepted, amended by ADR-0023
- Date: 2026-12-08
- Revised: 2026-12-10 (pull requests go against `master`, not `staging`; amended by ADR-0023, which retires `staging`)
- Supersedes: ADR-0013
- Amends: ADR-0008 (where the shared scenario list lives), ADR-0019 (what a feature branch is for), ADR-0020 (OpenSpec no longer runs with `pnpm dlx`)

## Context

ADR-0013 ran all development through OpenSpec 2.1.1: requirements of record in `openspec/specs/`, every piece of work an OpenSpec change with a proposal, delta specs, `design.md` and `tasks.md`, the `/opsx` workflows, `openspec validate` in CI, and generated skills in `.agents/skills/` linked from `.claude/skills/`.

All nine milestone changes are built and archived. The owner now wants to run development through the superpowers Claude Code plugin instead: brainstorming into a design doc, a written plan, test-first implementation, code review, verification and a finishing step. The repo already holds one superpowers design and plan (`docs/superpowers/`, 2026-11-30).

OpenSpec reached further than the docs. `make scenarios-check` read the client scenarios from `openspec/specs/sdk-scenarios/spec.md` and applied the deltas of active changes; `make check` and CI job `openspec` ran both `openspec validate` commands; `tools/versions.env` pinned the CLI.

## Options

**A. Requirements as plain documents in `docs/requirements/<capability>.md`.** The 17 capability files move unchanged in content and keep their headings (`### Requirement:`, `#### Scenario:`, SHALL, GIVEN, WHEN, THEN). A design doc says which requirements change; the same pull request edits them before the tests and code.

**B. Fold requirements back into SPEC-001 to SPEC-005.** One document per area, but a large rewrite, and it undoes the separation of requirements from design that ADR-0013 made.

**C. Drop the requirement files.** Design docs become the only record of intent and the scenario titles move to a small `tests/scenarios.yaml`. Least to maintain, but there is no living statement of what the repo does.

## Decision

Option A.

- Development runs through the superpowers skills. `superpowers:brainstorming` writes `docs/superpowers/specs/YYYY-MM-DD-<topic>-design.md`; `superpowers:writing-plans` writes `docs/superpowers/plans/YYYY-MM-DD-<topic>.md`; the build is test first; `superpowers:finishing-a-development-branch` ends with the work committed on the feature branch; the owner pushes it and opens the pull request against `master`. Agents never push or open, merge or close pull requests.
- The owner approves twice: the design doc, before anything is built, and the pull request, before it merges into `master`.
- Requirements of record live in `docs/requirements/`, one file per capability, with the capability map in `docs/requirements/README.md`. They change by ordinary review, in the same pull request as the behaviour, and before its tests.
- Client scenarios are `docs/requirements/sdk-scenarios.md`. `make scenarios-check` reads only its `## Requirements` section and fails when the file is missing or holds no scenario (ADR-0008 as amended).
- No tool replaces `openspec validate`: `make scenarios-check` is the only parser of a requirement file. The `make check` target `openspec-check` becomes `workflow-check` and keeps only `sdktool workflow-lint`; CI job `openspec` becomes `workflows`.
- `OPENSPEC_VERSION` leaves `tools/versions.env` (ADR-0020's `pnpm dlx` use for OpenSpec ends).
- `.claude/settings.json` enables `superpowers@claude-plugins-official`. Plugins cannot be pinned there; `DEPENDENCIES.md` records the version the workflow was written against.
- OpenSpec's archived changes, the last active change and `openspec/config.yaml` move to `docs/history/openspec/`. The generated OpenSpec skills are deleted.
- A feature branch (ADR-0019) carries one design doc's work instead of one OpenSpec change.

## Consequences

- No CI check enforces requirement structure any more. A malformed `### Requirement:` heading outside `sdk-scenarios.md` goes unnoticed until review.
- Requirement history is in git and in the design docs, not in delta specs.
- Archived changes, `docs/m0-findings.md`, the 2026-11-30 superpowers docs and earlier ADRs keep their OpenSpec wording as history.
- The superpowers plugin follows its marketplace. A new release can change the workflow with no change to this repo.
- The changelog's Tooling lines record "OpenSpec removed" for the next release.
