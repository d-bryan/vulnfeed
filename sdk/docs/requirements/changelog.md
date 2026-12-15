# changelog

## Purpose

Defines where the changelog is. The SDK keeps none of its own: the repository has one version and one changelog (ADR-0028).

## Requirements

### Requirement: The changelog is the repository's root CHANGELOG.md
The SDK SHALL keep no changelog of its own and no make target of the SDK, `make spec-intake` and `make pin` included, SHALL write a `CHANGELOG.md`; the changelog is the root `CHANGELOG.md`, which `make version VERSION=X.Y.Z` at the repository root drafts.

#### Scenario: Intake of a changed spec
- **GIVEN** a commit changed `../server/api/openapi.yaml` after the last intake
- **WHEN** `make spec-intake` is run
- **THEN** no `CHANGELOG.md` changes
