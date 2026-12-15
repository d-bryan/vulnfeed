# ci-pipeline

## Purpose

Defines when continuous integration runs the SDK's checks, which checks it always applies, and which actions it must never take. In the monorepo the SDK's CI workflow is the root `.github/workflows/sdk.yml`.

## Requirements

### Requirement: CI runs from the root workflow
The SDK's CI workflow SHALL be a reusable workflow whose only trigger is `workflow_call`, with no path filter of its own; the monorepo's root `ci.yml`, which runs on every push to `master` and every pull request that targets it (ADR-0023), SHALL call it when the pull request changes a path that the propagation table maps to the SDK, and on every push to `master` and every manual run (ADR-M008).

#### Scenario: Pull request that touches the SDK
- **GIVEN** a pull request into `master` that changes a file under `sdk/` or `server/api/`
- **WHEN** the root `ci.yml` runs
- **THEN** it calls the SDK's CI workflow

#### Scenario: Pull request that does not touch the SDK
- **GIVEN** a pull request into `master` that changes only files under `docs/`
- **WHEN** the root `ci.yml` runs
- **THEN** the SDK's CI workflow is skipped

#### Scenario: Push to master
- **WHEN** the root `ci.yml` runs for a push to `master`
- **THEN** it calls the SDK's CI workflow and every SDK job runs

#### Scenario: Manual run
- **WHEN** the root `ci.yml` is started by hand (`workflow_dispatch`)
- **THEN** it calls the SDK's CI workflow and every SDK job runs

### Requirement: Integration suite is a job of the root workflow
The root `ci.yml` SHALL run the SDK's integration suite (`make test-integration`, with `ENGINE=docker`) as its own job, `integration-sdk`, on every push to `master`, every manual run and every pull request whose changed paths map to the server or the SDK, and `ci-ok` SHALL fail when that job fails. The SDK's own workflow `sdk.yml` SHALL have no integration job (ADR-0028).

#### Scenario: Pull request that changes the SDK
- **GIVEN** a pull request into `master` that changes a file under `sdk/`
- **WHEN** the root `ci.yml` runs
- **THEN** the job `integration-sdk` runs, and a failure of it fails `ci-ok`

#### Scenario: Pull request that changes only the docs site
- **GIVEN** a pull request into `master` that changes only files under `docs/`
- **WHEN** the root `ci.yml` runs
- **THEN** `integration-sdk` is skipped and `ci-ok` still passes

### Requirement: Local check matches CI
`make check` SHALL run every check that CI runs, in the same order, so that a passing `make check` predicts a passing CI run.

#### Scenario: Local run before a pull request
- **GIVEN** a clean checkout with the pinned tools installed
- **WHEN** `make check` is run
- **THEN** it runs the same checks as the CI workflow and exits zero only if all of them pass

### Requirement: Regenerated files match commits
When a CI job regenerates committed files and the working tree then differs from the commit, CI SHALL fail that job and print the difference.

#### Scenario: Hand edit to a generated file
- **GIVEN** a commit that edits a file under `spec/derived/` by hand
- **WHEN** CI regenerates that file
- **THEN** the job fails and prints the diff

#### Scenario: Generated files are current
- **GIVEN** a commit whose generated files were produced by the make targets
- **WHEN** CI regenerates them
- **THEN** the working tree is unchanged and the job passes

### Requirement: Actions pinned by commit
Every workflow in the monorepo's root `.github/workflows/` SHALL reference every third party GitHub Action by a full commit SHA, never by a tag or branch, and SHALL use a fixed runner image, never a `-latest` one.

#### Scenario: Action referenced by tag
- **GIVEN** a step of any root workflow uses `actions/checkout@v4`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the file, the job and the step

### Requirement: Tags only from the release tooling
No root workflow SHALL push a git tag, and a root workflow that creates a GitHub Release SHALL run `gh release create` with `--verify-tag`, so a release never creates its tag. Tags are created only by release-please and by the release workflow's API call for `sdk/go/v*` (ADR-0027).

#### Scenario: Tag pushed from a workflow
- **GIVEN** a root workflow step that runs `git push origin refs/tags/server/v1.0.0`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step

#### Scenario: Release that would create its tag
- **GIVEN** a root workflow step that runs `gh release create "$TAG"` without `--verify-tag`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step

#### Scenario: Another component's release
- **GIVEN** a root workflow that is not the SDK's, whose jobs push images with `packages: write`, run `gh release create "$TAG" --verify-tag` with `contents: write`, and create a tag through `gh api`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check passes

### Requirement: No publishing or tagging
The SDK's own workflows (the root `sdk.yml`) SHALL contain no job or step that publishes a package, pushes an image, creates or pushes a git tag (also through `gh api`) or creates a GitHub Release, and SHALL grant no write permission; release-please creates the SDK's tags and releases (ADR-0027). The workflow lint SHALL fail when `sdk.yml` is missing from the root workflows.

#### Scenario: Publish step added
- **GIVEN** a step of `sdk.yml` that runs `npm publish`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step

#### Scenario: Release in an SDK workflow
- **GIVEN** a step of `sdk.yml` that runs `gh release create "$TAG" --verify-tag`, or a job of it with `contents: write`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step or the permission

#### Scenario: SDK workflow missing
- **GIVEN** the root workflows have no `sdk.yml`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and says `sdk.yml` is missing

### Requirement: Container engine in CI
CI SHALL run every container step with `ENGINE=docker`, while local runs default to `ENGINE=podman`.

#### Scenario: Local default
- **GIVEN** `ENGINE` is not set
- **WHEN** a make target starts a container locally
- **THEN** it uses Podman

### Requirement: Only feature and Dependabot branches merge into master
When a pull request targets `master` from a branch whose name starts with neither `feature/` nor `dependabot/` followed by a name, or when a pull request's source branch is `master`, `make branch-check` (`sdktool branch-check`, given the pull request's target and source as `BASE_REF` and `HEAD_REF`) SHALL fail and print the pull request's source branch with the rule it breaks (ADR-0023). In the monorepo the root `ci.yml`'s `repo-checks` job judges every pull request with the repository's rule (`scripts/branch-check.sh`), and `ci-ok` is the required check; `make branch-check` is not part of `make check`.

#### Scenario: Feature branch targets master
- **GIVEN** a pull request from `feature/add-feature` targeting `master`
- **WHEN** the branch flow check runs
- **THEN** it passes

#### Scenario: Dependabot branch targets master
- **GIVEN** a pull request from `dependabot/github_actions/actions/checkout-7.0.2` targeting `master`
- **WHEN** the branch flow check runs
- **THEN** it passes

#### Scenario: Branch without the feature prefix targets master
- **GIVEN** a pull request from `add-feature`, `staging`, `feature/` or `dependabot/` targeting `master`
- **WHEN** the branch flow check runs
- **THEN** it fails and prints the source branch with the rule that only `feature/<name>` and `dependabot/...` branches merge into `master`

#### Scenario: Master as the source of a pull request
- **GIVEN** a pull request from `master`, whatever its target
- **WHEN** the branch flow check runs
- **THEN** it fails and prints `master` with the rule that `master` is never the source of a pull request

#### Scenario: No pull request to judge
- **GIVEN** a push to `master`, or `make check` run locally
- **WHEN** the branch flow check runs without a pull request's target and source branch
- **THEN** it passes
