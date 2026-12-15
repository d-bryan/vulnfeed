# repo-tooling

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

### Requirement: Go code is formatted
`make sdktool-check` SHALL exit non-zero and name the file and line when a Go file under `tools/sdktool` is not formatted as `gofmt` would format it.

#### Scenario: Unformatted file
- **GIVEN** a Go file under `tools/sdktool` with a blank line `gofmt` would remove
- **WHEN** `make sdktool-check` is run
- **THEN** it exits non-zero and prints the file, the line and `gofmt`

#### Scenario: Formatted tree
- **GIVEN** every Go file under `tools/sdktool` is `gofmt` formatted
- **WHEN** `make sdktool-check` is run
- **THEN** the formatting check reports nothing

### Requirement: The tooling design reference is complete
`make check` SHALL fail and name what is missing when `docs/specs/SPEC-005-release-tooling-and-ci.md` does not mention a key of `tools/versions.env` in section 4.1, an `sdktool` subcommand in section 4.2, or one of the SDK's CI jobs (those named `sdk-*` in the monorepo's root `.github/workflows/ci.yml`) together with the `make` target it runs in section 4.5.

#### Scenario: New pinned tool
- **GIVEN** a key added to `tools/versions.env` but not to SPEC-005 section 4.1
- **WHEN** `make check` is run
- **THEN** it fails and names the key

#### Scenario: New CI job
- **GIVEN** an `sdk-*` CI job whose name or `make` target is missing from SPEC-005 section 4.5
- **WHEN** `make check` is run
- **THEN** it fails and names the job

#### Scenario: Reference in step with the tooling
- **GIVEN** SPEC-005 names every key, subcommand and job with its target
- **WHEN** `make check` is run
- **THEN** the check passes

### Requirement: No ignored file is tracked
`make check` SHALL fail and name the file when git tracks a file that `.gitignore` ignores.

#### Scenario: Committed bytecode
- **GIVEN** a tracked `tests/python/__pycache__/test_problem.cpython-313-pytest-9.2.0.pyc` while `.gitignore` ignores `__pycache__/`
- **WHEN** `make check` is run
- **THEN** it fails and names that file

#### Scenario: Clean index
- **GIVEN** no tracked file matches `.gitignore`
- **WHEN** `make check` is run
- **THEN** this check passes

### Requirement: Pinned images run on every platform
`make images-check` SHALL exit non-zero and name the key when a `*_DIGEST` in `tools/versions.env` is not the digest of an image index that includes `linux/amd64` and `linux/arm64`.

#### Scenario: Digest of one platform's manifest
- **GIVEN** `OPENAPI_GENERATOR_DIGEST` is the digest of the `linux/arm64` manifest of `openapi-generator-cli:v7.25.0`
- **WHEN** `make images-check` is run
- **THEN** it exits non-zero and names `OPENAPI_GENERATOR_DIGEST` and that the digest is a single-platform manifest

#### Scenario: Index without a CI platform
- **GIVEN** a `*_DIGEST` whose index lists only `linux/arm64`
- **WHEN** `make images-check` is run
- **THEN** it exits non-zero and names the key and the missing `linux/amd64`

#### Scenario: Multi-platform pins
- **GIVEN** every `*_DIGEST` is an index that includes `linux/amd64` and `linux/arm64`
- **WHEN** `make images-check` is run
- **THEN** it exits zero
