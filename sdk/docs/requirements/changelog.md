# changelog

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

### Requirement: Requirement changes in the changelog
`make changelog` SHALL list under `### Requirements` in `CHANGELOG.md` each requirement of capabilities `sdk-generation`, `sdk-customization`, `sdk-scenarios` and `api-docs` that was added, changed (its text differs) or removed since the latest tag, one line each, as `<capability>: "<requirement title>" added`, `changed` or `removed`. The section goes before `### Tooling`, under the same heading as the Tooling lines, and is written only when such a change exists (ADR-0024).

#### Scenario: Requirement added
- **GIVEN** `docs/requirements/sdk-customization.md` has the requirement "Readable Go error text" and the latest tag's copy does not
- **WHEN** `make changelog` is run
- **THEN** the Requirements section lists `sdk-customization: "Readable Go error text" added`

#### Scenario: Requirement changed
- **GIVEN** the text of requirement "Typed error access" in `docs/requirements/sdk-generation.md` differs from the latest tag's
- **WHEN** `make changelog` is run
- **THEN** the Requirements section lists `sdk-generation: "Typed error access" changed`

#### Scenario: Requirement removed
- **GIVEN** the latest tag's `docs/requirements/api-docs.md` has a requirement the working tree's copy does not
- **WHEN** `make changelog` is run
- **THEN** the Requirements section lists `api-docs: "<that title>" removed`

#### Scenario: Tooling capability not listed
- **GIVEN** the only requirement change since the latest tag is a new requirement in `docs/requirements/ci-pipeline.md`
- **WHEN** `make changelog` is run
- **THEN** `CHANGELOG.md` has no `### Requirements` section

#### Scenario: Release without changes
- **GIVEN** no API, tool version, image digest or listed requirement changed since the latest tag
- **WHEN** `make release-prep VERSION=0.1.5` is run
- **THEN** the `## 0.1.5 - <date>` section holds only the line "No changes since the previous release."

### Requirement: Release preparation
`make release-prep VERSION=x.y.z` SHALL rename `## Unreleased` to `## x.y.z - <date>`, write `x.y.z` to `VERSION`, regenerate every SDK and doc, and regenerate the compatibility table.

#### Scenario: Preparing 0.1.0
- **WHEN** `make release-prep VERSION=0.1.0` is run on `2026-12-01`
- **THEN** `CHANGELOG.md` has a `## 0.1.0 - 2026-12-01` heading, `VERSION` is `0.1.0`, and every SDK declares `0.1.0`

### Requirement: Release preparation needs a clean workspace intake
When `spec/spec.lock` records a source other than `workspace`, or records `dirty: true`, `make release-prep` SHALL exit non-zero without changing any file, printing that only a workspace intake of committed files is accepted (ADR-0025).

#### Scenario: Release pin at release time
- **GIVEN** `spec/spec.lock` records source `release` or `local`
- **WHEN** `make release-prep VERSION=0.1.0` is run
- **THEN** it exits non-zero, prints that only a workspace intake is accepted, and `git status` shows no change

#### Scenario: Dirty workspace intake at release time
- **GIVEN** `spec/spec.lock` records source `workspace` and `dirty: true`
- **WHEN** `make release-prep VERSION=0.1.0` is run
- **THEN** it exits non-zero, prints that the intake is dirty, and `git status` shows no change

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
`make check` SHALL run `make changelog` and fail when `CHANGELOG.md` differs from the commit. The generated Requirements and Tooling lines are rebuilt each time; the API changes blocks come from `make pin` and are not rebuilt.

#### Scenario: Hand edited changelog
- **GIVEN** a commit that edits the Tooling lines of `CHANGELOG.md` by hand
- **WHEN** `make check` is run
- **THEN** it fails and prints the diff
