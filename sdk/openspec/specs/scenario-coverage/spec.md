# scenario-coverage Specification

## Purpose

Defines how the repo proves that every client scenario in capability sdk-scenarios is implemented by all five SDKs.

## Requirements

### Requirement: Every scenario in every SDK
`make scenarios-check` SHALL fail when a scenario of capability `sdk-scenarios`, in `openspec/specs/` or in an active change that has a `tasks.md`, has no test in some target carrying the marker `scenario: <exact scenario title>`.

#### Scenario: Missing implementation
- **GIVEN** the Java tests have no test marked with the title of an `sdk-scenarios` scenario
- **WHEN** `make scenarios-check` is run
- **THEN** it exits non-zero and names the scenario title and `java`

#### Scenario: Full coverage
- **GIVEN** every scenario title is marked in all five targets
- **WHEN** `make scenarios-check` is run
- **THEN** it exits zero

#### Scenario: Planned change not started
- **GIVEN** an active change without a `tasks.md` adds a scenario to capability `sdk-scenarios`
- **WHEN** `make scenarios-check` is run
- **THEN** that scenario is not required and the run exits zero

### Requirement: Unknown markers are rejected
If a test carries a `scenario:` marker whose title matches no scenario of capability `sdk-scenarios`, `make scenarios-check` SHALL exit non-zero and print the file and line.

#### Scenario: Renamed scenario
- **GIVEN** a scenario was renamed in the spec but a Go test still carries the old title
- **WHEN** `make scenarios-check` is run
- **THEN** it exits non-zero and prints the Go test file and line

### Requirement: Coverage table
`make scenarios-check` SHALL print a table with one row per scenario title and one column per target showing whether a marked test exists.

#### Scenario: Table output
- **WHEN** `make scenarios-check` is run
- **THEN** it prints the scenario by target table before its result
