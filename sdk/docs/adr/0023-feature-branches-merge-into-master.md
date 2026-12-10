# ADR-0023: `feature/<name>` branches merge straight into `master`

- Status: Accepted
- Date: 2026-12-10
- Supersedes: ADR-0019
- Amends: ADR-0021 (pull requests go against `master`, not `staging`)

## Context

The `staging` branch (ADR-0019) added a second pull request to every change without adding a second reviewer: the owner approves a feature branch into `staging`, then approves the promotion of the same commits into `master`. Two promotions reached `master` that way (pull requests #2 and #6), and CI ran each change twice, once per pull request, as ADR-0019 expected.

The checkpoint also depends on a manual step. After each promotion, `staging` has to be fast-forwarded to `master` (`git push origin master:staging`) so the promotion merge and any tag on it are reachable from `staging`. That step was missed after #6: on 2026-12-10 `origin/staging` is at `05f58c9`, one merge commit behind `origin/master` at `10d962e`. With one owner and one release line, the promotion step costs a pull request, a CI run and a manual push per batch, and catches nothing the feature pull request did not already show.

The other four vulnfeed repositories drop `staging` at the same time, so all five use one flow.

## Options

1. **Keep `staging`** (ADR-0019). Every change runs CI twice and `staging` has to be fast-forwarded by hand after each promotion.
2. **`feature/<name>` into `master`, checked by CI.** Feature branches open pull requests against `master` and merge with a merge commit. The `branch-flow` job keeps a rule: a pull request into `master` comes from a `feature/<name>` branch, and no pull request comes from `master`.
3. **Trunk with any branch name**, as before ADR-0019, with no branch check. One less job, but nothing catches a pull request opened from `master` or from a branch outside the naming convention the five repos share.

## Decision

Option 2, with Dependabot's branches allowed alongside `feature/<name>`.

- Work branches `feature/<name>` from `master`. The owner pushes the branch, opens its pull request against `master`, approves it, and merges it with a merge commit, never a squash or a rebase, so each change keeps its own commits and its merge point in history.
- Nothing is pushed straight to `master`. The `master` branch ruleset (a repository setting the owner applies) requires a pull request.
- CI runs on pushes to `master` and on pull requests that target `master` (capability `ci-pipeline`). Its job `branch-flow` runs `sdktool branch-check`, which fails a pull request into `master` whose source branch is neither `feature/<name>` nor one of Dependabot's `dependabot/...` branches, and any pull request whose source branch is `master`. Without a pull request (a push, or `make check` run locally) it passes.
- Release tags are still cut on `master` by the owner (ADR-0010).
- `staging` is retired. The owner deletes it on GitHub; there is no fast-forward step any more.

## Consequences

- Each change runs CI once on its pull request and once on the merge push to `master`.
- The owner's checkpoint is the approval of each feature pull request. Changes no longer wait together on `staging` before a release; a release is a tag the owner cuts on `master`, judged by `make bump-check` as before.
- A pull request from a branch outside the convention fails `branch-flow`, including `staging`. Dependabot's `dependabot/...` branches pass, as they do in vulnfeed-charts, so its update pull requests need no rename. This repo has no Dependabot configuration today; one can be added without changing the check.
- ADR-0021 said the owner opens pull requests against `staging`. It is amended to say `master`, with a dated note in its header, and its status reads `Accepted, amended by ADR-0023`.
- `CLAUDE.md`, the `ci-pipeline` requirements, SPEC-005 and `.github/workflows/ci.yml` describe the new flow. `docs/history/` and the plans and design docs in `docs/superpowers/` keep their `staging` wording.
