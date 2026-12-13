# Contributing

## Branches

```
feature/<name> --PR--> master --tag vX.Y.Z--> GitHub Release
               (every check, protected, source of truth)
```

- Start every branch from `master` and name it `feature/<name>`. Open its
  pull request into `master`. CI runs on the pull request, and again on
  `master` after the merge. The pull request template carries the checklist.
- Pull requests are merged with a merge commit, never squashed or rebased
  onto `master`. The `build / branch-flow` check fails any pull request into
  `master` whose head isn't `feature/<name>` or one of Dependabot's
  `dependabot/...` branches.
- Nothing is pushed to `master` directly.
- Commits follow conventional commits (`feat:`, `fix:`, `docs:`, `ci:`,
  `build:`, `chore:`), with a body that says why. Keep them small.
- The owner pushes and tags.
- Until 2026-12-10 the flow was `feature → staging → master`, so older
  history has `staging` merges. `staging` is retired.

### Versions and releases

- The charts are versioned together: every `Chart.yaml` carries the same
  SemVer `version:` (`X.Y.Z`), and `build / version` fails on any branch when
  they differ. Bump them all at once, on the feature branch that changes a
  chart. Every feature branch is a pull request into `master`, so every one
  of them gets the second rule too: `build / version` fails when a chart's
  packaged files changed since `master` but the version didn't go up (a
  change to its unit tests alone needs no bump).
- To release, tag a `master` commit with the charts' version and push the
  tag:

  ```sh
  git switch master && git pull
  git tag -a v0.1.0 -m "v0.1.0" && git push origin v0.1.0
  ```

  `release.yml` runs the whole chain again, then packages the tagged commit,
  pushes both charts to `oci://ghcr.io/d-bryan/charts` and attaches them to
  a GitHub Release with generated notes. It refuses a tag that isn't every
  chart's version or isn't on `master`. The first push creates the GHCR
  packages `charts/vulnfeed` and `charts/vulnfeed-client` as private; the
  owner makes them public once, in each package's settings.

## Checks

```sh
make tools   # the pinned tools (mise.toml) and the helm-unittest plugin
make check   # everything CI runs
make docs    # regenerate the chart READMEs after changing values.yaml comments
```

`make help` lists every target. `make check` runs `CHECK_TARGETS`
(`branch-check version-check lint render-check unit package repo-check`), the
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

The workflows chain like this; each link is a reusable workflow, and each
job calls exactly one `make` target:

| Workflow | Jobs |
| --- | --- |
| `build.yml` | `branch-flow`, `version`, `lint`, `render` |
| `test.yml` | `unit`, `repo` (pins, parity, script and hook tests, shell lint, chart READMEs) |
| `package.yml` | `package` (`helm package`, kept as the run's `charts` artifact) |
| `release.yml` | the same chain, then `release` (`make release`: package, push both charts to `oci://ghcr.io/d-bryan/charts`, then the GitHub Release), on a pushed `vX.Y.Z` tag |

[`ci.yml`](.github/workflows/ci.yml) runs `build → test → package` on pull
requests into `master` and on pushes to it. Nothing is
deployed, built or published except what a tag creates: the GitHub Release
and the charts on GHCR. Every
workflow is read-only except the `release` job, which can write releases
and packages.

### Running it locally with act

```sh
make ci                # the CI chain as a push
make ci-pr             # as a pull request from feature/example into master
make ci-pr-master-bad  # passes only if build / branch-flow refuses staging into master
make ci-release        # the release chain for v<chart version>, as a dry run (no release is created)
```

They need a running Podman machine (`podman machine start`), or
`DOCKER_HOST`. act copies the working tree, uncommitted changes included,
and doesn't apply the workflows' `branches` or `tags` filters, so each
target names its workflow. The README's CI section has the details.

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
   - require status checks to pass: `build / branch-flow`, `build / version`,
     `build / lint`, `build / render`, `test / unit`, `test / repo` and
     `package / package`. A check can only be picked once it has run, so add
     them after the first CI run.
   - allow only merge commits, so a feature branch's commits, and the
     checks recorded on them, reach `master` unchanged.
5. Add a tag ruleset for `v*`: restrict creation, update and deletion to the
   owner, so only they can start a release.
6. Checks from manual runs (`workflow_dispatch`) don't satisfy a ruleset; a
   re-run of a push or pull request run does.
