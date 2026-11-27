# Design

## Context

- `ci.yml` on `master` (2026-11-27): jobs `lint` (golangci-lint, `go mod tidy -diff`, `go mod verify`, hook tests), `test`, `integration`, `e2e`, `spec`, `breaking-change` (skipped on pushes to `master`), `secret-scan`, `openspec`; triggers push to `staging`/`master`, pull requests into `staging`, `workflow_dispatch`; `permissions: contents: read`.
- No database needed by: the unit tests (no test file using testcontainers or `dbtest` lacks the `//go:build integration` tag, checked 2026-11-27); `vulnfeed spec` (`service-cli`, "Spec writes the contract without a database"); oasdiff (two files); gitleaks (the git history). `integration` and `e2e` start PostgreSQL.
- `Dockerfile`: one `golang:1.27.4-trixie` build stage, then `ingest` (`debian:trixie-slim`, pinned `git` and `ca-certificates`) and `serve` (distroless); base images pinned by index digest.
- `.goreleaser.yml`: six targets, archives, `checksums.txt`, `release: disable: true`.
- Actions, latest releases and commits (`gh api repos/<r>/releases/latest`, `commits/<tag>`, 2026-11-27): `docker/login-action` v4.8.0 `8aa5831f…`, `docker/setup-qemu-action` v4.4.0 `99012661…`, `docker/setup-buildx-action` v4.4.1 `f87e5991…`, `docker/metadata-action` v6.2.0 `dc802804…`, `docker/build-push-action` v7.4.0 `c3c9e263…`; `actions/checkout` v7.0.1 and `actions/setup-go` v7.1.0 as pinned today. Inputs used below are in each README at that tag (`images`, `tags`, `flavor` with `latest=false`; `context`, `target`, `platforms`, `push`, `tags`, `labels`; `registry: ghcr.io` with `GITHUB_TOKEN`).
- goreleaser v2.20.3: `release.disable` allows templates (`customization/publish/scm/_index.md`); `isEnvSet "NAME"` is a template function (`customization/general/templates.md`).
- GitHub Actions: a job whose `needs` dependency was skipped is itself skipped unless its `if:` says otherwise; so a check that skips on tags would block publishing.

## Goals / Non-Goals

**Goals:** CI runs no database; every database-free check runs on every event; a version tag publishes multi-arch images and a GitHub release only after every check passes; the checks removed from CI still run locally.

**Non-Goals:** signing, SBOMs, publishing on ordinary pushes.

## Decisions

### D1. Workflow

```yaml
on:
  push:
    branches: [staging, master]
    tags: ["v*"]
  pull_request:
    branches: [staging]
  workflow_dispatch:
permissions:
  contents: read
jobs:
  lint:             # golangci-lint (tools/golangci-lint/go.mod)
  test:             # needs lint; go test -race ./...
  spec:             # TEST-005: go run ./cmd/vulnfeed spec; git diff --exit-code api/
  breaking-change:  # TEST-006: make api-breaking BASE=<D3>; fetch-depth 0
  secret-scan:      # make secret-scan; fetch-depth 0
  images:           # needs [test, spec, breaking-change, secret-scan]; tags only; packages: write
  release:          # needs [test, spec, breaking-change, secret-scan]; tags only; contents: write
```

- `test` waits for `lint` (owner decision O4); `spec`, `breaking-change` and `secret-scan` run beside `lint` (O5). The publishing jobs need `test` (so also `lint`) and the three checks, so nothing is published unless every check passed.
- `images` is a matrix over `{target: serve, image: vulnfeed}` and `{target: ingest, image: vulnfeed-ingest}`: QEMU, Buildx, GHCR login with `GITHUB_TOKEN`, metadata for `ghcr.io/${{ github.repository_owner }}/<image>` with `type=semver,pattern={{version}}`, `type=semver,pattern={{major}}.{{minor}}` and `flavor: latest=false`, then build-push with `target`, `platforms: linux/amd64,linux/arm64`, `push: true`.
- `release`: checkout with `fetch-depth: 0`, setup-go, `go tool -modfile=tools/goreleaser/go.mod goreleaser release --clean` with `GITHUB_TOKEN`; the `before` hook (`make licences`) runs on the runner.
- Job-level `permissions` raise only what a job needs; no event data is interpolated into a `run:` (the base branch reaches `make` through `env:`).
- The concurrency group stays; `cancel-in-progress` is false for tag runs, so a release is never cut half-way.

