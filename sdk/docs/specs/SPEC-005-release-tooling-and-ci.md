# SPEC-005: Release tooling, sdktool and CI

Status: Design reference
Related: ADR-0004, ADR-0005, ADR-0010, ADR-0027, ADR-0021, ADR-0015, ADR-0017, ADR-0018, ADR-0019, ADR-0020

## 1. Purpose

Keep versions, the changelog and the compatibility table generated (the version and changelog by release-please, ADR-0027), and run every check in CI on `master` and on pull requests into it.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `ci-pipeline` | `add-ci-foundation` | `docs/requirements/ci-pipeline.md` |
| `repo-tooling` | `add-ci-foundation` | `docs/requirements/repo-tooling.md` |
| `release-versioning` | `add-release-tooling` | `docs/requirements/release-versioning.md` |
| `changelog` | `add-release-tooling` | `docs/requirements/changelog.md` |
| `compatibility-table` | `add-release-tooling` | `docs/requirements/compatibility-table.md` |

## 3. Requirements

Requirements live in `docs/requirements/`, not in this file (ADR-0021). This file holds the durable design that the requirements and the design docs in `docs/superpowers/specs/` refer to.

## 4. Design

### 4.1 `tools/versions.env`

The values live only in `tools/versions.env`; this section says what each key pins and what reads it, so a version bump never makes it wrong. The Makefile includes the file, every CI job loads it into `$GITHUB_ENV`, and `make changelog` (`sdktool changelog`) turns each key changed since the latest release tag into a Tooling line of the release pull request's notes (section 4.3). Images are pinned by the digest of their multi-platform image index (`docker buildx imagetools inspect <image:tag>`, the top-level `Digest`), never by one platform's manifest digest, which an amd64 CI runner cannot run; `make images-check` (`sdktool image-check`) requires every `*_DIGEST` to be an index offering `linux/amd64` and `linux/arm64` (capability `repo-tooling`, "Pinned images run on every platform"). A new key needs a row here (repocheck `TestSpec005NamesEveryPinSubcommandAndJob`).

| Key | Pins | Read by |
|---|---|---|
| `GO_VERSION` | Go toolchain | `mise.toml`; CI `actions/setup-go` |
| `NODE_VERSION` | Node | `mise.toml` (locally and in CI through `jdx/mise-action`) |
| `PNPM_VERSION` | pnpm (ADR-0020) | `mise.toml`; the root `package.json` `packageManager` |
| `JDK_VERSION` | Temurin JDK | `mise.toml` |
| `MAVEN_VERSION` | Maven | `mise.toml` |
| `PYTHON_VERSION` | Python | `mise.toml` |
| `MISE_VERSION` | mise itself | CI `jdx/mise-action` `version` |
| `SPECTRAL_VERSION` | Spectral CLI (`@stoplight/spectral-cli`), run with `pnpm dlx` | Makefile: `sdktool pin`, `validate30` and `make rules-check` |
| `PRISM_VERSION` | Prism mock (`@stoplight/prism-cli`); installed from `test/prism/pnpm-lock.yaml` (ADR-0018, ADR-0020) | repocheck keeps it equal to `test/prism/package.json` |
| `OPENAPI_GENERATOR_IMAGE`, `OPENAPI_GENERATOR_DIGEST` | openapi-generator container (ADR-0004) | Makefile `generate` and `docs`; `sdktool render-config` and `compat` read the version from the image tag |
| `OASDIFF_IMAGE`, `OASDIFF_DIGEST` | oasdiff container | Makefile `spec-intake`, `pin`, `bump-check` and `changelog` |
| `ASCIIDOCTOR_IMAGE`, `ASCIIDOCTOR_DIGEST` | asciidoctor container, the AsciiDoc render check | Makefile `docs` |
| `MYPY_VERSION`, `TYPES_DATEUTIL_VERSION`, `PYTEST_VERSION`, `PYYAML_VERSION` | Python gate and test tools | Makefile `build-python` |

The toolchain lines (`GO_VERSION` to `PYTHON_VERSION` above, except `MISE_VERSION`) equal `mise.toml`, and `PNPM_VERSION` equals the root `packageManager` (repocheck `TestVersionsEnvMatchesMise`, `TestPackageManagerMatchesPnpmVersion`); a change to one changes the others in the same commit. golangci-lint is pinned in `tools/golangci-lint/go.mod`, not here.

### 4.2 sdktool subcommands

Go 1.27, standard library plus `gopkg.in/yaml.v3`. No package level mutable state. `tools/sdktool/testdata/` holds the workflow-lint fixtures; the subset rule fixtures live in `spec/rules/testdata/`. `make sdktool-check` runs `go vet`, `golangci-lint` 2.15.0 (pinned in `tools/golangci-lint/go.mod`) with `tools/sdktool/.golangci.yml`, which keeps the default linters and enables the `gofmt` formatter (capability `repo-tooling`, "Go code is formatted"), and `go test ./...`. Every subcommand of the `subcommands` map in `tools/sdktool/main.go` has a row here (repocheck `TestSpec005NamesEveryPinSubcommandAndJob`).

