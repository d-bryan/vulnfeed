# changelog

## Purpose

Defines what the SDK adds to the changelog that release-please writes from the commit messages (ADR-0027): the lines `make changelog` prints for the release pull request, and how the release pull request's generated files follow the new `VERSION`.

## Requirements

### Requirement: release-please owns the changelog and the version
No make target of the SDK, `make spec-intake` and `make pin` included, SHALL write `CHANGELOG.md`; only `make release-pr` writes files that depend on `VERSION`, and nothing writes `VERSION`. release-please writes both in the release pull request.

#### Scenario: Intake of a changed spec
- **GIVEN** a commit changed `../server/api/openapi.yaml` after the last intake
- **WHEN** `make spec-intake` is run
- **THEN** `CHANGELOG.md` is unchanged

#### Scenario: Release notes printed
- **WHEN** `make changelog` is run
- **THEN** `CHANGELOG.md` and `VERSION` are unchanged

### Requirement: Tooling changes in the release notes
`make changelog` SHALL print under `### Tooling` each version or digest change in `tools/versions.env` and in the server's serve and ingest image digests since the latest `sdk/v*` tag, and SHALL print the section only when such a change exists.

#### Scenario: Generator upgrade
- **GIVEN** `tools/versions.env` moved openapi-generator from `7.25.0` to `7.26.0` since the latest tag
- **WHEN** `make changelog` is run
- **THEN** the Tooling section lists `openapi-generator 7.25.0 to 7.26.0`

#### Scenario: No tooling change
- **GIVEN** no tool version or digest changed since the latest tag
- **WHEN** `make changelog` is run
- **THEN** its output has no `### Tooling` section

### Requirement: Requirement changes in the release notes
`make changelog` SHALL print under `### Requirements` each requirement of capabilities `sdk-generation`, `sdk-customization`, `sdk-scenarios` and `api-docs` that was added, changed (its text differs) or removed since the latest `sdk/v*` tag, one line each, as `<capability>: "<requirement title>" added`, `changed` or `removed`. The section goes before `### Tooling` and is printed only when such a change exists (ADR-0024, ADR-0027).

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
- **THEN** its output has no `### Requirements` section

### Requirement: API changes in the release notes
When `spec/upstream/openapi.yaml` differs from the latest `sdk/v*` tag's copy, `make changelog` SHALL print, before the Requirements, an `### API changes (server <current lock's server tag>, from <the tag's lock's server tag>)` section holding `oasdiff changelog` between the two specs, without oasdiff's title and with its section headings nested under the section. When the spec did not change, it SHALL print no such section and start no container.

#### Scenario: API change since the latest release
- **GIVEN** the spec changed the API version since the latest tag
- **WHEN** `make changelog` is run
- **THEN** its output has `### API changes` naming both server tags, with oasdiff's `## Info` section as `#### Info`

#### Scenario: Unchanged spec
- **GIVEN** `spec/upstream/openapi.yaml` equals the latest tag's copy
- **WHEN** `make changelog` is run
- **THEN** its output has no `### API changes` section and no container ran

### Requirement: Release notes without changes
When no API, tool version, image digest or listed requirement changed since the latest `sdk/v*` tag, `make changelog` SHALL print one line saying so, naming the tag.

#### Scenario: No change since the latest release
- **GIVEN** nothing listed changed since `sdk/v0.1.4`
- **WHEN** `make changelog` is run
- **THEN** its output starts with "No API, requirement or tooling change since `sdk/v0.1.4`."

### Requirement: Release notes remind of the integration suite
`make changelog` SHALL end its output with one line telling the owner to run `make test-integration` locally before merging the release, and no release step SHALL run the integration suite itself (ADR-0017).

#### Scenario: Reminder in the release notes
- **WHEN** `make changelog` finishes
- **THEN** its last line names `make test-integration`
- **AND** no integration stack was started

### Requirement: Release pull request follows the new version
`make release-pr` SHALL regenerate every SDK, the API references and the compatibility table from `VERSION`, so the release pull request's generated files declare the version release-please set, and SHALL NOT create or push a git tag.

#### Scenario: release-please sets 0.1.5
- **GIVEN** the release pull request changed `VERSION` to `0.1.5`
- **WHEN** `make release-pr` is run
- **THEN** every SDK declares `0.1.5`, the compatibility table shows `0.1.5`, and `make generate-check release-files` pass

#### Scenario: After the regeneration
- **WHEN** `make release-pr` finishes
- **THEN** `git tag` lists no new tag

### Requirement: Release pull request needs a clean workspace intake
When `spec/spec.lock` records a source other than `workspace`, or records `dirty: true`, `make release-pr` SHALL exit non-zero without changing any file, printing that only a workspace intake of committed files is accepted (ADR-0025).

#### Scenario: Release pin at release time
- **GIVEN** `spec/spec.lock` records source `release`
- **WHEN** `make release-pr` is run
- **THEN** it exits non-zero, prints that only a workspace intake is accepted, and `git status` shows no change

#### Scenario: Dirty workspace intake at release time
- **GIVEN** `spec/spec.lock` records source `workspace` and `dirty: true`
- **WHEN** `make release-pr` is run
- **THEN** it exits non-zero, prints that the intake is dirty, and `git status` shows no change
