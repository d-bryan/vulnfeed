# CLAUDE.md

Instructions for coding agents working in `sdk/`, the SDK component of the `d-bryan/vulnfeed` monorepo.

## What this component is

Client SDKs and API reference docs for the vulnfeed HTTP API served by the vulnfeed server in `../server/` of this monorepo ([d-bryan/vulnfeed](https://github.com/d-bryan/vulnfeed)). Everything is generated with openapi-generator from the server's spec in the same checkout: `make spec-intake` reads `../server/api/openapi.yaml` and `../server/api/openapi-3.0.yaml` (ADR-0025). The server publishes its contract as OpenAPI 3.1 and also as OpenAPI 3.0.3; generation runs on the server's 3.0 file (ADR-0016). `d-bryan/vulnerability-feed`, the server these SDKs were first planned for, is retired; its decision log is in `docs/history/`.

Outputs: five SDKs (`typescript-fetch`, `typescript-angular`, `go`, `java`, `python`) and two doc formats (HTML through `html2`, AsciiDoc). It is a demo project. Nothing is published to package registries.

## Read before writing code

1. `docs/specs/README.md`: where requirements, design and history live.
2. `docs/requirements/README.md`: the capability map and how requirements are written; then the requirement files of the capabilities your work touches.
3. The design doc and plan you are working from: `docs/superpowers/specs/` and `docs/superpowers/plans/`.
4. `docs/adr/README.md` and every ADR it lists.
5. The design sections in `docs/specs/SPEC-001` to `SPEC-005` that those capabilities point to.
6. `docs/PROJECT_STRUCTURE.md`: which paths are generated and which are handwritten.
7. `DEPENDENCIES.md`: recommended server work and the assumptions M0 must check.

## Working with superpowers

All development runs through the superpowers Claude Code plugin (ADR-0021), enabled for the project in `.claude/settings.json`. Until 2026-12-08 the repo used OpenSpec (ADR-0013); its changes are history in `docs/history/openspec/`. Every piece of work follows these steps, on a `feature/<name>` branch from `master`:

| Step | Skill | Notes |
|---|---|---|
| Design | `superpowers:brainstorming` | Writes `docs/superpowers/specs/YYYY-MM-DD-<topic>-design.md`, naming the requirements in `docs/requirements/` it adds, changes or removes. **The owner approves the design doc before anything is built.** |
| Plan | `superpowers:writing-plans` | Writes `docs/superpowers/plans/YYYY-MM-DD-<topic>.md`. Its first tasks edit `docs/requirements/`; every task names the make target that verifies it. |
| Isolate | `superpowers:using-git-worktrees` | A worktree on a `feature/<name>` branch from `master`. |
| Build | `superpowers:subagent-driven-development`, or `superpowers:executing-plans` when working inline | With `superpowers:test-driven-development`: the test first, then the code that satisfies it. |
| Debug | `superpowers:systematic-debugging` | For any failing test or unexpected behaviour, before proposing a fix. |
| Review | `superpowers:requesting-code-review`, then `superpowers:receiving-code-review` | Before the pull request. |
| Verify | `superpowers:verification-before-completion` | `make check` passes, and `git diff` is empty after regeneration. |
| Finish | `superpowers:finishing-a-development-branch` | Choose to keep the branch: commit the work on the feature branch and stop. Never push, never open a pull request, never merge. **The owner pushes, opens the pull request against `master` and approves it before it merges with a merge commit.** |

Rules:

- **Specs come first.** New or changed behaviour starts as an edit to `docs/requirements/<capability>.md` in the same pull request, then the test, then the code. A new capability gets its own file and a row in the capability map in `docs/requirements/README.md`.
- **Requirements are not bent to fit code.** If an implementation cannot meet a requirement, stop, revise the design doc and the requirement with the owner, and add a superseding ADR if a decision changes.
- **A change with no behaviour change** (pure tooling or docs) edits no requirement and says so in its design doc.
- **Commit messages name the topic** of the design doc, for example `replace-openspec-with-superpowers: move requirements to docs/requirements`.
- **History keeps its wording.** `docs/history/`, `docs/m0-findings.md` and earlier design docs and plans in `docs/superpowers/` are not edited. An ADR changes only through a new ADR that supersedes or amends it.

## Hard rules

- **Never edit generated files.** The list is in `docs/PROJECT_STRUCTURE.md`. Fix the cause instead: the server spec in `../server/` (then `make spec-intake`), `codegen/config/`, or `codegen/templates/`.
- **Never edit `spec/upstream/` or `spec/spec.lock` by hand.** Use `make spec-intake`. `make pin TAG=<server tag>` exists only to rebuild an SDK from an old server release; CI and releases refuse its lock (ADR-0025).
- **Never edit `spec/derived/`.** `make spec` writes it.
- **Pin everything.** Tool versions and container image digests live in `tools/versions.env`. An image digest is the one of its multi-platform index, never one platform's manifest (`make images-check`). No `latest` tags, no unpinned GitHub Actions.
- **Branch flow** (ADR-0023, superseding ADR-0019): branch `feature/<name>` from `master`; the owner opens the pull request against `master` and merges it with a merge commit, never a squash or a rebase. Nothing is pushed straight to `master`. The branch check in the monorepo's root `ci.yml` (job `repo`) fails a pull request into `master` from a branch not named `feature/<name>` or Dependabot's `dependabot/...`, and any pull request from `master` (`make branch-check` is the SDK's copy of the rule). `master` is the default branch, the source of truth and the only branch release tags are cut from. The root `ci.yml` runs on pushes to `master` and on pull requests into it, and every run holds the SDK's jobs, whatever changed: `sdk-checks`, `sdk-languages`, `sdk-docs` and `integration-sdk`.
- **Customization order** (ADR-0007): server spec, config options, mappings, normalizer, new supporting files, and template overrides last. Every template override gets a row in the register in SPEC-002 section 4.8.
- **Every scenario in `docs/requirements/sdk-scenarios.md` is implemented by all five SDKs**, each test marked `scenario: <exact scenario title>`. `make scenarios-check` enforces it. A target that cannot behave the same writes the difference in `tests/README.md`; it never skips silently.
- **Handwritten code stays out of the generated SDK directories** (`go/`, `java/`, `python/`, `typescript-fetch/`, `typescript-angular/`). Tests go in `tests/<target>/`, examples in `examples/<target>/`.
- **No ellipses** in prose, code comments, commit messages or docs. **ASCII file names only.**
- **Never push, and never open, merge or close pull requests.** No `git push` of any branch or tag, no `gh pr create`, `gh pr merge` or other pull request actions. Work ends as local commits on the feature branch; the owner pushes, opens and merges every pull request, and creates release tags. Do not publish anything.
- When a finding contradicts an ADR or a requirement, stop and propose the change (superseding ADR, revised design doc and requirement). Do not diverge silently.

## Commands

| Command | Does |
|---|---|
| `mise trust && mise install` | Install the pinned local toolchains from `mise.toml` (Go, JDK, Maven, Node, pnpm, Python) |
| `make spec-intake` | Read both spec files from `../server/api/` and the version from the root `VERSION` (`FROM_HEAD=1`: as committed at `HEAD`), check them, record the version, the last commit that changed the spec files and their hashes in `spec/spec.lock`, run `make spec` (ADR-0025, ADR-0028). The version is `v<VERSION>`, plus `+<short commit>` once the tag `v<VERSION>` exists and its spec differs, so the lock is the same before and after the tag. Run `git fetch --tags origin` first: `make release` pushes the tags without creating them in the owner's clone, and a clone without the tag `v<VERSION>` labels the SDKs differently from CI. It calls no registry. Run it after every server spec change or version change and commit the result with the regenerated SDKs |
| `make pin TAG=vX.Y.Z` | Historical rebuilds only: read both spec files of an old `d-bryan/vulnfeed` release at its tag. CI refuses the result |
| `make server-image` | Build the server's `serve` image from `../server/Dockerfile` as `SERVER_IMAGE` (default `localhost/vulnfeed:local`), with `ENGINE` (ADR-0028) |
| `make dataset` | Replace `build/dataset/{full,partial}` with the invented data the server's `cmd/synthdata` writes through its real load code (ADR-0028). Needs no network and no image |
| `make spec` | Verify both spec files, validate the 3.0 file, residual and parity checks, write `spec/derived/` |
| `make generate` | All SDKs. `LANG=<target>` for one |
| `make build` | Build gates. `LANG=<target>` for one |
| `make test-contract` | SDK tests against the mock server |
| `make test-integration` | SDK tests and examples against the local stack, on the server image and the dataset it builds first (`server-image`, `dataset`; `LANG=<target>` for one). Runs in CI as a job of its own, never in `make check` (ADR-0028) |
| `make scenarios-check` | Scenario coverage across targets, from `docs/requirements/sdk-scenarios.md` |
| `make workflow-check` | Lint of every root workflow in `../.github/workflows/`: actions pinned by commit, fixed runner images, no tag pushes; `ci.yml` also publishes nothing and grants no write permission, except to its call of `docs.yml`, which deploys the docs site |
| `make docs` | HTML and AsciiDoc references, render and link checks |
| `make compat` | Regenerate the README compatibility table |
| `make bump-check` | Check `VERSION` against the version rules, with the latest release tag (`v*` from 0.4.0 on, before that `sdk/v*`); a bump that is too small names `make version VERSION=<minimum>` (ADR-0028) |
| `make branch-check BASE_REF=master HEAD_REF=<branch>` | The SDK's copy of the branch flow rule (the root `ci.yml`'s `repo` job runs the repository's rule, and `ci-ok` is the required check; not in `make check`): fails when `BASE_REF` is `master` and `HEAD_REF` is neither `feature/<name>` nor `dependabot/...`, and when `HEAD_REF` is `master`. Without both, passes |
| `make check` | Everything CI runs, including drift checks |

`ENGINE ?= podman`. Use `ENGINE=docker` where Podman is not available. CI uses Docker.

## Milestones

The milestones below are done: they were built as OpenSpec changes, now history in `docs/history/openspec/changes/`. New work is one `feature/<name>` branch per design doc, branching from `master`; the owner pushes it and opens its pull request against `master`.

**Owner approval:** the owner approves twice. First the design doc, before anything is built; then the work runs through plan, build, review and verification without stopping, and the owner approves the pull request before it merges into `master`. That approval is the owner's checkpoint; there is no separate promotion step (ADR-0023).

| Milestone | Changes (history in `docs/history/openspec/`) | Scope |
|---|---|---|
| **M0 Spike** | none (exploration only) | Throwaway, not merged except `docs/m0-findings.md`. Take `api/openapi.yaml` and `api/openapi-3.0.yaml` of `d-bryan/vulnfeed` at tag `v0.1.0` (or a later tag). Run all five SDK generators and `html2` and `asciidoc` at 7.25.0 on the 3.0 file, and on the 3.1 file for comparison. Try building each SDK. Measure a trimmed snapshot ingest. Answer every Open questions section in SPEC-001 to SPEC-004 and the assumptions in `DEPENDENCIES.md`. Done when the findings file is written, ADR-0015 to ADR-0017 are confirmed or superseding ADRs are proposed, and every planned change M0 proved wrong is corrected. |
| **M1 Skeleton** | `add-ci-foundation`, `add-spec-pinning`, `add-spec-intake` | CI workflow, `make check`, `tools/versions.env`, `sdktool`, `LICENSE`, `VERSION`, README skeleton; `make pin`, subset rules; `make spec` with its parity and residual checks. |
| **M2 Generate and build** | `add-sdk-generation` | Five SDK configs, ignore files, `make generate`, `make build`. |
| **M3 Contract tests** | `add-contract-testing` | Mock server, contract tests, added-field tests (`vulnfeed` TEST-020), `make scenarios-check`. |
| **M3b Integration** | `add-integration-testing` | The generated dataset (first an ingest snapshot, ADR-0017, ADR-0022; ADR-0028 replaced it), local stack, client scenarios in all five SDKs, `test/fixtures/expected.yaml` with the values of the invented records, the five examples. |
| **M4 Customization** | `add-sdk-customization` | Operation filter (`health` and `ready` out), user agent, spec version file. |
| **M5 Docs** | `add-api-docs` | HTML and AsciiDoc references with the handwritten sections. |
| **M6 Release tooling** | `add-release-tooling` | Bump check, compatibility table; its changelog and release prep ended with ADR-0028. A release commit for `0.1.0` is ready for the owner to tag. |

## Out of scope

- Publishing to npm, Maven Central or PyPI. The Go module is the one exception: the owner's `make release` pushes `sdk/go/vX.Y.Z` beside the release tag (ADR-0028, monorepo ADR-M009).
- OpenAPI 2.0 output.
- Markdown, PlantUML and Confluence doc generators.
- Languages beyond the five targets (C# and PowerShell are noted in ADR-0006 for later).
- Custom generators built with `meta`, schema mappings, import mappings.
- Changes to server code. Anything the server should change goes into `DEPENDENCIES.md` as recommended server work; the API is taken as published (ADR-0015).
- A docs hosting workflow, until the owner decides (`DEPENDENCIES.md`).
