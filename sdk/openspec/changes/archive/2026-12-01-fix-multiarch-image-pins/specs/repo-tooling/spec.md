# Spec Delta

## ADDED Requirements

### Requirement: Pinned images run on every platform
`make images-check` SHALL exit non-zero and name the key when a `*_DIGEST` in `tools/versions.env` is not the digest of an image index that includes `linux/amd64` and `linux/arm64`.

#### Scenario: Digest of one platform's manifest
- **GIVEN** `OPENAPI_GENERATOR_DIGEST` is the digest of the `linux/arm64` manifest of `openapi-generator-cli:v7.25.0`
- **WHEN** `make images-check` is run
- **THEN** it exits non-zero and names `OPENAPI_GENERATOR_DIGEST` and that the digest is a single-platform manifest

#### Scenario: Index without a CI platform
- **GIVEN** a `*_DIGEST` whose index lists only `linux/arm64`
- **WHEN** `make images-check` is run
- **THEN** it exits non-zero and names the key and the missing `linux/amd64`

#### Scenario: Multi-platform pins
- **GIVEN** every `*_DIGEST` is an index that includes `linux/amd64` and `linux/arm64`
- **WHEN** `make images-check` is run
- **THEN** it exits zero
