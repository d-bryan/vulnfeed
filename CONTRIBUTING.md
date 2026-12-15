# Contributing

This file covers what every component shares. Each component's `CONTRIBUTING.md` adds what is specific to it: [`server/`](server/CONTRIBUTING.md), [`web/`](web/CONTRIBUTING.md), [`deploy/`](deploy/CONTRIBUTING.md). The SDK and the docs site keep their contributor notes in [`sdk/README.md`](sdk/README.md) and [`docs/README.md`](docs/README.md).

## Branches

```
feature/<name> --PR, merge commit--> master
               (every check)         (protected; every release is cut from here)
```

- Start every branch from `master` as `feature/<name>`, and open its pull request into `master`. Only `feature/<name>` branches and Dependabot's `dependabot/...` branches merge into `master`; a version pull request is a `feature/<name>` branch like any other; the branch check in ci's `repo` job (`scripts/branch-check.sh`) fails any other head.
- Merge with a merge commit, never a squash or a rebase, so the branch's commits, and the checks recorded on them, reach `master` unchanged.
- Nothing is pushed to `master` directly. The owner pushes, tags and releases.

## Commits

Conventional Commits with a scope and the task ID in parentheses, and a body that says why:

```
fix(sdk): keep empty pages from ending pagination early (SDK-13)
```

Scopes are the component (`server`, `sdk`, `web`, `deploy`, `docs`), a part of it (`go`, `charts`), or `monorepo` for root files. Keep commits small; a move (`git mv`) and a content change go in separate commits so `git log --follow` and blame keep working, and generated output goes in its own commit after the change that caused it. Release tooling reads these subjects, so a breaking change carries a `!` (`feat(server)!: ...`).

## Before the first commit

```sh
mise trust && mise install
mise run git-hooks
```

`mise install` sets up every pinned tool (shared ones in the root `mise.toml`, the rest in each component's). `mise run git-hooks` points git at `.githooks/`, whose `pre-commit` hook checks what you stage, in seconds: a secret scan of the staged diff (gitleaks; reviewed false positives go in the root `.gitleaksignore`, with the rule in its header), the format of staged Go files in `server/` and `sdk/tools/sdktool/` (each module's pinned golangci-lint), and `go mod tidy -diff` when `server/go.mod` or `server/go.sum` is staged.

## Checks

Run the checks of every component your change touches, and of every component downstream of it (next section), before opening a pull request:

