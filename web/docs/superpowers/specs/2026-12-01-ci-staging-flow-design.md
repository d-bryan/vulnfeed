# CI and the staging branch flow — design

Date: 2026-12-01. Size: small change.

## Intent

The repo is about to go to GitHub. Before it does, it needs CI that runs the
existing checks on a feature → `staging` → `master` flow, where `master` is the
source of truth, and the same workflow must run locally with `act`. Deployment
and publishing are out of scope (owner, 2026-12-01).

## Goals

- A GitHub Actions workflow that runs typecheck, oxlint, vitest,
  `prettier --check .` and `pnpm build`.
- Branch flow: feature branches start from `staging` and merge into it by pull
  request; `staging` is promoted to `master` by pull request with a merge
  commit.
- `make` targets that run the checks directly and run the workflow under `act`
  (Podman).
- The repo ready to push: a local `staging` branch and the GitHub settings to
  apply written down.

## Non-goals and anti-goals

- No CD: no images, no GHCR, no GitHub Pages, no tag releases.
- No new checks (no secret scan, no coverage gate): only what the done gate
  already runs.
- The done gate's browser check stays manual; CI cannot run the vulnfeed stack.
- Not a failure mode to accept: a workflow that only works on GitHub, or a
  Makefile and workflow that drift apart.

## Approaches

1. **One `check` job whose steps call `make` targets (chosen).** One container
   and one `pnpm install` under `act`; one required check on GitHub; `make
   check` is exactly what CI runs.
2. One job per check, as vulnfeed does. Named failures and parallel jobs on
   GitHub, but five installs and five containers under `act`, and five
   required checks to keep in step with the rulesets.

The owner picked 1: the checks take seconds once installed, and fast local
`act` runs are half the point.

## Design

**Workflow `.github/workflows/ci.yml`** (modelled on vulnfeed's):

- Triggers: `pull_request` into `staging`; `push` to `staging` and `master`;
  `workflow_dispatch`.
- `concurrency` per PR number or ref, cancelling superseded runs.
- `permissions: contents: read`; checkout with `persist-credentials: false`.
- One job `check` on `ubuntu-latest` with a timeout: checkout, Node 24 (as the
  Dockerfile), pnpm at `packageManager`'s version, `pnpm install
  --frozen-lockfile`, then one step each for `make typecheck`, `make lint`,
  `make test`, `make format-check`, `make build`.
- Actions pinned by commit SHA with the release in a comment.

**Makefile:**

- `install`, `typecheck`, `lint`, `test`, `format-check`, `build`, and
  `check` (all five, in CI's order). Each wraps the existing pnpm script or
  `pnpm exec`.
- `ci`: the workflow under `act` as a push; `ci-pr`: as a pull request into
  `staging` (an event file supplies the base ref).
- `act` uses Podman's socket when `DOCKER_HOST` is unset.
- `help` lists the targets, as vulnfeed's does.

**`act` config:** a committed `.actrc` that maps `ubuntu-latest` to an `act`
runner image that has Node available.

**Docs and repo:**

- `CONTRIBUTING.md`: the branch flow, the checks, `make check` / `make ci`,
  and the settings to apply on GitHub after the first push: `staging` as the
  default branch, rulesets for `master` and `staging` requiring the `check`
  status, `master` allowing merge commits only with "up to date" off.
- `CLAUDE.md`: the Git section says branch from `staging`; Commands lists the
  `make` targets.
- `README.md`: a short pointer to `CONTRIBUTING.md`.
- Create the local `staging` branch from `master`. No remote is added and
  nothing is pushed.

## Left to the builder

- The exact `act` runner image and whether `act` needs
  `--container-architecture` on Apple silicon.
- How to set up pnpm in the workflow (corepack, as the Dockerfile does, or
  `pnpm/action-setup`), as long as it honours `packageManager`.
- Whether `.actrc` or the Makefile carries the Podman socket logic.
