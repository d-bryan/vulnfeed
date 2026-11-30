# repo-tooling Specification

## Purpose

Defines the output and error conventions that every subcommand of the repository helper tool `sdktool` follows.

## Requirements

### Requirement: Reproducible tool output
Every `sdktool` subcommand SHALL produce byte identical output for identical inputs.

#### Scenario: Two runs on the same input
- **GIVEN** unchanged input files
- **WHEN** any `sdktool` subcommand is run twice
- **THEN** the two outputs are byte identical

### Requirement: Tool errors name their cause
When an `sdktool` subcommand fails, it SHALL exit non-zero and print one line naming the subcommand, the file involved and the reason.

#### Scenario: Missing input file
- **GIVEN** `spec/spec.lock` does not exist
- **WHEN** `sdktool lock verify` is run
- **THEN** it exits non-zero
- **AND** prints one line naming `lock verify`, `spec/spec.lock` and that the file is missing