| Component | Command |
|---|---|
| all | `mise run check` (each component's check; `--jobs 1` if Podman contends), or `make check` from the root (after the install steps below; `make <target>-<component>` reaches any component target) |
| server | `make -C server check` |
| sdk | `make -C sdk check` |
| web | `make -C web install check` |
| deploy | `make -C deploy tools check` |
| docs | `pnpm -C docs install --frozen-lockfile && make -C docs test lint build test-site` |
| root | `mise run toolchain-check`, `bash .claude/hooks/test/run.sh` |

`make -C server secret-scan` scans the whole repository history.

On GitHub, `ci.yml` is the one CI workflow (it also runs on a release tag, called by `release.yml`), and `ci-ok` is the one required check (ADR-M009). Every pull request and every push to `master` runs every check, whatever changed, all in parallel:

| Job | Checks |
|---|---|
| `repo` | branch rule, pins, one version per tool, one version for every component (`scripts/version-check.sh`; on a release tag also that the tag is `v` plus `VERSION` and its commit is on `master`), root script tests, shellcheck, `goreleaser check`, actionlint, the secret scan |
| `server-lint`, `server-test`, `server-checks` | lint; unit tests; generated files, tidy modules and breaking API changes |
| `sdk-checks`, `sdk-languages`, `sdk-docs` | spec, generator and tooling; each language's build, unit and contract tests; scenario coverage, API references, the compatibility table and the version rules |
| `web`, `deploy` | each component's `make check` |
| `integration-sdk`, `integration-web` | the server's images start, then every SDK against a real server; web's nginx settings, then every screen through nginx to the same server, and that the images read the pinned demo data image |
| `package` | everything a release contains, built as a GoReleaser snapshot with nothing published (`make package`); the working tree must be unchanged afterwards, and `scripts/check-package.sh` holds `dist/` to the release's asset list |
| `ci-ok` | passes only when every job above succeeded |
| `docs` | last, after `ci-ok`: builds and checks the docs site, and deploys it on `master`; a failure blocks nothing |

A new push to a pull request cancels the run it supersedes. A run on `master` is never cancelled; `make release` asks for its `ci-ok` before it tags.

A breaking API change needs a major `info.version` increase (below 1.0.0, the minor): `make -C server api-breaking`, in `server-checks`.

Some checks run only locally because CI never starts the stacks they need: the server's `make test-integration` and `make e2e`, the charts' `make e2e`, and the docs' `make examples-check`. Run them when your change reaches what they cover. The SDK's and web's `make test-integration` also run in CI, as `integration-sdk` and `integration-web`, on data the server's own load code generates.

## Changing an interface between components

One pull request changes the contract and everything built from it. If you change the API (a handler, DTO, route, parameter or error shape), regenerate the spec (`make -C server spec`), regenerate and test the SDKs, and type-check and test the web client, all in the same pull request. The docs site reads the change when it is next built (ADR-M007). Config keys, ports, image names, the TypeScript SDK's exports, web's nginx contract and toolchain versions have their own rows; [`CLAUDE.md`](CLAUDE.md) lists them. Work that crosses components gets one spec and one plan in [`design/`](design/README.md).

## Pins

Pin everything, as each component did before the monorepo:

- GitHub Actions by full commit SHA (a trailing `# vX.Y.Z` comment is welcome), never a tag.
- Container images by `@sha256:` digest of the multi-platform index. The exceptions are a `localhost/` image built locally, and the three images this repository publishes, exactly `ghcr.io/d-bryan/vulnfeed`, `ghcr.io/d-bryan/vulnfeed-ingest` and `ghcr.io/d-bryan/vulnfeed-client`, when the tag equals the root `VERSION`: they need no digest in the repository, because a digest does not exist until the release builds the image (ADR-M009). The released charts carry digests. `vulnfeed-data`, with its own version, stays pinned by digest.
- No `:latest` tag and no `-latest` runner anywhere.
- Tools at exact versions: `mise.toml` for toolchains, a `go.mod` per Go tool (`go tool -modfile=...`), `sdk/tools/versions.env` for the SDK's generator images. `mise run toolchain-check` fails when two pins of one tool disagree.

The pin-check hook (`.claude/hooks/pin-check.sh`) and each component's pin checks enforce this.

## Releases

The whole repository has one version, the number in the root file `VERSION`, and one release: the server, the five SDKs, the web client and both charts. Its tag is `vX.Y.Z`, with `sdk/go/vX.Y.Z` beside it for the Go module. The first version is 0.4.0 (ADR-M009). The older tags `sdk/v*`, `web/v*` and `charts/v*`, and the server's `v0.1.0` to `v0.1.3` (the server never had a `server/v*` tag), are the releases before 0.4.0 and stay as they are.

To release, the owner runs three steps:

1. Run `git fetch --tags origin` and have a container engine running (Podman by default, or `ENGINE=docker`), then `make version VERSION=X.Y.Z`. `make release` pushes the tags without creating them in your clone, so without the fetch your clone lacks the last release's tag: the changelog is then drafted from an older release, and the SDK's version rules compare with that older release too. The engine is for the SDK generators the command runs. `make version` writes the version everywhere (`VERSION`, the SDKs, web, both charts, the image tags) and drafts the `CHANGELOG.md` section from the commit subjects since the last release. Edit that section.
2. Open a pull request from a `feature/<name>` branch, and merge it once `ci-ok` passes.
3. `make release` checks that the checkout is a clean `master` equal to `origin/master`, that `scripts/version-check.sh` passes, that the tags do not exist and that `ci-ok` passed on the commit. Then it pushes `vX.Y.Z` and `sdk/go/vX.Y.Z` together. Only the owner runs it; agents never do.

The tag starts `release.yml`, whose stages each need the one before: every check on the tagged commit, the images (`linux/amd64` and `linux/arm64`, tagged `X.Y.Z`, never `latest`), the GitHub Release with every package, the charts in `oci://ghcr.io/d-bryan/charts`, and the docs site. `make package` builds the same packages with nothing published, and the `package` job of `ci.yml` runs it on every pull request. Release the version directly after merging its pull request: until the release finishes, the compose files and charts on `master` name images that do not exist yet.

When a release fails:

- Re-run the failed jobs, never all jobs. Finished stages are not repeated. Re-running all jobs would rebuild the images and move the version's tags.
- If an upload failed halfway, delete the leftover draft release on GitHub by hand, then re-run the failed jobs.
- If the checks fail, nothing is published. Fix the cause and release the next patch version.
- If only the docs stage fails, the release is complete. Fix the site in a pull request.
- A bad release is never replaced and a tag is never moved: the next patch version fixes it. The Go module's tag may already be public (and Go's proxy keeps it), which is one more reason.

The demo data image has its own version and is not part of a release. Publish it with `data-demo.yml` when the data schema changes or the data should be refreshed: see [`server/deploy/README.md`](server/deploy/README.md#demo-data-image). On a schema change, run it first and put the new digest in the version pull request.

The Go SDK's lock needs no refresh after a release: `spec-intake` takes the version for `sdk/spec/spec.lock` from the root `VERSION`, not from a tag, so the lock is the same before and after the tag exists (SDK ADR-0028). Regenerate with `make -C sdk spec-intake generate docs compat` when `VERSION` or the server's spec files change.

The docs site is not part of the release's packages. Each push to `master` deploys it once every other check has passed (`docs.yml`, called by `ci.yml`), and a release deploys it as its last stage. To deploy by hand: `gh workflow run docs.yml --ref master`.

`go install` of a server release by version does not work, because Go would need a `server/vX.Y.Z` tag. Install the server from the archives or the images.

Each component's `CONTRIBUTING.md` adds its own notes. The component changelogs `sdk/CHANGELOG.md` and `web/CHANGELOG.md` stop at 0.4.0: the history from then on is the root [`CHANGELOG.md`](CHANGELOG.md).
