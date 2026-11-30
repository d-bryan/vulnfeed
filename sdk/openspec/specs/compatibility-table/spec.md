# compatibility-table Specification

## Purpose

Defines the generated README table that tells readers which server release, generator and minimum runtime each SDK version belongs to.

## Requirements

### Requirement: Generated compatibility table
`make compat` SHALL replace the content between `<!-- compat:start -->` and `<!-- compat:end -->` in `README.md` with one row per SDK showing SDK version, spec version, server release, generator version and minimum runtime.

#### Scenario: Table after a release prep
- **GIVEN** `VERSION` is `0.1.0` and server tag `v0.1.0` is pinned
- **WHEN** `make compat` is run
- **THEN** the README shows five rows, each with `0.1.0` and `v0.1.0`

### Requirement: Runtime minimums from build files
`make compat` SHALL read each SDK's minimum runtime from that SDK's generated build files.

#### Scenario: Java minimum
- **GIVEN** `sdks/java/pom.xml` targets Java 11
- **WHEN** `make compat` is run
- **THEN** the Java row shows Java 11 as the minimum runtime

### Requirement: Missing markers stop the update
If either compatibility marker is missing from `README.md`, `make compat` SHALL exit non-zero without changing `README.md`.

#### Scenario: End marker deleted
- **GIVEN** `README.md` has `<!-- compat:start -->` but no end marker
- **WHEN** `make compat` is run
- **THEN** it exits non-zero and `README.md` is unchanged

### Requirement: Version mismatch is reported
If an SDK's package version differs from `VERSION`, `make compat` SHALL exit non-zero and name the SDK.

#### Scenario: Stale Python version
- **GIVEN** `sdks/python/pyproject.toml` declares `0.0.9` while `VERSION` is `0.1.0`
- **WHEN** `make compat` is run
- **THEN** it exits non-zero and names `python`

### Requirement: Compatibility drift is checked
`make check` SHALL run `make compat` and fail when `README.md` differs from the commit.

#### Scenario: Stale table
- **GIVEN** a commit that changed `VERSION` without regenerating the table
- **WHEN** `make check` is run
- **THEN** it fails and prints the diff
