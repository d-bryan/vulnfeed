# Spec Delta

## Purpose

Defines how one tagged server release is pinned as the single input for every generated output, and how its fixture data is fetched and verified.

## ADDED Requirements

### Requirement: Pin downloads the release spec
`make pin TAG=<tag>` SHALL download `openapi.yaml` from the GitHub release `<tag>` of `d-bryan/vulnerability-feed`.

#### Scenario: Existing release tag
- **GIVEN** release `v0.1.0` has an `openapi.yaml` asset
- **WHEN** `make pin TAG=v0.1.0` is run
- **THEN** the spec is downloaded and checked against the subset rules

#### Scenario: Unknown release tag
- **GIVEN** no release `v9.9.9` exists
- **WHEN** `make pin TAG=v9.9.9` is run
- **THEN** it exits non-zero, names the tag and changes no committed file

### Requirement: Pin records the release
When a downloaded spec is accepted, `make pin` SHALL write `spec/spec.lock` with the server tag, the SHA-256 of `openapi.yaml` and of `fixtures.dump`, the spec's `info.version` and the digest of the server container image for that tag.

#### Scenario: Accepted spec
- **GIVEN** the spec for `v0.1.0` passes the subset rules
- **WHEN** `make pin TAG=v0.1.0` finishes
- **THEN** `spec/spec.lock` holds the tag, both hashes, the `info.version` and the image digest
- **AND** `spec/upstream/openapi.yaml` is byte identical to the downloaded file

### Requirement: Rejected spec changes nothing
If a downloaded spec breaks any subset rule, `make pin` SHALL exit non-zero, print each broken rule with its JSON Pointer, and leave every committed file unchanged.

#### Scenario: Operation without a tag
- **GIVEN** the release spec has an operation with no tag
- **WHEN** `make pin` is run for that release
- **THEN** it exits non-zero and prints the rule and the operation's JSON Pointer
- **AND** `spec/spec.lock` and `spec/upstream/openapi.yaml` are unchanged

### Requirement: Pin reports breaking changes
When a previous `spec/upstream/openapi.yaml` exists, `make pin` SHALL write the breaking change comparison between the old and the new spec to `build/breaking.txt`.

#### Scenario: Removed endpoint
- **GIVEN** the pinned spec has an endpoint that the new release removes
- **WHEN** `make pin` is run for the new release
- **THEN** `build/breaking.txt` lists the removed endpoint as a breaking change

#### Scenario: First pin
- **GIVEN** no `spec/upstream/openapi.yaml` exists
- **WHEN** `make pin` is run
- **THEN** no breaking change comparison is written

### Requirement: Pin records API changes in the changelog
When a previous `spec/upstream/openapi.yaml` exists, `make pin` SHALL add the API changes between the old and the new spec, in Markdown, under `## Unreleased` in `CHANGELOG.md`.

#### Scenario: New endpoint
- **GIVEN** the new release adds an endpoint
- **WHEN** `make pin` is run
- **THEN** `CHANGELOG.md` gains an API changes entry under `## Unreleased` naming the endpoint and both server tags

### Requirement: Pin runs the spec pipeline
After writing `spec/spec.lock`, `make pin` SHALL run `make spec` and exit with its result.

#### Scenario: Pipeline after pin
- **GIVEN** `make pin` accepted a new spec
- **WHEN** it has written `spec/spec.lock`
- **THEN** `make spec` runs and its exit code is the exit code of `make pin`

### Requirement: Fixture dump is verified
`make fixtures` SHALL download `fixtures.dump` for the tag in `spec/spec.lock` to `test/fixtures/fixtures.dump` and keep it only if its SHA-256 matches the lock.

#### Scenario: Matching hash
- **GIVEN** the release asset matches the hash in `spec/spec.lock`
- **WHEN** `make fixtures` is run
- **THEN** `test/fixtures/fixtures.dump` exists and the command exits zero

#### Scenario: Hash mismatch
- **GIVEN** the release asset does not match the hash in `spec/spec.lock`
- **WHEN** `make fixtures` is run
- **THEN** the downloaded file is deleted and the command exits non-zero, printing both hashes
