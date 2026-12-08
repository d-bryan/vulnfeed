# Spec Delta

## MODIFIED Requirements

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
