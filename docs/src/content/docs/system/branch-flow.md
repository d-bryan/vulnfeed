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

Until 2026-12-10 the repos had a third step: a feature branch merged into an integration branch, and that branch was promoted to `master` by a second pull request. The idea was a checkpoint, so that `master` only received work already integrated and checked together. With one owner and one release line it never caught anything the feature pull request had not already shown. It ran CI twice per change, and it needed a manual fast-forward of the integration branch after every promotion, which was missed once and left that branch a merge commit behind `master`. So I dropped it in all five repos at once ([ADR-0023](https://github.com/d-bryan/vulnfeed/blob/master/sdk/docs/adr/0023-feature-branches-merge-into-master.md), which supersedes the SDK's ADR-0019 that introduced it).

I kept the branch naming rule rather than going back to any branch name. A check that a pull request comes from `feature/<name>` costs one small CI job and catches a pull request opened from `master` or from a branch outside the convention. The cost of the change is that changes no longer wait together before a release: the checkpoint is now the approval of each feature branch, and a release is a tag I cut on `master` when I choose.

## How the repository holds it

One check holds the flow for the whole repository: the first step of the root `ci.yml`'s `repo-checks` job, which runs on every pull request and push, runs `scripts/branch-check.sh` ([ci.yml](https://github.com/d-bryan/vulnfeed/blob/master/.github/workflows/ci.yml), [branch-check.sh](https://github.com/d-bryan/vulnfeed/blob/master/scripts/branch-check.sh)). It fails a pull request into `master` from anything but `feature/<name>`, `dependabot/...` or release-please's release branch, and any pull request from `master`. Each component's own workflow then checks what a pull request changed in it, so a pull request that touches only `docs/` runs only the docs component's workflow, beside the shared `changes`, `repo-checks` and `ci-ok` jobs. A push to `master` runs every component's checks but the docs site's once more, and the releases wait for that run; the docs site is built from `master` daily instead.

Sources: [the root CONTRIBUTING, Branches](https://github.com/d-bryan/vulnfeed/blob/master/CONTRIBUTING.md#branches), [vulnfeed CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/master/server/CONTRIBUTING.md), [ADR-0023](https://github.com/d-bryan/vulnfeed/blob/master/sdk/docs/adr/0023-feature-branches-merge-into-master.md), [client CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/master/web/CONTRIBUTING.md), [charts CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/master/deploy/CONTRIBUTING.md).

The charts also test the refusal itself: `make ci-pr-master-bad` runs the root `ci.yml` under act with the retired integration branch as the head of a pull request into `master`, and passes only when `repo-checks` fails with the branch check's own message ([README](https://github.com/d-bryan/vulnfeed/blob/master/deploy/README.md#ci)).

On GitHub, the repository has two rulesets. `master` cannot be deleted or force-pushed, and only I can create, move or delete a release tag (`server/v*`, `sdk/v*`, `sdk/go/v*`, `web/v*`, `charts/v*`, and the older `v*`). The `master` ruleset also requires the `ci-ok` check, which covers the branch check, but no pull request, so the rest of the flow lives in CONTRIBUTING.

## The rules that hold for every component

- Start every branch from `master` as `feature/<name>`.
- Merge it into `master` with a merge commit, never a squash or a rebase, so the branch's commits and the checks recorded on them reach `master` unchanged.
- Push nothing to `master` except those merges. Coding agents push nothing at all; I do.
- Cut release tags on `master` only. Every release workflow (server, SDK, client, charts) starts with the same gate, `release-gate.yml`, which refuses a tag whose commit is not on `master` and waits for `ci-ok` on that commit.
- `make check` runs what CI runs, so a branch can be checked before it is pushed. The client and the charts also run their workflows locally under act.

Older history keeps its merges through the integration branch, and the archived plans and design docs still describe it: they record how the repos worked at the time.
