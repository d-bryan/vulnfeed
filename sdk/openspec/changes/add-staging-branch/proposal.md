# Proposal

## Why

Every change today merges straight into `master`, which is both the integration branch and the source of truth that release tags are cut from (ADR-0010). The owner wants a checkpoint between the two: feature branches merge into a `staging` branch, and only `staging` is promoted to `master`, so `master` only ever receives work that has already been integrated and checked together. Follow-up to milestone M1 (`add-ci-foundation`, which created capability `ci-pipeline`).

## What Changes

- CI runs on pushes to `staging` and `master` and on pull requests that target either branch. A branch with no pull request still runs no CI.
- A new CI job `branch-flow` fails a pull request that targets `master` from any branch other than `staging`, and names the branch. Pull requests into `staging` may come from any branch. `make check` runs the same check, which passes when there is no pull request to judge.
- ADR-0019 (Proposed) records the branch flow: feature branch, then `staging`, then `master`.
- The working rules move to the new flow: changes branch from and merge into `staging` (`CLAUDE.md`, `openspec/config.yaml`), and SPEC-005 section 4.5 describes the triggers and the new job.

Assumptions recorded here rather than asked: `master` stays the GitHub default branch and the only branch release tags are cut from (ADR-0010 unchanged); branch protection rules are GitHub settings the owner applies, listed as follow-up, not automated.

Out of scope: GitHub branch protection or rulesets as code, deploy or publish steps for `staging` (nothing is published, ADR-0010), release tagging, and any change to which checks CI runs.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ci-pipeline`: the requirement "CI triggers on master" is renamed "CI triggers on staging and master" and covers `staging`; a new requirement "Only staging is promoted to master" adds the branch flow check.

## Impact

Changed: `.github/workflows/ci.yml` (triggers, job `branch-flow`), `Makefile` (`branch-check` in `CHECK_TARGETS`), `tools/sdktool` (subcommand `branch-check`), `tools/sdktool/repocheck/workflow_shape_test.go`, `CLAUDE.md`, `openspec/config.yaml`, `docs/specs/SPEC-005` sections 1 and 4.5, `docs/adr/README.md`. New: `docs/adr/0019-staging-branch-before-master.md`. Design references: SPEC-005 section 4.5, ADR-0010.
