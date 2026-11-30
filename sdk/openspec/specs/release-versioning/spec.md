# release-versioning Specification

## Purpose

Defines how the repository version in `VERSION` must grow with each release, based on what changed since the latest release tag.

## Requirements

### Requirement: Version bump matches the change
`make bump-check` SHALL compare `VERSION` with the latest `v*` tag on `master` and fail when the bump is smaller than the changes since that tag require.

#### Scenario: Breaking change after 1.0
- **GIVEN** the latest tag is `v1.2.0` and the breaking change report lists a removed endpoint
- **WHEN** `make bump-check` is run with `VERSION` at `1.3.0`
- **THEN** it exits non-zero and states that a major bump is required

#### Scenario: Breaking change before 1.0
- **GIVEN** the latest tag is `v0.2.0` and the breaking change report lists a removed endpoint
- **WHEN** `make bump-check` is run with `VERSION` at `0.2.1`
- **THEN** it exits non-zero and states that a minor bump is required

#### Scenario: Compatible spec change
- **GIVEN** `spec/upstream/openapi.yaml` changed since the latest tag with no breaking change
- **WHEN** `make bump-check` is run with only a patch bump
- **THEN** it exits non-zero and states that a minor bump is required

#### Scenario: Tooling only change
- **GIVEN** only `tools/versions.env` changed since the latest tag
- **WHEN** `make bump-check` is run with a patch bump
- **THEN** it exits zero
