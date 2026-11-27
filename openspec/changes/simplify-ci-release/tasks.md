# Tasks

Commit messages start with `simplify-ci-release:`. Nothing here pushes, tags or publishes.

## 1. Local checks

- [ ] 1.1 Spec "Committed spec is current", scenario "Stale spec caught locally", and TEST-006 locally: add `api-breaking` to `make check` (D5). Verify: `make check` passes and its output shows the oasdiff verdict; with a hand-edited `api/openapi-3.0.yaml` it fails on the spec diff; `make api-breaking BASE=HEAD^1` passes on `master`'s history.

## 2. Images

- [ ] 2.1 Cross-compiling build stage (D4). Verify: `make image` and `make e2e` still pass (41/41), and a local multi-platform build of both targets for `linux/amd64,linux/arm64` succeeds (`podman build --platform linux/amd64,linux/arm64 --manifest …`), with `vulnfeed version` from the arm64 image's binary naming the four upstreams.

## 3. Release

- [ ] 3.1 `release.disable` template (D6). Verify: `make release-check` and `make release-snapshot` pass locally; `GITHUB_ACTIONS=true goreleaser check` reports the missing-remote error, showing the release pipe would run in Actions.

## 4. Workflow

- [ ] 4.1 Rewrite `ci.yml` to the seven jobs (D1 to D3). Verify: the YAML parses to exactly `lint`, `test`, `spec`, `breaking-change`, `secret-scan`, `images`, `release`; `test` needs `lint`; both publishing jobs need `test`, `spec`, `breaking-change` and `secret-scan` and run only on `v*` tags; no job starts a database or declares a service container; `breaking-change` has no `if:`; every `uses:` is pinned by SHA (the `pin-check` hook passes); no `${{ }}` event data appears in a `run:`; each check job's command passes locally (`make lint`, `go test ./...`, `go run ./cmd/vulnfeed spec && git diff --exit-code api/`, `make api-breaking`, `make secret-scan`).

## 5. Documentation

- [ ] 5.1 `CONTRIBUTING.md` (required checks `lint`, `test`, `spec`, `breaking-change`, `secret-scan`; releases by tag; run `make check` and `make e2e` before a pull request or a tag), `README.md` (published images and releases), `CLAUDE.md` (repo map row for CI). Verify: every command named runs.

## 6. Final checks

- [ ] 6.1 Lint, `go test ./...`, `make check`, `make e2e`, `openspec validate --all --strict`.

## Workflow follow-up

- Archive (syncing the `api-contract` delta); the hook scaffolds `sync-docs-simplify-ci-release` (the "CI/CD" paragraph and TEST-006's events, NFR-001, the phase 4 row, `06-ARCHITECTURE.md`).
