# SPEC-005: Release tooling, sdktool and CI

Status: Design reference
Related: ADR-0004, ADR-0005, ADR-0010, ADR-0013, ADR-0015, ADR-0017

## 1. Purpose

Keep versions, the changelog and the compatibility table generated, check every requirement's form, and run every check in CI on `staging` and `master`.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `ci-pipeline` | `add-ci-foundation` | `openspec/changes/add-ci-foundation/specs/ci-pipeline/spec.md`, then `openspec/specs/ci-pipeline/spec.md` once archived |
| `repo-tooling` | `add-ci-foundation` | `openspec/changes/add-ci-foundation/specs/repo-tooling/spec.md`, then `openspec/specs/repo-tooling/spec.md` once archived |
| `release-versioning` | `add-release-tooling` | `openspec/changes/add-release-tooling/specs/release-versioning/spec.md`, then `openspec/specs/release-versioning/spec.md` once archived |
| `changelog` | `add-release-tooling` | `openspec/changes/add-release-tooling/specs/changelog/spec.md`, then `openspec/specs/changelog/spec.md` once archived |
| `compatibility-table` | `add-release-tooling` | `openspec/changes/add-release-tooling/specs/compatibility-table/spec.md`, then `openspec/specs/compatibility-table/spec.md` once archived |

## 3. Requirements

Requirements live in OpenSpec, not in this file (ADR-0013). This file holds the durable design the changes and their `design.md` files refer to.

## 4. Design

### 4.1 `tools/versions.env`

Fill at implementation time with the latest stable release, images by digest, and record the date in a comment.

```
OPENAPI_GENERATOR_VERSION=7.25.0
OPENAPI_GENERATOR_IMAGE=docker.io/openapitools/openapi-generator-cli:v7.25.0
OPENAPI_GENERATOR_DIGEST=sha256:7e9378b58c055ad0efb6d93e364ddbf1584c2eb91bdfe1ac3f1b08362a76002e
OPENSPEC_VERSION=2.1.1
SPECTRAL_VERSION=6.17.1
PRISM_VERSION=5.16.0
PRISM_DIGEST=sha256:<fill>
OASDIFF_IMAGE=docker.io/tufin/oasdiff:v1.41.0
OASDIFF_DIGEST=sha256:ea90f31bc5f17979c2774d8ae4205f3a280e7329c081464b23aa76e0769f340e
ASCIIDOCTOR_IMAGE=docker.io/asciidoctor/docker-asciidoctor:<fill>
ASCIIDOCTOR_DIGEST=sha256:<fill>
POSTGRES_IMAGE=docker.io/library/postgres:18-alpine
POSTGRES_DIGEST=sha256:<fill>
NODE_VERSION=24.22.3
PNPM_VERSION=12.22.0
GO_VERSION=1.27.4
JDK_VERSION=temurin-21.0.13.1+2.0.LTS
MAVEN_VERSION=3.10.2
PYTHON_VERSION=3.13.18
```

The toolchain lines match `mise.toml`, which pins the same versions for local work (`mise install`); M0 built all five SDKs with them. A change to one file changes the other in the same commit. Prism 5.16.0 is the version M0 confirmed (SPEC-003 section 4.3); it runs from its npm package, pinned by `test/prism/pnpm-lock.yaml`, because no 5.16.0 image exists (ADR-0018, ADR-0020). `PNPM_VERSION` also equals the root `package.json` `packageManager` (repocheck).

PostgreSQL follows the server's major version (18, `vulnfeed`'s `deploy/compose.yaml`). The server's own images are not listed here: their digests come from `spec/spec.lock` (SPEC-001 section 4.1).

### 4.2 sdktool subcommands

Go 1.27, standard library plus `gopkg.in/yaml.v3`. No package level mutable state. Golden files in `tools/sdktool/testdata/`. `go vet` and `golangci-lint` in CI.

