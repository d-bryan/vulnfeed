# SPEC-005: Release tooling, sdktool and CI

Status: Draft for implementation
Related: ADR-0004, ADR-0005, ADR-0010, ADR-0011

## 1. Purpose

Keep versions, the changelog, the compatibility table and the requirements themselves generated and checked, and run every check in CI on `master`.

## 2. System names

| Name | What it is |
|---|---|
| sdktool | `tools/sdktool`, one Go binary with the subcommands in section 4.2 |
| the bump check | `make bump-check` |
| the changelog tool | `make changelog` |
| the release tooling | `make release-prep VERSION=x.y.z` |
| the compat tool | `make compat` |
| the requirements check | `make reqs-check` |
| CI | `.github/workflows/ci.yml` |

## 3. Requirements

### 3.1 sdktool

| ID | Requirement | Verified by |
|---|---|---|
| REL-001 | sdktool shall produce byte identical output for identical inputs in every subcommand. | Golden tests; CI drift checks |
| REL-002 | If a sdktool subcommand fails, then sdktool shall exit non-zero and print one line naming the subcommand, the file and the reason. | `go test` in `tools/sdktool` |

### 3.2 Versioning

| ID | Requirement | Verified by |
|---|---|---|
| REL-010 | When `make bump-check` is run, the bump check shall compare `VERSION` with the latest `v*` tag on `master`. | sdktool test `TestBumpCheck` |
| REL-011 | If `build/breaking.txt` reports a breaking change since the latest tag and `VERSION` does not raise the major version, then the bump check shall exit non-zero. | sdktool test `TestBumpCheck` |
| REL-012 | While the major version is 0, if `build/breaking.txt` reports a breaking change since the latest tag and `VERSION` does not raise the minor version, then the bump check shall exit non-zero. | sdktool test `TestBumpCheck` |
| REL-013 | If `spec/upstream/openapi.yaml` changed since the latest tag and `VERSION` does not raise at least the minor version, then the bump check shall exit non-zero. | sdktool test `TestBumpCheck` |
| REL-014 | If only files outside `spec/upstream/` changed since the latest tag and `VERSION` does not raise at least the patch version, then the bump check shall exit non-zero. | sdktool test `TestBumpCheck` |

REL-011 applies from version 1.0.0. REL-012 replaces it while the major version is 0, following semantic versioning for 0.x releases.

### 3.3 Changelog and release preparation

| ID | Requirement | Verified by |
|---|---|---|
| REL-020 | When `make changelog` is run, the changelog tool shall write a `### Tooling` section under `## Unreleased` in `CHANGELOG.md`, listing each version or digest change in `tools/versions.env` and in the image digest of `spec/spec.lock` since the latest tag. | sdktool golden test `TestChangelogTooling` |
| REL-021 | When no tooling change exists since the latest tag, the changelog tool shall leave no `### Tooling` section. | sdktool golden test |
| REL-022 | When `make release-prep VERSION=x.y.z` is run, the release tooling shall rename `## Unreleased` to `## x.y.z - <date>` in `CHANGELOG.md`. | Release prep test in M6 |
| REL-023 | When `make release-prep VERSION=x.y.z` is run, the release tooling shall write `x.y.z` to `VERSION`, regenerate every SDK and doc, and run the compat tool. | Release prep test in M6 |
| REL-024 | The release tooling shall not create or push git tags. | Inspection of `Makefile` |

### 3.4 Compatibility table

| ID | Requirement | Verified by |
|---|---|---|
| REL-030 | When `make compat` is run, the compat tool shall replace the content between `<!-- compat:start -->` and `<!-- compat:end -->` in `README.md` with one row per SDK in the format of section 4.4. | sdktool golden test `TestCompat` |
| REL-031 | When the compat tool builds a row, the compat tool shall read the SDK version and minimum runtime from that SDK's generated build files. | sdktool golden test `TestCompat` |
| REL-032 | If either compat marker is missing from `README.md`, then the compat tool shall exit non-zero without changing `README.md`. | sdktool test `TestCompatMarkers` |
| REL-033 | If an SDK's package version differs from `VERSION`, then the compat tool shall exit non-zero and name the SDK. | sdktool test `TestCompatVersionMismatch` |

### 3.5 Requirements check

| ID | Requirement | Verified by |
|---|---|---|
| REL-040 | When `make reqs-check` is run, the requirements check shall read every table under a `Requirements` heading in `docs/specs/*.md` and every `requirement` field in `test/scenarios.yaml`. | sdktool test `TestReqsParse` |
| REL-041 | If a requirement ID appears more than once, then the requirements check shall exit non-zero and print each location. | sdktool test `TestReqsDuplicate` |
| REL-042 | If a requirement ID does not use its spec's prefix from `docs/specs/README.md`, then the requirements check shall exit non-zero. | sdktool test `TestReqsPrefix` |
| REL-043 | If a requirement statement matches none of the EARS patterns in `docs/specs/README.md`, then the requirements check shall exit non-zero and print the ID. | sdktool test `TestReqsPattern` |
| REL-044 | If a requirement statement uses a system name missing from its spec's System names section, then the requirements check shall exit non-zero and print the ID and the name. | sdktool test `TestReqsSystemName` |
| REL-045 | If a requirement statement contains a forbidden word from the house rules in `docs/specs/README.md`, then the requirements check shall exit non-zero and print the ID and the word. | sdktool test `TestReqsForbidden` |
| REL-046 | If a requirement has an empty Verified by cell, then the requirements check shall exit non-zero and print the ID. | sdktool test `TestReqsVerified` |

### 3.6 CI

