# Design

## Context

The repo holds only planning documents, `mise.toml` and the M0 findings: no `Makefile`, no workflow, no Go code. The SDK repo has no GitHub remote yet, so the workflow is written and linted locally now and first runs on GitHub when the owner creates the remote. Motivation and scope: `proposal.md`. Requirements: `specs/ci-pipeline/spec.md` and `specs/repo-tooling/spec.md`. Durable design this change builds on: SPEC-005 sections 4.1 (`tools/versions.env`), 4.2 (`sdktool`) and 4.5 (CI jobs); ADR-0004, ADR-0005, ADR-0010, ADR-0013.

Constraints that shape the approach:

- Everything pinned (CLAUDE.md): tool versions and image digests in `tools/versions.env`, actions by commit SHA, no `latest`.
- `mise.toml` already pins the local toolchains (Go 1.27.4, Node 24.22.3 and the rest); `tools/versions.env` must name the same versions (SPEC-005 4.1).
- Later changes add CI jobs and `make check` steps one capability at a time, so both must be easy to extend without breaking "Local check matches CI".

## Goals / Non-Goals

**Goals:**
- A single place, the `Makefile`, that defines each check; CI jobs and `make check` both call those targets, and a test proves they list the same targets in the same order.
- A `sdktool` skeleton whose subcommand dispatch, error format and determinism are fixed now, so later subcommands only add a package.
- Mechanisms for the two rules every later change relies on: drift detection after regeneration, and the workflow lint.

**Non-Goals:**
- Any job beyond `openspec` and `sdktool` (SPEC-005 4.5: each job comes with its capability).
- Creating the GitHub remote, branch protection or required checks; those are owner actions.
- Replacing `mise` for local toolchains; `make` uses whatever `mise` puts on `PATH`.

## Decisions

### D1. The Makefile is the single source of checks; CI calls make targets

Each CI job's `run` steps are `make <target>` calls, never inline commands. `make check` is the ordered list of the same targets:

```make
CHECK_TARGETS := openspec-check sdktool-check
check: $(CHECK_TARGETS)
```

A Go test in `tools/sdktool/repocheck/` parses `.github/workflows/ci.yml` and the `Makefile`, collects the `make <target>` calls of every job in workflow order, and fails if that sequence differs from `CHECK_TARGETS`. Later changes add a job and append its target in the same commit, and the test holds them together.

Alternatives: generating `ci.yml` from the Makefile (more machinery, and generated workflows are harder to review); a shell script called by both (the same idea with a second place to look). Rejected for this demo's size.

### D2. Pinning: `tools/versions.env` read by make and by CI

`tools/versions.env` is plain `KEY=value` lines (SPEC-005 4.1). The `Makefile` does `include tools/versions.env`. CI has one first step per job that appends the file to `$GITHUB_ENV`, then `actions/setup-node` and `actions/setup-go` take `NODE_VERSION` and `GO_VERSION` from it. A `repocheck` test fails when a toolchain version in `tools/versions.env` differs from `mise.toml`.

Tools without a toolchain of their own:

| Tool | How it runs | Pin |
|---|---|---|
| OpenSpec CLI | `npx --yes @fission-ai/openspec@$(OPENSPEC_VERSION)` | `OPENSPEC_VERSION=2.1.1` (`DEPENDENCIES.md`); a locally installed `openspec` of another version is never used by `make` |
| golangci-lint | `go tool -modfile=../golangci-lint/go.mod golangci-lint`, run from `tools/sdktool` (the repo root has no `go.mod`, so `-modfile` needs a main module there) | v2.15.0, the module version in that `go.mod` and `go.sum`, the version `vulnfeed` uses |
| `gopkg.in/yaml.v3` | `tools/sdktool/go.mod` | module version and `go.sum` |

Alternative: `mise` in CI (`jdx/mise-action`). Rejected for now: SPEC-005 already names `tools/versions.env` and setup actions; the parity test keeps both files honest.

### D3. Runner image `ubuntu-24.04`, not `ubuntu-latest`

SPEC-005 4.5 says `ubuntu-latest`, which contradicts the rule against `latest`. The workflow uses `ubuntu-24.04`, and a task updates SPEC-005 4.5. `workflow-lint` rejects a `runs-on` value ending in `-latest`.

### D4. Workflow shape

- `on: push: branches: [master]` and `pull_request: branches: [master]`. No other triggers, which gives the scenario "Push to another branch without a pull request".
- Top-level `permissions: contents: read`; no job widens it.
- `env: ENGINE: docker` at workflow level ("Container engine in CI"); the `Makefile` has `ENGINE ?= podman`, and a `print-%` target (`make print-ENGINE`) makes the local default observable for the test.
- `concurrency: group: ci-${{ github.ref }}`, `cancel-in-progress: true` for pull requests only.
- Every `uses:` is `owner/repo@<40 hex>` with the release tag in a trailing comment, for example `actions/checkout@<sha> # v5.0.0`. SHAs are looked up at implementation time from each action's release.

