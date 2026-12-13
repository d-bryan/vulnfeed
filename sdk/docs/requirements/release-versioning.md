# release-versioning

## Purpose

Defines how the repository version in `VERSION` must grow with each release, based on what changed since the latest release tag.

## Requirements

### Requirement: Version bump matches the change
`make bump-check` SHALL compare `VERSION` with the latest `sdk/v*` tag on `master` and fail when the bump is smaller than the changes since that tag require.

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

### Requirement: Release workflow
When the owner pushes a tag `sdk/vX.Y.Z`, the workflow `release` SHALL create its GitHub Release with the `## X.Y.Z - <date>` section of `CHANGELOG.md` as the notes, and SHALL fail without creating one when the tagged commit is not on `master`, when `VERSION` on that commit is not `X.Y.Z`, or when `CHANGELOG.md` has no such section. `make release-notes TAG=sdk/vX.Y.Z` runs the same checks and writes the notes to `build/release-notes.md`.

#### Scenario: Prepared release
- **GIVEN** tag `sdk/v0.1.3` on a `master` commit whose `VERSION` is `0.1.3` and whose `CHANGELOG.md` has `## 0.1.3 - 2026-12-11`
- **WHEN** `make release-notes TAG=sdk/v0.1.3` runs
- **THEN** `build/release-notes.md` holds that section's body, without its heading

#### Scenario: Tag before release-prep
- **GIVEN** tag `sdk/v0.1.1` on a commit whose `VERSION` is `0.1.0`
- **WHEN** `make release-notes TAG=sdk/v0.1.1` runs
- **THEN** it fails, prints both versions and writes no notes

#### Scenario: Tag not on master
- **GIVEN** a tag on a commit that `origin/master` does not contain
- **WHEN** `make release-notes` runs for it
- **THEN** it fails, says the commit is not on `master` and writes no notes

#### Scenario: No changelog section
- **GIVEN** tag `sdk/v0.1.3` on a `master` commit whose `VERSION` is `0.1.3` and whose `CHANGELOG.md` has no `## 0.1.3 - ` section
- **WHEN** `make release-notes TAG=sdk/v0.1.3` runs
- **THEN** it fails, names `CHANGELOG.md` and writes no notes
