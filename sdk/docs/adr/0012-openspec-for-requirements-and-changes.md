# ADR-0012: OpenSpec holds the requirements of record and drives each change

- Status: Superseded by ADR-0013
- Date: 2026-11-20
- Amends: ADR-0011 (where requirements live and how they are checked; EARS itself is unchanged)

## Context

ADR-0011 put EARS requirements in tables inside `docs/specs/SPEC-001` to `SPEC-005`, checked by `make reqs-check`. The repo has since been initialised with OpenSpec 2.1.1 (`openspec init --tools claude --scope project`), schema `spec-driven`, with the workflows propose, explore, new, continue, apply, update, sync, archive, verify and onboard.

OpenSpec keeps requirements in `openspec/specs/<capability>/spec.md` as `### Requirement:` blocks with `#### Scenario:` blocks, and changes them only through deltas (ADDED, MODIFIED, REMOVED) in a change folder that also holds a proposal, a design and a task list. `openspec validate --strict` checks the structure. Its keyword check only recognises upper case `SHALL` and `MUST`.

Keeping both the SPEC tables and OpenSpec as sources of truth would let them drift.

## Options

**A. Convert every SPEC table into OpenSpec specs up front.** One large change that adds 137 requirements before any code exists. OpenSpec's own guidance warns that bulk converting requirement documents produces large specs nobody trusts.

**B. Keep the SPEC tables as the source and use OpenSpec only for change tracking.** Two copies of every requirement.

**C. Move requirements into OpenSpec one milestone at a time.** Each milestone is one or more OpenSpec changes. A change takes its rows from the draft tables, writes them as ADDED requirements in OpenSpec format, and deletes the rows from the drafts. After archive, `openspec/specs/` is the record for that behaviour.

## Decision

Option C.

- `openspec/specs/` holds the requirements of record. `docs/specs/SPEC-001` to `SPEC-005` keep their design sections and hold draft rows only until a change moves them.
- Requirements keep EARS (ADR-0011) inside OpenSpec's format: `### Requirement: <ID> <name>`, one EARS statement with upper case `SHALL`, scenarios mapped from the EARS clauses.
- Verification moves from a Verified by column into `tasks.md`: each requirement gets a test task naming the test and its `req: <ID>` marker.
- Capabilities and their allowed system names are listed in `docs/specs/README.md`.
- The `spec-driven` schema is used unchanged. Project rules go in `openspec/config.yaml`. A forked schema (for example one with a test plan artifact, like the community `anvil` schema) was considered and rejected for now: it adds a schema to maintain across OpenSpec upgrades, and config rules plus the task rules cover the need.
- `make reqs-check` is retargeted at OpenSpec files (REL-040 to REL-048). CI also runs `openspec validate --all --strict` and `openspec validate --archived`.
- Changes are archived inside the milestone's pull request, after CI is green, so each pull request carries code and spec diff together.
- The OpenSpec CLI is pinned in `tools/versions.env` (`OPENSPEC_VERSION=2.1.1`). Generated OpenSpec skill and command files under `.claude/` are refreshed with `openspec update`, never edited by hand.

## Consequences

- The first change, `add-requirements-lint`, sets up the checks every later change is held to.
- Milestones map to named changes (`CLAUDE.md`).
- `/opsx:onboard` is not used: it looks for a small improvement in existing code, and this repo starts with none.
- ADR-0011's statements about spec layout and the Verified by column are replaced by this ADR. Its choice of EARS stands.
