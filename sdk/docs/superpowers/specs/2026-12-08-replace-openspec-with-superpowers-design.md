# Replace OpenSpec with the superpowers workflow: design

- Date: 2026-12-08
- Decision: ADR-0021 (supersedes ADR-0013)
- Approved by the owner on 2026-12-08, before the build

## Intent

The owner wants development to run through the superpowers Claude Code plugin instead of OpenSpec. Everything that required OpenSpec goes: the CLI pin, the CI check, the generated skills, and the `/opsx` instructions in `CLAUDE.md` and `docs/`. The requirements and the scenario coverage check stay.

## Goals

- `CLAUDE.md`, `docs/` and `.claude/` describe one workflow: brainstorming, a design doc, a plan, a test-first build, review, verification, then a pull request against `staging`.
- The requirements of record survive with their content intact.
- `make check` and CI pass with no OpenSpec tool installed.

## Non-goals

- Rewording requirements beyond what removing OpenSpec forces.
- Rewriting history: archived changes, `docs/m0-findings.md`, earlier ADR bodies and the 2026-11-30 superpowers docs keep their wording.
- Creating `CLAUDE.local.md`. It is personal, untracked and does not exist.

## Approaches

| Approach | Trade-off | Chosen |
|---|---|---|
| Requirements as plain docs in `docs/requirements/<capability>.md` | The smallest rewrite and one source of truth; no validator | Yes (owner) |
| Requirements folded into SPEC-001 to SPEC-005 | One file per area, but a large rewrite that undoes ADR-0013's split of requirements and design | No |
| Requirements dropped; scenarios in `tests/scenarios.yaml` | Least to maintain, but no living record of behaviour | No |

## Decisions

- **Owner's decisions:**
  - **Approvals:** the owner approves twice, first the design doc, then the pull request.
  - **Plugin setting:** `.claude/settings.json` enables `superpowers@claude-plugins-official`. It is unpinned, and `DEPENDENCIES.md` records 7.0.2.
- **Calls made during the build:**
  - **Coverage check:** `scenarios-check` reads `docs/requirements/sdk-scenarios.md` and no longer applies deltas. It now fails when that file is missing or holds no scenario; before, a missing file meant zero scenarios and a pass.
  - **Requirement changes:** in capability `scenario-coverage`, the requirement "The scenario list exists" is added and the scenario "Planned change not started" is removed. In capability `ci-pipeline`, "OpenSpec structure is validated" and "Archived changes are complete" are removed.
  - **Make and CI:** the target `openspec-check` becomes `workflow-check`, and CI job `openspec` becomes `workflows`. Both keep only `sdktool workflow-lint`.
  - **Pin:** `OPENSPEC_VERSION` is removed, and `make changelog` writes "OpenSpec removed".
  - **History:** the OpenSpec history moves to `docs/history/openspec/`, including `accept-adrs-0014-0020`, which was merged but never archived. The generated skills are deleted.

## Left to the builder

Wording of the docs, as long as no prose keeps describing OpenSpec as the current workflow.
