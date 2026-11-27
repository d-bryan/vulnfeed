# Design

## Context

- `ci.yml` on `master` (2026-11-27): jobs `lint`, `test`, `integration`, `e2e`, `spec`, `breaking-change`, `secret-scan`, `openspec`; triggers push to `staging`/`master`, pull requests into `staging`, `workflow_dispatch`; `permissions: contents: read`.
- Unit tests: no test file that uses testcontainers or `dbtest` lacks the `//go:build integration` tag (checked 2026-11-27), so `go test ./...` needs no database or container engine.
- `Dockerfile`: one `golang:1.27.4-trixie` build stage (pinned by index digest), then `ingest` (`debian:trixie-slim`, pinned `git` and `ca-certificates` packages) and `serve` (distroless), all base images pinned by index digest.
- `.goreleaser.yml`: six targets, archives, `checksums.txt`, `release: disable: true`.
- Actions, latest releases and their commits (`gh api repos/<r>/releases/latest`, `commits/<tag>`, 2026-11-27): `docker/login-action` v4.8.0 `8aa5831f…`, `docker/setup-qemu-action` v4.4.0 `99012661…`, `docker/setup-buildx-action` v4.4.1 `f87e5991…`, `docker/metadata-action` v6.2.0 `dc802804…`, `docker/build-push-action` v7.4.0 `c3c9e263…`; `actions/checkout` v7.0.1 and `actions/setup-go` v7.1.0 as pinned today. Inputs used below are in each README at that tag (`images`, `tags`, `flavor` with `latest=false`; `context`, `target`, `platforms`, `push`, `tags`, `labels`; `registry: ghcr.io` with `GITHUB_TOKEN`).
- goreleaser v2.20.3: `release.disable` allows templates (`customization/publish/scm/_index.md`); `isEnvSet "NAME"` is a template function (`customization/general/templates.md`).

## Goals / Non-Goals

**Goals:** CI runs no database; a version tag publishes multi-arch images and a GitHub release; every check removed from CI still runs locally.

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
  lint:      # every event: checkout, setup-go, go tool -modfile=tools/golangci-lint/go.mod golangci-lint run
  test:      # needs lint; checkout, setup-go, go test -race ./...
  images:    # needs test; if: startsWith(github.ref, 'refs/tags/v'); permissions packages: write
  release:   # needs test; same if; permissions contents: write
```

- `lint` runs first and `test` waits for it (`needs: lint`), so the publishing jobs, which need `test`, also run only on lint-clean code (owner decision O4). It is the golangci-lint step only; the old `lint` job's `go mod tidy -diff`, `go mod verify` and hook tests stay in `make check` (D4).

- `images` is a matrix over `{target: serve, image: vulnfeed}` and `{target: ingest, image: vulnfeed-ingest}`: QEMU, Buildx, GHCR login with `GITHUB_TOKEN`, metadata for `ghcr.io/${{ github.repository_owner }}/<image>` with `type=semver,pattern={{version}}` and `type=semver,pattern={{major}}.{{minor}}` and `flavor: latest=false` (the project never publishes `latest`), then build-push with `target`, `platforms: linux/amd64,linux/arm64`, `push: true`.
- `release`: checkout with `fetch-depth: 0` (goreleaser needs the tag and history), setup-go, `go tool -modfile=tools/goreleaser/go.mod goreleaser release --clean` with `GITHUB_TOKEN`. The `before` hook (`make licences`) runs on the runner, which has `make`.
- Job-level `permissions` raise only what each job needs; the workflow default stays `contents: read`. No event data is interpolated into `run:`.
- The concurrency group stays, but a tag run is never cancelled (`cancel-in-progress` only for branches and pull requests), so a release is not cut half-way.

### D2. Publishing on version tags only (owner decision O1)

A tag `vX.Y.Z` runs `lint`, `test`, then both publishing jobs. Ordinary pushes and pull requests run `lint` and `test` only. Not chosen: images on every `master` push.

### D3. amd64 and arm64 images (owner decision O2)

The build stage becomes `FROM --platform=$BUILDPLATFORM golang… AS build` and compiles with `GOOS=$TARGETOS GOARCH=$TARGETARCH` (BuildKit's automatic platform arguments), so Go cross-compiles natively. The runtime stages stay per platform: the base images are multi-arch indexes pinned by digest, and only `ingest`'s `apt-get install` runs under QEMU for arm64. `make licences` runs on the build platform; the module set is the same for both Linux targets. A local `make image` or compose build is unchanged (build and target platform are the same).

### D4. The dropped checks stay local (owner decision O3)

`make check` gains `api-breaking`, so TEST-006 runs there against `master` (on `master` itself it compares with itself and passes). `make check` then covers lint (also in CI), unit (also in CI) and hook tests, the spec diff (TEST-005), TEST-006, tidiness, OpenSpec validation and the secret scan. `make test-integration` and `make e2e` stay manual. The `api-contract` requirement "Committed spec is current" moves from CI to `make check` (spec delta).

### D5. goreleaser publishes from CI

`release.disable: '{{ if isEnvSet "GITHUB_ACTIONS" }}false{{ else }}true{{ end }}'`: locally (no remote) `make release-check` and `make release-snapshot` still pass and publish nothing; in Actions the release is created. Verified by `make release-check` locally and, for the CI branch, by `goreleaser check` with `GITHUB_ACTIONS=true` set (it then needs a remote, so the expected local result is the "no remote" error, recorded in the task).

### D6. Branch protection

The required checks become `lint` and `test` for `staging` and `master` (`CONTRIBUTING.md`); a promotion still reuses `staging`'s push-run checks (`add-staging-branch-flow` O4). Pushing tags is the owner's action.

## Risks / Trade-offs

- [The spec diff, TEST-006, tidiness and the secret scan are no longer enforced on GitHub] → They run in `make check` and the pre-commit hook; a contributor who skips them is caught only in review. Accepted by the owner (O3).
- [The images are not exercised before publishing (no e2e in CI)] → Run `make e2e` before tagging; the README and `CONTRIBUTING.md` say so.
- [The multi-arch build has never run] → Its first run is the first tag; a local `docker buildx` or `podman build --platform` run is a task.

## Owner decisions

Taken 2026-11-27: O1 publish on version tags only; O2 amd64 and arm64 images; O3 dropped checks stay local in `make check`, with `api-breaking` added; O4 (after the first plan) lint back in CI, as its own job before `test`.

CON-006 holds (branch flow unchanged). TEST-005 and TEST-006 change from CI to local (recorded for the doc follow-up). No ADR is touched.

## Open Questions

- None.
