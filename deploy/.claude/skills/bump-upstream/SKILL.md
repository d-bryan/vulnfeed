---
name: bump-upstream
description: Re-pin vulnfeed-charts to a new vulnfeed release (serve and ingest image digests, appVersion, copied role files) or to a re-pinned PostgreSQL image. Use when the owner asks to bump vulnfeed or postgres in the charts.
disable-model-invocation: true
argument-hint: "<vulnfeed tag, e.g. v0.2.0> (optional: omit to re-pin postgres only)"
---

# bump-upstream $ARGUMENTS

Work on a feature branch off `staging` named `build/bump-vulnfeed-<version>` (or `build/bump-postgres`). Sibling checkouts come from `VULNFEED_SRC` and `SDK_SRC` (default: found from `git rev-parse --git-common-dir`).

## 1. Find the new digests (primary sources only)

**vulnfeed serve and ingest:**
- Don't copy digests from `$SDK_SRC/spec/spec.lock`: as of 0.1.0 it records the arm64 child manifests, not the index.
- List the GHCR versions and take the digest tagged with the version (without the `v`):
  - `gh api /users/d-bryan/packages/container/vulnfeed/versions`
  - `gh api /users/d-bryan/packages/container/vulnfeed-ingest/versions`
- Confirm each is the multi-platform **index** digest: `podman manifest inspect ghcr.io/d-bryan/vulnfeed@<digest>` must show a `manifests` list with `linux/amd64` and `linux/arm64`. A manifest with `layers` instead is a single-platform child, so don't pin it. The images are private, so this needs a GHCR login; ask the owner if it isn't available.

**postgres:** use the digest in `$VULNFEED_SRC/deploy/compose.yaml`. The chart must match what vulnfeed tests against.

## 2. Read what changed upstream

`git -C "$VULNFEED_SRC" diff <old tag> <new tag> -- deploy/ internal/config/ cmd/ Dockerfile`

Look for:
- new, renamed or removed `VULNFEED_*` settings or config keys;
- changes to `deploy/sql/roles.sql` or `deploy/initdb/10-roles.sh`;
- port, probe, user (UID) or entrypoint changes;
- new ingest sources, feeds or exit codes.

Each one either needs a chart change or a line in the report saying why it doesn't.

## 3. Apply

- `charts/vulnfeed/values.yaml`: `serve.image`, `ingest.image`, `postgresql.image`. Keep the `name@sha256:` form, with the version in a comment.
- `charts/vulnfeed/Chart.yaml`: `appVersion` set to the release without the `v`. Bump the chart `version` (patch for a pin-only change, minor when templates or values changed).
- `make sync` to refresh the copied role files.
- The template, values and unit-test changes found in step 2.

## 4. Verify and commit

Run the `verify-charts` skill, including `make e2e`: images and roles are runtime changes.

Then commit `build(chart): bump vulnfeed to <version>` (or `build(chart): re-pin postgres`). The body lists the digests, old and new, and the upstream changes handled. Merge into `staging` with `--no-ff` only if the owner has asked for local merges. Never push.