### D5. `sdktool` layout and conventions

```
tools/sdktool/
  go.mod                      module github.com/d-bryan/vulnfeed-sdk/tools/sdktool, Go 1.27
  main.go                     subcommand table and dispatch, nothing else
  internal/cli/               error type, exit codes, the one-line error format
  internal/workflowlint/      this change's subcommand
  internal/drift/             this change's subcommand
  repocheck/                  repository tests (D1, D2), run with go test
  testdata/                   golden inputs and outputs
```

- Dispatch on the first one or two arguments (`lock verify` has two words), standard `flag` per subcommand; no CLI framework.
- Errors: one line on stderr, `sdktool <subcommand>: <file>: <reason>`, exit 1; usage errors exit 2. Every subcommand returns errors to `main`, which formats them; no subcommand calls `os.Exit`. This is "Tool errors name their cause".
- Determinism ("Reproducible tool output"): output sorted where a map or directory listing feeds it, no timestamps, no absolute paths, `\n` line endings. A shared test helper runs each subcommand twice on its golden input and compares bytes.
- `go vet`, `golangci-lint` and `go test ./...` form `make sdktool-check`.

### D6. `sdktool drift` for "Regenerated files match commits"

No file is generated yet, but every later job needs the same check, so it is built once now: `sdktool drift <path> [<path>]` runs `git status --porcelain -- <paths>`; if anything changed or appeared, it prints `git diff -- <paths>` plus the list of untracked files and exits 1 with `sdktool drift: <path>: differs from the commit`. Make targets call it after regenerating (`make spec && sdktool drift spec/derived`). Untracked files count, so a newly generated file that was never committed also fails. Tests run it in a temporary git repository: a clean tree passes, an edited tracked file and a new untracked file each fail and are named. SPEC-005 4.2 gets a `drift` row.

Alternative: `git diff --exit-code` inline in each job. It misses untracked files and repeats the same lines in every job.

### D7. `sdktool workflow-lint`

Parses every file in `.github/workflows/` with `yaml.v3` and reports, one line each, with the workflow file, job id and step name or index:

- a `uses:` that is not local (`./`) and not `<owner>/<repo>[/<path>]@<40 hex>`;
- a `run:` matching the publish and tag deny-list: `npm publish`, `yarn publish`, `pnpm publish`, `mvn deploy`, `gradle publish`, `twine upload`, `python -m twine`, `gh release create`, `git tag`, `git push --tags`, `git push` with `refs/tags/`, `docker push`, `podman push`;
- a `uses:` of a known publishing action (`softprops/action-gh-release`, `pypa/gh-action-pypi-publish`, `JS-DevTools/npm-publish`, `docker/build-push-action` with `push: true`);
- a `permissions` entry granting `contents: write`, `packages: write` or `id-token: write`;
- a `runs-on` ending in `-latest` (D3).

Golden fixtures in `testdata/workflowlint/` break each rule once; the real `ci.yml` must lint clean. The deny-list is deliberately literal: it catches the cases in the specs and obvious relatives, and a reviewer still reads every workflow change.

### D8. Repository files

- `LICENSE`: the Apache License 2.0 text, unmodified.
- `VERSION`: `0.1.0` and a newline.
- `README.md` already exists with the compatibility markers; this change only adds a "Checks" line pointing at `make check`.
- `.gitignore`: `build/`, `test/fixtures/*.dump`, `test/fixtures/snapshot.json`, toolchain folders (`node_modules/`, `target/`, `dist/`, `.venv/`), as `docs/PROJECT_STRUCTURE.md` lists.

## Risks / Trade-offs

- [The workflow cannot run on GitHub until the remote exists] → `make check` runs the same targets locally, and `workflow-lint` checks the file; the first real CI run is a task for the owner after creating the remote.
- [`npx` fetches the OpenSpec CLI on each run] → cached by npm after the first run; CI caches `~/.npm` keyed on `OPENSPEC_VERSION`.
- [The publish deny-list misses an unusual publish command] → the rule is a guard, not a proof; `permissions: contents: read` means a missed `git push --tags` would still fail on GitHub.
- [OpenSpec 2.1.1 pinned while 2.2.0 is installed locally] → `make` only ever runs the pinned version through `npx`; moving to 2.2.0 is a separate pin change followed by `openspec update`, as CLAUDE.md requires.
- [The make-target parity test constrains how jobs are written] → intended: a job that needs an inline command gets a make target instead.

## Migration Plan

None: the repo has no CI today. After merge and once the remote exists, the owner makes the `openspec` and `sdktool` jobs required checks on `master`.