| Subcommand | Serves capability |
|---|---|
| `pin` | `spec-pinning` (`--workspace <dir>` for `make spec-intake`, or `--tag` for a historical release pin; reads the files, runs the subset rules and oasdiff, writes `spec/spec.lock` last) |
| `lock verify`, `lock source` | `spec-pinning`, `spec-intake` (`lock source` refuses every lock but a clean workspace intake when `CI=true`, ADR-0025) |
| `lock image` | `integration-testing` (the runnable reference of the pinned serve or ingest image: `name@digest`) |
| `check30` | `spec-intake` |
| `parity` | `spec-intake` |
| `validate30` | `spec-intake` (OpenAPI 3.0 validation with Spectral's `oas3-schema`, `spec/rules/oas30.spectral.yaml`) |
| `derive` | `spec-intake` (writes `spec/derived/openapi-3.0.yaml`, the last step of `make spec`) |
| `render-config` | `sdk-generation`, `sdk-customization` |
| `scenarios-check` | `scenario-coverage`, `integration-testing` (scenarios from `docs/requirements/sdk-scenarios.md`) |
| `contract-coverage` | `contract-testing` (every operation the SDKs expose has an `op:` marked contract test in each target) |
| `fixtures` | `integration-testing` (builds the local snapshot, SPEC-003 section 4.4a) |
| `snapshot-check` | `integration-testing` (compares the local dumps' SHA-256 with `snapshot:` in `test/fixtures/expected.yaml`) |
| `compat` | `compatibility-table` |
| `changelog` | `changelog` (prints the release pull request's SDK lines since the latest `sdk/v*` tag: API changes, Requirements, Tooling, the integration reminder; writes no file, ADR-0027) |
| `bump-check` | `release-versioning` (the `VERSION` release-please set grew at least as much as the contract change requires; the failure names the `Release-As:` footer that fixes it) |
| `docs-check` | `api-docs` (every internal link of the HTML reference and of the rendered AsciiDoc reference has its anchor; the rendered AsciiDoc has the handwritten sections) |
| `branch-check` | `ci-pipeline` (a pull request into `master` must come from a `feature/<name>` or `dependabot/...` branch, and no pull request comes from `master`, ADR-0023; `make branch-check` is not in `make check`: the branch check in the monorepo's root `ci.yml` (`repo-checks`) judges every pull request) |
| `image-check` | `repo-tooling` (every `*_DIGEST` of `tools/versions.env` is a multi-platform index with `linux/amd64` and `linux/arm64`; asks the registries anonymously) |
| `workflow-lint` | `ci-pipeline` (`-dir ../.github/workflows`, every root workflow: actions pinned by commit SHA and `docker://` images by digest, no `-latest` runner, no `git push` of tags, `gh release create` only with `--verify-tag`; `-sdk sdk.yml`, the SDK's own workflows, which must exist: also no publish step or publishing action, no `git tag` or tag made through `gh api`, no `gh release create`, no write permission) |
| `drift` | `ci-pipeline` (regenerated files, tracked or untracked, must match the commit) |

Repository checks that are tests rather than subcommands live in `tools/sdktool/repocheck/`: no `health` or `ready` operation in any SDK, no CI files or test stubs in SDKs, spec version files, pinned versions and the pnpm lockfiles, the Prism version, docs coverage, the CI workflow's shape and its parity with `make check`, and this document's completeness. They all run in `go test ./...`, so in `make sdktool-check` and the CI job `checks`. The checks read paths relative to the SDK's own directory (`sdk/` in the monorepo); the CI workflow they read is set once, in `repocheck/repo.go` (`ciWorkflowFile`: `../.github/workflows/sdk.yml`, the monorepo's root workflow).

### 4.3 `CHANGELOG.md` and the release pull request

release-please writes `CHANGELOG.md` (ADR-0027, monorepo ADR-M003): when it opens or updates the SDK's release pull request, it sets `VERSION` and prepends an entry built from the Conventional Commits that touched `sdk/` since the latest `sdk/vX.Y.Z` release; merging that pull request creates the tag and its GitHub Release. Entries up to `0.1.4` keep their `## x.y.z - <date>` headings from the retired tooling. Nothing in the SDK writes `CHANGELOG.md`; `make spec-intake` and `make pin` write only the breaking change report, `build/breaking.txt`.

What the commits do not show, `make changelog` (`sdktool changelog`) prints to standard output (run it as `make -s changelog`, so make prints no command line), for the release pull request's comment:

```markdown
SDK changes since `sdk/v0.1.4` that the commit messages do not show (ADR-0027).

### API changes (server v0.2.0, from v0.1.3+0a3515d)

#### Info
-  the API version changed from `0.1.1` to `0.2.0`

### Requirements

- sdk-customization: "Readable Go error text" added

### Tooling

- openapi-generator 7.25.0 to 7.26.0

Before merging the release: run `make test-integration` locally (ADR-0017); CI does not run the integration suite.
```

- **API changes**, only when `spec/upstream/openapi.yaml` differs from the tag's copy: `oasdiff changelog --format markdown` between the two (the tag's copy staged as `build/release/base-openapi.yaml`), its title dropped and its section headings moved down two levels; the heading names `server.tag` of the current lock and of the tag's lock.
- **Requirements** (ADR-0024's rules): each `### Requirement:` of capabilities `sdk-generation`, `sdk-customization`, `sdk-scenarios` and `api-docs` added, changed (its text differs) or removed since the tag, as `<capability>: "<requirement title>" added`, `changed` or `removed`, comparing `docs/requirements/<capability>.md` at the tag with the working tree; the repository's own tooling capabilities are not listed.
- **Tooling**: every key of `tools/versions.env` and each serve and ingest image digest of `spec/spec.lock` that changed since the tag, a version as `<name> <old> to <new>` and a digest as `<name> image digest <old> to <new>` (12 characters each).
- Without any of the three: "No API, requirement or tooling change since `<tag>`."; without a tag: "No `sdk/v*` release tag yet: there is nothing to compare with." The integration reminder ends every output.

The release pull request job, in the root `release-please.yml`, runs when release-please opened or updated the SDK's pull request (branch `release-please--branches--master--components--sdk`): it checks out that branch with the full history, runs `make release-pr` (refuses every lock but a clean workspace intake, then `make generate docs compat` from the new `VERSION`), commits and pushes what changed to the same branch, and posts `make -s changelog` as the pull request's comment, editing its last comment on later runs.

### 4.4 Compatibility table

| SDK | SDK version | Spec version | Server version | Generator | Minimum runtime |
|---|---|---|---|---|---|
| typescript-fetch | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Node from `package.json` engines |
| typescript-angular | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Angular range from `package.json` peer dependencies |
| go | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Go from `go.mod` |
| java | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Java from `pom.xml` (11 or later for `native`) |
| python | 0.1.0 | 0.1.0 | v0.1.0 | 7.25.0 | Python from `pyproject.toml` |

Values come from `VERSION`, `spec/spec.lock` (`openapi.info_version` and `server.tag`, the server version that `SERVER_TAG` holds), `tools/versions.env` and the generated build files: `go.mod`'s `go` line, `pom.xml`'s `maven.compiler.source`, `pyproject.toml`'s `requires-python`, the `@angular/core` peer range, and `engines.node` for typescript-fetch, which the generator does not write, so the table says "not declared". Only the current release is shown. `make compat` fails, writing nothing, when a marker is missing or an SDK's package version differs from `VERSION`.

`make bump-check` takes the highest `sdk/v*` tag reachable from `HEAD` as the latest release; the unprefixed `v*` tags in the monorepo are the server's, and `sdk/go/v*` tags do not match. Without one, or with `VERSION` equal to it, it passes; so it runs in `make check` on every branch and judges only a branch that bumps `VERSION`, in practice the release pull request, where release-please set `VERSION` from the commit types (ADR-0027). When that bump is smaller than the rules ask (a breaking contract change: major, minor before 1.0; any other contract change: minor; tooling alone: patch), it fails and names the fix, a commit with the footer `Release-As: <minimum>`. CI job `docs`, which runs `release-files`, checks out the full history for the tags. On the release pull request, `make compat` sees the new `VERSION` only after the release pull request job's `make release-pr` commit.

### 4.5 CI jobs

The SDK's jobs are the monorepo's root workflow `.github/workflows/sdk.yml`, a reusable workflow (`on: workflow_call` only, no path filter; repocheck `TestCIIsCalledByTheRootWorkflow`; a manual run is one of `ci.yml`, which checks everything). The root `ci.yml` runs on pushes to `master` and on pull requests that target it (ADR-0023), works out from the changed paths which components' workflows to call (the propagation table, monorepo ADR-M005: `sdk/**`, `server/api/**`, the root pnpm files, `mise.toml`, `.github/**` and `scripts/**` call `sdk.yml`), and gathers every result in one required check. The same `ci.yml` runs, once for the whole repository, what used to be SDK jobs: the branch check (a step of its `repo-checks` job, which replaces this file's `branch-flow` job), the toolchain check and the pin check. Work happens on `feature/<name>` branches, which open pull requests against `master` and merge with a merge commit. Dependabot's `dependabot/...` branches may open pull requests against `master` too.

All jobs run on `ubuntu-24.04` (a fixed image; `workflow-lint` rejects `-latest`) with `ENGINE=docker` and `defaults.run.working-directory: sdk`, load `tools/versions.env` into `$GITHUB_ENV`, and then call exactly one `make` invocation; `make check` runs the same targets in the same order (`add-ci-foundation` design D1, repocheck `TestMakeCheckRunsWhatCIRuns`). Paths given to actions (`actions/setup-go` `cache-dependency-path`, `jdx/mise-action` `working_directory`) are relative to the repository root, since `working-directory` applies to `run` steps only; `jdx/mise-action` runs with `monorepo: "false"`, so it installs the tools of `sdk/mise.toml` and the root `mise.toml`, not every component's. The workflow grants `contents: read` and sets no workflow-level concurrency group: a called workflow runs under its caller's. No job has `needs:`: the three jobs start in parallel, and each sets up only what its targets use. Each SDK language is built once, in `sdks`, and that build is unit and contract tested. Every row's make call is checked against the workflow (repocheck `TestSpec005NamesEveryPinSubcommandAndJob`).

| Job | Runs | What the target does | Tools | Capability |
|---|---|---|---|---|
| `checks` | `make images-check workflow-check sdktool-check spec-intake spec-check generate-check` | in order: `images-check` (`sdktool image-check`: asks Docker Hub for each pinned image digest and fails unless it is an index offering `linux/amd64` and `linux/arm64`; the runners are amd64); `workflow-check` (`sdktool workflow-lint -dir ../.github/workflows -sdk sdk.yml`: every root workflow's third party actions pinned by commit SHA, no `-latest` runner image, no tag pushes; `sdk.yml` also publishes nothing, creates no tag or release and grants no write permission, section 4.2); `sdktool-check` (`go vet`, `golangci-lint` with `tools/sdktool/.golangci.yml`, default linters plus the `gofmt` formatter, and `go test ./...`, which includes every repocheck test); `spec-intake` (the workspace intake of `../server/api` from this checkout, with the full history for the server's release tags: writes `spec/spec.lock`, then `make spec`); `spec-check` (`rules-check`, the Spectral rule fixtures; `lock-source`, which refuses every lock but a clean workspace intake when `CI=true`; `spec`: `lock verify`, `validate30`, `check30`, `parity`, `derive`; then `sdktool drift spec`, which fails if the intake changed a committed file); `generate-check` (`make generate`, the five SDKs from the openapi-generator container, then `sdktool drift` over the five SDK directories) | Node and pnpm from `mise.toml` (`install_args: node pnpm`, `MISE_EXEC_AUTO_INSTALL=false`), Go, Docker (oasdiff, openapi-generator) | `repo-tooling`, `ci-pipeline`, `spec-pinning`, `spec-subset-rules`, `spec-intake`, `sdk-generation`, `sdk-customization`, and every capability with a repocheck test |
| `sdks` | `make build test-unit test-contract` | matrix of the five targets with `LANG=<target>`: the build gate (SPEC-003 section 4.1; the TypeScript gates install from the root `pnpm-lock.yaml`), the unit tests, then `sdktool contract-coverage` and the contract tests against the Prism mock (`test/prism/with-mock.sh`, ADR-0018; includes the added-field tests, `vulnfeed` TEST-020) | every `mise.toml` toolchain | `sdk-build-gates`, `contract-testing` |
| `docs` | `make scenarios-check docs-check release-files` | in order: `scenarios-check` (`sdktool scenarios-check`); `docs-check` (`make docs`: HTML and AsciiDoc from the openapi-generator container, the asciidoctor render with `--failure-level WARN`, `sdktool docs-check`; then `sdktool drift docs/api`); `release-files` (`compat`, `bump-check`, which always runs and passes without a release tag or when `VERSION` equals the latest, then `sdktool drift README.md`); checks out the full history for the tags | Go, Docker (openapi-generator, asciidoctor, oasdiff) | `scenario-coverage`, `api-docs`, `release-versioning`, `compatibility-table` |

Drift is checked by `sdktool drift`, which fails when regenerated files, tracked or untracked, differ from the commit. No publish job, no tag job, no release job (`ci-pipeline`). release-please creates the tag `sdk/vX.Y.Z` and its GitHub Release when the release pull request merges, and that tag push starts the root `release-sdk.yml`: once `release-gate.yml` has checked the tag and seen `ci-ok` on its commit, it adds `sdk/go/vX.Y.Z` on the same commit (`scripts/sdk-go-tag.sh`, ADR-0027) and runs no check again. It publishes no package. No integration job: integration tests run locally only (ADR-0017), because the snapshot needs live upstream feeds and a large machine.
