# release-versioning

## Purpose

Defines how the SDK's version in `VERSION` must grow with each release, based on what changed since the latest release tag. The owner sets the version with `make version VERSION=X.Y.Z` at the repository root; these rules are the minimum it must reach (ADR-0028).

## Requirements

### Requirement: Version bump matches the change
`make bump-check` SHALL compare `VERSION` with the latest release tag on `master` and fail when the bump is smaller than the changes since that tag require, naming the minimum version and the command `make version VERSION=<minimum>` that sets it.

#### Scenario: Breaking change after 1.0
- **GIVEN** the latest tag is `v1.2.0` and the breaking change report lists a removed endpoint
- **WHEN** `make bump-check` is run with `VERSION` at `1.3.0`
- **THEN** it exits non-zero and states that a major bump is required

#### Scenario: Breaking change before 1.0
- **GIVEN** the latest tag is `v0.5.0` and the breaking change report lists a removed endpoint
- **WHEN** `make bump-check` is run with `VERSION` at `0.5.1`
- **THEN** it exits non-zero and states that a minor bump is required

#### Scenario: Compatible spec change
- **GIVEN** `spec/upstream/openapi.yaml` changed since the latest tag with no breaking change
- **WHEN** `make bump-check` is run with only a patch bump
- **THEN** it exits non-zero and states that a minor bump is required

#### Scenario: Tooling only change
- **GIVEN** only `tools/versions.env` changed since the latest tag
- **WHEN** `make bump-check` is run with a patch bump
- **THEN** it exits zero

#### Scenario: Version bumped too little
- **GIVEN** the latest tag is `v1.2.0` and the spec changed compatibly
- **WHEN** `make bump-check` runs with `VERSION` at `1.2.1`
- **THEN** it exits non-zero, states that a minor bump to `1.3.0` is required and names the command `make version VERSION=1.3.0`

### Requirement: Latest release tag
`make bump-check` SHALL take as the latest release the highest of the tags `vX.Y.Z` from `v0.4.0` on reachable from `HEAD`, never a tag below `v0.4.0` (the server's old releases), an `sdk/v*` tag (the SDK's releases before 0.4.0) or a Go module tag `sdk/go/v*`.

#### Scenario: Server and Go module tags on later commits
- **GIVEN** tag `v0.4.0`, then the server's `v0.1.3` and `sdk/go/v1.0.0` on later commits
- **WHEN** the latest release is looked up
- **THEN** it is `v0.4.0`

#### Scenario: The monorepo's first tag
- **GIVEN** the tags `sdk/v0.1.4`, `v0.1.3` and `v0.4.0`
- **WHEN** the latest release is looked up
- **THEN** it is `v0.4.0`

#### Scenario: Go module tag of a later version
- **GIVEN** the tags `v0.4.0` and `sdk/go/v0.5.0`
- **WHEN** the latest release is looked up
- **THEN** it is `v0.4.0`

#### Scenario: SDK tag of a higher version
- **GIVEN** the tags `v0.4.0` and `sdk/v9.0.0`
- **WHEN** the latest release is looked up
- **THEN** it is `v0.4.0`
