# ADR-0011: Write spec requirements in EARS

- Status: Superseded by ADR-0013
- Date: 2026-11-20

## Context

The first drafts of SPEC-001 to SPEC-005 mixed requirements, design detail and process rules in prose and bullet lists, with "must" statements scattered through them and acceptance criteria at the end. A coding agent reading them cannot always tell what is required, what is a suggestion and how each item is verified.

EARS (Easy Approach to Requirements Syntax), created by Alistair Mavin, constrains requirement sentences to a few patterns built around one generic form: `While <precondition>, when <trigger>, the <system> shall <response>`. Its patterns are ubiquitous, state driven (While), event driven (When), optional feature (Where), unwanted behaviour (If, then) and complex combinations.

Kiro, an AI coding tool, writes acceptance criteria in a reduced form, `WHEN <condition/event> THE SYSTEM SHALL <behaviour>`.

## Options

**A. Full EARS, official patterns.** Keeps the distinction between normal events, ongoing states, optional features and failures, which matters here (for example, conversion failures and network failures are unwanted behaviour, not events).

**B. Kiro's reduced form.** Simpler, one pattern. Loses While, Where and If, then.

**C. Gherkin (Given, When, Then).** Good for test scenarios, but describes examples rather than requirements, and is longer.

## Decision

Option A.

- Every spec has the layout in `docs/specs/README.md`: Purpose, System names, Requirements, Design, Open questions.
- Every requirement is an EARS statement with an ID and at least one verification entry.
- House rules (one response per requirement where natural, only "shall", testable responses, system names from a fixed list) are written in `docs/specs/README.md` and marked as this project's additions.
- Scenarios in `test/scenarios.yaml` carry an EARS statement each, and the scenario ID is the requirement ID.
- `sdktool reqs-check` checks the form of every requirement in CI.

ADRs, `CLAUDE.md` and `DEPENDENCIES.md` stay in prose. EARS applies to requirements, not to decisions or tasks.

## Consequences

- Specs are longer, but each requirement can be traced to the test or CI job that verifies it.
- Milestone "done" criteria in `CLAUDE.md` point at requirement ID ranges.
- New behaviour starts with a new requirement ID, before code.
