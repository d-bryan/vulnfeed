# sdk-build-gates Specification

## Purpose

Defines how each generated SDK is proven to compile and package with its language toolchain before any test runs against it.

## Requirements

### Requirement: Build every SDK
`make build` SHALL run the build gate listed for each target in SPEC-003 section 4.1 and exit zero only if every gate passes.

#### Scenario: All gates pass
- **GIVEN** all five SDKs are generated
- **WHEN** `make build` is run
- **THEN** each gate runs and the command exits zero

#### Scenario: Type error in one SDK
- **GIVEN** the fetch SDK fails `tsc --noEmit`
- **WHEN** `make build` is run
- **THEN** it exits non-zero and names `typescript-fetch`

#### Scenario: Python type check with third party stubs
- **GIVEN** the generated Python SDK imports `dateutil`
- **WHEN** the Python gate runs `mypy` on `vulnfeed_sdk`
- **THEN** `mypy` reports no error, because the gate installs `types-python-dateutil` with `mypy`

### Requirement: Build one SDK
`make build LANG=<target>` SHALL run only that target's build gate.

#### Scenario: Only Java
- **WHEN** `make build LANG=java` is run
- **THEN** only the Java gate runs
