# changelog Specification

## Purpose

Defines how `CHANGELOG.md` is generated, never written by hand, and how a release commit is prepared without creating a tag.

## Requirements

### Requirement: Tooling changes in the changelog
`make changelog` SHALL list under `### Tooling` in `CHANGELOG.md` each version or digest change in `tools/versions.env` and in the server's serve and ingest image digests since the latest tag, writing the section only when such a change exists: below `## Unreleased`, or below `## <VERSION> - <date>` while that release heading exists and its tag does not.

#### Scenario: Generator upgrade
- **GIVEN** `tools/versions.env` moved openapi-generator from `7.25.0` to `7.26.0` since the latest tag
- **WHEN** `make changelog` is run
- **THEN** the Tooling section lists `openapi-generator 7.25.0 to 7.26.0`

#### Scenario: No tooling change
- **GIVEN** no tool version or digest changed since the latest tag
- **WHEN** `make changelog` is run
- **THEN** `CHANGELOG.md` has no `### Tooling` section under `## Unreleased`

#### Scenario: Release prepared but not tagged
- **GIVEN** `make release-prep VERSION=0.2.0` renamed `## Unreleased` to `## 0.2.0 - <date>` with its Tooling section, and no tag `v0.2.0` exists
- **WHEN** `make changelog` is run
- **THEN** the Tooling section stays under `## 0.2.0 - <date>` and no `## Unreleased` section is added

### Requirement: Release preparation
`make release-prep VERSION=x.y.z` SHALL rename `## Unreleased` to `## x.y.z - <date>`, write `x.y.z` to `VERSION`, regenerate every SDK and doc, and regenerate the compatibility table.

#### Scenario: Preparing 0.1.0
- **WHEN** `make release-prep VERSION=0.1.0` is run on `2026-12-01`
- **THEN** `CHANGELOG.md` has a `## 0.1.0 - 2026-12-01` heading, `VERSION` is `0.1.0`, and every SDK declares `0.1.0`

### Requirement: Release preparation refuses a local pin
When `spec/spec.lock` records source `local`, `make release-prep` SHALL exit non-zero without changing any file, printing that a release needs a pin of a GitHub release.

#### Scenario: Local pin at release time
- **GIVEN** `spec/spec.lock` records source `local`
- **WHEN** `make release-prep VERSION=0.1.0` is run
- **THEN** it exits non-zero, prints that a release needs a pin of a GitHub release, and `git status` shows no change

### Requirement: Release preparation reminds of the integration suite
`make release-prep` SHALL print one line telling the owner to run `make test-integration` before tagging, and SHALL NOT run the integration suite itself.

#### Scenario: Reminder after preparation
- **WHEN** `make release-prep VERSION=0.1.0` finishes
- **THEN** its output contains a line naming `make test-integration`
- **AND** no integration stack was started

### Requirement: Release preparation never tags
`make release-prep` SHALL NOT create or push a git tag.

#### Scenario: After preparation
- **WHEN** `make release-prep VERSION=0.1.0` finishes
- **THEN** `git tag` lists no new tag

### Requirement: Changelog drift is checked
`make check` SHALL run `make changelog` and fail when `CHANGELOG.md` differs from the commit. The generated Tooling lines are rebuilt each time; the API changes blocks come from `make pin` and are not rebuilt.

#### Scenario: Hand edited changelog
- **GIVEN** a commit that edits the Tooling lines of `CHANGELOG.md` by hand
- **WHEN** `make check` is run
- **THEN** it fails and prints the diff
