# Contributing

The branch flow, commit format, pin rules and how to change an interface between components are shared by every component: see the root [`CONTRIBUTING.md`](../CONTRIBUTING.md). This file covers what is specific to `deploy/`.

Until 2026-12-10 the charts repository's flow was `feature → staging → master`, so older
history has `staging` merges. `staging` is retired.

## Versions and releases

- The charts are versioned together, and release-please owns the version:
  every `Chart.yaml` carries the same SemVer `version:` (`X.Y.Z`) with a
  trailing `# x-release-please-version` marker, and the `deploy` entry of
  `.release-please-manifest.json` (at the repository root) says the same.
  `deploy-build / version` fails when the charts differ from each other or
  from the manifest, or when a `version:` line has lost its marker.
  **Don't bump `version:` in a pull request**, and keep the marker: release-please's release pull request raises the manifest and both
  charts together, from the Conventional Commits since the last
  `charts/v*` tag (`fix(charts): ...` makes a patch). A change to a chart's
  files needs no bump.
- Pins (the images' digests, `appVersion`, the compose and Tilt defaults) are
  bumped by the root `scripts/bump-images.sh` after a server or web release,
  not by hand. It doesn't touch `version:`; the `fix(charts): ...` commit it
  makes is what lets release-please cut the next charts patch.
- To release, merge release-please's charts release pull request. That
  creates the tag `charts/vX.Y.Z` and its GitHub Release; the root
  `release.yml` then calls `release-charts.yml`, which packages the tagged
  commit, pushes both charts to `oci://ghcr.io/d-bryan/charts` and attaches
  them to that Release (`gh release upload --clobber`). It refuses a tag that
  isn't every chart's version or isn't on `master`. The first push creates
  the GHCR packages `charts/vulnfeed` and `charts/vulnfeed-client` as
  private; the owner makes them public once, in each package's settings.

## Checks

```sh
make tools   # the pinned tools (mise.toml) and the helm-unittest plugin
make check   # everything CI runs
make docs    # regenerate the chart READMEs after changing values.yaml comments
```

`make help` lists every target. `make check` runs `CHECK_TARGETS`
(`version-check lint render-check unit package repo-check compose-drift`), the
same list the CI jobs call, one each; `parity-check` fails if the workflows
and the Makefile drift apart.

A change to the charts, the dev values or the Tiltfile also needs the stack:
`make e2e` (kind + Tilt, then the smoke checks), and `make down` after. It
needs the local vulnfeed images `localhost/vulnfeed:0.1.3` and
`localhost/vulnfeed-data:0.1.3` in Podman (see README, Run the stack).

The rules every change keeps (details in `CLAUDE.md`):

- Pin everything: actions by 40-hex SHA with a `# vX.Y.Z` comment, images by
  `@sha256:` index digest, tools in `mise.toml`, no `latest` anywhere. Only
  local images named `localhost/<name>:<tag>` are exempt: Tilt's builds and
  the images Tilt loads (`values/dev/`). The charts' defaults are the
  published images, pinned by index digest. `pin-check` and `render-check` (container images and
  image-volume references) enforce it; Dependabot keeps the action pins
  current (a weekly pull request into `master`).
- The charts share one version (`version-check`), and the server chart's
  `appVersion` is the vulnfeed version its data image was built with.
- Access stays on loopback: no NodePort, LoadBalancer, Ingress or kind
  `extraPortMappings`.

## CI

The charts' workflows are in the repository root's `.github/workflows/`.
They chain like this; each link is a reusable workflow, and each job calls
exactly one `make` target (the branch rule is the root `branch-flow.yml`):

| Workflow | Jobs |
| --- | --- |
| `deploy-build.yml` | `version`, `lint`, `render` |
| `deploy-test.yml` | `unit`, `repo` (pins, parity, script and hook tests, shell lint, chart READMEs), `compose-drift` |
| `deploy-package.yml` | `package` (`helm package`, kept as the run's `charts` artifact) |
| `release-charts.yml` | `release` (`make release`: package, push both charts to `oci://ghcr.io/d-bryan/charts`, attach them to the Release release-please created), called by the root `release.yml` for a charts release |

[`deploy.yml`](../.github/workflows/deploy.yml) runs `build → test →
package`; the root `ci.yml` calls it on pull requests into `master` and on
pushes to it when `deploy/` or what it depends on changed. Nothing is
deployed, built or published except what a charts release creates: the
packages on its GitHub Release and the charts on GHCR. Every workflow is
read-only except the `release` job, which can write releases and packages.

### Running it locally with act

```sh
make ci                # the charts' CI chain (deploy.yml)
make ci-pr-master-bad  # passes only if the root ci.yml's branch-flow job refuses staging into master
make ci-release        # make release for charts/v<chart version>, as a dry run (nothing is pushed or uploaded)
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
   contents" (the release job asks for its own write access).
4. Add a branch ruleset for `master` with:
   - restrict deletions; block force pushes;
   - require a pull request before merging;
   - require status checks to pass: the root `ci.yml`'s `ci-ok` job, which
     covers this chain (`deploy / build / version`, and so on) whenever it
     ran. A check can only be picked once it has run, so add it after the
     first CI run.
   - allow only merge commits, so a feature branch's commits, and the
     checks recorded on them, reach `master` unchanged.
5. Add a tag ruleset for `charts/v*` (and the other components' tags):
   restrict update and deletion to the owner. release-please creates the tags;
   only merging its release pull request starts a release.
6. Checks from manual runs (`workflow_dispatch`) don't satisfy a ruleset; a
   re-run of a push or pull request run does.
