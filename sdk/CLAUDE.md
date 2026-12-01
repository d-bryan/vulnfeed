# CLAUDE.md

Instructions for coding agents working in `d-bryan/vulnfeed-sdk`.

## What this repo is

Client SDKs and API reference docs for the vulnfeed HTTP API served by [d-bryan/vulnfeed](https://github.com/d-bryan/vulnfeed) (local checkout `../vulnfeed`). Everything is generated with openapi-generator from one pinned server release. The server publishes its contract as OpenAPI 3.1 and also as OpenAPI 3.0.3; generation runs on the server's 3.0 file (ADR-0016). The API is taken as the server publishes it (ADR-0015). `d-bryan/vulnerability-feed`, the server this repo was first planned for, is retired; its decision log is in `docs/history/`.

Outputs: five SDKs (`typescript-fetch`, `typescript-angular`, `go`, `java`, `python`) and two doc formats (HTML through `html2`, AsciiDoc). It is a demo project. Nothing is published to package registries.

## Read before writing code

1. `docs/specs/README.md`: where requirements and design live, the planned OpenSpec changes in order, the capability map, how requirements are written.
2. `openspec/config.yaml`: the context and rules OpenSpec injects into every artifact.
3. The change you are working on: `openspec/changes/<change>/proposal.md` and its `specs/`.
4. `docs/adr/README.md` and every ADR it lists.
5. The design sections in `docs/specs/SPEC-001` to `SPEC-005` that the change's capabilities point to.
6. `docs/PROJECT_STRUCTURE.md`: which paths are generated and which are handwritten.
7. `DEPENDENCIES.md`: recommended server work and the assumptions M0 must check.

## Working with OpenSpec

All development runs through OpenSpec (ADR-0013). The nine milestone changes (M1 to M6) are built and archived; `docs/specs/README.md` lists them and every follow-up change since. New work starts as a new change (`/opsx:propose` for small changes, `/opsx:new` then `/opsx:continue` otherwise), branched from `staging`.

| Step | Workflow | Notes |
|---|---|---|
| Investigate | `/opsx:explore` | M0, and any time the right approach is unclear. Produces no change. |
| Plan a change | `/opsx:continue <change>` | After `/opsx:new`, creates the next artifact (proposal, specs, `design.md`, `tasks.md`). Continue straight on; no stop for review between artifacts. |
| Fix planning | `/opsx:update <change>` | Planning artifacts only. Use it when M0 or implementation shows a requirement is wrong. |
| Build | `/opsx:apply <change>` | Works through `tasks.md`: test first, then the code that satisfies it. |
| Check | `/opsx:verify <change>` | Before every archive. |
| Merge specs | `/opsx:sync <change>` | Optional; archive offers it. |
| Finish | `/opsx:archive <change>` | Inside the change's pull request, after CI is green. |
| New, unplanned work | `/opsx:new <change>` then `/opsx:continue`, or `/opsx:propose <change>` for small changes | Add any new capability to the capability map. |

`/opsx:onboard` is not used: it looks for an improvement in existing code, and this repo starts with none.

Rules:

- **Specs come first.** New or changed behaviour starts as an ADDED or MODIFIED requirement in a change, then the test, then the code.
- **Requirements are not bent to fit code.** If an implementation cannot meet a requirement, stop and revise it with `/opsx:update` (plus a superseding ADR if a decision changes).
- **`openspec/specs/` changes only through archive**, except a capability's `## Purpose`.
- **`openspec validate --all --strict` passes** before any pull request is opened.
- **Commit messages name the change**, for example `add-spec-pinning: verify upstream hash`.
- **OpenSpec's own skills** in `.agents/skills/` (linked from `.claude/skills/`) are generated. Refresh them with `openspec update` after changing the pinned OpenSpec version; never edit them.

## Hard rules

- **Never edit generated files.** The list is in `docs/PROJECT_STRUCTURE.md`. Fix the cause instead: the server spec (as recommended server work in `DEPENDENCIES.md`), `config/`, or `templates/`.
- **Never edit `spec/upstream/` or `spec/spec.lock` by hand.** Use `make pin TAG=<server tag>`, or `make pin TAG=<server tag> SERVER_REPO=<path>` for a local development pin.
- **Never edit `spec/derived/`.** `make spec` writes it.
- **Pin everything.** Tool versions and container image digests live in `tools/versions.env`. An image digest is the one of its multi-platform index, never one platform's manifest (`make images-check`). No `latest` tags, no unpinned GitHub Actions.
- **Branch flow** (ADR-0019): feature branch, then `staging`, then `master`. Branch from `staging` and open the pull request against `staging`. Only a pull request from `staging` merges into `master` (CI job `branch-flow`). `master` stays the default branch, the source of truth and the only branch release tags are cut from. After each promotion, `staging` is fast-forwarded to `master`. CI runs on both branches.
- **Customization order** (ADR-0007): server spec, config options, mappings, normalizer, new supporting files, and template overrides last. Every template override gets a row in the register in SPEC-002 section 4.8.
- **Every scenario of capability `sdk-scenarios` is implemented by all five SDKs**, each test marked `scenario: <exact scenario title>`. `make scenarios-check` enforces it. A target that cannot behave the same writes the difference in `tests/README.md`; it never skips silently.
- **Handwritten code stays out of `sdks/`.** Tests go in `tests/<target>/`, examples in `examples/<target>/`.
- **No ellipses** in prose, code comments, commit messages or docs. **ASCII file names only.**
- **Do not push tags or publish anything.** The owner creates release tags.
- When an M0 finding contradicts an ADR or a planned requirement, stop and propose the change (superseding ADR, `/opsx:update`). Do not diverge silently.

## Commands

| Command | Does |
|---|---|
| `openspec validate --all --strict` | OpenSpec structure of every spec and active change |
| `openspec validate --archived` | Archived changes with unticked tasks |
| `openspec status --change <change>` | Which artifacts of a change exist and what comes next |
| `mise install` | Install the pinned local toolchains from `mise.toml` (Go, JDK, Maven, Node, pnpm, Python) |
| `make pin TAG=vX.Y.Z` | Needs `podman login ghcr.io` (the server's images are private). Read both spec files of a `d-bryan/vulnfeed` release at its tag, check them, record tag, commit, hashes and image digests in `spec/spec.lock`, update the changelog, run `make spec` |
| `make pin TAG=vX.Y.Z SERVER_REPO=../vulnfeed` | Local development only (ADR-0014): pin a tag from a local server checkout. CI and `make release-prep` refuse the result |
| `make fixtures` | Build the local integration snapshot with the pinned ingest image (ADR-0017); needs `podman login ghcr.io` for a release pin. `REBUILD=1` to replace an existing one. Needs network access to the upstream feeds |
| `make spec` | Verify both spec files, validate the 3.0 file, residual and parity checks, write `spec/derived/` |
| `make generate` | All SDKs. `LANG=<target>` for one |
| `make build` | Build gates. `LANG=<target>` for one |
| `make test-contract` | SDK tests against the mock server |
| `make test-integration` | SDK tests and examples against the local fixture stack. Local only, never in CI or `make check` |
| `make scenarios-check` | Scenario coverage across targets |
| `make docs` | HTML and AsciiDoc references, render and link checks |
| `make compat` | Regenerate the README compatibility table |
| `make changelog` | Regenerate the Tooling lines in `CHANGELOG.md` |
| `make bump-check` | Check `VERSION` against the version rules |
| `make release-prep VERSION=x.y.z` | Prepare a release commit (no tag) |
| `make branch-check BASE_REF=master HEAD_REF=<branch>` | The branch flow check of CI job `branch-flow`: fails unless `HEAD_REF` is `staging` when `BASE_REF` is `master`. Without both, passes |
| `make check` | Everything CI runs, including drift checks |

Each command exists from the change that introduces it. `ENGINE ?= podman`. Use `ENGINE=docker` where Podman is not available. CI uses Docker.

## Milestones

One pull request per OpenSpec change, branching from `staging` and targeting `staging`. A milestone is done when its changes are archived and CI is green.

**Owner approval:** a change runs from design through tasks, apply, verify and archive without stopping for review. The owner approves once, before the change is merged into `staging`. Promoting `staging` to `master` is the owner's checkpoint.

| Milestone | OpenSpec changes | Scope |
|---|---|---|
| **M0 Spike** | none (`/opsx:explore`) | Throwaway, not merged except `docs/m0-findings.md`. Take `api/openapi.yaml` and `api/openapi-3.0.yaml` of `d-bryan/vulnfeed` at tag `v0.1.0` (or a later tag). Run all five SDK generators and `html2` and `asciidoc` at 7.25.0 on the 3.0 file, and on the 3.1 file for comparison. Try building each SDK. Measure a trimmed snapshot ingest. Answer every Open questions section in SPEC-001 to SPEC-004 and the assumptions in `DEPENDENCIES.md`. Done when the findings file is written, ADR-0015 to ADR-0017 are confirmed or superseding ADRs are proposed, and every planned change M0 proved wrong is corrected with `/opsx:update`. |
| **M1 Skeleton** | `add-ci-foundation`, `add-spec-pinning`, `add-spec-intake` | CI workflow, `make check`, `tools/versions.env`, `sdktool`, `LICENSE`, `VERSION`, README skeleton; `make pin`, subset rules; `make spec` with its parity and residual checks. |
| **M2 Generate and build** | `add-sdk-generation` | Five SDK configs, ignore files, `make generate`, `make build`. |
| **M3 Contract tests** | `add-contract-testing` | Mock server, contract tests, added-field tests (`vulnfeed` TEST-020), `make scenarios-check`. |
| **M3b Integration** | `add-integration-testing` | `make fixtures` snapshot, local fixture stack, client scenarios in all five SDKs, `test/fixtures/expected.yaml` with the snapshot it describes, the five examples. Local only. |
| **M4 Customization** | `add-sdk-customization` | Operation filter (`health` and `ready` out), user agent, spec version file. |
| **M5 Docs** | `add-api-docs` | HTML and AsciiDoc references with the handwritten sections. |
| **M6 Release tooling** | `add-release-tooling` | Bump check, changelog, release prep, compatibility table. A release commit for `0.1.0` is ready for the owner to tag. |

## Out of scope

- Publishing to npm, Maven Central, PyPI or Go module tags.
- OpenAPI 2.0 output.
- Markdown, PlantUML and Confluence doc generators.
- Languages beyond the five targets (C# and PowerShell are noted in ADR-0006 for later).
- Custom generators built with `meta`, schema mappings, import mappings.
- Changes to server code. Anything the server should change goes into `DEPENDENCIES.md` as recommended server work; the API is taken as published (ADR-0015).
- A docs hosting workflow, until the owner decides (`DEPENDENCIES.md`).