### D2. Publishing on version tags only (owner decision O1)

A tag `vX.Y.Z` runs every check, then both publishing jobs. Ordinary pushes and pull requests run the five checks only.

Added at apply, after the automated security review of task 4.1 flagged that any `v*` tag, and a manual run on a tag, could publish: the publishing jobs run only for `github.event_name == 'push'` on a `v*` tag, and both need a `tag-on-master` job that fails unless the tagged commit is an ancestor of `origin/master` (`git merge-base --is-ancestor`). Restricting who may create `v*` tags (a tag ruleset) and an approval environment for the publishing jobs are GitHub settings, listed for the owner in `CONTRIBUTING.md`. This enforces what D2 already meant (a release is a tag on `master`); no owner decision was needed.

### D3. `breaking-change` on every event (owner decision O5)

Base: a pull request's `origin/<base_ref>`; a push to `staging`, `origin/master` (what a promotion would change); a push to `master` or a tag, `HEAD^1`, the previous `master` commit (a promotion's merge commit's first parent), so the job never skips and never blocks publishing. `HEAD^1` reaches `make api-breaking` as `BASE`; a base without the file passes.

### D4. amd64 and arm64 images (owner decision O2)

The build stage becomes `FROM --platform=$BUILDPLATFORM golang… AS build` and compiles with `GOOS=$TARGETOS GOARCH=$TARGETARCH` (BuildKit's automatic platform arguments), so Go cross-compiles natively; the runtime stages stay per platform on multi-arch base indexes pinned by digest, and only `ingest`'s `apt-get install` runs under QEMU. `make licences` runs on the build platform; the module set is the same for both Linux targets. Local `make image` and compose builds are unchanged.

### D5. Checks that stay local (owner decision O3)

`integration` and `e2e` start PostgreSQL, so they stay `make test-integration` and `make e2e`. `openspec` validation, `go mod tidy -diff`, `go mod verify`'s purpose and the hook tests stay in `make check`, which also gains `api-breaking` (against `master`; on `master` itself it compares with itself and passes).

### D6. goreleaser publishes from CI

`release.disable: '{{ if isEnvSet "GITHUB_ACTIONS" }}false{{ else }}true{{ end }}'`: locally `make release-check` and `make release-snapshot` still pass and publish nothing; in Actions the release is created.

### D7. Branch protection

The required checks become `lint`, `test`, `spec`, `breaking-change` and `secret-scan` for `staging` and `master` (`CONTRIBUTING.md`); a promotion still reuses `staging`'s push-run checks (`add-staging-branch-flow` O4). Pushing tags is the owner's action.

## Risks / Trade-offs

- [The images are not exercised before publishing (no e2e in CI)] → Run `make e2e` before tagging; `CONTRIBUTING.md` and the README say so.
- [OpenSpec validation and tidiness are no longer enforced on GitHub] → `make check` and review.
- [The multi-arch build has never run] → A local multi-platform build is a task; the first tag is its first CI run.

## Owner decisions

Taken 2026-11-27: O1 publish on version tags only; O2 amd64 and arm64 images; O3 checks that need a database, and the rest of the old `lint` job and `openspec`, stay local in `make check`, which gains `api-breaking`; O4 lint in CI, before `test`; O5 TEST-005, TEST-006 and the secret scan back in CI, as none needs a live database.

CON-006 holds. No ADR is touched.

## Open Questions

- None.
