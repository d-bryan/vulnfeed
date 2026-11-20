# CLAUDE.md

Instructions for coding agents working in `d-bryan/vulnerability-feed-sdk`.

## What this repo is

Client SDKs and API reference docs for the vulnfeed HTTP API served by [d-bryan/vulnerability-feed](https://github.com/d-bryan/vulnerability-feed). Everything is generated with openapi-generator from one pinned server release. The server's OpenAPI 3.1 document is converted down to OpenAPI 3.0 first, and generation runs on the 3.0 file.

Outputs: five SDKs (`typescript-fetch`, `typescript-angular`, `go`, `java`, `python`) and two doc formats (HTML through `html2`, AsciiDoc). It is a demo project. Nothing is published to package registries.

## Read before writing code

1. `docs/specs/README.md`: how specs and requirements are written (EARS).
2. `docs/adr/README.md` and every ADR it lists.
3. `docs/specs/SPEC-001` to `SPEC-005`. Each has System names, Requirements (EARS, with IDs) and Design.
4. `docs/PROJECT_STRUCTURE.md`: which paths are generated and which are handwritten.
5. `DEPENDENCIES.md`: server prerequisites and the assumptions M0 must check.

## Working from requirements

- **Requirements come first.** Before writing code for new or changed behaviour, add or change the EARS requirement in the right spec: new ID, statement, Verified by. Then write the test named in Verified by, then the code.
- **Follow `docs/specs/README.md`.** Official EARS patterns (While, When, Where, If then, complex), the house rules, the ID prefixes, and system names from the spec's System names section. `make reqs-check` must pass.
- **Requirements are not edited to fit code.** If an implementation cannot meet a requirement, stop and propose the change to the requirement (and an ADR if it changes a decision).
- **Reference IDs.** Commit messages and pull request descriptions list the requirement IDs they implement, for example `Implements SP-040, SP-041`.
- **Design sections describe how.** Requirements say what. If you find a "shall" in a design section, move it into the requirements table with an ID.

## Hard rules

- **Never edit generated files.** The list is in `docs/PROJECT_STRUCTURE.md`. Fix the cause instead: the server spec (as a prerequisite in `DEPENDENCIES.md`), the conversion, `config/`, or `templates/`.
- **Never edit `spec/upstream/` or `spec/spec.lock` by hand.** Use `make pin TAG=<server tag>`.
- **Never edit `spec/derived/`.** `make spec` writes it.
- **Pin everything.** Tool versions and container image digests live in `tools/versions.env`. No `latest` tags, no unpinned GitHub Actions.
- **Default branch is `master`.** CI triggers, docs and scripts use `master`.
- **Customization order** (ADR-0007): server spec, config options, mappings, normalizer, new supporting files, and template overrides last. Every template override gets a row in the register in SPEC-002 section 4.8.
- **Every scenario in `test/scenarios.yaml` is implemented by all five SDKs.** `make scenarios-check` enforces it. A target that cannot behave the same writes the difference in `tests/README.md`; it never skips silently.
- **Handwritten code stays out of `sdks/`.** Tests go in `tests/<target>/`, examples in `examples/<target>/`.
- **No ellipses** in prose, code comments, commit messages or docs. **ASCII file names only.**
- **Do not push tags or publish anything.** The owner creates release tags.
- When an M0 finding contradicts an ADR or a requirement, stop and propose the change (superseding ADR, changed requirement). Do not diverge silently.

## Commands

| Command | Does |
|---|---|
| `make pin TAG=vX.Y.Z` | Download server release assets, lint, diff, update `spec/spec.lock` and the changelog, run `make spec` |
| `make fixtures` | Download `fixtures.dump` for the pinned tag and verify it |
| `make spec` | Verify, convert to 3.0, validate, residual check, loss report |
| `make generate` | All SDKs and docs. `LANG=<target>` or `DOCS=html2` or `DOCS=asciidoc` for one |
| `make build` | Build gates. `LANG=<target>` for one |
| `make test-contract` | SDK tests against Prism |
| `make test-integration` | SDK tests and examples against the fixture stack |
| `make scenarios-check` | Scenario coverage across targets |
| `make reqs-check` | EARS form, IDs, system names and verification of every requirement |
| `make docs` | HTML and AsciiDoc, plus AsciiDoc render check |
| `make compat` | Regenerate the README compatibility table |
| `make changelog` | Regenerate the Tooling lines in `CHANGELOG.md` |
| `make bump-check` | Check `VERSION` against the version rules |
| `make release-prep VERSION=x.y.z` | Prepare a release commit (no tag) |
| `make check` | Everything CI runs, including drift checks |

`ENGINE ?= podman`. Use `ENGINE=docker` where Podman is not available. CI uses Docker.

## Milestones

Work one milestone at a time, one pull request each (or smaller), branching from `master`. A milestone is done when every requirement listed for it is verified as its Verified by cell says, and CI is green.

| Milestone | Scope | Done when these requirements hold |
|---|---|---|
| **M0 Spike** | Throwaway, not merged except the findings file. Get the server spec at its latest tag (or the current `api/openapi.yaml` if no release exists yet). Convert with openapi-down-convert 0.14.2. Run all five SDK generators and `html2` and `asciidoc` at 7.25.0 on the 3.0 output, and also on the original 3.1 for comparison. Try building each SDK. Answer every Open questions section in SPEC-001 to SPEC-004 and the assumptions in `DEPENDENCIES.md`. | None. Done when `docs/m0-findings.md` is written, ADR-0003 is confirmed or a superseding ADR is proposed, `DEPENDENCIES.md` assumptions are marked, and requirements M0 proved wrong have proposed changes. |
| **M1 Skeleton** | `tools/sdktool` (`lock`, `check30`, `loss-report`, `render-config`, `reqs-check`), `tools/versions.env`, `Makefile`, `make pin`, `make fixtures`, `make spec`, `make reqs-check`, `spec/rules/.spectral.yaml` with its fixtures, the config layout, CI jobs `reqs`, `sdktool` and `spec`, `LICENSE` (Apache-2.0), `VERSION` at `0.1.0`, README skeleton. | SP-001 to SP-052, GEN-005, REL-001, REL-002, REL-040 to REL-046 |
| **M2 Generate and build** | All five SDK config files, ignore files, `make generate`, `make build`, CI jobs `generate` and `build`. | GEN-001 to GEN-004, GEN-006 to GEN-008, GEN-011, GEN-013 to GEN-016, GEN-018, GEN-019, GEN-022, TST-001, TST-002 |
| **M3 Contract tests** | `test/scenarios.yaml`, Prism setup, contract tests for each target, `sdktool scenarios-check`, CI jobs `contract` and `scenarios`. | TST-010 to TST-015, TST-030 to TST-033 |
| **M3b Integration** | `test/compose.yaml`, fixture restore with the partial database, `test/fixtures/expected.yaml`, integration tests for every scenario in all five targets, the five `kb-superseded` examples, CI job `integration`. | TST-020 to TST-029, every scenario requirement in SPEC-003 section 3.4, TST-040 to TST-044 |
| **M4 Customization** | Operation filter, enum mappings, user agent, the spec version file template. | GEN-010, GEN-012, GEN-017, GEN-020, GEN-021 |
| **M5 Docs** | `html2` and `asciidoc` targets, the handwritten includes, the render and link checks, CI job `docs`. | DOC-001 to DOC-009 |
| **M6 Release tooling** | `sdktool compat`, `changelog-tooling`, `bump-check`, `make release-prep`, CI job `release-files`, README completed. | REL-010 to REL-033, REL-050 to REL-054. A release commit for `0.1.0` is ready for the owner to tag. |

## Out of scope

- Publishing to npm, Maven Central, PyPI or Go module tags.
- OpenAPI 2.0 output.
- Markdown, PlantUML and Confluence doc generators.
- Languages beyond the five targets (C# and PowerShell are noted in ADR-0006 for later).
- Custom generators built with `meta`, schema mappings, import mappings.
- Changes to server code. Anything the server must change goes into `DEPENDENCIES.md` as a prerequisite.
- A docs hosting workflow, until the owner decides (`DEPENDENCIES.md`).
