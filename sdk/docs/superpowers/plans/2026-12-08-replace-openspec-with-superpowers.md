# Replace OpenSpec with the superpowers workflow: plan

Design: [2026-12-08-replace-openspec-with-superpowers-design.md](../specs/2026-12-08-replace-openspec-with-superpowers-design.md). This is the plan the owner approved, kept as written.

## Context

The owner wants to stop using OpenSpec (`openspec` CLI, `/opsx:*`, `openspec/`) and run development through the superpowers Claude Code plugin: brainstorming, design doc, plan, test-first build, review, then the finishing step. `docs/superpowers/` already holds one design and one plan from 2026-11-30.

OpenSpec is wired into more than the docs:
- `make scenarios-check` reads the 18 client scenario titles from `openspec/specs/sdk-scenarios/spec.md` and applies the deltas of active changes (`tools/sdktool/internal/scenarios/scenarios.go:93,101`).
- `make openspec-check` is a `make check` target and has a CI job (`openspec`). The CI job list, `CHECK_TARGETS` and SPEC-005 must stay in step, which `repocheck/ci_parity_test.go` and `spec005_test.go` check.
- `tools/versions.env` pins `OPENSPEC_VERSION=2.1.1`.
- There are 17 requirement files of record (about 1,460 lines), 10 generated skills in `.agents/skills/`, 10 symlinks in `.claude/skills/`, and ADR-0013.

Decisions taken in this conversation:
- **Requirements become plain docs** in `docs/requirements/<capability>.md`, with the same content.
- **`.claude/settings.json` is committed**, enabling `superpowers@claude-plugins-official`. It is unpinned; DEPENDENCIES.md records that 7.0.2 is the version the docs were written against.
- **`CLAUDE.local.md` stays absent.** It is untracked and personal, so there is nothing to update.
- **Two owner checkpoints:** approval of the design doc (the brainstorming gate), then approval of the PR before it merges into `staging`. There are no stops in between.

My calls:
- The new ADR-0021 is `Accepted`, because the owner decided here. ADR-0013's status becomes "Superseded by ADR-0021", following the precedent of ADR-0012.
- OpenSpec history is moved to `docs/history/openspec/`, not deleted.
- No replacement structure validator is added. `scenarios-check` is the only parser.
- The check target is renamed `openspec-check` → `workflow-check`. It keeps the `workflow-lint` step, and the CI job is renamed `openspec` → `workflows`.
- Historical docs keep their OpenSpec wording: `docs/history/*`, `docs/m0-findings.md`, the 2026-11-30 superpowers docs and the bodies of ADRs 0011 to 0020.

## Setup

- Work in a worktree branched from `staging`, on branch `replace-openspec-with-superpowers`.
- Commit messages are prefixed `replace-openspec-with-superpowers:`.
- Dogfood the new workflow: first write `docs/superpowers/specs/2026-12-08-replace-openspec-with-superpowers-design.md`, built from this plan, plus the matching plan under `docs/superpowers/plans/`.

## Steps

### 1. Decision record
- Add `docs/adr/0021-superpowers-workflow-with-plain-requirement-docs.md` (Context, Options, Decision, Consequences). It:
  - supersedes ADR-0013;
  - amends ADR-0008 (where the scenario list lives);
  - amends ADR-0019 (feature branch per superpowers design, not per OpenSpec change);
  - amends ADR-0020 (no more OpenSpec through `pnpm dlx`).
- Change the status line of ADR-0013 and update the rows for 0008, 0013, 0019, 0020 and 0021 in `docs/adr/README.md`.

### 2. Move requirements and history (git mv, so history is kept)
- Move `openspec/specs/<cap>/spec.md` to `docs/requirements/<cap>.md` for all 17 capabilities.
  - Keep the headings `## Purpose`, `## Requirements`, `### Requirement:` and `#### Scenario:` (SHALL plus GIVEN, WHEN, THEN) as the house format.
  - Change the title `# <cap> Specification` to `# <cap>`.
- Add `docs/requirements/README.md` with:
  - the format rules carried over from `openspec/config.yaml` (one behaviour per requirement, scenarios cover error cases, the `scenario:` marker rule);
  - the capability map, moved from `docs/specs/README.md`;
  - the rule that a requirement changes in the same PR as its tests and code, before them.
- Move `openspec/changes/archive/*`, the active `openspec/changes/accept-adrs-0014-0020/` and `openspec/config.yaml` to `docs/history/openspec/`, then remove `openspec/`.
- Delete the generated `.agents/skills/openspec-*`, `.agents/skills/.openspec-target` and the 10 symlinks in `.claude/skills/`. Remove the directories once they are empty.

### 3. scenarios-check (test first)
1. In `tools/sdktool/internal/scenarios/scenarios_test.go`, point the fixtures at `docs/requirements/sdk-scenarios.md`. Delete the delta tests (RENAMED, REMOVED, MODIFIED, ADDED, active changes). Keep or add these cases:
   - a missing file errors;
   - a file with no scenarios errors;
   - duplicate titles are handled as they are today.

   Run `go test ./internal/scenarios/`; it fails.
