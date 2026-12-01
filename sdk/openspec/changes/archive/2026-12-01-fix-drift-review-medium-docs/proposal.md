# Proposal

## Why

The drift review of 2026-12-01 found medium-severity drift in the project documents and in what git tracks. Several documents still describe the repository as a plan:
- CLAUDE.md, `docs/PROJECT_STRUCTURE.md` and `docs/specs/README.md` say the nine planned changes "already exist" waiting to be built, though all are archived.
- The README says "Status: planned".
- No document lists the follow-up changes made since M6.

Other documents point at things that do not exist or are stale:
- Two documents describe `.claude/commands/opsx/`, which does not exist. The generated OpenSpec skills are tracked under `.agents/skills/` and linked from `.claude/skills/`.
- The README's "In CI" list names four of the ten CI jobs.
- `DEPENDENCIES.md` still asks for tools "to fill in at M1" that `tools/versions.env` pins.

And two `.pyc` files are tracked although `.gitignore` ignores `__pycache__/`. `.gitignore` also repeats its fixture lines. Follow-up to milestone M6.

## What Changes

- **CLAUDE.md:** "Working with OpenSpec" describes the current state (milestones archived; new work through `/opsx:propose` or `/opsx:new`). The OpenSpec-files rule names `.agents/skills/` and the `.claude/skills/` links.
- **`docs/PROJECT_STRUCTURE.md`:** the tree and the generated-paths table show `.agents/skills/` and the `.claude/skills/` links, drop `.claude/commands/opsx/`, and stop calling `openspec/changes/` the planned changes.
- **`docs/specs/README.md`:** the change table becomes "Milestone changes" (all archived), plus a "Follow-up changes" table of the changes since M6 and the capabilities each modified.
- **README:** "Status" says M0 to M6 are done and `0.1.0` is prepared. "In CI" lists every job by pointing at SPEC-005 section 4.5. The diagram shows `make docs` writing `docs/api/*`.
- **`DEPENDENCIES.md`:** the pinned tools are ticked with their versions, and the review date is updated.
- **Git hygiene:** the two tracked `.pyc` files are removed from git, the duplicate `.gitignore` lines go, and a repository check fails when any tracked file matches `.gitignore`.

Out of scope: the spec and test items of the review (`fix-drift-review-medium-tests`), and the low-severity items.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `repo-tooling`: adds "No ignored file is tracked".

## Impact

Changed: `CLAUDE.md`, `README.md`, `DEPENDENCIES.md`, `docs/PROJECT_STRUCTURE.md`, `docs/specs/README.md`, `.gitignore`. Removed from git: `tests/python/__pycache__/*.pyc` and `tests/python/contract/__pycache__/*.pyc`. New: `tools/sdktool/repocheck/gitignore_test.go`.
