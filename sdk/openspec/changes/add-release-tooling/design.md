# Design

## Context

See proposal.md for why. ADR-0010 sets the rules (major when `oasdiff breaking --fail-on ERR` reports a breaking change since the last release, minor for any other spec change, patch for tooling only), and the delta spec makes a breaking change before 1.0 a minor bump. SPEC-005 sections 4.3 and 4.4 give the changelog and table layouts. Current state:

- No `v*` tag exists yet, and there is no `CHANGELOG.md`: `make pin` writes an "API changes" block under `## Unreleased` only when it replaces an earlier pin, and v0.1.0 was the first. `VERSION` is `0.1.0`.
- `README.md` already holds the `<!-- compat:start -->` and `<!-- compat:end -->` markers.
- `sdktool` has the `run.Runner` seam for git and the container engine, `lock.Source` (which refuses a local pin in CI), and `drift`. The oasdiff image is pinned in `tools/versions.env`.

## Goals / Non-Goals

**Goals:**

- Every check usable in `make check` on any branch at any time, so CI and local runs agree.
- The first release, `0.1.0`, prepared by the tools themselves, with no tag to compare against.

**Non-Goals:**

- Tags and publishing (ADR-0010: the owner tags).
- Judging SDK changes that do not come from the spec (a config change that alters the SDK surface counts as tooling); the version rules are about the contract.

## Decisions

### D1. The latest release

The latest release is the highest `v*` tag reachable from `HEAD` (`git tag --merged HEAD --list 'v*' --sort=-v:refname`); on `master` that is the latest tag on `master`. With no tag there is no previous release: `bump-check` passes and the changelog has no tooling lines.

### D2. `sdktool bump-check`

1. No release tag: pass ("first release").
2. `VERSION` equal to the tag's version: pass ("no release in preparation"). This lets `make check` run the check on every branch; it judges only a branch that bumps `VERSION`.
3. `VERSION` lower than the tag: fail.
4. Otherwise the required bump is: oasdiff `breaking --fail-on ERR` between the tag's `spec/upstream/openapi.yaml` (read with `git show`) and the current one fails, so major from 1.0, minor before; else the spec file differs, so minor; else patch. A smaller bump fails, naming the bump required and why.

### D3. `sdktool changelog-tooling`

Compares `tools/versions.env` and the serve and ingest image digests of `spec/spec.lock` at the latest tag with the current files, one line per changed key: a version as `<name> <old> to <new>` (names such as `openapi-generator` from the image tag, `Go` from `GO_VERSION`), a digest as `<name> image digest <old> to <new>` with 12 characters of each. The lines go into a `### Tooling` subsection of the changelog's target section, replacing an earlier one; with no lines the subsection is removed. The target section is the heading of the version in `VERSION` when that version is prepared but not tagged yet (`## <VERSION> - <date>` exists, `v<VERSION>` does not), else `## Unreleased`, created below the title when lines exist. A prepared release therefore stays unchanged when `make check` reruns the command. Other subsections (`make pin`'s "API changes") are left alone. Without `CHANGELOG.md` and with no lines, nothing is written.

### D4. `make release-prep VERSION=x.y.z`

`sdktool release-prep --version x.y.z [--date YYYY-MM-DD]` first refuses a local pin (`spec/spec.lock` source `local`) without touching a file, and an invalid version. It then runs the tooling update of D3, renames `## Unreleased` to `## x.y.z - <date>` (today unless `--date`), or, without an Unreleased section, adds that heading with one line ("First release, generated from `d-bryan/vulnfeed` <tag>." when no tag exists, else "No changes since the previous release."), and writes `VERSION`. The make target then runs `make generate docs compat` and prints one line telling the owner to run `make test-integration` before tagging. It creates no tag and starts no stack.

### D5. `sdktool compat`

Rows for the five SDKs from `VERSION`, `openapi.info_version` and `server.tag` of `spec/spec.lock`, the generator version from `OPENAPI_GENERATOR_IMAGE`, and the minimum runtime read from each SDK's generated build files: Go from `go.mod` (`go 1.23`), Java from `maven.compiler.source` in `pom.xml`, Python from `requires-python` in `pyproject.toml`, Angular from the `@angular/core` peer range in `package.json`, and typescript-fetch from `engines.node` in `package.json`, shown as "not declared" while the generator writes none. Each SDK's package version (`package.json`, `pom.xml`, `pyproject.toml`, Go's README "Package version") must equal `VERSION`; a mismatch fails naming the SDK. The table replaces the text between the two markers; a missing marker fails without writing.

### D6. Make and CI

`make bump-check`, `make changelog`, `make compat` and `make release-prep` wrap the subcommands (`bump-check` gets the oasdiff image and `ENGINE`). `release-files: compat changelog bump-check`, then `sdktool drift README.md CHANGELOG.md`, joins `CHECK_TARGETS` last. CI job `release-files` checks out with `fetch-depth: 0`, so the tags are present, and runs `make release-files`; it needs Docker only when a tag exists and oasdiff runs.

### D7. The 0.1.0 release commit

The last task runs `make release-prep VERSION=0.1.0` and commits the result as the release commit of this change (`VERSION` is already `0.1.0`, so the SDKs do not change; `CHANGELOG.md` gains `## 0.1.0 - <date>`, and the README table fills in). The owner tags `v0.1.0` after the merge.

## Risks / Trade-offs

- [A shallow clone has no tags, so every check sees a first release] → CI fetches full history; locally a clone has its tags.
- [The changelog target rule depends on the tag not existing yet] → once `v<VERSION>` is tagged, the next tooling change goes to `## Unreleased`, as intended.
- [Only the Tooling lines are rebuilt, so a hand edit elsewhere in `CHANGELOG.md` (an API changes block of `make pin`, the first-release line) passes the drift check] → rebuilding those would mean rerunning oasdiff over every pin in history; the requirement now names the Tooling lines, and review covers the rest.
- [Breaking detection relies on oasdiff's rules] → the same tool `make pin` already uses for the API changes block, pinned by digest.
