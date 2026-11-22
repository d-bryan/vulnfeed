# Spec Delta

## Purpose

Defines how one tagged server release is pinned as the single input for every generated output, and how its fixture data is fetched and verified.

## ADDED Requirements

### Requirement: Pin downloads the release spec
When `SERVER_REPO` is not set, `make pin TAG=<tag>` SHALL download `openapi.yaml` from the GitHub release `<tag>` of `d-bryan/vulnerability-feed`.

#### Scenario: Existing release tag
- **GIVEN** release `v0.1.0` has an `openapi.yaml` asset
- **WHEN** `make pin TAG=v0.1.0` is run
- **THEN** the spec is downloaded and checked against the subset rules

#### Scenario: Unknown release tag
- **GIVEN** no release `v9.9.9` exists
- **WHEN** `make pin TAG=v9.9.9` is run
- **THEN** it exits non-zero, names the tag and changes no committed file

### Requirement: Pin records the release
When a downloaded spec is accepted, `make pin` SHALL write `spec/spec.lock` with source `release`, the server tag, the SHA-256 of `openapi.yaml` and of `fixtures.dump`, the spec's `info.version` and the digest of the server container image for that tag.

#### Scenario: Accepted spec
- **GIVEN** the spec for `v0.1.0` passes the subset rules
- **WHEN** `make pin TAG=v0.1.0` finishes
- **THEN** `spec/spec.lock` holds source `release`, the tag, both hashes, the `info.version` and the image digest
- **AND** `spec/upstream/openapi.yaml` is byte identical to the downloaded file

### Requirement: Local pin reads a local server checkout
When `SERVER_REPO=<path>` is set, `make pin TAG=<tag>` SHALL read `api/openapi.yaml` as committed at tag `<tag>` in the git repository at `<path>`, instead of downloading a release, and then apply the same subset rules, reports and spec pipeline as a release pin.

#### Scenario: Existing local tag
- **GIVEN** the git repository `../vulnerability-feed` has tag `v0.3.0`
- **WHEN** `make pin TAG=v0.3.0 SERVER_REPO=../vulnerability-feed` is run
- **THEN** the spec is checked against the subset rules
- **AND** once accepted, `spec/upstream/openapi.yaml` is byte identical to `api/openapi.yaml` at tag `v0.3.0`

#### Scenario: Uncommitted server edits are ignored
- **GIVEN** the server checkout has uncommitted edits to `api/openapi.yaml`
- **WHEN** `make pin TAG=v0.3.0 SERVER_REPO=../vulnerability-feed` is run
- **THEN** the pinned file is the version committed at tag `v0.3.0`, not the working copy

#### Scenario: Unknown local tag
- **GIVEN** the git repository at `SERVER_REPO` has no tag `v9.9.9`
- **WHEN** `make pin TAG=v9.9.9 SERVER_REPO=../vulnerability-feed` is run
- **THEN** it exits non-zero, names the tag and the path, and changes no committed file

#### Scenario: Path is not a git repository
- **GIVEN** `SERVER_REPO` names a directory that is not a git repository
- **WHEN** `make pin` is run
- **THEN** it exits non-zero, names the path, and changes no committed file

### Requirement: Local pin records its source
When a spec read from a local checkout is accepted, `make pin` SHALL write `spec/spec.lock` with source `local`, the server tag, the full commit SHA the tag points to, the SHA-256 of `openapi.yaml` and the spec's `info.version`, and with no fixture entry.

#### Scenario: Accepted local spec
- **GIVEN** the spec at local tag `v0.3.0` passes the subset rules
- **WHEN** `make pin TAG=v0.3.0 SERVER_REPO=../vulnerability-feed` finishes
- **THEN** `spec/spec.lock` holds source `local`, the tag, the commit SHA, the spec hash and the `info.version`
- **AND** it has no `fixtures` entry

### Requirement: Local pin records a local image
When `make pin` reads a local checkout and the container engine holds the image named by `SERVER_IMAGE` (default `localhost/vulnfeed:dev`), it SHALL record that image's name and local image ID in `spec/spec.lock`.

#### Scenario: Local image present
- **GIVEN** the container engine holds `localhost/vulnfeed:dev`
- **WHEN** a local pin is accepted
- **THEN** `spec/spec.lock` holds the image name `localhost/vulnfeed:dev` and its local image ID

#### Scenario: Local image missing
- **GIVEN** the container engine has no image named by `SERVER_IMAGE`
- **WHEN** a local pin is accepted
- **THEN** `spec/spec.lock` has no `image` entry
- **AND** `make pin` prints one line naming the missing image and still exits zero

### Requirement: Local pins are refused in CI
When the environment variable `CI` is `true`, `make check` SHALL exit non-zero if `spec/spec.lock` records source `local`, printing the source and the tag.

#### Scenario: Local lock in CI
- **GIVEN** `spec/spec.lock` records source `local`
- **WHEN** `make check` runs with `CI=true`
- **THEN** it exits non-zero and prints that the pin of the tag is local

#### Scenario: Release lock in CI
- **GIVEN** `spec/spec.lock` records source `release`
- **WHEN** `make check` runs with `CI=true`
- **THEN** the source check passes

#### Scenario: Local lock on a development machine
- **GIVEN** `spec/spec.lock` records source `local`
- **WHEN** `make check` runs with `CI` unset
- **THEN** the source check passes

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

### Requirement: Local pin has no fixture dump
When `spec/spec.lock` records source `local`, `make fixtures` SHALL exit non-zero without writing `test/fixtures/fixtures.dump`, printing that the pin is local and has no fixture dump.

#### Scenario: Fixtures for a local pin
- **GIVEN** `spec/spec.lock` records source `local`
- **WHEN** `make fixtures` is run
- **THEN** it exits non-zero, prints that the pin is local and has no fixture dump, and writes no file
