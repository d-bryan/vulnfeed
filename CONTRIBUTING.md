# Contributing

This file covers what every component shares. Each component's `CONTRIBUTING.md` adds what is specific to it: [`server/`](server/CONTRIBUTING.md), [`web/`](web/CONTRIBUTING.md), [`deploy/`](deploy/CONTRIBUTING.md). The SDK and the docs site keep their contributor notes in [`sdk/README.md`](sdk/README.md) and [`docs/README.md`](docs/README.md).

## Branches

```
feature/<name> --PR, merge commit--> master
               (every check)         (protected; each component releases from here)
```

- Start every branch from `master` as `feature/<name>`, and open its pull request into `master`. Only `feature/<name>` branches, Dependabot's `dependabot/...` branches and release-please's release branches merge into `master`; the branch check in ci's `repo` job (`scripts/branch-check.sh`) fails any other head.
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

On GitHub, `ci.yml` is the one CI workflow (`release-please.yml` also runs on pushes to `master`), and `ci-ok` is the one required check (ADR-M009). Every pull request and every push to `master` runs every check, whatever changed, all in parallel:

| Job | Checks |
|---|---|
| `repo` | branch rule, pins, one version per tool, root script tests, shellcheck, actionlint, the secret scan |
| `server-lint`, `server-test`, `server-checks` | lint; unit tests; generated files, tidy modules and breaking API changes |
| `sdk-checks`, `sdk-languages`, `sdk-docs` | spec, generator and tooling; each language's build, unit and contract tests; API references and release files |
| `web`, `deploy` | each component's `make check` |
| `integration-sdk`, `integration-web` | the server's images start, then every SDK against a real server; web's nginx settings, then every screen through nginx to the same server |
| `ci-ok` | passes only when every job above succeeded |
| `docs` | last, after `ci-ok`: builds and checks the docs site, and deploys it on `master`; a failure blocks nothing |

A new push to a pull request cancels the run it supersedes. A run on `master` is never cancelled; the releases wait for its `ci-ok`.

A breaking API change needs a major `info.version` increase (below 1.0.0, the minor): `make -C server api-breaking`, in `server-checks`. Mark its commit with a `!`, which the release tooling reads.

Some checks run only locally because CI never starts the stacks they need: the server's `make test-integration` and `make e2e`, the charts' `make e2e`, and the docs' `make examples-check`. Run them when your change reaches what they cover. The SDK's and web's `make test-integration` also run in CI, as `integration-sdk` and `integration-web`, on data the server's own load code generates.

## Changing an interface between components

One pull request changes the contract and everything built from it. If you change the API (a handler, DTO, route, parameter or error shape), regenerate the spec (`make -C server spec`), regenerate and test the SDKs, and type-check and test the web client, all in the same pull request. The docs site reads the change when it is next built (ADR-M007). Config keys, ports, image names, the TypeScript SDK's exports, web's nginx contract and toolchain versions have their own rows; [`CLAUDE.md`](CLAUDE.md) lists them. Work that crosses components gets one spec and one plan in [`design/`](design/README.md).

## Pins

Pin everything, as each component did before the monorepo:

- GitHub Actions by full commit SHA (a trailing `# vX.Y.Z` comment is welcome), never a tag.
- Container images by `@sha256:` digest of the multi-platform index; the only exception is a `localhost/` image built locally.
- No `:latest` tag and no `-latest` runner anywhere.
- Tools at exact versions: `mise.toml` for toolchains, a `go.mod` per Go tool (`go tool -modfile=...`), `sdk/tools/versions.env` for the SDK's generator images. `mise run toolchain-check` fails when two pins of one tool disagree.

The pin-check hook (`.claude/hooks/pin-check.sh`) and each component's pin checks enforce this.

## Releases

Each releasable component has its own version and tag namespace: `server/vX.Y.Z`, `sdk/vX.Y.Z` (plus `sdk/go/vX.Y.Z` for the Go module), `web/vX.Y.Z`, `charts/vX.Y.Z`. Tags `v0.1.0` to `v0.1.3` are the server's releases from before the monorepo.

- release-please opens one release pull request per component. Merging it creates the component's tag and GitHub Release, and the tag push starts that component's `release-<component>.yml` (ADR-M003, ADR-M008; ADR-M009 replaces this flow once `release.yml` exists).
- Each release first runs `release-gate.yml`: the tag must be on `master` and agree with the manifest (and the package or chart versions), and the release waits for `ci-ok` on the tagged commit, so no suite runs again. Then the server publishes its images and archives, web its image, the charts their OCI packages, and the SDK the `sdk/go/vX.Y.Z` tag. The newest server or web release also opens the pull request that pins its images in `deploy/`.
- To rebuild the images of an existing server or web release alone, dispatch `images.yml` from `master` with the tag: `gh workflow run images.yml --ref master -f tag=server/vX.Y.Z`. It pushes `X.Y.Z` (and `X.Y` if that release is the newest of its minor), and touches no archive, chart or GitHub Release. Only a tag whose commit has a passing `master` `ci-ok` can be rebuilt, so only tags released after ADR-M008: `web/v0.1.0`, `web/v0.1.1` and the older `v0.1.x` tags cannot.
- After a server release, the SDK's `sdk-checks` job fails until its lock is refreshed. Its `spec-intake` check writes the newest server release tag into `sdk/spec/spec.lock`, so once the release-please pull request is merged and the tag exists, every pull request and every push to `master` fails `sdk-checks` and `ci-ok`, and the docs deploy, which waits for `ci-ok`, stops too. Once the release's images are published (the lock records their digests), run `make -C sdk spec-intake generate docs compat` on a feature branch, commit the result and merge it before anything else.
- The docs site is not released. Each push to `master` deploys it once every other check has passed (`docs.yml`, called by `ci.yml`). A release tag starts no deploy: the site names a new release from the first deploy after the tag exists. To deploy by hand: `gh workflow run docs.yml --ref master`.

Each component's `CONTRIBUTING.md` adds its own release notes.