| ID | Requirement | Verified by |
|---|---|---|
| REL-050 | When a commit is pushed to `master` or a pull request targets `master`, CI shall run every job in section 4.5. | Inspection of `ci.yml`; CI runs |
| REL-051 | If a job that regenerates committed files leaves a diff, then CI shall fail that job and print the diff. | Pull request that edits a generated file, in M2 |
| REL-052 | CI shall reference every third party GitHub Action by commit SHA. | sdktool test `TestActionsPinned` on `ci.yml` |
| REL-053 | CI shall contain no job that publishes packages or creates tags. | Inspection of `ci.yml` |
| REL-054 | CI shall run with `ENGINE=docker`. | Inspection of `ci.yml` |

## 4. Design

### 4.1 `tools/versions.env`

Fill at implementation time with the latest stable release, images by digest, and record the date in a comment.

```
OPENAPI_GENERATOR_VERSION=7.25.0
OPENAPI_GENERATOR_IMAGE=docker.io/openapitools/openapi-generator-cli:v7.25.0
OPENAPI_GENERATOR_DIGEST=sha256:<fill>
CONVERTER=openapi-down-convert
DOWN_CONVERT_VERSION=0.14.2
SPECTRAL_VERSION=<fill>
PRISM_IMAGE=docker.io/stoplight/prism:<fill>
PRISM_DIGEST=sha256:<fill>
OASDIFF_IMAGE=docker.io/tufin/oasdiff:<fill>
OASDIFF_DIGEST=sha256:<fill>
ASCIIDOCTOR_IMAGE=docker.io/asciidoctor/docker-asciidoctor:<fill>
ASCIIDOCTOR_DIGEST=sha256:<fill>
POSTGRES_IMAGE=docker.io/library/postgres:18-alpine
POSTGRES_DIGEST=sha256:<fill>
REDIS_IMAGE=docker.io/library/redis:8-alpine
REDIS_DIGEST=sha256:<fill>
NODE_VERSION=<fill, current LTS>
GO_VERSION=1.27
JDK_VERSION=<fill>
PYTHON_VERSION=<fill>
```

`CONVERTER` selects the converter for SP-050 (`openapi-down-convert` or `sdktool`).

### 4.2 sdktool subcommands

Go 1.27, standard library plus `gopkg.in/yaml.v3`. No package level mutable state. Golden files in `tools/sdktool/testdata/`. `go vet` and `golangci-lint` in CI.

| Subcommand | Requirements |
|---|---|
| `lock verify`, `lock write` | SP-003, SP-010, SP-040, SP-041 |
| `check30` | SP-045 |
| `loss-report` | SP-047, SP-048 |
| `convert` (only if ADR-0003 switches) | SP-051, SP-052 |
| `render-config` | GEN-005 |
| `scenarios-check` | TST-030 to TST-033 |
| `compat` | REL-030 to REL-033 |
| `changelog-tooling` | REL-020, REL-021 |
| `bump-check` | REL-010 to REL-014 |
| `reqs-check` | REL-040 to REL-046 |

Test only checks listed elsewhere (`TestNoServiceOps`, `TestNoCiFiles`, `TestNoTestStubs`, `TestSpecVersionFiles`, `TestContractCoverage`, `TestDocsCoverage`, `TestActionsPinned`) live in `tools/sdktool/repocheck/` and run in the CI job named in their requirement.

### 4.3 `CHANGELOG.md`

```markdown
# Changelog

## Unreleased

### API changes (server v0.2.0, from v0.1.0)
<oasdiff changelog output, Markdown>

### Tooling
- openapi-generator 7.25.0 to 7.26.0

## 0.1.0 - 2026-12-01
```

API changes come from the pin command (SP-007). Nobody edits `CHANGELOG.md` by hand.

### 4.4 Compatibility table

| SDK | SDK version | Spec version | Server release | Generator | Minimum runtime |
|---|---|---|---|---|---|
| typescript-fetch | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Node from `package.json` engines |
| typescript-angular | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Angular range from `package.json` peer dependencies |
| go | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Go from `go.mod` |
| java | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Java from `pom.xml` (11 or later for `native`) |
| python | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Python from `pyproject.toml` |

Values come from `VERSION`, `spec/spec.lock`, `tools/versions.env` and the generated build files. Only the current release is shown.

### 4.5 CI jobs

All on `ubuntu-latest` with `ENGINE=docker`.

| Job | Runs | Depends on | Covers |
|---|---|---|---|
| `reqs` | `make reqs-check` | none | REL-040 to REL-046 |
| `sdktool` | `go vet`, `golangci-lint`, `go test` in `tools/sdktool` | none | REL-001, REL-002 and every sdktool test |
| `spec` | `make spec`, `git diff --exit-code` | `sdktool` | SP-040 to SP-049 |
| `generate` | `make generate docs`, `git diff --exit-code` | `spec` | GEN-001 to GEN-022, DOC-001 to DOC-004, DOC-009 |
| `build` | matrix of five targets, `make build LANG=<target>` | `generate` | TST-001, TST-002 |
| `contract` | matrix, `make test-contract LANG=<target>` | `build` | TST-010 to TST-015 |
| `integration` | matrix, `make test-integration LANG=<target>` with `GITHUB_TOKEN` for the fixture download | `build` | TST-020 to TST-028, scenario requirements, TST-040 to TST-044 |
| `scenarios` | `make scenarios-check` | none | TST-030 to TST-033 |
| `docs` | AsciiDoc render with warnings as errors, HTML link check | `generate` | DOC-005 to DOC-008 |
| `release-files` | `make compat changelog`, `git diff --exit-code`; `make bump-check` when `VERSION` changed | `generate` | REL-010 to REL-033 |

No publish job, no tag job (REL-053).
