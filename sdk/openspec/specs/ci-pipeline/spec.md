# ci-pipeline Specification

## Purpose

Defines when continuous integration runs on this repository, which checks it always applies, and which actions it must never take.

## Requirements

### Requirement: CI triggers on master
The CI workflow SHALL run on every push to `master` and on every pull request that targets `master`.

#### Scenario: Pull request to master
- **GIVEN** a branch with new commits
- **WHEN** a pull request targeting `master` is opened or updated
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

### Requirement: OpenSpec structure is validated
CI SHALL fail when `openspec validate --all --strict`, run with the OpenSpec version pinned in `tools/versions.env`, reports any issue.

#### Scenario: Valid specs and changes
- **GIVEN** every spec and active change passes strict validation
- **WHEN** CI runs
- **THEN** the OpenSpec check passes

#### Scenario: Requirement without a scenario
- **GIVEN** an active change contains a requirement with no scenario
- **WHEN** CI runs
- **THEN** the OpenSpec check fails and names the change and requirement

### Requirement: Archived changes are complete
CI SHALL fail when `openspec validate --archived` reports an archived change with unticked tasks.

#### Scenario: Change archived with open tasks
- **GIVEN** a change under `openspec/changes/archive/` whose `tasks.md` has an unticked task
- **WHEN** CI runs
- **THEN** the check fails and names the archived change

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
The CI workflow SHALL NOT contain any job or step that publishes a package or creates or pushes a git tag.

#### Scenario: Publish step added
- **GIVEN** a workflow step that runs `npm publish`
- **WHEN** `make check` runs the workflow lint
- **THEN** the check fails and names the step

### Requirement: Container engine in CI
CI SHALL run every container step with `ENGINE=docker`, while local runs default to `ENGINE=podman`.

#### Scenario: Local default
- **GIVEN** `ENGINE` is not set
- **WHEN** a make target starts a container locally
- **THEN** it uses Podman
