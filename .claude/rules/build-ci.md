---
paths:
  - ".github/**"
  - ".githooks/**"
  - "server/scripts/release-*.sh"
  - ".gitleaksignore"
  - "server/.golangci.yml"
  - "server/tools/**"
  - "server/CONTRIBUTING.md"
---

# Tools, CI, release and licences

Loaded when you touch CI, git hooks, release, lint or tool-module files.

## Tool modules

Every tool has its own module file and runs as `go tool -modfile=tools/<name>/go.mod <name>` from `server/`, or `go -C server tool -modfile=tools/<name>/go.mod <name>` from the monorepo root (`-modfile` needs a `go.mod` in the working directory; DEV-21) (`tools/README.md`; `uniform-tool-modules`):

| Tool | Version | Module dir | Used by |
| --- | --- | --- | --- |
| golangci-lint | v2.15.0 | `tools/golangci-lint/` | lint, and the `go-fmt` hook |
| gopls | v0.24.0 | `tools/gopls/` | the LSP plugin |
| gitleaks | v8.30.1 | `tools/gitleaks/` | `make secret-scan` |
| oasdiff | v1.41.0 | `tools/oasdiff/` | TEST-006 |
| go-licenses | v2.0.1 | `tools/go-licenses/` | `make licences` |
| sqlc | v1.31.1 | `tools/sqlc/` | `make sqlc`, `make sqlc-check` |

Never put a tool in the main `go.mod`. The tools do not build in one graph: gopls breaks on golangci-lint's `golang.org/x/tools`, and gitleaks on its `charmbracelet` libraries. A tool there would also change the modules compiled into the binary.

## `.golangci.yml`

- depguard holds the module boundaries: per-module `source-*` rules; `shared` for non-test files under `internal/` outside `internal/source`; and `cmd`.
- forbidigo bans every package-level `viper.*` identifier except `viper.New`.

## CI (the root `.github/workflows/`)

CI never starts a database (`simplify-ci-release`). The model is ADR-M008. The monorepo's `ci.yml` runs on every pull request into `master` and every push to `master`; branch protection requires `ci-ok` alone.

- A pull request runs only what it affects (`scripts/ci-paths.sh` against its base, ADR-M005), plus `repo-checks` (branch rule, toolchain and pin checks, every `scripts/*.test.sh`, shellcheck, actionlint over every workflow, and the gitleaks scan over every commit). A push to `master` runs every component but docs (`--all`), once per commit and never cancelled. A pull request checks the docs site only when its own inputs change; `docs-pages.yml` builds it from `master` daily.
- `server.yml` (reusable, `working-directory: server`) runs five independent jobs: `lint`; `test` (unit tests); `checks` (spec drift (TEST-005), then `make sqlc-check tidy release-test export-test image-targets-test`); `history` (TEST-006 against the pull request's merge base or, on a push, where `master` was before it, then `scripts/contract-breaking.sh`: a breaking change needs a `!` commit and, on a pull request, the `breaking-api` label, read live, so add the label and re-run the failed `server / history` job); and `image` (`make image ENGINE=docker`, then `version` in both images).
- Pull requests come from `feature/<name>` branches and merge with a merge commit, so the checks recorded on the branch's commits reach `master` unchanged.
- Releases (ADR-M003, ADR-M008): release-please opens the server release pull request; merging it creates the tag `server/vX.Y.Z` and the GitHub Release with `RELEASE_TOKEN`, and that tag push starts `release-server.yml`. Its gate (`release-gate.yml`) checks the tag and waits for `ci-ok` on the tagged `master` commit, so no suite runs again. Then:
  - `images` (`images.yml`): serve and ingest, `linux/amd64` and `linux/arm64`, pushed to GHCR as `X.Y.Z`, and `X.Y` only for the newest release of that minor; never `latest`. `fail-fast` is off. For the newest release it then runs `scripts/bump-images.sh` and opens the pin bump pull request (`scripts/open-bump-pr.sh`). The data image is not built here: its context is an export, which a checkout never has;
  - `archives`: `scripts/release-archives.sh` (D3 (c), replacing GoReleaser) builds the tar.gz/zip archives and `checksums.txt` and attaches them to the release.
- `images.yml` dispatched by hand from `master` with an existing tag rebuilds that release's images alone; it touches no archive, chart or GitHub Release. Only a tag whose commit has a passing `master` `ci-ok` can be rebuilt, so only tags released after ADR-M008: `web/v0.1.0`, `web/v0.1.1` and the older `v0.1.x` tags cannot.
- `data-demo.yml` (SRV-05) is manual only (`workflow_dispatch` with a `server/vX.Y.Z` tag): it checks free disk (10 GiB), exports `DEMO_SYNC` with that release's published ingest image, and pushes `vulnfeed-data:X.Y.Z-demo` for amd64 and arm64. Publishing third-party data stays the owner's call per release.
- Two integration suites run in CI as jobs of `ci.yml` (ADR-0028): `integration-sdk` (`make -C sdk build test-integration ENGINE=docker`, when `server` or `sdk` is true) and `integration-web` (`make -C web test-integration PODMAN=docker`, when `server`, `sdk` or `web` is true). Both build the server image from the checkout and run on data its own load code generates, and `ci-ok` fails if either fails. The server's own integration tests and e2e, the charts' e2e and the docs' examples run only locally. The component workflows' integration checks are the server image smoke run, web's nginx test and the SDK contract tests against Prism.

## Git hooks and contributing

- `.githooks/pre-commit`, enabled per clone by `mise run git-hooks` (`core.hooksPath`), runs:
  - gitleaks on the staged diff;
  - the format check on staged Go files;
  - `go mod tidy -diff` when `go.mod` or `go.sum` is staged.
- `CONTRIBUTING.md` holds the branch flow (`feature/<name>` into `master`; owner, 2026-12-10) and the GitHub settings the owner applies (from `add-staging-branch-flow` D1 to D6, less its `staging` step).
- `.gitleaksignore` lists reviewed false positives of `make secret-scan`: one `#` reason line and one fingerprint each. The triage rule is in its header: a real credential is rotated, never listed (`add-secret-scan` D4, D6). The file has been empty since the first full-history scan (2026-11-27) found nothing.

## Licences (CON-004)

`make licences` writes into `build/licences/`, which is generated and never committed (`untrack-spikes-generate-licences`).

- go-licenses saves the licence of every module linked into `vulnfeed`, except our own, into `build/licences/<module path>/`.
- It fails on a licence it cannot classify.
- log15's Apache-2.0 short notice is the one exception: it is left out of the classifier and copied as is (owner decision O5).

The images carry the result (see the deploy rules).
