# Contributing

This file covers what every component shares. Each component's `CONTRIBUTING.md` adds what is specific to it: [`server/`](server/CONTRIBUTING.md), [`web/`](web/CONTRIBUTING.md), [`deploy/`](deploy/CONTRIBUTING.md). The SDK and the docs site keep their contributor notes in [`sdk/README.md`](sdk/README.md) and [`docs/README.md`](docs/README.md).

## Branches

```
feature/<name> --PR, merge commit--> master
               (every check)         (protected; each component releases from here)
```

- Start every branch from `master` as `feature/<name>`, and open its pull request into `master`. Only `feature/<name>` branches and Dependabot's `dependabot/...` branches merge into `master`; a branch-flow check fails any other head.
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

`make -C server secret-scan` scans the whole repository history. Some checks run only locally because CI never starts the stacks they need: the server's `make test-integration` and `make e2e`, the SDK's `make test-integration`, the charts' `make e2e`, and the docs' `make examples-check`. Run them when your change reaches what they cover.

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

Each releasable component has its own version and tag namespace: `server/vX.Y.Z`, `sdk/vX.Y.Z` (plus `sdk/go/vX.Y.Z` for the Go module), `web/vX.Y.Z`, `charts/vX.Y.Z`. The docs site deploys on every merge to `master`. Tags `v0.1.0` to `v0.1.3` are the server's releases from before the monorepo. Each component's `CONTRIBUTING.md` describes its release steps until the shared release workflow replaces them.
