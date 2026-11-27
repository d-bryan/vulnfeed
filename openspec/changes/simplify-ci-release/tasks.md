# Tasks

Commit messages start with `simplify-ci-release:`. Nothing here pushes, tags or publishes.

## 1. Local checks

- [ ] 1.1 Spec "Committed spec is current" (TEST-005) and TEST-006: add `api-breaking` to `make check` (D4). Verify: `make check` passes and its output shows the oasdiff verdict; with a hand-edited `api/openapi-3.0.yaml` it fails on the spec diff.

## 2. Images

- [ ] 2.1 Cross-compiling build stage (D3). Verify: `make image` and `make e2e` still pass (41/41), and a local multi-platform build of both targets for `linux/amd64,linux/arm64` succeeds (`podman build --platform linux/amd64,linux/arm64 --manifest …`), with `vulnfeed version` from the arm64 image's binary naming the four upstreams.

## 3. Release

- [ ] 3.1 `release.disable` template (D5). Verify: `make release-check` and `make release-snapshot` pass locally; `GITHUB_ACTIONS=true goreleaser check` reports the missing-remote error, showing the release pipe would run in Actions.

## 4. Workflow

- [ ] 4.1 Rewrite `ci.yml` to the four jobs (D1, D2). Verify: the YAML parses to exactly `lint`, `test`, `images`, `release`, with `test` needing `lint` and both publishing jobs needing `test`; `make lint` passes as the `lint` job runs it; no job starts a database or a service container; every `uses:` is pinned by SHA (the `pin-check` hook passes); no `${{ }}` event data appears in a `run:`.

## 5. Documentation

- [ ] 5.1 `CONTRIBUTING.md` (required checks `lint` and `test`, releases by tag, run `make check` and `make e2e` before a pull request or a tag), `README.md` (published images and releases), `CLAUDE.md` (repo map row for CI, "CI fails on any diff" becomes `make check`). Verify: every command named runs.

## 6. Final checks

- [ ] 6.1 Lint, `go test ./...`, `make check`, `make e2e`, `openspec validate --all --strict`.

## Workflow follow-up

- Archive (syncing the `api-contract` delta); the hook scaffolds `sync-docs-simplify-ci-release` (TEST-005, TEST-006, the "CI/CD" paragraph, CON-006, NFR-001, the phase 4 row and gate, `06-ARCHITECTURE.md`).
