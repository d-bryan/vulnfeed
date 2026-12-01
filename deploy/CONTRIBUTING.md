# Contributing

## Branches

```
feature branch --PR--> staging --PR--> master
                       (every check)    (protected, source of truth)
```

- Start every branch from `staging`, and open its pull request into
  `staging`. CI runs on the pull request, and again on `staging` after the
  merge.
- `master` only receives `staging`, by a pull request merged with a merge
  commit. The `branch-flow` check fails any pull request into `master` whose
  head isn't `staging`.
- Nothing is pushed to `staging` or `master` directly. Until the repository
  is on GitHub, finished feature branches are merged into `staging` locally
  with `git merge --no-ff`.
- Commits follow conventional commits (`feat:`, `fix:`, `docs:`, `ci:`,
  `build:`, `chore:`), with a body that says why. Keep them small.
- The owner pushes, tags and creates releases.

## Checks

```sh
make tools   # the pinned tools (mise.toml) and the helm-unittest plugin
make check   # everything CI runs, plus sync-check
```

`make help` lists every target. `make check` runs `CHECK_TARGETS` (`branch-check
lint render-check unit package repo-check`), the same list the CI jobs call,
one each; `parity-check` fails if the workflow and the Makefile drift apart.
`sync-check` is local only: it compares the copied role files with the
vulnfeed checkout, which CI doesn't have.

A change to the charts, the dev values or the Tiltfile also needs the stack:
`make e2e` (kind + Tilt, then the smoke checks), and `make down` after.

The rules every change keeps (details in `CLAUDE.md`):

- Pin everything: actions by 40-hex SHA with a `# vX.Y.Z` comment, images by
  `@sha256:` index digest, tools in `mise.toml`, no `latest` anywhere. Only
  local builds named `localhost/<name>:<tag>` are exempt. `pin-check` enforces
  it.
- `charts/vulnfeed/files/roles.sql` and `10-roles.sh` are byte copies of
  vulnfeed's `deploy/`. Refresh them with `make sync`; never edit them.
- The chart never generates passwords, and they must match
  `^[A-Za-z0-9_-]+$`.
- Access stays on loopback: no NodePort, LoadBalancer, Ingress or kind
  `extraPortMappings`.

## CI

[`.github/workflows/ci.yml`](.github/workflows/ci.yml) runs on pull requests
into `staging` and `master` and on pushes to them. It checks the charts and
the scripts only: nothing is deployed, built or published. Six jobs, each
calling one `make` target: `branch-flow`, `lint`, `render`, `unit`,
`package` and `repo`.

### Running it locally with act

```sh
make ci                # the workflow as a push
make ci-pr             # as a pull request into staging
make ci-pr-master      # as a pull request from staging into master
make ci-pr-master-bad  # passes only if branch-flow refuses a feature branch into master
```

They need a running Podman machine (`podman machine start`), or
`DOCKER_HOST`. act copies the working tree, uncommitted changes included,
and doesn't apply the workflow's `branches` filters: the event file decides
what runs. The README's CI section has the details.

## GitHub settings

The owner applies these once, after the first push:

1. Push `master` and `staging`.
2. Make `staging` the default branch, so new pull requests target it.
3. Add a branch ruleset for `master` and one for `staging`, each with:
   - restrict deletions; block force pushes;
   - require a pull request before merging;
   - require status checks to pass: `branch-flow`, `lint`, `render`,
     `unit`, `package` and `repo`. A check can only be picked once it has
     run, so add them after the first CI run.
   - For `master`, leave "require branches to be up to date before merging"
     off: each promotion adds a merge commit to `master` that `staging`
     doesn't have.
   - For `master`, allow only merge commits, so `staging`'s commits, and the
     checks recorded on them, reach `master` unchanged.
4. Checks from manual runs (`workflow_dispatch`) don't satisfy a ruleset; a
   re-run of a push or pull request run does.
