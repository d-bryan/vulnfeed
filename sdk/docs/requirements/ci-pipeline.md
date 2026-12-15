# ci-pipeline

## Purpose

Defines when continuous integration runs the SDK's checks, which checks it always applies, and which actions it must never take. In the monorepo the SDK's checks are the jobs named `sdk-*` and the job `integration-sdk` of the root workflow `.github/workflows/ci.yml` (ADR-M009).

## Requirements

### Requirement: Every run checks the SDK
The root `ci.yml` SHALL hold the SDK's checks as the jobs `sdk-checks`, `sdk-languages` and `sdk-docs`, and SHALL run on every push to `master`, every pull request that targets it (ADR-0023), every manual run and every call from another workflow, with no path filter on the workflow and no condition on any of these jobs. The required check `ci-ok` SHALL need every job of `ci.yml` except the docs site's, and SHALL pass only when each of them succeeded: a job that failed, was cancelled or was skipped fails it.

#### Scenario: Any pull request
- **GIVEN** a pull request into `master` that changes only files under `docs/`
- **WHEN** the root `ci.yml` runs
- **THEN** every SDK job runs, as it does for a change under `sdk/` or `server/api/`

#### Scenario: Push to master
- **WHEN** the root `ci.yml` runs for a push to `master`
- **THEN** every SDK job runs, and no later push cancels the run

#### Scenario: Manual run
- **WHEN** the root `ci.yml` is started by hand (`workflow_dispatch`)
- **THEN** every SDK job runs

#### Scenario: Release
- **WHEN** another workflow calls the root `ci.yml` for a tag
- **THEN** every SDK job runs on the tagged commit

#### Scenario: Skipped job
- **GIVEN** a run in which an SDK job was skipped or cancelled
- **WHEN** `ci-ok` runs
- **THEN** it fails

### Requirement: Integration suite runs in CI
The root `ci.yml` SHALL run the SDK's integration suite (`make build test-integration`, with `ENGINE=docker`) as its own job, `integration-sdk`, in every run, after building the server's serve and ingest images from the checkout, and `ci-ok` SHALL fail when that job fails. No job named `sdk-*` SHALL run the integration suite (ADR-0028).

#### Scenario: Integration suite fails
- **GIVEN** a pull request into `master`
- **WHEN** one scenario fails against the server image built from it
- **THEN** the job `integration-sdk` fails, and so does `ci-ok`

### Requirement: Local check matches CI
`make check` SHALL run every check that CI's `sdk-*` jobs run, in the same order, so that a passing `make check` predicts a passing CI run.

#### Scenario: Local run before a pull request
- **GIVEN** a clean checkout with the pinned tools installed
- **WHEN** `make check` is run
- **THEN** it runs the same checks as those jobs and exits zero only if all of them pass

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

### Requirement: No workflow creates a tag
No root workflow SHALL push a git tag or create or move one through the API (`gh api` writing to a tag ref or to the tag objects; `release.yml` may read refs), and a root workflow that creates a GitHub Release SHALL run `gh release create` with `--verify-tag`, so a release never creates its tag. No workflow creates a tag: `make release` on the owner's machine pushes `vX.Y.Z` and `sdk/go/vX.Y.Z` (monorepo ADR-M009, ADR-0028).

#### Scenario: Tag pushed from a workflow
- **GIVEN** a root workflow step that runs `git push origin refs/tags/v1.0.0`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step

#### Scenario: Tag made through the API
- **GIVEN** a root workflow step that runs `gh api` with `-f ref=refs/tags/v1.0.0` on the repository's git refs, or with `--method PATCH` on a tag ref
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step, in `release.yml` as in any other workflow

#### Scenario: Refs read in the release workflow
- **GIVEN** a step of `release.yml` that reads a ref with `gh api`, without a field, `--input` or a method other than GET
- **WHEN** `make check` runs the workflow lint
- **THEN** the check passes

#### Scenario: Release that would create its tag
- **GIVEN** a root workflow step that runs `gh release create "$TAG"` without `--verify-tag`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step

#### Scenario: The release workflow
- **GIVEN** a root workflow other than `ci.yml`, whose jobs push images with `packages: write` and run `gh release create "$TAG" --verify-tag` with `contents: write`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check passes

### Requirement: No publishing or tagging
The CI workflow (the root `ci.yml`) SHALL contain no job or step that publishes a package, pushes an image, creates or pushes a git tag (also through `gh api`) or creates a GitHub Release, and SHALL grant no write permission, with one exception: the job that calls the root `docs.yml`, which deploys the docs site, may hold `contents: write`. The release workflow, `release.yml`, creates the release of a pushed tag (monorepo ADR-M009). The workflow lint SHALL fail when `ci.yml` is missing from the root workflows.

#### Scenario: Publish step added
- **GIVEN** a step of `ci.yml` that runs `npm publish`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step

#### Scenario: Release in the CI workflow
- **GIVEN** a step of `ci.yml` that runs `gh release create "$TAG" --verify-tag`, or a job with steps that holds `contents: write`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step or the permission

#### Scenario: Write permission on another job
- **GIVEN** a job of `ci.yml` that holds any write permission and does not call `docs.yml`, or that calls it with a write permission other than `contents`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the job and the permission

#### Scenario: The docs site's deploy
- **GIVEN** the job of `ci.yml` that calls `docs.yml` with `contents: write`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check passes

#### Scenario: CI workflow missing
- **GIVEN** the root workflows have no `ci.yml`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and says `ci.yml` is missing

### Requirement: Container engine in CI
CI SHALL run every container step with `ENGINE=docker`, while local runs default to `ENGINE=podman`.

#### Scenario: Local default
- **GIVEN** `ENGINE` is not set
- **WHEN** a make target starts a container locally
- **THEN** it uses Podman

### Requirement: Only feature and Dependabot branches merge into master
When a pull request targets `master` from a branch whose name starts with neither `feature/` nor `dependabot/` followed by a name, or when a pull request's source branch is `master`, `make branch-check` (`sdktool branch-check`, given the pull request's target and source as `BASE_REF` and `HEAD_REF`) SHALL fail and print the pull request's source branch with the rule it breaks (ADR-0023). In the monorepo the root `ci.yml`'s `repo` job judges every pull request with the repository's rule (`scripts/branch-check.sh`), and `ci-ok` is the required check; `make branch-check` is not part of `make check`.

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
