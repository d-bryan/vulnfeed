---
paths:
  - ".github/**"
  - ".githooks/**"
  - "server/scripts/*version*.sh"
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

CI never starts a database (`simplify-ci-release`). The model is ADR-M009. The monorepo's `ci.yml` runs on every pull request into `master` and every push to `master`; branch protection requires `ci-ok` alone.

- Every run of `ci.yml` runs every job, in parallel; there is no path filter. `ci-ok` passes only when each of them succeeded (a skipped or cancelled job fails it), so a new job also goes in its `needs:`. A pull request's new push cancels its older run; a run on `master` is never cancelled. `docs` calls `docs.yml` after `ci-ok`: it builds and checks the docs site on every run and deploys it from `master`, and blocks nothing.
- `repo`: branch rule, toolchain and pin checks, every `scripts/*.test.sh`, shellcheck, actionlint over every workflow, and the gitleaks scan over every commit.
- The server's jobs: `server-lint`; `server-test` (unit tests); `server-checks` (spec drift (TEST-005), then `make sqlc-check tidy version-test export-test image-targets-test`, then `make api-breaking` (TEST-006) against the pull request's merge base or, on a push, where `master` was before it). `integration-sdk` builds both images (`make image ENGINE=docker`) and runs `version` in each.
- Pull requests come from `feature/<name>` branches and merge with a merge commit, so the checks recorded on the branch's commits reach `master` unchanged.
- Releases (ADR-M009): one version for the whole repository, the root `VERSION`, and one tag `vX.Y.Z`, which `make release` pushes from the owner's machine (with `sdk/go/vX.Y.Z`); no workflow creates a tag and no agent runs it. The tag starts `release.yml`, whose stages each need the one before: `ci` (`ci.yml` on the tagged commit; its `repo` job also checks that the tag is `v` plus `VERSION` and that the commit is on `master`), `images`, `release`, `charts`, `docs`. Then:
  - `images`: serve and ingest (`server/Dockerfile`) and the client (`web/Dockerfile`), `linux/amd64` and `linux/arm64`, pushed to GHCR as `X.Y.Z`; never `latest`. The data image is not built here: its context is an export, which a checkout never has;
  - `release`: GoReleaser (`.goreleaser.yaml` at the root) builds the server archives and `checksums.txt` and creates the GitHub Release with every package. `make package` does the same as a snapshot with nothing published, and the `package` job of `ci.yml` runs it on every pull request;
  - `charts`: both charts pushed to `oci://ghcr.io/d-bryan/charts`, packaged from a copy in which the image references of `vulnfeed` and `vulnfeed-client` carry the digests the `images` stage pushed (the charts do not name `vulnfeed-ingest`, which only the compose files use).
- When a release fails, re-run the failed jobs, never all jobs (that would rebuild the images and move the version's tags); delete a draft release an upload left behind; a bad release is fixed by the next patch version (root `CONTRIBUTING.md`).
- `data-demo.yml` (SRV-05) is manual only (`workflow_dispatch`, run from `master`; the input `version` is `X.Y.Z`): it checks free disk (10 GiB), builds the ingest image from that commit, exports `DEMO_SYNC`, and pushes `vulnfeed-data:X.Y.Z-demo` for amd64 and arm64. No release is needed first. Publishing third-party data stays the owner's call.
- Two integration suites run in CI as jobs of `ci.yml` (ADR-0028): `integration-sdk` (`make -C sdk build test-integration ENGINE=docker`) and `integration-web` (`make -C web test-integration PODMAN=docker`, after web's `make nginx-test`). Both build the server image from the checkout and run on data its own load code generates, and `ci-ok` fails if either fails. The server's own integration tests and e2e, the charts' e2e and the docs' examples run only locally.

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
