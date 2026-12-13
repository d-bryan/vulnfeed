# Design

## Context

See proposal.md (Why). Today `.github/workflows/ci.yml` triggers on `push` and `pull_request` for `[master]` only, and `tools/sdktool/repocheck/workflow_shape_test.go` (`TestCIRunsOnlyForMaster`) pins exactly that. Every CI job only calls `make` targets, and `make check` runs `CHECK_TARGETS` in the order of the CI jobs; `repocheck/ci_parity_test.go` keeps the two equal (SPEC-005 section 4.5, `add-ci-foundation` design D1). Release tags are cut on `master` by the owner (ADR-0010), and `make bump-check` compares `VERSION` with the highest `v*` tag reachable from `HEAD`.

## Goals / Non-Goals

**Goals:**
- CI runs the same full set of checks for `staging` as for `master`.
- A pull request into `master` from anything but `staging` fails CI with a message naming the branch.
- The working rules (CLAUDE.md, OpenSpec apply guidance) describe the new flow, so agents branch from and target `staging`.

**Non-Goals:**
- Branch protection, required checks and the default branch are GitHub repository settings; the owner applies them (follow-up list below). No rulesets or settings files are added.
- A pull request from a fork whose branch is also named `staging` passes the check; branch protection on `master` (only maintainers merge) covers that case.

## Decisions

### D1: Trigger on both long-lived branches

`on.push.branches` and `on.pull_request.branches` both become `[staging, master]`. No other events and no path filters, so "a branch with no pull request runs no CI" still holds. `TestCIRunsOnlyForMaster` becomes `TestCIRunsForStagingAndMaster` and expects exactly that list. The concurrency group (`ci-${{ github.ref }}`, cancel only for pull requests) needs no change: a push to `staging` and one to `master` have different refs.

### D2: The branch flow check is an sdktool subcommand behind a make target

`sdktool branch-check --base <ref> --head <ref>`:

- `--base master` and `--head` other than `staging`: fails with exit 1 and the line `sdktool branch-check: <head> -> master: only staging merges into master (ADR-0019)`.
- Anything else, including empty `--base` (a push, or a local run): prints nothing and exits 0.

The logic is one function in `tools/sdktool/internal/branchflow` with a table test, and `main.go` registers the subcommand like the others (capability `repo-tooling` conventions: one stderr line, exit 1 on failure, 2 on usage error).

`make branch-check` runs `$(SDKTOOL) branch-check --base "$$BASE_REF" --head "$$HEAD_REF"`, reading both from the environment through the shell, so a branch name is never expanded by make or pasted into a command line. It is the first entry of `CHECK_TARGETS`; locally both variables are unset and the check passes.

The CI job `branch-flow` is the first job: checkout, load `tools/versions.env`, set up Go, then `make branch-check` with step `env` `BASE_REF: ${{ github.base_ref }}` and `HEAD_REF: ${{ github.head_ref }}`. Branch names are chosen by whoever opens the pull request, so they reach the shell only as environment variables, never inside `run:` (GitHub's guidance on script injection). On a push both are empty.

Alternatives:
- An `if: github.base_ref == 'master' && github.head_ref != 'staging'` step that runs `exit 1`: breaks the rule that jobs only call make targets, and `make check` could not run it.
- A shell one-liner in the Makefile: works, but cannot be unit tested and its message would not follow the sdktool conventions.
- Branch protection alone: GitHub can require a pull request but cannot restrict which branch a pull request comes from, so the rule needs a check.

### D3: ADR-0019 records the flow

`docs/adr/0019-staging-branch-before-master.md`, status Proposed, like ADR-0014 to ADR-0018. It does not supersede ADR-0010: tags stay on `master`. It states the flow, the check, and the sync after a promotion (risk below).

### D4: Documents follow the flow

- `CLAUDE.md`: hard rule "Default branch is `master`" gains the branch flow; milestones read "branching from `staging`"; owner approval happens before a change merges into `staging`, and promoting `staging` to `master` is the owner's checkpoint.
- `openspec/config.yaml`: the context line on the default branch, and the apply guidance "Branch from `staging`".
- SPEC-005 section 1 (CI on `staging` and `master`) and section 4.5 (triggers sentence and a `branch-flow` row in the jobs table).
- `docs/adr/README.md`: ADR-0019 row.

Archived changes keep their wording; they record what was true then.

## Risks / Trade-offs

- [A promotion merge commit on `master` is not on `staging`, so a tag cut on it is not reachable from `staging` and `make bump-check` there compares against an older tag] → After each promotion the owner fast-forwards `staging` to `master` (`git push origin master:staging`), stated in ADR-0019 and CLAUDE.md. `staging` then never holds commits that `master` lacks except new work.
- [Agents forget to target `staging`] → The `branch-flow` job fails the pull request with a message naming the rule.
- [CI minutes double for each change: once on the feature pull request, again on the promotion] → Accepted; the promotion run is the checkpoint the owner asked for.

## Migration Plan

1. Merge this change; create `staging` from `master` (locally now, on GitHub when the branches are pushed).
2. Owner settings (follow-up, not automated): keep `master` as the default branch; protect `staging` and `master` with required pull requests and the CI jobs as required checks; allow only maintainers to merge into `master`.

Rollback: revert the change's commits; `staging` can stay or be deleted, nothing depends on it outside CI.
