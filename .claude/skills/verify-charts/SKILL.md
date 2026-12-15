---
name: verify-charts
description: The done gate for the charts in deploy/ (formerly vulnfeed-charts). Run it before calling any change finished, before merging a feature branch into master, or when asked to verify. It runs make check, the CI workflow under act and, when runtime behaviour changed, the full kind + Tilt end-to-end run, and stops at the first failure.
---

# verify-charts

Monorepo: this skill came from the charts repository (MR-ROOT-050). Its paths are relative to `deploy/`, and its `make` targets run there (`make -C deploy <target>`).

Prove the change works and report the evidence. Never say a step passed without its command output in front of you.

## 1. What changed

Run `git status --short` and `git diff --name-only master...HEAD`. Sort the changed paths:

- **runtime:** `charts/*/templates/**`, `charts/*/values.yaml`, `charts/*/files/**`, `values/dev/**`, `kind/**`, `scripts/smoke.sh`, `compose/**`, and the root `Tiltfile` (`../Tiltfile` from `deploy/`; it moved to the repository root in MR-DEP-020)
- **ci:** the root workflows `../.github/workflows/{ci,deploy,release-gate,release-charts}.yml`, `../.github/act/**`, `../.actrc`, `Makefile`, `scripts/*-check.sh`, `mise.toml` (the workflows and act files moved to the repository root in Phase 4)
- **docs only:** `*.md`, `docs/**`

If a `make` target named below doesn't exist yet (the plan builds them task by task), say so in the report. Don't skip it silently.

## 2. Static checks: always

`make check`

This covers version-check, lint, render-check (kubeconform + digest + no NodePort/LoadBalancer), unit, package, and repo-check (pin, parity, script tests, hook tests, shellcheck + shfmt).

- Stop at the first failure.
- Quote the failing lines, fix the cause, then re-run from this step.

## 3. CI under act: when anything other than docs changed

Requires the Podman machine to be running (`podman machine list`).

- `make ci` (the charts' CI, the `deploy` job of the root `ci.yml`): the job must succeed.
- If **ci** paths changed, also run `make ci-pr-master-bad` (the branch check in the root `ci.yml`'s `repo` job, under act). It must exit 0, and its log must contain `only feature/<name> branches merge into master`.

## 4. End to end: when runtime paths changed

`make e2e`

- This creates the `vulnfeed` kind cluster if missing, then runs `tilt ci`. It takes minutes: the client build, plus about two minutes the first time `vulnfeed-images` loads the 12 GB data image.
- It needs `localhost/vulnfeed:0.1.3` and `localhost/vulnfeed-data:0.1.3` in Podman (or the tag in `VULNFEED_IMAGE_TAG`). If `vulnfeed-images` says one is missing, report it; don't build it.
- Pass means exit 0 and four `ok` lines from `smoke`.
- If the client's nginx env change isn't merged in `vulnfeed-client` yet, run with `CLIENT_SRC=<path to the branch's checkout>`.
- Leave the cluster running unless asked; `make down` removes it.

## 5. Report

One line per step: the command, pass/fail, and the decisive output lines (or why it was skipped). End with anything the owner must do: push, merge in vulnfeed-client, or GitHub settings.
