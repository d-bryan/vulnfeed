# Contributing

The branch flow, commit format, pin rules and how to change an interface between components are shared by every component: see the root [`CONTRIBUTING.md`](../CONTRIBUTING.md). This file covers what is specific to `server/`.

## Before the first commit

```sh
make git-hooks
```

This points git at `.githooks/`, whose `pre-commit` hook checks what you stage, in seconds:

- a secret scan of the staged diff (gitleaks; reviewed false positives go in `.gitleaksignore`, with the rule in its header);
- the format of staged Go files (gofumpt and goimports through the pinned golangci-lint);
- `go mod tidy -diff`, when `go.mod` or `go.sum` is staged.

`git commit --no-verify` skips it. Before opening a pull request, run:

- `make check`: lint, unit tests, hook tests, the generated contract (TEST-005), the generated sqlc code, breaking changes against `master` (TEST-006), module tidiness and the full-history secret scan;
- `make test-integration` and `make e2e` when a change touches storage, ingest or the deployment: CI never starts the compose deployment, so nothing else runs them.

The tests need no database. A shell that still exports a non-empty `VULNFEED_DATABASE_*` variable makes every test that loads the configuration fail, because vulnfeed refuses PostgreSQL settings; unset them first.

## CI checks

The root `.github/workflows/ci.yml` runs the server's checks on every pull request into `master` and every push to it, whatever changed (ADR-M009). None of its jobs starts a database, and none waits for another. The server's are:

| Job | What it runs |
| --- | --- |
| `server-lint` | golangci-lint (`tools/golangci-lint/go.mod`) |
| `server-test` | `go test -race ./...`; the tests that need data build it in temporary files, so none needs a database |
| `server-checks` | the committed `api/` matches what `vulnfeed spec` generates (TEST-005); then `make sqlc-check tidy version-test export-test image-targets-test`: the committed `internal/source/*/sqlitedb/` matches what the pinned sqlc (`tools/sqlc/go.mod`) generates and no generated file is untracked, `go mod tidy -diff`, and the version, export and image target script tests; then `make api-breaking`: a breaking change to `api/openapi-3.0.yaml` needs a major `info.version` increase (below 1.0.0, the minor), against the pull request's merge base, or where `master` was before a push (TEST-006) |
| `integration-sdk` | `make image ENGINE=docker`, then `version` in the serve and ingest images; then the SDK's integration suite against the serve image |

The secret scan (`make secret-scan`, over the whole history) runs in the same workflow's `repo` job.

## Releases

The server has no release of its own: it is released with the rest of the repository, under the one version of the root `VERSION`, by the root `release.yml` when the owner pushes the tag `vX.Y.Z` (`make release`; the steps, and what to do when a release fails, are in the root [`CONTRIBUTING.md`](../CONTRIBUTING.md#releases)). The workflow first runs every check above on the tagged commit, then publishes:

- `images`: the `serve` and `ingest` images for `linux/amd64` and `linux/arm64`, pushed to `ghcr.io/<owner>/vulnfeed` and `ghcr.io/<owner>/vulnfeed-ingest` with the tag `X.Y.Z` (never `latest`);
- `release`: GoReleaser builds an archive per platform and `checksums.txt` and creates the GitHub release.

In both, `vulnfeed version` reports exactly `X.Y.Z`: GoReleaser and the Dockerfile (`ARG VERSION`) link it in with `-ldflags -X`, since Go stamps no version when `go.mod` is not at the repository root. `make package` at the root builds the same archives locally without publishing.

Before the version pull request is merged, run `make test-integration` and `make e2e`: CI builds the images and runs `version` in them, but never starts the deployment. Never move or re-push a published tag; the next patch version fixes a bad release. The tags before 0.4.0 stay: the server's `v0.1.0` to `v0.1.3` have no prefix, and it never had a tag of the form `server/vX.Y.Z`. The demo data image `vulnfeed-data` is not part of a release: [`deploy/README.md`](deploy/README.md#demo-data-image) says how `data-demo.yml` publishes it.

## GitHub settings

The repository owner applies these once, after the first push of `master`:

1. Keep `master` as the default branch, so new pull requests target it.
2. Add a branch ruleset for `master` with:
   - restrict deletions; block force pushes;
   - require a pull request before merging;
   - require status checks to pass: `ci-ok` (the root `ci.yml` job that passes only when every check, the branch check included, succeeded; see ADR-M009). A check can only be picked once it has run, so add it after the first CI run.
   - allow only merge commits, so a feature branch's commits, and the checks recorded on them, reach `master` unchanged.
3. Checks from manual runs (`workflow_dispatch`) do not satisfy a ruleset; a re-run of a push or pull request run does.
4. Add a tag ruleset for `v*` and `sdk/go/v*` (and the older `server/v*`) that only the owner may create, update or delete. `make release` pushes the tags from the owner's machine and no workflow creates one, so the tag push starts `release.yml`, whose `repo` job refuses a tag whose commit is not on `master`.
5. The first image push creates the two GHCR packages; check each package's visibility in its settings, and make it public if the images should be pulled without a login.

## Changes

Behaviour starts as a specification: each change gets a design spec in `docs/superpowers/specs/` and an implementation plan in `docs/superpowers/plans/`, written with the Superpowers skills (brainstorming, then writing-plans), before any code. The design lives in `docs/architecture/`. `docs/archive/openspec/` keeps the capability specs and the archived changes (proposal, design, tasks) of the earlier OpenSpec process, read-only.
