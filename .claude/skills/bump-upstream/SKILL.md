---
name: bump-upstream
description: Carry a new server version into the charts in deploy/ (what changed upstream, and the pin of the demo data image). Use when the owner asks to bump vulnfeed in the charts or to adopt a new demo data image.
disable-model-invocation: true
argument-hint: "<version, e.g. 0.5.0>"
---

# bump-upstream $ARGUMENTS

Monorepo: this skill came from the charts repository (MR-ROOT-050). Its paths are relative to `deploy/`, and its `make` targets run there (`make -C deploy <target>`).

Work on a feature branch off `master` named `feature/bump-server-<version>`. The server and SDK are the `server/` and `sdk/` directories of this repository (`VULNFEED_SRC` and `SDK_SRC` in `deploy/Makefile` default to them; MR-DEP-010).

There is one version for the whole repository (ADR-M009): the three published images `vulnfeed`, `vulnfeed-ingest` and `vulnfeed-client`, `appVersion` and both charts' `version` all take the root `VERSION`. `make version VERSION=X.Y.Z` at the repository root writes them, with the image tag and no digest (a digest does not exist until the release builds the image; the released charts carry digests). Never write those references by hand, and never run a bump script: there is none. This skill covers what `make version` does not: reading what changed in the server, adjusting the charts to it, and the demo data image.

The chart has two images: `serve.image` (vulnfeed's `serve` target, named by the tag of `VERSION`) and `data.image` (the demo data image, the exported SQLite files). The data image keeps its own version and stays pinned by index digest. The server refuses data whose schema version differs from its own, so a schema change needs a new data image first.

## 1. Find the new demo data image, when the data changed

Skip this step when the schema did not change and the data need not be refreshed: most releases keep the pinned image.

A new image is published by the manual workflow `data-demo.yml` from `master` (the input `version` is `X.Y.Z`; see `server/deploy/README.md`, "Demo data image"). Take its digest from GHCR:

- Don't copy digests from `$SDK_SRC/spec/spec.lock`: it records no image digest.
- List the GHCR versions and take the digest tagged `<version>-demo`: `gh api /users/d-bryan/packages/container/vulnfeed-data/versions`
- Confirm it is the multi-platform **index** digest: `podman manifest inspect ghcr.io/d-bryan/vulnfeed-data@<digest>` must show a `manifests` list with `linux/amd64` and `linux/arm64`. A manifest with `layers` instead is a single-platform child, so don't pin it. If the image is private, this needs a GHCR login; ask the owner if it isn't available.

## 2. Read what changed upstream

`git diff <old tag> <new tag> -- server/deploy/ server/internal/config/ server/internal/store/ server/cmd/ server/Dockerfile` (tags `vX.Y.Z` from 0.4.0 on; the releases before it were tagged `server/vX.Y.Z`, and `v0.1.0` to `v0.1.3` predate the monorepo and hold these paths without the `server/` prefix)

Look for:
- new, renamed or removed `VULNFEED_*` settings or config keys;
- changes to the storage layout or `schema_version` (the data image must be rebuilt with the new version);
- where the `data` target puts the tree (`data.path`, default `var/lib/vulnfeed`) and the files' owner (serve runs as UID 65532);
- port, probe, user (UID) or entrypoint changes;
- what `/readyz` checks.

Each one either needs a chart change or a line in the report saying why it doesn't.

## 3. Apply

- `charts/vulnfeed/values.yaml`: `data.image` with the new digest, when step 1 found one (and the same digest in both `compose.published.yaml` files, `server/deploy/` and `deploy/compose/`, and the unit tests that name it). Leave the three published images, `appVersion` and `version` to `make version`.
- The template, values and unit-test changes found in step 2.
- `make docs` for the chart READMEs. Commit generated output in its own commit.

## 4. Verify and commit

Run the `verify-charts` skill, including `make e2e` (set `VULNFEED_IMAGE_TAG` if the local tag isn't the chart's default yet): images are runtime changes. A version pull request also needs the root `integration-web` job, which starts the pinned demo image with the images it built.

Then commit `fix(charts): <what changed> (<task ID>)`. The body lists the references, old and new, and the upstream changes handled. Merge into `master` with `--no-ff` only if the owner has asked for local merges. Never push.
