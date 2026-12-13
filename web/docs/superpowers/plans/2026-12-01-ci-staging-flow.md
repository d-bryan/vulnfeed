# CI on the staging branch flow Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A GitHub Actions `check` job that runs the existing checks on the feature → `staging` → `master` flow, driven by a Makefile and runnable locally under `act` on Podman.

**Architecture:** The Makefile is the single source of the checks (`make check`). `.github/workflows/ci.yml` has one job that installs once and calls each `make` target as its own step. `make ci` / `make ci-pr` run that workflow under `act` against Podman's API socket.

**Tech Stack:** GNU Make 3.81, GitHub Actions, act 0.2.99, Podman 6 (machine `default-machine`), pnpm 12.11.2, Node 24.

**Spec:** `docs/superpowers/specs/2026-12-01-ci-staging-flow-design.md`

## Global Constraints

- pnpm only (`pnpm`, `pnpm exec`); never npm/npx, never `package-lock.json`.
- No CD: no image builds, registries, Pages or tag jobs.
- Checks are exactly: `tsc -b`, `oxlint`, `vitest run`, `prettier --check .`, `tsc -b && vite build` (the existing `package.json` scripts).
- Actions pinned by SHA with the release in a comment: `actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1 # v7.0.1`, `actions/setup-node@949feb2413d6458794dcd2491c4babbbce0c15c1 # v7.1.0` (the versions vulnfeed and its SDK use).
- Node 24 (the Dockerfile's `node:24-alpine`); pnpm through corepack with `COREPACK_ENABLE_DOWNLOAD_PROMPT=0`, as the Dockerfile does.
- New YAML, JSON and Markdown must pass `prettier --check .`.
- Conventional commits with a body explaining why, ending `Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>`.
- Make 3.81 (macOS): no `.ONESHELL`, no `$(file ...)`, no grouped targets.

## Review Focus

1. **A failing check fails the run** — under `act` and on GitHub, a Prettier, lint or type error must turn the job red, not just print. Pinned in Task 2, Step 6.
2. **Lockfile drift** — a `package.json` change without the matching `pnpm-lock.yaml` must fail `make install` in CI (`--frozen-lockfile`). Pinned in Task 1, Step 5.
3. **`DOCKER_HOST` already set** (Docker Desktop, another Podman setup) — `make ci` must use it untouched. Pinned in Task 2, Step 5.
4. **No running Podman machine** — `make ci` must stop with a one-line message naming the fix (`podman machine start`), not an `act` stack trace. Pinned in Task 2, Step 5.
5. **PR event shape** — `make ci-pr` must run the job as a `pull_request` with base `staging`, so the trigger filter is exercised, not bypassed. Pinned in Task 2, Step 4.

---

### Task 1: Makefile check targets

**Files:**

- Create: `Makefile`

**Interfaces:**

- Produces (used by Task 2's workflow and Task 3's docs): phony targets `help`, `install`, `typecheck`, `lint`, `test`, `format-check`, `build`, `check`. `install` = `pnpm install --frozen-lockfile`; `typecheck` = `pnpm typecheck`; `lint` = `pnpm lint`; `test` = `pnpm test`; `format-check` = `pnpm exec prettier --check .`; `build` = `pnpm build`; `check` = `typecheck lint test format-check build` in that order. `help` is the default goal and prints `## `-commented targets alphabetically, like `../vulnfeed/Makefile`'s `help`.

- [ ] **Step 1: Show the target is missing** — Run: `make check`. Expected: `make: *** No rule to make target 'check'` (or no Makefile).
- [ ] **Step 2: Write `Makefile`** with the targets above, each with a `## target: description` comment; `.DEFAULT_GOAL := help`; `PNPM ?= pnpm`.
- [ ] **Step 3: Run it** — `make help` lists all eight; `make check` exits 0 and runs the five checks in order.
- [ ] **Step 4: A failing check stops `make check`** — temporarily add `export const broken: number = 'a';` to `src/main.tsx`, run `make check`, expect exit ≠ 0 at `typecheck`; revert with `git checkout src/main.tsx`.
- [ ] **Step 5: Lockfile drift fails `install`** — in a throwaway clone (`git clone -q . "$CLAUDE_JOB_DIR/tmp/drift" && cd` there), add `"left-pad": "1.3.0"` to `dependencies`, run `make install`; expect exit ≠ 0 with `ERR_PNPM_OUTDATED_LOCKFILE`. Delete the clone.
- [ ] **Step 6: Commit** — `git add Makefile`; `chore: add Makefile targets for the CI checks` (body: one source for the checks CI and `make check` run).

### Task 2: Workflow and `act`

**Files:**

- Create: `.github/workflows/ci.yml`, `.actrc`, `.github/act/pull_request.json`
- Modify: `Makefile` (add `ci`, `ci-pr`)

**Interfaces:**

- Consumes: Task 1's targets.
- Produces: workflow `ci`, job id `check` (job `name: check` — the status name the rulesets require; Task 3 documents it). Make targets `ci` (= `act push`) and `ci-pr` (= `act pull_request -e .github/act/pull_request.json`).

- [ ] **Step 1: Write `ci.yml`** —
  - Header comment in vulnfeed's style (what runs, when, that the browser check stays manual).
  - `on`: `push` branches `[staging, master]`; `pull_request` branches `[staging]`; `workflow_dispatch`.
  - `concurrency`: group `ci-${{ github.event.pull_request.number || github.ref }}`, `cancel-in-progress: true`.
  - `permissions: contents: read`.
  - Job `check`: `runs-on: ubuntu-latest`, `timeout-minutes: 15`, `env: COREPACK_ENABLE_DOWNLOAD_PROMPT: 0`.
  - Steps:
    1. checkout with `persist-credentials: false`;
    2. setup-node `node-version: 24`;
    3. `corepack enable pnpm`;
    4. `make install`, then one step per target: `make typecheck`, `make lint`, `make test`, `make format-check`, `make build`, each `name:`d after the check.
- [ ] **Step 2: Lint it** — Run: `actionlint .github/workflows/ci.yml`. Expected: no output, exit 0.
- [ ] **Step 3: `act` config and targets** —
  - `.actrc` lines:
    - `-P ubuntu-latest=catthehacker/ubuntu:act-24.04-20261115` (already pulled here);
    - `--container-daemon-socket -` (don't bind-mount the host socket path into the job: on macOS it doesn't exist inside the Podman VM).
  - `.github/act/pull_request.json`: `{"pull_request": {"number": 1, "base": {"ref": "staging"}, "head": {"ref": "feature"}}}`.
  - Makefile:
    - `ACT ?= act`.
    - When `DOCKER_HOST` is unset, set it to `unix://` + `podman machine inspect <m> --format '{{.ConnectionInfo.PodmanSocket.Path}}'`, where `<m>` is the first machine with `Running` true from `podman machine list --format '{{.Name}} {{.Running}}'`. Don't use bare `podman machine inspect`: it assumes `podman-machine-default`, and the machine here is `default-machine`.
    - With no machine (Linux), fall back to `podman info --format '{{.Host.RemoteSocket.Path}}'`.
    - `export DOCKER_HOST` only for `ci`/`ci-pr`.
    - If neither yields a socket, `ci` fails with `no container socket: start Podman (podman machine start) or set DOCKER_HOST`.
- [ ] **Step 4: Run both events** — `make ci` then `make ci-pr`. Expected for each: `act` runs job `check`, every step `✅`, final `Job succeeded`. If Node/pnpm fail on Apple silicon, add `--container-architecture linux/amd64` to `.actrc` and record why in a comment there.
- [ ] **Step 5: Socket edge cases** — `DOCKER_HOST=unix:///nonexistent make -n ci` shows that value passed through unchanged. Simulate no machine with `make ci PODMAN=false` (make the `podman` binary a variable, `PODMAN ?= podman`). Expected: the one-line message above, exit ≠ 0.
- [ ] **Step 6: A failing check fails under `act`** — temporarily add a mis-formatted line (`const  y = 1`) to `src/paths.ts`, run `make ci`. Expected: the `make format-check` step fails, `Job failed`, exit ≠ 0. Revert with `git checkout src/paths.ts`.
- [ ] **Step 7: Full gate** — `make check` passes (Prettier now also covers the new YAML/JSON).
- [ ] **Step 8: Commit** — `git add .github .actrc Makefile`; `ci: run the checks on the staging branch flow, locally with act` (body: triggers, one job, Podman socket lookup).

### Task 3: Docs and the `staging` branch

**Files:**

- Create: `CONTRIBUTING.md`
- Modify: `CLAUDE.md` (Commands, Done gate, Git), `README.md` (one pointer)

**Interfaces:**

- Consumes: target names from Tasks 1–2; status check name `check`.

- [ ] **Step 1: `CONTRIBUTING.md`** — sections:
  - **Branch flow:**
    - branch from `staging`, PR into `staging`;
    - `staging` → `master` by PR with a merge commit;
    - `master` is the source of truth.
  - **Checks:** `make check`, `make ci`, `make ci-pr`; the browser check stays manual (`/verify-change`).
  - **GitHub setup after the first push:**
    - push `master` and `staging`;
    - make `staging` the default branch;
    - rulesets for `master` and `staging`: require a PR, require status check `check`, block force pushes and deletion;
    - for `master`: merge commits only, "require branches to be up to date" off, since each promotion adds a merge commit `staging` lacks.
    - Model the wording on `../vulnfeed/CONTRIBUTING.md` lines 50–65, minus tag and release items.
- [ ] **Step 2: `CLAUDE.md`** —
  - Commands: add `make check` (the static half of the done gate) and `make ci` / `make ci-pr` (the workflow under `act`; needs a running Podman machine).
  - Git: "Work on a feature branch from `staging`; PRs go into `staging`; `master` only takes `staging`. The user reviews and merges."
  - Keep every other line.
- [ ] **Step 3: `README.md`** — one sentence and link to `CONTRIBUTING.md` in the section that covers development; no other changes.
- [ ] **Step 4: Verify** — `make check` passes; read the three files once for accuracy against the Makefile and workflow.
- [ ] **Step 5: Commit** — `docs: document the staging branch flow and the GitHub settings`.
- [ ] **Step 6: Create `staging`** — `git branch staging master` (branches are shared with the main checkout; do not switch it). Verify with `git branch --list staging`. Nothing is pushed and no remote is added.
