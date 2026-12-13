# Contributing

## Branches

```
feature/<name> --PR, merge commit--> master
(every check)                        (protected, source of truth)
```

- Branch `feature/<name>` from `master`, and open its pull request into `master`. CI runs on the pull request, and again on `master` after the merge.
- The pull request merges with a merge commit, not a squash or a rebase, so the branch's commits, and the check recorded on them, reach `master` unchanged.
- Nothing is pushed to `master` directly.

## Checks

```sh
make install   # pnpm install --frozen-lockfile
make check     # typecheck, oxlint, vitest, prettier --check, README links, script tests, compose drift, production build
```

`make help` lists every target; each check also has its own (`make typecheck`, `make lint`, `make test`, `make format-check`, `make links`, `make scripts-test`, `make compose-drift`, `make build`). `make links` checks every `](../` link in `README.md` and `CONTRIBUTING.md`: it must resolve inside the repository root and its target must exist, so `../server/README.md` passes and a link out of the repository, or to a missing file, fails. GitHub resolves such a link against the file's own directory, which is why the root matters.

`make check` is the static half of the done gate. The other half is checking changed screens in a browser against the running vulnfeed stack (`/verify-change` in Claude Code): CI cannot run the stack, so nothing else does it.

## CI

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on pull requests into `master` and on pushes to `master`. It has one job, `check`, which installs once and runs each `make` target above as its own step, so `make check` runs exactly what CI does. It deploys and publishes nothing; only a release tag does (next section).

### Running it locally with act

```sh
make ci      # the workflow as a push
make ci-pr   # the workflow as a pull request from feature/example into master
```

Both need [act](https://github.com/nektos/act) and a container engine. They use `DOCKER_HOST` when it is set; otherwise the running Podman machine's API socket (macOS), or Podman's own socket (Linux). Start Podman first with `podman machine start`. [`.actrc`](.actrc) maps `ubuntu-latest` to the `catthehacker/ubuntu:act-24.04` runner image.

act copies the working tree, uncommitted changes included, and does not apply the workflow's `branches` or `tags` filters: `make ci-pr` checks the job, not which pull requests trigger it. Both targets name `ci.yml` (`-W`), so the release workflow never runs under them.

## Releases

The version is `package.json`'s `version`, and a release is a tag `vX.Y.Z` on `master`. Only the owner pushes `v*` tags (a tag ruleset). Push `master` first and let its CI finish, then push the tag; [`.github/workflows/release.yml`](.github/workflows/release.yml) then:

1. `verify`: checks that the tag is on `master` and that `package.json` says `X.Y.Z` ([`scripts/release-check.sh`](scripts/release-check.sh)), then runs `make check`;
2. `image`: builds the `Dockerfile` for `linux/amd64` and `linux/arm64` and pushes `ghcr.io/d-bryan/vulnfeed-client:X.Y.Z` and `:X.Y`, never `latest`, with OCI labels (the `source` label links the package to this repository);
3. `release`: creates the GitHub Release with generated notes.

A tag that fails a check is never moved or deleted: fix `master` and cut the next patch version. After the first release, the package's visibility is set to public once, in its settings on GitHub.

`make ci-release TAG=vX.Y.Z` runs `verify` under act for a local tag, from a clone that has `origin/master` (act copies `.git`, and a git worktree's `.git` only points elsewhere); its event skips `image` and `release`, so nothing is published.

## Upgrading a local stack from PostgreSQL

Versions of this stack before vulnfeed's SQLite storage (vulnfeed v0.1.1) ran PostgreSQL. Its data isn't migrated. With `VULNFEED_DATA` set, remove the old database container, then the old volume to free its space:

```sh
podman compose down --remove-orphans     # also removes vulnfeed-client-db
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