2. In `scenarios.go`, read the new path and drop the changes glob, the delta application and the regexes that only deltas use. Update the comments.
3. Change the failure label at `tools/sdktool/main.go:151` from `"openspec"` to `"requirements"`.
4. Keep `"OPENSPEC": "OpenSpec"` in `internal/release/changelog.go:27`, with a comment saying why: it names the removed pin in the changelog's "OpenSpec removed" Tooling line.

### 4. Make, CI and pins (changed together)
- **`Makefile`:**
  - drop the `OPENSPEC` variable;
  - rename `openspec-check` → `workflow-check`, which runs only `$(SDKTOOL) workflow-lint`, in the same position in `CHECK_TARGETS` and `.PHONY`;
  - update the `##` help line.
- **`.github/workflows/ci.yml`:** rename job `openspec` → `workflows`. Its steps are checkout, load versions, setup-go and `make workflow-check`. It no longer needs mise, node or pnpm.
- **`tools/versions.env`:** remove `OPENSPEC_VERSION`.
- **SPEC-005:** remove the `OPENSPEC_VERSION` row in §4.1 and replace the `openspec` job row in §4.5.
- Run `make changelog`; `CHANGELOG.md` gains the "OpenSpec removed" line under Unreleased.

### 5. Claude settings
- Add `.claude/settings.json` containing `{"enabledPlugins": {"superpowers@claude-plugins-official": true}}`. Confirm the key format against the current Claude Code docs before writing it.

### 6. Docs
- **`CLAUDE.md`:**
  - **Reading order:** `docs/requirements/` replaces the `openspec/` files.
  - **New "Working with superpowers" section, replacing the `/opsx` table**, with these steps:

    | Step | Skill | Notes |
    |---|---|---|
    | Design | `superpowers:brainstorming` | Writes `docs/superpowers/specs/YYYY-MM-DD-<topic>-design.md`. The owner approves it; this is checkpoint 1. |
    | Plan | `superpowers:writing-plans` | Writes `docs/superpowers/plans/YYYY-MM-DD-<topic>.md`. Its first tasks edit `docs/requirements/`. |
    | Isolate | `superpowers:using-git-worktrees` | Branch from `staging`. |
    | Build | `superpowers:subagent-driven-development` or `superpowers:executing-plans`, with `superpowers:test-driven-development` | |
    | Debug | `superpowers:systematic-debugging` | |
    | Review | `superpowers:requesting-code-review` | |
    | Verify | `superpowers:verification-before-completion` | `make check`. |
    | Finish | `superpowers:finishing-a-development-branch` | Always a PR against `staging`; never merge locally or into `master`. The owner approves the PR; this is checkpoint 2. |

  - **Rules:**
    - specs come first, through `docs/requirements/`;
    - requirements are not bent to fit code: revise the design doc and the requirement, and add a superseding ADR when a decision changes;
    - commit messages name the topic slug.
  - **Hard rule:** the scenarios come from `docs/requirements/sdk-scenarios.md`.
  - **Commands table:** drop the `openspec` rows.
  - **Milestones table:** the column becomes "Changes (history in `docs/history/openspec/`)".
  - **Owner approval paragraph:** the two checkpoints.
- **`docs/specs/README.md`:**
  - retitle it "Specs and design";
  - rewrite the "Where things live" table;
  - keep the milestone and follow-up tables as history, with paths to `docs/history/openspec/changes/`;
  - move the capability map to `docs/requirements/README.md`;
  - update the Checks table.
- **SPEC-001 to SPEC-005:** change "Requirements live in OpenSpec (ADR-0013)" and the capability path tables to `docs/requirements/` (ADR-0021). Also update SPEC-003 §4.5 line 123.
- **`docs/PROJECT_STRUCTURE.md`:**
  - in the tree, remove `openspec/`, `.agents/` and `.claude/skills`, and add `docs/requirements/` and `.claude/settings.json`;
  - update the "changed by" rules and the "a requirement" row;
  - update the `docs/superpowers/` line.
- **`README.md`:** at line 89, "OpenSpec validation" becomes "workflow lint"; the link at line 97 points to `docs/requirements/`.
- **`DEPENDENCIES.md:58`:** the OpenSpec pin note is replaced by a superpowers note: enabled through `.claude/settings.json`, written against 7.0.2, not pinnable.
- **`tests/README.md`:** fix any path to the scenario list.

## Verification
- `cd tools/sdktool && go vet ./... && go test ./...`: scenarios, repocheck CI parity, SPEC-005 coverage and changelog tests pass.
- `make sdktool-check workflow-check scenarios-check`.
- `make changelog`, then `git diff CHANGELOG.md` shows only "OpenSpec removed".
- `make check` (Podman). Report exactly which targets ran and their results; image or registry targets may need `podman login` or network access.
- `rg -il 'openspec|opsx'`, excluding `docs/history/`, `docs/m0-findings.md`, the 2026-11-30 superpowers docs, the bodies of ADRs 0011 to 0013, 0019 and 0020, and `changelog.go`, returns nothing.
- `.claude/settings.json` parses as JSON, and a fresh `claude` session in the worktree lists superpowers as enabled.
- `git diff --staged` reviewed. Commit, push the branch and open a draft PR against `staging`. No tags.
