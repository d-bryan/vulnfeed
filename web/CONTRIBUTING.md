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
make check     # typecheck, oxlint, vitest, prettier --check, README links, production build
```

`make help` lists every target; each check also has its own (`make typecheck`, `make lint`, `make test`, `make format-check`, `make links`, `make build`). `make links` fails on a `](../` link in `README.md` or `CONTRIBUTING.md`: GitHub resolves `../vulnfeed` against `/blob/master/`, so link the other repos by absolute URL.

`make check` is the static half of the done gate. The other half is checking changed screens in a browser against the running vulnfeed stack (`/verify-change` in Claude Code): CI cannot run the stack, so nothing else does it.

## CI

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on pull requests into `master` and on pushes to `master`. It has one job, `check`, which installs once and runs each `make` target above as its own step, so `make check` runs exactly what CI does. Nothing is deployed or published.

### Running it locally with act

```sh
make ci      # the workflow as a push
make ci-pr   # the workflow as a pull request from feature/example into master
```

Both need [act](https://github.com/nektos/act) and a container engine. They use `DOCKER_HOST` when it is set; otherwise the running Podman machine's API socket (macOS), or Podman's own socket (Linux). Start Podman first with `podman machine start`. [`.actrc`](.actrc) maps `ubuntu-latest` to the `catthehacker/ubuntu:act-24.04` runner image.

act copies the working tree, uncommitted changes included, and does not apply the workflow's `branches` filters: `make ci-pr` checks the job, not which pull requests trigger it.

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
