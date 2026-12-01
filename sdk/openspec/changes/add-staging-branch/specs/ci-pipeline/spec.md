# Spec Delta

## RENAMED Requirements

- FROM: `### Requirement: CI triggers on master`
- TO: `### Requirement: CI triggers on staging and master`

## MODIFIED Requirements

### Requirement: CI triggers on staging and master
The CI workflow SHALL run on every push to `staging` or `master` and on every pull request that targets `staging` or `master`.

#### Scenario: Pull request to staging
- **GIVEN** a feature branch with new commits
- **WHEN** a pull request targeting `staging` is opened or updated
- **THEN** the CI workflow runs

#### Scenario: Pull request to master
- **GIVEN** `staging` has commits that `master` does not
- **WHEN** a pull request from `staging` targeting `master` is opened or updated
- **THEN** the CI workflow runs

#### Scenario: Push to staging
- **GIVEN** a pull request into `staging` was merged
- **WHEN** the merge commit lands on `staging`
- **THEN** the CI workflow runs

#### Scenario: Push to another branch without a pull request
- **GIVEN** a branch other than `staging` or `master` with no open pull request
- **WHEN** commits are pushed to it
- **THEN** the CI workflow does not run

## ADDED Requirements

### Requirement: Only staging is promoted to master
When a pull request targets `master` from any branch other than `staging`, the CI job `branch-flow` SHALL fail and print the pull request's source branch.

#### Scenario: Feature branch targets master
- **GIVEN** a pull request from `add-feature` targeting `master`
- **WHEN** CI runs
- **THEN** the job `branch-flow` fails and prints `add-feature` with the rule that only `staging` merges into `master`

#### Scenario: Staging promoted to master
- **GIVEN** a pull request from `staging` targeting `master`
- **WHEN** CI runs
- **THEN** the job `branch-flow` passes

#### Scenario: Feature branch targets staging
- **GIVEN** a pull request from `add-feature` targeting `staging`
- **WHEN** CI runs
- **THEN** the job `branch-flow` passes

#### Scenario: No pull request to judge
- **GIVEN** a push to `staging` or `master`, or `make check` run locally
- **WHEN** the branch flow check runs without a pull request's target and source branch
- **THEN** it passes
