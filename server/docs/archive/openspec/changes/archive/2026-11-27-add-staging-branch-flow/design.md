# Design

## Context

- `.github/workflows/ci.yml` (checked 2026-11-27): jobs `lint` (golangci-lint, `go mod tidy -diff`, `go mod verify`, hook tests), `test`, `integration`, `e2e`, `spec` (TEST-005), `openspec`; triggers `push` and `pull_request` on `master`; `permissions: contents: read`; checkout with `persist-credentials: false`.
- Action pins are current: `actions/checkout` v7.0.1 = `3d3c42e5…`, `actions/setup-go` v7.1.0 = `d8cbb804…`, `actions/setup-node` v7.1.0 = `949feb24…` (`gh api repos/<repo>/releases/latest` and `commits/<tag>`, 2026-11-27).
- `@fission-ai/openspec`: CI pins 2.1.1 (2026-11-19); 2.2.0 (2026-11-24, `engines.node >=22.20.0`) is the version in local use (`openspec --version`; `npm view`).
- GitHub required checks (docs.github.com, "Troubleshooting required status checks", read 2026-11-27): required checks must pass on the pull request's latest head commit; check runs of workflows triggered by `push` or `pull_request` count; a required check that no workflow reports leaves the pull request "Waiting for status to be reported"; a skipped job counts as success; `workflow_dispatch` runs do not satisfy a ruleset's required check. That a `push` run on the head commit satisfies a pull request's required check follows from those rules; the page does not say it in one sentence.
- No CI job runs `make secret-scan`; no job implements TEST-006.

## Goals / Non-Goals

**Goals:** every check runs on `staging` before anything reaches `master`; `master`'s required checks are satisfiable without a second full run; the repository's own contract and secrets are checked in CI; cheap mistakes are stopped at commit time.

**Non-Goals:** GitHub settings (owner); SDK checks (TEST-007, TEST-020, SDK repository).

## Decisions

### D1. Triggers (owner decision O4)

```yaml
on:
  push:
    branches: [staging, master]
  pull_request:
    branches: [staging]
  workflow_dispatch:
```

- A pull request into `staging` runs every job. Its merge pushes `staging`, which runs every job again on the new tip.
- A `staging` to `master` pull request has `staging`'s tip as head, which already carries every check from that push run, so it can merge without a second run.
- The push to `master` after the merge runs every job on the merge commit, as a record.
- `workflow_dispatch` lets the owner re-run by hand; such runs do not satisfy rulesets, which is fine because they are not the gate.
- A `concurrency` group per ref cancels a superseded run on the same branch or pull request.

Alternative (not chosen): also trigger on pull requests into `master`, a second full run of every promotion.

### D2. `secret-scan` job

Checkout with `fetch-depth: 0` (every branch and tag; without it the scan sees one commit), setup-go, `make secret-scan`. Same pins as the other jobs.

### D3. `breaking-change` job and `make api-breaking` (TEST-006; owner decision O3)

- Tool: oasdiff v1.41.0 (`go list -m … @latest`, 2026-11-25; Apache-2.0; `main.go` is `package main` at the module root), pinned in its own `tools/oasdiff/go.mod` like gitleaks and gopls, run as `go tool -modfile=tools/oasdiff/go.mod oasdiff`.
- Command: `oasdiff breaking <base> <revision> --fail-on MISSING-VERSION-BUMP` (`docs/VERSIONING.md` at v1.41.0): exit 1 when a change at `WARN` or `ERR` comes without a major increase of `info.version`; exit 0 when there is no breaking change or the major increased.
- Below 1.0.0 oasdiff treats the minor as the major (same page), so `0.1.0` to `0.2.0` satisfies it. The project's own rule (CLAUDE.md: a breaking change is an `info.version` major bump) is stricter; the check enforces semver's reading and the owner's rule stays a review matter until 1.0.0. Recorded, not a decision: no tool option enforces the stricter rule.
- Why the version and not a pull-request label: `master`'s required checks come from `staging`'s push runs (D1), which have no labels. The version bump is in the repository, so the same rule holds on every event.
- `make api-breaking BASE=<ref>`: writes `git show <ref>:api/openapi-3.0.yaml` to a temporary file and runs the command against the working tree's `api/openapi-3.0.yaml`. A base without the file (none yet) passes.
- Base per event: a pull request's `origin/<base_ref>`; a push to `staging`, `origin/master` (what a promotion would change); a push to `master`, the job is skipped (`if:`), which counts as success. Checkout with `fetch-depth: 0` so the base ref exists.

