---
title: Every change reaches master from a feature branch
description: The feature/<name> to master branch flow the whole repository uses, why it replaced an integration branch, and how CI and the GitHub settings hold it.
sidebar:
  order: 3
  label: Branch flow
---

The whole repository, this site included, uses one flow: work happens on a `feature/<name>` branch cut from `master`, and it merges back into `master` with a merge commit. `master` is the source of truth, and release tags are cut there and nowhere else.

```mermaid
flowchart TB
  feat["feature branch"] -->|"every check, merge commit"| master["master"]
  master -->|"tag vX.Y.Z"| release["release"]
```

## Why there is no integration branch

Until 2026-12-10 the repos had a third step: a feature branch merged into an integration branch, and that branch was promoted to `master` by a second pull request. The idea was a checkpoint, so that `master` only received work already integrated and checked together. With one owner and one release line it never caught anything the feature pull request had not already shown. It ran CI twice per change, and it needed a manual fast-forward of the integration branch after every promotion, which was missed once and left that branch a merge commit behind `master`. So I dropped it in all five repos at once ([ADR-0023](https://github.com/d-bryan/vulnfeed/blob/1980e92109b5a13c879b61a0b2f5c8a305437bbf/sdk/docs/adr/0023-feature-branches-merge-into-master.md), which supersedes the SDK's ADR-0019 that introduced it).

I kept the branch naming rule rather than going back to any branch name. A check that a pull request comes from `feature/<name>` costs one small CI job and catches a pull request opened from `master` or from a branch outside the convention. The cost of the change is that changes no longer wait together before a release: the checkpoint is now the approval of each feature branch, and a release is a tag I cut on `master` when I choose.

## How the repository holds it

One check holds the flow for the whole repository: the `branch-flow` job, which the root `ci.yml` calls on every run, runs `scripts/branch-check.sh` ([branch-flow.yml](https://github.com/d-bryan/vulnfeed/blob/1980e92109b5a13c879b61a0b2f5c8a305437bbf/.github/workflows/branch-flow.yml), [branch-check.sh](https://github.com/d-bryan/vulnfeed/blob/1980e92109b5a13c879b61a0b2f5c8a305437bbf/scripts/branch-check.sh)). It fails a pull request into `master` from anything but `feature/<name>`, `dependabot/...` or release-please's release branch, and any pull request from `master`. Each component's own workflow then checks what a pull request changed in it, so a pull request that touches only `docs/` runs only the docs component's workflow, beside the shared `changes`, `repo-checks`, `branch-flow` and `ci-ok` jobs.

Sources: [the root CONTRIBUTING, Branches](https://github.com/d-bryan/vulnfeed/blob/1980e92109b5a13c879b61a0b2f5c8a305437bbf/CONTRIBUTING.md#branches), [vulnfeed CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/1980e92109b5a13c879b61a0b2f5c8a305437bbf/server/CONTRIBUTING.md), [ADR-0023](https://github.com/d-bryan/vulnfeed/blob/1980e92109b5a13c879b61a0b2f5c8a305437bbf/sdk/docs/adr/0023-feature-branches-merge-into-master.md), [client CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/1980e92109b5a13c879b61a0b2f5c8a305437bbf/web/CONTRIBUTING.md), [charts CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/1980e92109b5a13c879b61a0b2f5c8a305437bbf/deploy/CONTRIBUTING.md).

The charts also test the refusal itself: `make ci-pr-master-bad` runs the root `ci.yml` under act with the retired integration branch as the head of a pull request into `master`, and passes only when `branch-flow` fails with its own message ([README](https://github.com/d-bryan/vulnfeed/blob/1980e92109b5a13c879b61a0b2f5c8a305437bbf/deploy/README.md#ci)).

On GitHub, the repository has two rulesets. `master` cannot be deleted or force-pushed, and only I can create, move or delete a release tag (`server/v*`, `sdk/v*`, `sdk/go/v*`, `web/v*`, `charts/v*`, and the older `v*`). Neither ruleset requires a pull request or a passing check, so those rules live in CONTRIBUTING and in the `branch-flow` job.

## The rules that hold for every component

- Start every branch from `master` as `feature/<name>`.
- Merge it into `master` with a merge commit, never a squash or a rebase, so the branch's commits and the checks recorded on them reach `master` unchanged.
- Push nothing to `master` except those merges. Coding agents push nothing at all; I do.
- Cut release tags on `master` only. The server's, the client's and the charts' release workflows each refuse a tag whose commit is not on `master`, and the server's job for it is `tag-on-master`.
- `make check` runs what CI runs, so a branch can be checked before it is pushed. The client and the charts also run their workflows locally under act.

Older history keeps its merges through the integration branch, and the archived plans and design docs still describe it: they record how the repos worked at the time.
