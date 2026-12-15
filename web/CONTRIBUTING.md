# Contributing

The branch flow, commit format, pin rules and how to change an interface between components are shared by every component: see the root [`CONTRIBUTING.md`](../CONTRIBUTING.md). This file covers what is specific to `web/`.

## Checks

```sh
make install   # pnpm install --frozen-lockfile
make check     # typecheck, oxlint, vitest, prettier --check, README links, script tests, production build
```

`make help` lists every target; each check also has its own (`make typecheck`, `make lint`, `make test`, `make format-check`, `make links`, `make scripts-test`, `make build`). `make links` checks every `](../` link in `README.md` and `CONTRIBUTING.md`: it must resolve inside the repository root and its target must exist, so `../server/README.md` passes and a link out of the repository, or to a missing file, fails. GitHub resolves such a link against the file's own directory, which is why the root matters.

`make check` is the static half of the done gate. The other half is checking changed screens in a browser against the running vulnfeed stack (`/verify-change` in Claude Code): CI cannot run the stack, so nothing else does it.

## CI

[`web.yml`](../.github/workflows/web.yml) is a reusable workflow. The root orchestrator, `../.github/workflows/ci.yml`, calls it on a pull request into `master` when the changed paths touch `web/`, the SDK package (`sdk/typescript-fetch/`) or the root workspace files, and on every push to `master`. It has two jobs. `check` takes node and pnpm from the mise pins, installs once and runs `make check`, so the local command and CI cannot drift. `image` runs `make nginx-test PODMAN=docker`: it builds `web/Dockerfile` and checks its nginx template, which a release would otherwise find late. It deploys and publishes nothing; only a release does (next section).

### Running it locally with act

```sh
make ci      # web.yml's check job, as a workflow_call
make ci-pr   # the root ci.yml, as a pull request from feature/example into master
```

Both need [act](https://github.com/nektos/act) and a container engine. They use `DOCKER_HOST` when it is set; otherwise the running Podman machine's API socket (macOS), or Podman's own socket (Linux). Start Podman first with `podman machine start`. act runs from the repository root through [`deploy/scripts/act-run.sh`](../deploy/scripts/act-run.sh), which uses a clone when this is a git worktree; the root [`.actrc`](../.actrc) maps `ubuntu-24.04` to the `catthehacker/ubuntu:act-24.04` runner image and the pull request event is [`.github/act/pull_request.json`](../.github/act/pull_request.json). `ACT_ARGS` adds act arguments, for example `ACT_ARGS='-j changes'` with `make ci-pr` (what the pull request would check). act gets no container engine inside the jobs, so the image jobs (`web.yml`'s `image`, `server.yml`'s `image`) fail under `make ci-pr`; run `make nginx-test` on the host instead.

act copies the working tree, uncommitted changes included, and does not apply the workflow's `branches` or `paths` filters. Both targets name their workflow (`-W`), so no other workflow runs under them.

## Releases

The version is `package.json`'s `version`. [release-please](../release-please-config.json) opens a release PR from the Conventional Commits that touch `web/`; merging it bumps `web/package.json`, writes `CHANGELOG.md`, tags `web/vX.Y.Z` on `master` and creates the GitHub Release. The tag push starts [`release-web.yml`](../.github/workflows/release-web.yml), which runs [`images.yml`](../.github/workflows/images.yml):

1. `gate` ([`release-gate.yml`](../.github/workflows/release-gate.yml)): checks that the tag is `web/vX.Y.Z`, on `master`, that the manifest and `web/package.json` say `X.Y.Z` ([`scripts/release-check.sh`](scripts/release-check.sh)), and waits for `ci-ok` on the tagged commit, whose `master` run already ran `make check` and the image test;
2. `build`: builds `web/Dockerfile` with the repository root as the context, for `linux/amd64` and `linux/arm64`, and pushes `ghcr.io/d-bryan/vulnfeed-client:X.Y.Z`, and `:X.Y` when it is the newest release of that minor, never `latest`, with OCI labels (the `source` label links the package to this repository);
3. `bump`: for the newest release only, opens the pull request that pins the image in `deploy/`.

To rebuild an existing release's image alone, dispatch `images.yml` from `master` with its tag. Only a tag whose commit has a passing `master` `ci-ok` can be rebuilt, so only tags released after ADR-M008: `web/v0.1.0` and `web/v0.1.1` cannot.

It creates no GitHub Release (release-please already did). A tag that fails a check is never moved or deleted: fix `master` and let release-please cut the next patch version. After the first release, the package's visibility is set to public once, in its settings on GitHub.

`make ci-release TAG=web/vX.Y.Z` runs the gate's tag checks (`scripts/release-gate.sh`) for a local tag, from a clone that has `origin/master`; nothing is built or published.

## Upgrading a local stack from PostgreSQL

Versions of this stack before vulnfeed's SQLite storage (vulnfeed v0.1.1) ran PostgreSQL. Its data isn't migrated. With `VULNFEED_DATA` set, remove the old database container, then the old volume to free its space:

```sh
podman compose -f deploy/compose/compose.yaml down --remove-orphans     # from the repository root; also removes vulnfeed-client-db
podman volume rm vulnfeed-client_pgdata
```

## GitHub settings

The repository owner applies these once, after the first push:

1. Push `master`, and keep it the default branch, so new pull requests target it.
2. Add a branch ruleset for `master` with:
   - restrict deletions; block force pushes;
   - require a pull request before merging;
   - require status checks to pass: `check`. A check can only be picked once it has run, so add it after the first CI run.
   - allow only merge commits.
3. Checks from manual runs (`workflow_dispatch`) do not satisfy a ruleset; a re-run of a push or pull request run does.
