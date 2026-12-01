# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

Helm charts for the vulnfeed server (`charts/vulnfeed`: API, ingest Job, PostgreSQL) and client (`charts/vulnfeed-client`), a kind cluster on Podman driven by a Tiltfile, and CI that only checks the charts, run under `act` before any GitHub runners. The design is `docs/superpowers/specs/2026-12-01-vulnfeed-charts-design.md`, and the task plan is `docs/superpowers/plans/2026-12-01-vulnfeed-charts.md`. Read both before changing scope or structure.

## Git

- Branch flow: feature branch off `staging` → `staging` → `master`. Never commit directly to `staging` or `master`.
  - Until the repo is on GitHub, finished feature branches are merged into `staging` locally with `git merge --no-ff`.
  - `master` only moves when the owner promotes `staging`.
- Never push, tag, create the remote, open PRs or create releases. The owner does those. `.claude/settings.json` denies them.
- Conventional commits (`feat:`, `fix:`, `docs:`, `ci:`, `build:`, `chore:`) with a body explaining why. Keep commits small and reviewable.

## Rules

- **Pin everything:**
  - Actions by 40-hex SHA with a `# vX.Y.Z` comment.
  - Images by `@sha256:` digest (the multi-platform index digest).
  - Tools in `mise.toml`.
  - No `latest`, and no `*-latest` runners (`runs-on: ubuntu-24.04`).
  - The only exception: local builds named `localhost/<name>:<tag>`, which Tilt replaces.
- **CI parity:** every CI job calls exactly one `make` target, and `make check` runs the same list. Change both together.
- **Verify against primary sources:** check every version, flag, Helm/Tilt/kind/act behaviour and Kubernetes field against `--help`, release notes or Context7 before relying on it. Helm here is v4, so v3-era advice and plugins may not apply.
- **Copied upstream files:** `charts/vulnfeed/files/roles.sql` and `10-roles.sh` are byte copies of `vulnfeed/deploy/`. Refresh them with `make sync` and never hand-edit them.
- **Passwords:**
  - The chart never generates passwords. Tilt renders with `helm template`, where `lookup` is empty, so generated passwords would change on every deploy and stop matching the initialised database.
  - Passwords must match `^[A-Za-z0-9_-]+$`.

## Environment

- **Containers:** the engine is Podman on macOS (`docker` is Podman).
  - kind needs `KIND_EXPERIMENTAL_PROVIDER=podman`; the SessionStart hook exports it, together with `DOCKER_HOST`.
  - Only touch the kind cluster `vulnfeed` / context `kind-vulnfeed`. Never stop, prune or remove other projects' containers, volumes or clusters.
  - Every `kubectl` command, and every helm command that reaches a cluster, names the context: `--context kind-vulnfeed` / `--kube-context kind-vulnfeed`. Never rely on the current context; the Bash guard refuses commands that do.
  - The guard also refuses any Bash call that mentions kubectl, helm or kind together with `$(` or a backtick. That includes heredoc commit messages, so write such a message to a file and use `git commit -F <file>`.
- **Sibling checkouts** (`vulnfeed`, `vulnfeed-client`, `vulnfeed-sdk`) are found from git's common dir (`git rev-parse --git-common-dir`), never `../`, because `../` is wrong inside `.claude/worktrees/`.
  - Override them with `VULNFEED_SRC`, `CLIENT_SRC` and `SDK_SRC`.
  - Tilt builds all three images from them. The GHCR images are private until the owner makes the repositories public, and there is no published client image, so there is no published-image mode yet.
- **Access:**
  - Access is loopback only: Tilt port-forwards the client to `127.0.0.1:3000` and the API to `127.0.0.1:18080`. The API has no authentication.
  - No NodePort, LoadBalancer, Ingress or kind `extraPortMappings`.
- **Host checks (HTTP 421):**
  - vulnfeed `serve` answers 421 to a `Host` that is not `localhost`, an IP, or listed in `VULNFEED_SERVER_ALLOWED_HOSTS`. The client's nginx does the same against `NGINX_SERVER_NAMES`.
  - Probes send `Host: localhost`. In-cluster callers need their DNS name listed.
- **act** runs the working tree, including uncommitted changes, and ignores the workflow's `branches` filters.
