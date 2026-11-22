# CLAUDE.md

Instructions for coding agents working in `d-bryan/vulnerability-feed-sdk`.

## What this repo is

Client SDKs and API reference docs for the vulnfeed HTTP API served by [d-bryan/vulnerability-feed](https://github.com/d-bryan/vulnerability-feed). Everything is generated with openapi-generator from one pinned server release. The server's OpenAPI 3.1 document is converted down to OpenAPI 3.0 first, and generation runs on the 3.0 file.

Outputs: five SDKs (`typescript-fetch`, `typescript-angular`, `go`, `java`, `python`) and two doc formats (HTML through `html2`, AsciiDoc). It is a demo project. Nothing is published to package registries.

## Read before writing code

1. `docs/specs/README.md`: where requirements and design live, the planned OpenSpec changes in order, the capability map, how requirements are written.
2. `openspec/config.yaml`: the context and rules OpenSpec injects into every artifact.
3. The change you are working on: `openspec/changes/<change>/proposal.md` and its `specs/`.
4. `docs/adr/README.md` and every ADR it lists.
5. The design sections in `docs/specs/SPEC-001` to `SPEC-005` that the change's capabilities point to.
6. `docs/PROJECT_STRUCTURE.md`: which paths are generated and which are handwritten.
7. `DEPENDENCIES.md`: server prerequisites and the assumptions M0 must check.

## Working with OpenSpec

All development runs through OpenSpec (ADR-0013). The nine planned changes already exist with their proposals and delta specs. Build them in the order in `docs/specs/README.md`; each assumes the earlier ones are archived.

| Step | Workflow | Notes |
|---|---|---|
| Investigate | `/opsx:explore` | M0, and any time the right approach is unclear. Produces no change. |
| Plan the next change | `/opsx:continue <change>` | The proposal and specs exist, so this creates `design.md`, then `tasks.md`. Stop after each for the owner to review. |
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
- **OpenSpec's own files under `.claude/`** (skills and `/opsx` commands) are generated. Refresh them with `openspec update` after changing the pinned OpenSpec version; never edit them.

## Hard rules

- **Never edit generated files.** The list is in `docs/PROJECT_STRUCTURE.md`. Fix the cause instead: the server spec (as a prerequisite in `DEPENDENCIES.md`), the conversion, `config/`, or `templates/`.
- **Never edit `spec/upstream/` or `spec/spec.lock` by hand.** Use `make pin TAG=<server tag>`, or `make pin TAG=<server tag> SERVER_REPO=<path>` for a local development pin.
- **Never edit `spec/derived/`.** `make spec` writes it.
- **Pin everything.** Tool versions and container image digests live in `tools/versions.env`. No `latest` tags, no unpinned GitHub Actions.
- **Default branch is `master`.** CI triggers, docs and scripts use `master`.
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
| `make pin TAG=vX.Y.Z` | Download server release assets, check them, update `spec/spec.lock` and the changelog, run `make spec` |
| `make pin TAG=vX.Y.Z SERVER_REPO=../vulnerability-feed` | Local development only (ADR-0014): pin a tag from a local server checkout. CI and `make release-prep` refuse the result |
| `make fixtures` | Download `fixtures.dump` for the pinned tag and verify it. Refuses a local pin |
| `make spec` | Verify, convert to 3.0, validate, residual check, loss report |
| `make generate` | All SDKs. `LANG=<target>` for one |
| `make build` | Build gates. `LANG=<target>` for one |
| `make test-contract` | SDK tests against the mock server |
| `make test-integration` | SDK tests and examples against the fixture stack |
| `make scenarios-check` | Scenario coverage across targets |
| `make docs` | HTML and AsciiDoc references, render and link checks |
| `make compat` | Regenerate the README compatibility table |
| `make changelog` | Regenerate the Tooling lines in `CHANGELOG.md` |
| `make bump-check` | Check `VERSION` against the version rules |
| `make release-prep VERSION=x.y.z` | Prepare a release commit (no tag) |
| `make check` | Everything CI runs, including drift checks |

Each command exists from the change that introduces it. `ENGINE ?= podman`. Use `ENGINE=docker` where Podman is not available. CI uses Docker.

## Milestones

One pull request per OpenSpec change, branching from `master`. A milestone is done when its changes are archived and CI is green.

| Milestone | OpenSpec changes | Scope |
|---|---|---|
| **M0 Spike** | none (`/opsx:explore`) | Throwaway, not merged except `docs/m0-findings.md`. Get the server spec at its latest tag (or the current `api/openapi.yaml` if no release exists yet). Convert with openapi-down-convert 0.14.2. Run all five SDK generators and `html2` and `asciidoc` at 7.25.0 on the 3.0 output, and on the original 3.1 for comparison. Try building each SDK. Answer every Open questions section in SPEC-001 to SPEC-004 and the assumptions in `DEPENDENCIES.md`. Done when the findings file is written, ADR-0003 is confirmed or a superseding ADR is proposed, and every planned change M0 proved wrong is corrected with `/opsx:update`. |
| **M1 Skeleton** | `add-ci-foundation`, `add-spec-pinning`, `add-spec-conversion` | CI workflow, `make check`, `tools/versions.env`, `sdktool`, `LICENSE`, `VERSION`, README skeleton; `make pin`, `make fixtures`, subset rules; `make spec` and the loss report. |
| **M2 Generate and build** | `add-sdk-generation` | Five SDK configs, ignore files, `make generate`, `make build`. |
| **M3 Contract tests** | `add-contract-testing` | Mock server, contract tests, `make scenarios-check`. |
| **M3b Integration** | `add-integration-testing` | Fixture stack, client scenarios in all five SDKs, `test/fixtures/expected.yaml`, the five examples. |
| **M4 Customization** | `add-sdk-customization` | Operation filter, enum names, user agent, spec version file. |
| **M5 Docs** | `add-api-docs` | HTML and AsciiDoc references with the handwritten sections. |
| **M6 Release tooling** | `add-release-tooling` | Bump check, changelog, release prep, compatibility table. A release commit for `0.1.0` is ready for the owner to tag. |

## Out of scope

- Publishing to npm, Maven Central, PyPI or Go module tags.
- OpenAPI 2.0 output.
- Markdown, PlantUML and Confluence doc generators.
- Languages beyond the five targets (C# and PowerShell are noted in ADR-0006 for later).
- Custom generators built with `meta`, schema mappings, import mappings.
- Changes to server code. Anything the server must change goes into `DEPENDENCIES.md` as a prerequisite.
- A docs hosting workflow, until the owner decides (`DEPENDENCIES.md`).
