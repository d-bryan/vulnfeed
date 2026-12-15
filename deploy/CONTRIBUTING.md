# Contributing

The branch flow, commit format, pin rules and how to change an interface between components are shared by every component: see the root [`CONTRIBUTING.md`](../CONTRIBUTING.md). This file covers what is specific to `deploy/`.

Until 2026-12-10 the charts repository's flow was `feature → staging → master`, so older
history has `staging` merges. `staging` is retired.

## Versions and releases

- The charts are versioned with the whole repository: the root `VERSION`
  file is the version, and every `Chart.yaml` carries it as `version:` and
  `appVersion:`. `make version VERSION=X.Y.Z` (at the repository root) writes
  it, together with the image tags in the chart values, their unit tests and
  the compose files, and regenerates the chart READMEs; `make version-check`
  (in CI's `repo` job) fails when any of them disagrees. **Don't edit them by
  hand.** A change to a chart's files needs no bump.
- To release, follow the root [`CONTRIBUTING.md`](../CONTRIBUTING.md#releases):
  `make version`, a pull request, then the owner's `make release`. The tag
  `vX.Y.Z` starts the root `release.yml`, whose `release` stage packages both
  charts (`scripts/package.sh`) from a copy of the tagged commit, in which
  the image references of `vulnfeed` and `vulnfeed-client` (the only ones of the three published
  images the charts name) carry the digests the `images` stage pushed. Its
  `charts` stage downloads them and pushes them to
  `oci://ghcr.io/d-bryan/charts`; the same packages are assets of the GitHub
  Release. The first push creates the GHCR packages `charts/vulnfeed` and
  `charts/vulnfeed-client` as private; the owner makes them public once, in
  each package's settings. Charts before 0.4.0 were released as `charts/v*`
  tags, which stay as they are.
- The demo data image is not part of a release: it has its own version.
  After `data-demo.yml` has published a new one, its digest goes into the
  values and the compose files in the version pull request (see
  [`server/deploy/README.md`](../server/deploy/README.md#demo-data-image)).

## Checks

```sh
make tools   # the pinned tools (mise.toml) and the helm-unittest plugin
make check   # everything CI runs
make docs    # regenerate the chart READMEs after changing values.yaml comments
```

`make help` lists every target. `make check` runs `CHECK_TARGETS`
(`lint render-check unit package repo-check compose-drift`), the
same list CI's `deploy` job runs; `parity-check` fails if the workflows
and the Makefile drift apart.

A change to the charts, the dev values or the Tiltfile also needs the stack:
`make e2e` (kind + Tilt, then the smoke checks), and `make down` after. It
needs the local vulnfeed images `localhost/vulnfeed:0.1.3` and
`localhost/vulnfeed-data:0.1.3` in Podman (see README, Run the stack).

The rules every change keeps (details in `CLAUDE.md`):

- Pin everything: actions by 40-hex SHA with a `# vX.Y.Z` comment, images by
  `@sha256:` index digest, tools in `mise.toml`, no `latest` anywhere. Two
  kinds of image are exempt. Local images named `localhost/<name>:<tag>`:
  Tilt's builds and the images Tilt loads (`values/dev/`). And exactly
  `ghcr.io/d-bryan/vulnfeed`, `vulnfeed-ingest` and `vulnfeed-client`, when
  the tag equals the root `VERSION`: a digest does not exist until the
  release builds the image (ADR-M009), and the released charts carry
  digests. The demo data image `vulnfeed-data`, with its own version, stays
  pinned by index digest. `pin-check` and `render-check` (container images and
  image-volume references) enforce it; Dependabot keeps the action pins
  current (a weekly pull request into `master`).
- The charts share the repository's version (the root `version-check`), which
  is also the tag of the server and client images they run.
- Access stays on loopback: no NodePort, LoadBalancer, Ingress or kind
  `extraPortMappings`.

## CI

The charts' workflows are in the repository root's `.github/workflows/`.
Every `run:` of the charts' jobs is one `make` call (the branch rule is a
step of the root `ci.yml`'s `repo` job):

| Workflow | Jobs |
| --- | --- |
| `ci.yml` | `deploy`: `make tools check`, which runs `$(CHECK_TARGETS)` (lint, render, unit, package, repo: pins, parity, script and hook tests, shell lint, chart READMEs; compose-drift) |
| `release.yml` | its `release` stage runs `scripts/package.sh`, not a make target of this directory, and its `charts` stage pushes the charts that built; `ci.yml`'s `package` job runs the same packaging without publishing |

The root [`ci.yml`](../.github/workflows/ci.yml) runs the `deploy` job on
every pull request into `master` and every push to it, whatever changed.
Nothing is deployed, built or published
except by a release (the root `release.yml`): the charts on its GitHub Release
and on GHCR. Every charts job is read-only.

### Running it locally with act

```sh
make ci                # the charts' CI (ci.yml's deploy job)
make ci-pr-master-bad  # passes only if the root ci.yml's repo job refuses staging into master
```

They need a running Podman machine (`podman machine start`), or
`DOCKER_HOST`. act runs from the repository root (its `.actrc` and event
files in `.github/act/` are the root's), copies the working tree,
uncommitted changes included, and doesn't apply the workflows' `branches`
or `tags` filters, so each target names its workflow. The README's CI section has the details.

## GitHub settings

The owner applies these once, after the first push:

1. Push `master`.
2. Keep `master` as the default branch, so new pull requests, Dependabot's
   included, target it.
3. Settings → Actions → General: workflow permissions "Read repository
   contents" (the publishing jobs of `release.yml` ask for their own write access).
4. Add a branch ruleset for `master` with:
   - restrict deletions; block force pushes;
   - require a pull request before merging;
   - require status checks to pass: the root `ci.yml`'s `ci-ok` job, which
     passes only when `deploy` and every other check did. A check can only be picked once it has run, so add it after the
     first CI run.
   - allow only merge commits, so a feature branch's commits, and the
     checks recorded on them, reach `master` unchanged.
5. Add a tag ruleset for `v*` and `sdk/go/v*` (and the older `server/v*`,
   `sdk/v*`, `web/v*` and `charts/v*`): restrict creation, update and
   deletion to the owner. `make release` pushes the tags from the owner's
   machine, and no workflow creates one.
6. Checks from manual runs (`workflow_dispatch`) don't satisfy a ruleset; a
   re-run of a push or pull request run does.
