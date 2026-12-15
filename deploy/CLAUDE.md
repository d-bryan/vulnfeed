# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in `deploy/`, one component of the vulnfeed monorepo (shared rules: the root `CLAUDE.md`).

Helm charts for the vulnfeed server (`charts/vulnfeed`: the API, reading its SQLite data from a data image mounted read-only) and client (`charts/vulnfeed-client`), a kind cluster on Podman driven by a Tiltfile, and CI that only checks the charts, run under `act` before any GitHub runners. The design is `docs/superpowers/specs/2026-12-01-vulnfeed-charts-design.md`, with its server chart and data loading replaced by `docs/superpowers/specs/2026-12-09-sqlite-data-image-design.md`; the task plans are `docs/superpowers/plans/2026-12-01-vulnfeed-charts.md` and `docs/superpowers/plans/2026-12-09-sqlite-data-image.md`. Read them before changing scope or structure.

## Git

- Branch flow: `feature/<name>` off `master` → pull request into `master`, merged with a merge commit (`--no-ff`). Never commit directly to `master`.
  - The branch check in the root `ci.yml`'s `repo` job (`scripts/branch-check.sh`) refuses any other head into `master`, except Dependabot's `dependabot/...` branches and release-please's `release-please--branches--master--components--<name>` release branches.
  - Never edit a chart's `version:` or `appVersion:` by hand: they are the repository's one version (the root `VERSION` file), which `make version VERSION=X.Y.Z` writes everywhere. The root `scripts/version-check.sh` (in CI's `repo` job) fails a chart that differs from `VERSION`. A change to a chart's files needs no bump; it ships in the next release.
  - Merging is the owner's step: a pull request, or a local `git merge --no-ff` into `master` when the owner asks for one. `staging` is retired.
- Never push, tag, create the remote, open PRs or create releases. The owner does those. `.claude/settings.json` denies them.
- Conventional commits (`feat:`, `fix:`, `docs:`, `ci:`, `build:`, `chore:`) with a body explaining why. Keep commits small and reviewable.

## Rules

- **Pin everything:**
  - Actions by 40-hex SHA with a `# vX.Y.Z` comment.
  - Images by `@sha256:` digest (the multi-platform index digest). The one exception is the three images this repository publishes (`vulnfeed`, `vulnfeed-ingest`, `vulnfeed-client`): in git they are named by the tag of the root `VERSION`, with no digest, because the digest exists only once the release builds the image (`scripts/version-files.sh`; the packaged charts of a release carry the digests).
  - Tools in `mise.toml`.
  - No `latest`, and no `*-latest` runners (`runs-on: ubuntu-24.04`).
  - The other exception: local images named `localhost/<name>:<tag>`: Tilt's builds and the images Tilt loads (`values/dev/`). The charts' defaults are the published GHCR images: the demo data image pinned by index digest, the others by the tag of `VERSION`. `render-check` holds image-volume references to the same rule.
- **CI parity:** every `run:` of the charts' jobs is one `make` call; the `deploy` job of the root `ci.yml` runs `make tools check`, and `check` runs `$(CHECK_TARGETS)` (`scripts/parity-check.sh` holds both). A charts release runs no check of its own: it waits for `ci-ok` on the tagged `master` commit.
- **Verify against primary sources:** check every version, flag, Helm/Tilt/kind/act behaviour and Kubernetes field against `--help`, release notes or Context7 before relying on it. Helm here is v4, so v3-era advice and plugins may not apply.

## Environment

- **Containers:** the engine is Podman on macOS (`docker` is Podman).
  - kind needs `KIND_EXPERIMENTAL_PROVIDER=podman`; the SessionStart hook exports it, together with `DOCKER_HOST`.
  - Only touch the kind cluster `vulnfeed` / context `kind-vulnfeed`. Never stop, prune or remove other projects' containers, volumes or clusters.
  - Every `kubectl` command, and every helm command that reaches a cluster, names the context: `--context kind-vulnfeed` / `--kube-context kind-vulnfeed`. Never rely on the current context; the Bash guard refuses commands that do.
  - The guard also refuses any Bash call that mentions kubectl, helm or kind together with `$(` or a backtick. That includes heredoc commit messages, so write such a message to a file and use `git commit -F <file>`.
- **Components** (`server/`, `web/`, `sdk/`) are directories of this repository, found from git's top level (`git rev-parse --show-toplevel`, or `REPO_ROOT`), never `../`, because `../` is wrong inside `.claude/worktrees/`.
  - Override them with `VULNFEED_SRC`, `CLIENT_SRC` and `SDK_SRC`; `REPO_ROOT` moves all three. The client image always builds with the repository root as its context, so `CLIENT_SRC` only picks the Dockerfile's directory.
  - Tilt builds the client image from the repository root with `web/Dockerfile`. serve and the data image are the owner's local `localhost/vulnfeed:0.1.3` and `localhost/vulnfeed-data:0.1.3` (built in `server/`), which the `vulnfeed-images` step loads into the node with `scripts/load-images.sh`; `--from-source` builds serve instead. The stack never uses the charts' published defaults: `kind load` keeps a tag, not an index digest.
- **Access:**
  - Access is loopback only: Tilt port-forwards the client to `127.0.0.1:3000` and the API to `127.0.0.1:18080`. The API has no authentication.
  - No NodePort, LoadBalancer, Ingress or kind `extraPortMappings`.
- **Host checks (HTTP 421):**
  - vulnfeed `serve` answers 421 to a `Host` that is not `localhost`, an IP, or listed in `VULNFEED_SERVER_ALLOWED_HOSTS`. The client's nginx does the same against `NGINX_SERVER_NAMES`.
  - Probes send `Host: localhost`. In-cluster callers need their DNS name listed.
- **act** runs the repository root's workflows (`make ci` runs `ci.yml`'s `deploy` job; the root `.actrc` maps the runner image) on the working tree, including uncommitted changes, and ignores the workflows' `branches` filters.
