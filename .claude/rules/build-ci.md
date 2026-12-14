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

CI never starts a database (`simplify-ci-release`). The monorepo's `ci.yml` calls `server.yml` when `scripts/ci-paths.sh` says a change affects the server (ADR-M005); branch protection requires `ci-ok` and `branch-flow`.

- `server.yml` (reusable, `working-directory: server`) runs `lint`, then `test` (unit tests), plus `spec` (TEST-005), `sqlc` (`make sqlc-check`: the committed `sqlitedb` code matches the pinned sqlc and no generated file is untracked), `breaking-change` (TEST-006) and `secret-scan` (from the repository root, over the whole history).
- A contract change also runs `contract.yml` (spec drift, the breaking gate with the `breaking-api` label, SDK regeneration, web, docs).
- Pull requests come from `feature/<name>` branches and merge with a merge commit, so the checks recorded on the branch's commits reach `master` unchanged.
- Releases (ADR-M003): release-please opens the server release pull request; merging it creates the tag `server/vX.Y.Z` and the GitHub Release, and `release.yml` calls `release-server.yml`, which runs `server.yml` again, checks the tagged commit is on `master` (`tag-on-master`), then:
  - `images`: serve and ingest, `linux/amd64` and `linux/arm64`, pushed to GHCR with version and minor tags (the stripped version), never `latest`. `fail-fast` is off. The data image is not built here: its context is an export, which a checkout never has;
  - `archives`: `scripts/release-archives.sh` (D3 (c), replacing GoReleaser) builds the tar.gz/zip archives and `checksums.txt` and attaches them to the release.
  - Then `release.yml` runs `scripts/bump-images.sh server <version>` and opens the pin bump pull request.
- `data-demo.yml` (SRV-05) is manual only (`workflow_dispatch` with a `server/vX.Y.Z` tag): it checks free disk (10 GiB), exports `DEMO_SYNC` with that release's published ingest image, and pushes `vulnfeed-data:X.Y.Z-demo` for amd64 and arm64. Publishing third-party data stays the owner's call per release.
- Integration tests and e2e run only locally.

## Git hooks and contributing

- `.githooks/pre-commit`, enabled per clone by `make git-hooks` (`core.hooksPath`), runs:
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
