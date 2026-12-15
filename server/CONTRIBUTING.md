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
| `server-checks` | the committed `api/` matches what `vulnfeed spec` generates (TEST-005); then `make sqlc-check tidy release-test export-test image-targets-test`: the committed `internal/source/*/sqlitedb/` matches what the pinned sqlc (`tools/sqlc/go.mod`) generates and no generated file is untracked, `go mod tidy -diff`, and the release, export and image target script tests; then `make api-breaking`: a breaking change to `api/openapi-3.0.yaml` needs a major `info.version` increase (below 1.0.0, the minor), against the pull request's merge base, or where `master` was before a push (TEST-006) |
| `integration-sdk` | `make image ENGINE=docker`, then `version` in the serve and ingest images; then the SDK's integration suite against the serve image |

The secret scan (`make secret-scan`, over the whole history) runs in the same workflow's `repo` job.

## Releases

Releases come from release-please: merging its release PR for the server creates the tag `server/vX.Y.Z` and the GitHub release, and that tag push starts the root `.github/workflows/release-server.yml`. Its `gate` (`release-gate.yml`) checks the tag against the manifest and waits for `ci-ok` on the tagged `master` commit, whose run already covered every check above, then it publishes:

- `images` (`images.yml`): the `serve` and `ingest` images for `linux/amd64` and `linux/arm64`, pushed to `ghcr.io/<owner>/vulnfeed` and `ghcr.io/<owner>/vulnfeed-ingest` with the tag `X.Y.Z`, and `X.Y` when it is the newest release of that minor (never `latest`); for the newest release, it then opens the pull request that pins the images in `deploy/`;
- `archives`: an archive per platform and `checksums.txt`, built by `scripts/release-archives.sh` (GoReleaser OSS cannot read a `server/v*` tag) and attached to the release, which it never creates.

In both, `vulnfeed version` reports exactly `X.Y.Z`: the archive script and the Dockerfile (`ARG VERSION`) link it in with `-ldflags -X`, since Go stamps no version when `go.mod` is not at the repository root.

Before merging the release PR, run `make test-integration` and `make e2e` on `master`: CI builds the images and runs `version` in them, but never starts the deployment. To rebuild an existing release's images alone, dispatch `images.yml` from `master` with its tag; that touches no archive or GitHub Release. Only a tag whose commit has a passing `master` `ci-ok` can be rebuilt, so only `server/v*` tags released after ADR-M008, not the older `v0.1.x` tags. `make release-snapshot` builds the same archives locally without publishing.

A tag whose commit is not on `master` fails the gate, and nothing is published: that is why `v0.1.2` has no images or archives (its tag was pushed while the commit was only on the retired `staging` branch). Never move or re-push a published tag; cut the next patch version instead. The tags before the monorepo, `v0.1.0` to `v0.1.3`, have no `server/` prefix.

## GitHub settings

The repository owner applies these once, after the first push of `master`:

1. Keep `master` as the default branch, so new pull requests target it.
2. Add a branch ruleset for `master` with:
   - restrict deletions; block force pushes;
   - require a pull request before merging;
   - require status checks to pass: `ci-ok` (the root `ci.yml` job that passes only when every check, the branch check included, succeeded; see ADR-M009). A check can only be picked once it has run, so add it after the first CI run.
   - allow only merge commits, so a feature branch's commits, and the checks recorded on them, reach `master` unchanged.
3. Checks from manual runs (`workflow_dispatch`) do not satisfy a ruleset; a re-run of a push or pull request run does.
4. Add a tag ruleset for `server/v*` (and `v*`, the older tags) that only the owner and the identity release-please tags with (`RELEASE_TOKEN`) may create, update or delete. release-please creates the tag with `RELEASE_TOKEN`, a user token, so the tag push starts `release-server.yml`, whose gate refuses a tag whose commit is not on `master`. For a second key, put the `archives` job and `images.yml`'s `build` job behind a GitHub environment that needs approval.
5. The first image push creates the two GHCR packages; check each package's visibility in its settings, and make it public if the images should be pulled without a login.

## Changes

Behaviour starts as a specification: each change gets a design spec in `docs/superpowers/specs/` and an implementation plan in `docs/superpowers/plans/`, written with the Superpowers skills (brainstorming, then writing-plans), before any code. The design lives in `docs/architecture/`. `docs/archive/openspec/` keeps the capability specs and the archived changes (proposal, design, tasks) of the earlier OpenSpec process, read-only.
