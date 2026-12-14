# release-versioning

## Purpose

Defines how the SDK's version in `VERSION` must grow with each release, based on what changed since the latest release tag. release-please sets `VERSION` in the release pull request from the commit types; these rules are the minimum it must reach (ADR-0027).

## Requirements

### Requirement: Version bump matches the change
`make bump-check` SHALL compare `VERSION` with the latest `sdk/v*` tag on `master` and fail when the bump is smaller than the changes since that tag require, naming the minimum version and the `Release-As: <version>` commit footer that makes release-please reach it.

#### Scenario: Breaking change after 1.0
- **GIVEN** the latest tag is `sdk/v1.2.0` and the breaking change report lists a removed endpoint
- **WHEN** `make bump-check` is run with `VERSION` at `1.3.0`
- **THEN** it exits non-zero and states that a major bump is required

#### Scenario: Breaking change before 1.0
- **GIVEN** the latest tag is `sdk/v0.2.0` and the breaking change report lists a removed endpoint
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

#### Scenario: Release pull request with too small a bump
- **GIVEN** the latest tag is `sdk/v1.2.0`, the spec changed compatibly, and release-please set `VERSION` to `1.2.1` because the commits since the tag are `fix:` commits
- **WHEN** `make bump-check` runs on the release pull request
- **THEN** it exits non-zero, states that a minor bump to `1.3.0` is required and names the footer `Release-As: 1.3.0`

### Requirement: Latest release tag
`make bump-check` and `make changelog` SHALL take the highest `sdk/vX.Y.Z` tag reachable from `HEAD` as the latest release, never one of the server's unprefixed `v*` tags or a Go module tag `sdk/go/v*`.

#### Scenario: Server and Go module tags on later commits
- **GIVEN** tag `sdk/v0.1.4`, then the server's `v0.1.3` and `sdk/go/v1.0.0` on later commits
- **WHEN** the latest release is looked up
- **THEN** it is `sdk/v0.1.4`
