# ADR-0019: A staging branch before master

- Status: Accepted, amended by ADR-0021
- Date: 2026-12-01

## Context

Every change has merged straight into `master`, which is both where work is integrated and the source of truth that release tags are cut from (ADR-0010). The owner wants a checkpoint between the two, so that `master` only receives work that has already been integrated and checked together with the other changes waiting for release.

## Options

1. **Trunk only.** Feature branches merge into `master`, as before. No checkpoint.
2. **A `staging` branch.** Feature branches merge into `staging`; `staging` is promoted to `master` by a pull request.
3. **Release branches.** A branch per release, cut from an integration branch. More branches than a demo project with one release line needs.

## Decision

Option 2 (`add-staging-branch`, 2026-12-01).

- Each OpenSpec change branches from `staging` and opens its pull request against `staging`. The owner approves before it merges.
- `staging` is promoted to `master` by a pull request from `staging`. That promotion is the owner's checkpoint; `master` stays the source of truth and the GitHub default branch.
- CI runs on pushes and pull requests for both branches (capability `ci-pipeline`). Its job `branch-flow` fails any pull request into `master` whose source branch is not `staging`.
- Release tags are still cut on `master` by the owner (ADR-0010).
- After each promotion, `staging` is fast-forwarded to `master` (`git push origin master:staging`), so a promotion merge commit and any tag on it are reachable from `staging`, and `make bump-check` on `staging` compares against the latest release.

## Consequences

- Each change runs CI twice: on its pull request into `staging`, and again within the promotion.
- Branch protection is a repository setting the owner applies: pull requests and required checks on both branches, and only maintainers merge into `master`.
- `CLAUDE.md`, `openspec/config.yaml` and SPEC-005 describe the flow. Archived changes keep their wording, which says `master`.
