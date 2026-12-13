---
title: Every change reaches master from a feature branch
description: The feature/<name> to master branch flow that all five repos share, why it replaced an integration branch, and how each repo's CI and GitHub settings hold it.
sidebar:
  order: 3
  label: Branch flow
---

All five repos, this site included, use one flow: work happens on a `feature/<name>` branch cut from `master`, and it merges back into `master` with a merge commit. `master` is the source of truth, and release tags are cut there and nowhere else.

```mermaid
flowchart TB
  feat["feature branch"] -->|"every check, merge commit"| master["master"]
  master -->|"tag vX.Y.Z"| release["release"]
```

## Why there is no integration branch

Until 2026-12-10 the repos had a third step: a feature branch merged into an integration branch, and that branch was promoted to `master` by a second pull request. The idea was a checkpoint, so that `master` only received work already integrated and checked together. With one owner and one release line it never caught anything the feature pull request had not already shown. It ran CI twice per change, and it needed a manual fast-forward of the integration branch after every promotion, which was missed once and left that branch a merge commit behind `master`. So I dropped it in all five repos at once ([ADR-0023](https://github.com/d-bryan/vulnfeed/blob/19994ae40273af9fd9548c497d54067c99b2b63a/sdk/docs/adr/0023-feature-branches-merge-into-master.md), which supersedes the SDK's ADR-0019 that introduced it).

I kept the branch naming rule rather than going back to any branch name. A check that a pull request comes from `feature/<name>` costs one small CI job and catches a pull request opened from `master` or from a branch outside the convention. The cost of the change is that changes no longer wait together before a release: the checkpoint is now the approval of each feature branch, and a release is a tag I cut on `master` when I choose.

## How each repo holds it

The flow is the same everywhere. The checks differ: only the SDK and the charts check a pull request's head branch in CI.

| Repo | What refuses the wrong branch | What CI checks |
|---|---|---|
| `vulnfeed` | Convention: CI runs on pull requests into `master` and on pushes to it. | `lint`, `test`, `spec`, `sqlc`, `breaking-change`, `secret-scan` |
| `vulnfeed-sdk` | CI job `branch-flow` fails a pull request into `master` from anything but `feature/<name>` or `dependabot/...`, and any pull request from `master`. | 11 jobs, from `branch-flow` and spec pinning to the release files |
| `vulnfeed-client` | Convention, with the same triggers as the server. | `check` |
| `vulnfeed-charts` | CI job `build / branch-flow` runs `scripts/branch-check.sh`, with the same rule as the SDK. | Seven, from `build / branch-flow` to `package / package` |

Sources: [the root CONTRIBUTING, Branches](https://github.com/d-bryan/vulnfeed/blob/19994ae40273af9fd9548c497d54067c99b2b63a/CONTRIBUTING.md#branches), [vulnfeed CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/19994ae40273af9fd9548c497d54067c99b2b63a/server/CONTRIBUTING.md), [ADR-0023](https://github.com/d-bryan/vulnfeed/blob/19994ae40273af9fd9548c497d54067c99b2b63a/sdk/docs/adr/0023-feature-branches-merge-into-master.md), [vulnfeed-client CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/19994ae40273af9fd9548c497d54067c99b2b63a/web/CONTRIBUTING.md), [vulnfeed-charts CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/19994ae40273af9fd9548c497d54067c99b2b63a/deploy/CONTRIBUTING.md).

The charts also test the refusal itself: `make ci-pr-master-bad` runs the workflow under act with the retired integration branch as the head of a pull request into `master`, and passes only when `build / branch-flow` fails with its own message ([README](https://github.com/d-bryan/vulnfeed/blob/19994ae40273af9fd9548c497d54067c99b2b63a/deploy/README.md#ci)).

On GitHub, every repo has the same two rulesets. `master` cannot be deleted or force-pushed, and only I can create, move or delete a `v*` tag. Neither ruleset requires a pull request or a passing check, so those rules live in each repo's CONTRIBUTING and, for the SDK and the charts, in CI.

## The rules that hold in all five

- Start every branch from `master` as `feature/<name>`.
- Merge it into `master` with a merge commit, never a squash or a rebase, so the branch's commits and the checks recorded on them reach `master` unchanged.
- Push nothing to `master` except those merges. Coding agents push nothing at all; I do.
- Cut release tags on `master` only. Each repo's release workflow refuses a tag whose commit is not on `master`, and the server's job for it is `tag-on-master`.
- `make check` runs what CI runs, so a branch can be checked before it is pushed. The client and the charts also run their workflows locally under act.

Older history keeps its merges through the integration branch, and the archived plans and design docs still describe it: they record how the repos worked at the time.