| Subcommand | Serves capability |
|---|---|
| `pin` | `spec-pinning` (reads the files, runs the subset rules and oasdiff, writes `spec/spec.lock` last) |
| `lock verify`, `lock source` | `spec-pinning`, `spec-intake` (`lock source` refuses a local pin when `CI=true`) |
| `lock image` | `integration-testing` (the runnable reference of the pinned serve or ingest image: `name@digest`, or a local pin's image ID) |
| `check30` | `spec-intake` |
| `parity` | `spec-intake` |
| `validate30` | `spec-intake` (OpenAPI 3.0 validation with Spectral's `oas3-schema`, `spec/rules/oas30.spectral.yaml`) |
| `derive` | `spec-intake` (writes `spec/derived/openapi-3.0.yaml`, the last step of `make spec`) |
| `render-config` | `sdk-generation`, `sdk-customization` |
| `scenarios-check` | `scenario-coverage`, `integration-testing` (scenarios from the main spec and from active changes that have a `tasks.md`) |
| `contract-coverage` | `contract-testing` (every operation the SDKs expose has an `op:` marked contract test in each target) |
| `fixtures` | `integration-testing` (builds the local snapshot, SPEC-003 section 4.4a) |
| `snapshot-check` | `integration-testing` (compares the local dumps' SHA-256 with `snapshot:` in `test/fixtures/expected.yaml`) |
| `compat` | `compatibility-table` |
| `changelog-tooling` | `changelog` |
| `bump-check` | `release-versioning` |
| `workflow-lint` | `ci-pipeline` (actions pinned by commit, no publish or tag steps, no write permissions, no `-latest` runner) |
| `drift` | `ci-pipeline` (regenerated files, tracked or untracked, must match the commit) |

Repository checks that are tests rather than subcommands (no `health` or `ready` operation in any SDK, no CI files or test stubs in SDKs, spec version files, the Prism version, docs coverage) live in `tools/sdktool/repocheck/` and run in the CI job for their capability.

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

API changes come from `make pin`. The Tooling lines come from `make changelog` (`sdktool changelog-tooling`): every key of `tools/versions.env` and each serve and ingest image digest of `spec/spec.lock` that changed since the latest `v*` tag, a version as `<name> <old> to <new>` and a digest as `<name> image digest <old> to <new>` (12 characters each). They go under the prepared release's heading while that release is untagged, else under `## Unreleased`. `make release-prep VERSION=x.y.z` renames `## Unreleased` to `## x.y.z - <date>`, or adds that heading with one line for a release without changes ("First release, generated from `d-bryan/vulnfeed` <tag>." when there is no tag yet). Only the Tooling lines are rebuilt by `make check`, so a hand edit elsewhere is not caught; nobody edits `CHANGELOG.md` by hand.

### 4.4 Compatibility table

| SDK | SDK version | Spec version | `d-bryan/vulnfeed` release | Generator | Minimum runtime |
|---|---|---|---|---|---|
| typescript-fetch | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Node from `package.json` engines |
| typescript-angular | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Angular range from `package.json` peer dependencies |
| go | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Go from `go.mod` |
| java | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Java from `pom.xml` (11 or later for `native`) |
| python | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Python from `pyproject.toml` |

Values come from `VERSION`, `spec/spec.lock` (`openapi.info_version` and `server.tag`), `tools/versions.env` and the generated build files: `go.mod`'s `go` line, `pom.xml`'s `maven.compiler.source`, `pyproject.toml`'s `requires-python`, the `@angular/core` peer range, and `engines.node` for typescript-fetch, which the generator does not write, so the table says "not declared". Only the current release is shown. `make compat` fails, writing nothing, when a marker is missing or an SDK's package version differs from `VERSION`.

`make bump-check` takes the highest `v*` tag reachable from `HEAD` as the latest release. Without one, or with `VERSION` equal to it, it passes; so it runs in `make check` on every branch and judges only a branch that bumps `VERSION`. CI job `release-files` checks out the full history for the tags.

### 4.5 CI jobs

All on `ubuntu-24.04` (a fixed image; `workflow-lint` rejects `-latest`) with `ENGINE=docker`. Every job loads `tools/versions.env` into `$GITHUB_ENV` and then only calls `make` targets; `make check` runs the same targets in the same order (`add-ci-foundation` design D1).

CI runs on pushes to `staging` and `master` and on pull requests that target either (ADR-0019). Feature branches open pull requests against `staging`; only `staging` is promoted to `master`.

| Job | Runs | Depends on | Capability |
|---|---|---|---|
| `branch-flow` | `make branch-check`: `sdktool branch-check` with the pull request's target and source from step `env` (`github.base_ref`, `github.head_ref`); fails a pull request into `master` from any branch but `staging`, passes when there is no pull request | none | `ci-pipeline` |
| `openspec` | `openspec validate --all --strict`, `openspec validate --archived`, `sdktool workflow-lint` | none | `ci-pipeline` |
| `sdktool` | `go vet`, `golangci-lint`, `go test` in `tools/sdktool` | none | `repo-tooling` |
| `spec` | `make spec`, `git diff --exit-code` | `sdktool` | `spec-pinning`, `spec-intake` |
| `generate` | `make generate docs`, `git diff --exit-code` | `spec` | `sdk-generation`, `sdk-customization`, `api-docs` |
| `build` | matrix of five targets, `make build test-unit LANG=<target>` | `generate` | `sdk-build-gates` |
| `contract` | matrix, `make build test-contract LANG=<target>` (Prism from `test/prism/`, ADR-0018; includes the added-field tests, `vulnfeed` TEST-020) | `build` | `contract-testing` |
| `scenarios` | `make scenarios-check` | none | `scenario-coverage` |
| `docs` | AsciiDoc render with warnings as errors, HTML link check | `generate` | `api-docs` |
| `release-files` | `make compat changelog`, `git diff --exit-code`; `make bump-check` when `VERSION` changed | `generate` | `release-versioning`, `changelog`, `compatibility-table` |

No publish job, no tag job (`ci-pipeline`). No integration job: integration tests run locally only (ADR-0017), because the snapshot needs live upstream feeds and a large machine. Each job is added by the change that creates its capability; `add-ci-foundation` starts with `openspec` and `sdktool`.