### D4. OpenSpec CLI 2.2.0

The `openspec` job pins `@fission-ai/openspec@2.2.0`, the version planning and `make check` use. `node-version: 24` stays (meets `>=22.20.0`).

### D5. Pre-commit rules (owner decisions O1, O2)

- `.githooks/pre-commit` (bash), versioned; `make git-hooks` runs `git config core.hooksPath .githooks` once per clone. A relative `core.hooksPath` resolves in each worktree's root (git-config(1), `core.hooksPath`: "relative to the directory where the hooks are run"), so worktrees use it too. UNVERIFIED wording quoted from memory; task 3.2 checks the behaviour in a worktree.
- Checks, in order, each skipped when nothing staged concerns it:
  1. `gitleaks git --pre-commit --staged --redact --no-banner` (flags in `cmd/git.go` at v8.30.1; `.gitleaksignore` applies);
  2. staged `*.go` files: `go tool -modfile=tools/go.mod golangci-lint fmt --diff <files>` (the `--diff` flag: `golangci-lint fmt --help`); any diff fails, and the message names `golangci-lint fmt` to fix it. It reads the working-tree copy of each staged file, so a file staged and then edited is checked as edited; documented, accepted for speed;
  3. `go mod tidy -diff` when `go.mod` or `go.sum` is staged.
- `git commit --no-verify` skips it; CI runs everything anyway.
- Not a Claude Code hook: it guards every committer, and Claude Code's own `go-fmt.sh` stays.

### D6. Where the GitHub settings are written

`CONTRIBUTING.md` at the root: the flow, `make git-hooks`, and the settings the owner applies: `staging` created from `master`; default branch `staging`, so new pull requests and bump pull requests target it; for `master` and `staging`, pull requests required, no force-push, no deletion, required checks `lint`, `test`, `integration`, `e2e`, `spec`, `openspec`, `secret-scan`, `breaking-change`; "require branches to be up to date" off for `master`, because a merge commit on `master` leaves `staging` behind after each promotion; `staging` merged into `master` with a merge commit, never squash or rebase, so `staging`'s commits and their checks reach `master` unchanged. Recommended defaults, all the owner's to change; no ruleset JSON is committed, because the owner configures GitHub by hand.

### D7. Branch convention in CLAUDE.md and config.yaml

Feature and change branches start from `staging`; nothing merges into `master` except `staging`. Until `staging` exists on GitHub, local branches start from `master`, which `staging` starts equal to.

## Risks / Trade-offs

- [The `e2e` job has never run on Docker; the licence check's `docker cp` is UNVERIFIED] → It runs on the first push to `staging`; a failure there blocks only `staging`'s promotion.
- [`staging`'s tip was pushed but its run was cancelled by a newer push] → The newer tip has its own run; a promotion uses the latest tip.
- [Hook speed grows with the history] → Only the staged diff is scanned; the full history scan is CI's and `make check`'s.

## Migration Plan

The owner, after the merge: push `master`, create `staging` from it, set the default branch and rulesets per `CONTRIBUTING.md`; each clone runs `make git-hooks`. Rollback: revert the commits; `git config --unset core.hooksPath`.

## Owner decisions

Taken 2026-11-27:
- O1: pre-commit as a plain, versioned git hook enabled by a make target.
- O2: the hook runs fast checks only (staged secret scan, Go format, tidy).
- O3: TEST-006 in this change, with oasdiff.
- O4: `staging` to `master` pull requests reuse `staging`'s push-run checks.

CON-006 changes in substance (D1, D7): recorded for the doc follow-up. Checked against every accepted ADR: none covers branches or CI triggers.

## Open Questions

- No Q- ID is touched.
- None new.
