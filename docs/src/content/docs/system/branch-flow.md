---
title: Nothing reaches master without passing staging
description: The feature, staging, master branch flow that all four repos share, why it exists, and how each repo's CI enforces it.
sidebar:
  order: 3
  label: Branch flow
---

All four repos use the same three-step flow: a feature branch merges into `staging` by pull request, and `staging` is promoted to `master` by another pull request. `master` is the source of truth, and release tags are cut there and nowhere else.

```mermaid
flowchart TB
  feat["feature branch"] -->|"PR, every check"| staging["staging"]
  staging -->|"PR, merge commit"| master["master"]
  master -->|"tag vX.Y.Z"| release["release"]
```

## Why a staging branch

Before this, every change merged straight into `master`, which was both where work was integrated and where releases were cut from. I wanted a checkpoint between the two, so that `master` only receives work that has already been integrated and checked together with everything else waiting for release ([ADR-0019](https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/docs/adr/0019-staging-branch-before-master.md)).

I looked at two other shapes first. Trunk only, as before, has no checkpoint at all. A branch per release is more branches than a project with one release line needs. A single `staging` branch was the smallest thing that gave me the checkpoint.

The cost is that CI runs more than once per change: on the pull request into `staging`, and again within the promotion ([ADR-0019](https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/docs/adr/0019-staging-branch-before-master.md)).

## How each repo enforces it

The rule is the same everywhere. The mechanism is not, because the repos made different trade-offs on how often CI runs.

| Repo | What stops a feature branch reaching `master` | What CI checks |
|---|---|---|
| `vulnfeed` | Rulesets on GitHub. CI runs on pull requests into `staging` and pushes to `staging` and `master`, so a promotion is judged by the checks `staging`'s push run already reported on the same commit. | `lint`, `test`, `spec`, `breaking-change`, `secret-scan` |
| `vulnfeed-sdk` | CI job `branch-flow` fails any pull request into `master` whose source is not `staging`. | 11 jobs, from `branch-flow` and spec pinning to the release files |
| `vulnfeed-client` | Rulesets, with the same trigger model as the server. | `check` |
| `vulnfeed-charts` | CI job `build / branch-flow` runs `scripts/branch-check.sh`, which fails when the base is `master` and the head is not `staging`. | Seven, from `build / branch-flow` to `package / package` |

Sources: [vulnfeed CONTRIBUTING](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/CONTRIBUTING.md), [vulnfeed-sdk CLAUDE.md](https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/CLAUDE.md), [vulnfeed-client CONTRIBUTING](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/CONTRIBUTING.md), [vulnfeed-charts CONTRIBUTING](https://github.com/d-bryan/vulnfeed-charts/blob/cd14886a51538d5e5ce0b6f299e875c5b80e2af8/CONTRIBUTING.md).

The server and client skip a CI run on the promotion pull request. A `staging` to `master` pull request has `staging`'s tip as its head, and that commit already carries every check from its push run, which GitHub counts for required checks. Triggering on pull requests into `master` as well would mean a second full run of every promotion ([add-staging-branch-flow design](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/docs/archive/openspec/changes/archive/2026-11-27-add-staging-branch-flow/design.md)).

The SDK and the charts run CI on pull requests into `master` as well. That costs the second run, and buys a job that can read the pull request's head branch and refuse it outright. The charts go one step further and test the refusal itself: `make ci-pr-master-bad` runs the workflow under act with a feature branch into `master`, and passes only when `build / branch-flow` fails with its own message ([README](https://github.com/d-bryan/vulnfeed-charts/blob/cd14886a51538d5e5ce0b6f299e875c5b80e2af8/README.md#ci)).

## The rules that hold in all four

- Start every branch from `staging`, and open its pull request into `staging`.
- `master` only receives `staging`, by a pull request merged with a merge commit, so `staging`'s commits and the checks recorded on them reach `master` unchanged.
- Nothing is pushed to `staging` or `master` directly; both branches require a pull request.
- Release tags are cut on `master`. The server's CI also refuses to publish a tag whose commit is not on `master` (job `tag-on-master`), and the charts' release job checks the same ([charts CONTRIBUTING](https://github.com/d-bryan/vulnfeed-charts/blob/cd14886a51538d5e5ce0b6f299e875c5b80e2af8/CONTRIBUTING.md)).
- `make check` runs what CI runs, so a branch can be checked before it is pushed. The client and the charts also run their workflows locally under act.

## A detail worth copying

The SDK fast-forwards `staging` to `master` after each promotion (`git push origin master:staging`). Without it, the promotion's merge commit and any tag on it would not be reachable from `staging`, and `make bump-check` on `staging` would compare against the wrong release ([ADR-0019](https://github.com/d-bryan/vulnfeed-sdk/blob/10d962ec02571b9ec00f17fe3ae18c067e9d1046/docs/adr/0019-staging-branch-before-master.md)). The server, client and charts handle the same merge commit on the GitHub side: their rulesets leave "require branches to be up to date" off on `master`, since each promotion adds a merge commit that `staging` does not have.
