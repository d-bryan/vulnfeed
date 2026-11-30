# sdk-examples Specification

## Purpose

Defines the short `kb-superseded` example program shipped for each SDK, so readers can compare the five SDKs doing the same task side by side.

## Requirements

### Requirement: Superseded KB report
Each `examples/<target>/kb-superseded` program SHALL take a KB number, digits only, and print whether it is superseded and, if so, the highest-numbered KB that supersedes it.

#### Scenario: Superseded KB
- **GIVEN** the known KB from `expected.yaml`, which has superseding KBs
- **WHEN** the example runs with it
- **THEN** it prints `KB<n> is superseded; newest replacement: KB<m>` with the expected `<m>` and exits 0

#### Scenario: Current KB
- **GIVEN** the current KB from `expected.yaml`, which nothing supersedes
- **WHEN** the example runs with it
- **THEN** it prints `KB<n> is current` and exits 0

#### Scenario: Invalid KB argument
- **GIVEN** the argument `KBabc`
- **WHEN** the example runs
- **THEN** it prints `invalid KB: KBabc` and exits 1

### Requirement: Default server address
Each example SHALL use `VULNFEED_URL` as the API base URL when it is set, and `http://127.0.0.1:8080` when it is not.

#### Scenario: Variable unset
- **GIVEN** `VULNFEED_URL` is not set
- **WHEN** the example runs
- **THEN** it calls the API at `http://127.0.0.1:8080`

### Requirement: Minimal dependencies
Each example SHALL import only its SDK, the framework the SDK requires to run, and the language's standard library.

#### Scenario: Import review
- **WHEN** the imports of any example are listed
- **THEN** each one is the SDK, a package of the framework the SDK requires (Angular and RxJS for the Angular SDK, none for the others), or part of the standard library
