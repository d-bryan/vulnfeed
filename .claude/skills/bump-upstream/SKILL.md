---
name: bump-upstream
description: Re-pin the charts in deploy/ to a new server release (the serve and data image references, appVersion). Use when the owner asks to bump vulnfeed in the charts.
disable-model-invocation: true
argument-hint: "<vulnfeed tag, e.g. v0.2.0>"
---

# bump-upstream $ARGUMENTS

Monorepo: this skill came from the charts repository (MR-ROOT-050). Its paths are relative to `deploy/`, and its `make` targets run there (`make -C deploy <target>`).

Work on a feature branch off `master` named `feature/bump-server-<version>` (the release's own bump pull request, from `scripts/open-bump-pr.sh`, uses `feature/bump-server-<version>-<hash>`). The server and SDK are the `server/` and `sdk/` directories of this repository (`VULNFEED_SRC` and `SDK_SRC` in `deploy/Makefile` default to them; MR-DEP-010).

The chart has two images: `serve.image` (vulnfeed's `serve` target) and `data.image` (its `data` target: the exported SQLite files). Both come from the same vulnfeed version, so every data file's schema matches serve's.

## 1. Find the new references (primary sources only)

**Until the owner publishes the images,** the defaults are the local tags `localhost/vulnfeed:<version>` and `localhost/vulnfeed-data:<version>` (a labelled exception to the digest rule, see CLAUDE.md). Check both exist in Podman (`podman image inspect`) and are multi-platform (`podman manifest inspect` lists `linux/amd64` and `linux/arm64`). If they don't exist, ask the owner to build them; don't build them yourself.

**Once the images are published to GHCR,** pin their index digests instead, and the `localhost/` exception for the chart defaults goes (CLAUDE.md, CONTRIBUTING, README):
- Don't copy digests from `$SDK_SRC/spec/spec.lock`: as of 0.1.0 it records the arm64 child manifests, not the index.
- List the GHCR versions and take the digest tagged with the version (without the `v`):
  - `gh api /users/d-bryan/packages/container/vulnfeed/versions`
  - `gh api /users/d-bryan/packages/container/vulnfeed-data/versions`
- Confirm each is the multi-platform **index** digest: `podman manifest inspect ghcr.io/d-bryan/vulnfeed@<digest>` must show a `manifests` list with `linux/amd64` and `linux/arm64`. A manifest with `layers` instead is a single-platform child, so don't pin it. If the images are private, this needs a GHCR login; ask the owner if it isn't available.

## 2. Read what changed upstream

`git diff <old tag> <new tag> -- server/deploy/ server/internal/config/ server/internal/store/ server/cmd/ server/Dockerfile` (legacy tags `v0.1.0` to `v0.1.3` predate the monorepo and hold these paths without the `server/` prefix)

Look for:
- new, renamed or removed `VULNFEED_*` settings or config keys;
- changes to the storage layout or `schema_version` (the data image must be rebuilt with the new version);
- where the `data` target puts the tree (`data.path`, default `var/lib/vulnfeed`) and the files' owner (serve runs as UID 65532);
- port, probe, user (UID) or entrypoint changes;
- what `/readyz` checks.

Each one either needs a chart change or a line in the report saying why it doesn't.

## 3. Apply

Once the images are published, `scripts/bump-images.sh server <version>` (from the repository root) does the reference part of this step: it reads the index digests, then pins `serve.image` (and `data.image` when `<version>-demo` is published), `appVersion`, both `compose.published.yaml` files (`server/deploy/` and `deploy/compose/`), the unit tests' default references and the Tiltfile's default local tag, then runs `make -C deploy docs check` (MR-ROOT-042). After the newest server release, `images.yml`'s `bump` job runs it (with `--no-check`: the pull request's own CI runs the checks) and opens the pull request itself (`scripts/open-bump-pr.sh`); run it by hand only to redo a bump.

- `charts/vulnfeed/values.yaml`: `serve.image` and `data.image`, with the version in a comment for a digest.
- `charts/vulnfeed/Chart.yaml`: `appVersion` set to the release without the `v`. Leave the chart `version` alone: release-please's charts release pull request sets it in both charts (ADR-M003; `version-check` requires both to equal `.release-please-manifest.json`).
- The template, values and unit-test changes found in step 2 (the unit tests name the default image references).
- `make docs` for the chart READMEs.

## 4. Verify and commit

Run the `verify-charts` skill, including `make e2e` (set `VULNFEED_IMAGE_TAG` if the local tag isn't the chart's default yet): images are runtime changes.

Then commit `fix(charts): bump server images to <version>` (a `fix` so release-please cuts the next charts patch release). The body lists the references, old and new, and the upstream changes handled. Merge into `master` with `--no-ff` only if the owner has asked for local merges. Never push.
