# ADR-0013: OpenSpec native requirements, with the milestone plan written as changes

- Status: Superseded by ADR-0021
- Date: 2026-11-20
- Supersedes: ADR-0011, ADR-0012
- Amends: ADR-0008 (the shared scenario list is now an OpenSpec capability, not `test/scenarios.yaml`)

## Context

ADR-0011 wrote requirements in EARS with numbered IDs in tables in `docs/specs/`. ADR-0012 kept EARS but moved requirements into OpenSpec one milestone at a time, with a custom `make reqs-check` enforcing EARS form, ID prefixes and system names.

The owner will run the whole development workflow through OpenSpec 2.1.1 (schema `spec-driven`, workflows propose, explore, new, continue, apply, update, sync, archive, verify, onboard). Layering EARS and IDs on top of OpenSpec meant a second format, a custom linter and a capability map of system names, all of which OpenSpec already covers in its own way:

- Its guide asks for one behaviour per requirement, stated with `SHALL` or `MUST`, observable, without implementation detail, and with GIVEN, WHEN, THEN scenarios that cover error cases.
- `openspec validate --strict` checks structure, keywords, scenario steps, description length and `## Purpose`.
- Requirements are identified by name, and deltas (ADDED, MODIFIED, REMOVED, RENAMED) carry their history.

## Options

**A. Keep EARS and IDs inside OpenSpec (ADR-0012).** Extra format and tooling to maintain.

**B. OpenSpec native format, requirements kept as draft tables until each milestone starts.** Drafts in a different format would need rewriting later anyway.

**C. OpenSpec native format, with every milestone written now as an OpenSpec change holding its proposal and delta specs.** Design and tasks are created when each change starts. OpenSpec supports several active changes, and `openspec validate` checks all of them today.

## Decision

Option C.

- No EARS, no requirement IDs. Requirements follow OpenSpec's best practice, plus the project rules in `openspec/config.yaml`.
- The nine changes in `docs/specs/README.md` hold every planned requirement. They are built in order; each assumes the earlier ones are archived.
- Each capability is created by exactly one change, so no change modifies a capability that is not yet archived.
- `docs/specs/SPEC-001` to `SPEC-005` keep only design. Their requirement tables are removed.
- `make reqs-check` is dropped. CI runs `openspec validate --all --strict` and `openspec validate --archived`.
- Client scenarios are the capability `sdk-scenarios`; tests are matched to scenario titles by the marker `scenario: <exact scenario title>`. `test/scenarios.yaml` is dropped.
- Verification is planned in each change's `tasks.md` (every task names its verifying command) and checked by `/opsx:verify` before archive.
- The `spec-driven` schema is used unchanged, and changes are archived inside their pull request after CI is green.

## Consequences

- Planning artifacts for all milestones exist and validate before any code is written; the owner reviews each change's specs before running `/opsx:continue` for design and tasks.
- If M0 shows a planned requirement is wrong, it is fixed in its change with `/opsx:update` before that change starts.
- Traceability is by capability and requirement name rather than by number.
