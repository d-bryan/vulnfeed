# Contributing

## Branches

```
feature branch --PR--> staging --PR--> master
                       (every check)    (protected, source of truth)
```

- Start every branch from `staging`, and open its pull request into `staging`. CI runs on the pull request, and again on `staging` after the merge.
- `master` only receives `staging`, by a pull request merged with a merge commit. That pull request's head is `staging`'s tip, whose push run has already reported the check, so it needs no second run.
- Nothing is pushed to `staging` or `master` directly.

## Checks

```sh
make install   # pnpm install --frozen-lockfile
make check     # typecheck, oxlint, vitest, prettier --check, README links, production build
```

`make help` lists every target; each check also has its own (`make typecheck`, `make lint`, `make test`, `make format-check`, `make links`, `make build`). `make links` fails on a `](../` link in `README.md` or `CONTRIBUTING.md`: GitHub resolves `../vulnfeed` against `/blob/master/`, so link the other repos by absolute URL.

`make check` is the static half of the done gate. The other half is checking changed screens in a browser against the running vulnfeed stack (`/verify-change` in Claude Code): CI cannot run the stack, so nothing else does it.

## CI

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on pull requests into `staging` and on pushes to `staging` and `master`. It has one job, `check`, which installs once and runs each `make` target above as its own step, so `make check` runs exactly what CI does. Nothing is deployed or published.

### Running it locally with act

```sh
make ci      # the workflow as a push
make ci-pr   # the workflow as a pull request into staging
```

Both need [act](https://github.com/nektos/act) and a container engine. They use `DOCKER_HOST` when it is set; otherwise the running Podman machine's API socket (macOS), or Podman's own socket (Linux). Start Podman first with `podman machine start`. [`.actrc`](.actrc) maps `ubuntu-latest` to the `catthehacker/ubuntu:act-24.04` runner image.

act copies the working tree, uncommitted changes included, and does not apply the workflow's `branches` filters: `make ci-pr` checks the job, not which pull requests trigger it.

## GitHub settings

The repository owner applies these once, after the first push:

1. Push `master` and `staging`.
2. Make `staging` the default branch, so new pull requests target it.
3. Add a branch ruleset for `master` and one for `staging`, each with:
   - restrict deletions; block force pushes;
   - require a pull request before merging;
   - require status checks to pass: `check`. A check can only be picked once it has run, so add it after the first CI run.
   - For `master`, leave "require branches to be up to date before merging" off: each promotion adds a merge commit to `master` that `staging` does not have.
   - For `master`, allow only merge commits, so `staging`'s commits, and the check recorded on them, reach `master` unchanged.
4. Checks from manual runs (`workflow_dispatch`) do not satisfy a ruleset; a re-run of a push or pull request run does.
