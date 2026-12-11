# ci-pipeline

## Purpose

Defines when continuous integration runs on this repository, which checks it always applies, and which actions it must never take.

## Requirements

### Requirement: CI triggers on master
The CI workflow SHALL run on every push to `master` and on every pull request that targets `master` (ADR-0023).

#### Scenario: Pull request to master
- **GIVEN** a `feature/<name>` branch with new commits
- **WHEN** a pull request targeting `master` is opened or updated
- **THEN** the CI workflow runs

#### Scenario: Push to master
- **GIVEN** a pull request into `master` was merged
- **WHEN** the merge commit lands on `master`
- **THEN** the CI workflow runs

#### Scenario: Push to another branch without a pull request
- **GIVEN** a branch other than `master` with no open pull request
- **WHEN** commits are pushed to it
- **THEN** the CI workflow does not run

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
The CI workflow SHALL reference every third party GitHub Action by a full commit SHA, never by a tag or branch.

#### Scenario: Action referenced by tag
- **GIVEN** a workflow step uses `actions/checkout@v4`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step

### Requirement: No publishing or tagging
No workflow SHALL contain a job or step that publishes a package, pushes an image, or creates or pushes a git tag. The one exception is the GitHub Release of a tag the owner pushed: a workflow triggered only by pushed tags MAY run `gh release create` with `--verify-tag`, and grant `contents: write` to that job only; every workflow keeps `contents: read` at the top level.

#### Scenario: Publish step added
- **GIVEN** a workflow step that runs `npm publish`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step

#### Scenario: Release of a pushed tag
- **GIVEN** a workflow triggered only by pushed `v*` tags, whose job has `contents: write` and runs `gh release create "$TAG" --verify-tag`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check passes

#### Scenario: Release outside a tag workflow
- **GIVEN** a workflow triggered by pull requests or branch pushes that runs `gh release create`, or a tag workflow that runs it without `--verify-tag` or grants `contents: write` at the top level
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step or the permission

### Requirement: Container engine in CI
CI SHALL run every container step with `ENGINE=docker`, while local runs default to `ENGINE=podman`.

#### Scenario: Local default
- **GIVEN** `ENGINE` is not set
- **WHEN** a make target starts a container locally
- **THEN** it uses Podman

### Requirement: Only feature and Dependabot branches merge into master
When a pull request targets `master` from a branch whose name starts with neither `feature/` nor `dependabot/` followed by a name, or when a pull request's source branch is `master`, the CI job `branch-flow` SHALL fail and print the pull request's source branch with the rule it breaks (ADR-0023).

#### Scenario: Feature branch targets master
- **GIVEN** a pull request from `feature/add-feature` targeting `master`
- **WHEN** CI runs
- **THEN** the job `branch-flow` passes

#### Scenario: Dependabot branch targets master
- **GIVEN** a pull request from `dependabot/github_actions/actions/checkout-7.0.2` targeting `master`
- **WHEN** CI runs
- **THEN** the job `branch-flow` passes

#### Scenario: Branch without the feature prefix targets master
- **GIVEN** a pull request from `add-feature`, `staging`, `feature/` or `dependabot/` targeting `master`
- **WHEN** CI runs
- **THEN** the job `branch-flow` fails and prints the source branch with the rule that only `feature/<name>` and `dependabot/...` branches merge into `master`

#### Scenario: Master as the source of a pull request
- **GIVEN** a pull request from `master`, whatever its target
- **WHEN** the branch flow check runs
- **THEN** it fails and prints `master` with the rule that `master` is never the source of a pull request

#### Scenario: No pull request to judge
- **GIVEN** a push to `master`, or `make check` run locally
- **WHEN** the branch flow check runs without a pull request's target and source branch
- **THEN** it passes
