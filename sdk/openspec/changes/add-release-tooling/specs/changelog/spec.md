# Spec Delta

## Purpose

Defines how `CHANGELOG.md` is generated, never written by hand, and how a release commit is prepared without creating a tag.

## ADDED Requirements

### Requirement: Tooling changes in the changelog
`make changelog` SHALL list under `### Tooling`, below `## Unreleased` in `CHANGELOG.md`, each version or digest change in `tools/versions.env` and in the server image digest since the latest tag, writing the section only when such a change exists.

#### Scenario: Generator upgrade
- **GIVEN** `tools/versions.env` moved openapi-generator from `7.25.0` to `7.26.0` since the latest tag
- **WHEN** `make changelog` is run
- **THEN** the Tooling section lists `openapi-generator 7.25.0 to 7.26.0`

#### Scenario: No tooling change
- **GIVEN** no tool version or digest changed since the latest tag
- **WHEN** `make changelog` is run
- **THEN** `CHANGELOG.md` has no `### Tooling` section under `## Unreleased`

### Requirement: Release preparation
`make release-prep VERSION=x.y.z` SHALL rename `## Unreleased` to `## x.y.z - <date>`, write `x.y.z` to `VERSION`, regenerate every SDK and doc, and regenerate the compatibility table.

#### Scenario: Preparing 0.1.0
- **WHEN** `make release-prep VERSION=0.1.0` is run on `2026-12-01`
- **THEN** `CHANGELOG.md` has a `## 0.1.0 - 2026-12-01` heading, `VERSION` is `0.1.0`, and every SDK declares `0.1.0`

### Requirement: Release preparation never tags
`make release-prep` SHALL NOT create or push a git tag.

#### Scenario: After preparation
- **WHEN** `make release-prep VERSION=0.1.0` finishes
- **THEN** `git tag` lists no new tag

### Requirement: Changelog drift is checked
`make check` SHALL run `make changelog` and fail when `CHANGELOG.md` differs from the commit.

#### Scenario: Hand edited changelog
- **GIVEN** a commit that edits `CHANGELOG.md` by hand
- **WHEN** `make check` is run
- **THEN** it fails and prints the diff
