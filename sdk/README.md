# vulnfeed-sdk

[![ci](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml?query=branch%3Amaster)
[![tag](https://img.shields.io/github/v/tag/d-bryan/vulnfeed?filter=sdk%2Fv*&sort=semver)](https://github.com/d-bryan/vulnfeed/tags)
[![license](https://img.shields.io/github/license/d-bryan/vulnfeed)](LICENSE)

Client SDKs and API reference docs for [vulnfeed](https://github.com/d-bryan/vulnfeed), a Go service that collects CVE, CPE, OVAL and MSRC (Microsoft security update) data from public sources into SQLite files it manages and serves it through one REST API.

Everything in this directory is generated from one pinned server release. The server describes its API in OpenAPI 3.1 and also publishes an OpenAPI 3.0.3 version of it. The SDK pipeline checks both, runs [openapi-generator](https://github.com/OpenAPITools/openapi-generator) on the 3.0 file, then tests each SDK against a mock server and against the real server, built from the same checkout and loaded with a small generated dataset.

These SDKs are the `sdk/` directory of the vulnfeed monorepo, [d-bryan/vulnfeed](https://github.com/d-bryan/vulnfeed). The [docs site](https://d-bryan.github.io/vulnfeed/) covers how its parts fit together: the server ([`server/`](../server/)), these SDKs, the React demo client that calls the server through the TypeScript SDK ([`web/`](../web/)), the Helm charts ([`deploy/`](../deploy/)) and the site itself ([`docs/`](../docs/)).

One version covers all five SDKs; [Compatibility](#compatibility) shows the current one and the server release it was generated from. The SDKs are not published to package registries, by design ([ADR-0027](docs/adr/0027-release-please-owns-versions-changelog-and-tags.md), restating ADR-0010); use them from a checkout.

## Why this repo exists

The generated code is the least interesting part. The pipeline around it is the point:

- **One hash-checked spec, from the server beside it.** `make spec-intake` reads the server's spec from `../server/api/` and records the server version, the commit that last changed the spec, the SHA-256 of both spec files and the image index digests in `spec/spec.lock`, and `make spec` checks those hashes before anything is generated ([ADR-0025](docs/adr/0025-monorepo-in-tree-spec-intake.md)).
- **No drift.** CI regenerates all five SDKs and both API references and fails when the result differs from what is committed ([ADR-0005](docs/adr/0005-commit-generated-output-with-drift-checks.md)).
- **Two test layers.** In CI every SDK is contract-tested against a Prism mock of the spec; every SDK also runs the same client scenarios against the real server image built from this checkout, on invented data the server's own load code writes ([ADR-0008](docs/adr/0008-test-layers.md), [ADR-0028](docs/adr/0028-one-version-and-synthetic-integration-data.md)).
- **One version, enforced.** release-please sets the version and writes the changelog from the commits, the compatibility table is generated, and `make bump-check` refuses a version that grew less than the contract changes since the latest tag require ([ADR-0027](docs/adr/0027-release-please-owns-versions-changelog-and-tags.md)).

## SDKs

| SDK | Folder | Example |
|---|---|---|
| TypeScript (fetch) | [typescript-fetch](typescript-fetch) | [kb-superseded](examples/typescript-fetch/kb-superseded) |
| TypeScript (Angular) | [typescript-angular](typescript-angular) | [kb-superseded](examples/typescript-angular/kb-superseded) |
| Go | [go](go) | [kb-superseded](examples/go/kb-superseded) |
| Java | [java](java) | [kb-superseded](examples/java/kb-superseded) |
| Python | [python](python) | [kb-superseded](examples/python/kb-superseded) |

Each example does the same thing: ask whether a Microsoft KB has been superseded, and print the newest KB that supersedes it, for a KB number given as its one argument (for example `go run . 5034441` in `examples/go/kb-superseded`, against `VULNFEED_URL`, default `http://127.0.0.1:8080`). Read them side by side to compare the SDKs.

The SDKs are not published to package registries. Use them from a local checkout; each SDK folder's README shows how. `make generate` regenerates them from the pinned spec and `make build` runs each SDK's build gate (`LANG=<target>` for one).

### Contract version

Every SDK exposes `SERVER_TAG`, `SPEC_SHA256`, `SDK_VERSION` and `GENERATOR_VERSION`: the server version (`vX.Y.Z` when the spec is that server release's, else `vX.Y.Z+<short commit>` of the last commit that changed the spec, such as `v0.1.3+0a3515d`; a string, not strict semver), the SHA-256 of its OpenAPI 3.0 file, the SDK version and the openapi-generator version it was generated from (Go `vulnfeed.SERVER_TAG`, Java `SpecVersion.SERVER_TAG`, Python `vulnfeed_sdk.spec_version`, fetch `@d-bryan/vulnfeed-sdk-fetch/dist/specVersion.js`, Angular `@d-bryan/vulnfeed-sdk-angular/spec-version`). The SDKs leave out the server's `health` and `ready` probes.

### Errors

Every SDK has one way to read a failed call as its HTTP status plus the server's `ErrorModel`, for any status, declared or not; a body that is not a problem document gives a status and no model:

| SDK | Helper |
|---|---|
| TypeScript (fetch) | `import { toProblem } from '@d-bryan/vulnfeed-sdk-fetch/dist/problem.js'`; `await toProblem(e)` returns `{ status, error? }` |
| TypeScript (Angular) | `import { toProblem } from '@d-bryan/vulnfeed-sdk-angular/problem'`; `toProblem(e: HttpErrorResponse)` returns `{ status, error? }` |
| Go | `status, model := vulnfeed.AsProblem(err, resp)` with the error and `*http.Response` from `Execute()` |
| Java | `Problems.status(e)` and `Problems.errorModel(e)` (an `Optional<ErrorModel>`) for an `ApiException e` |
| Python | `status, model = to_problem(e)` from `vulnfeed_sdk.problem`, for an `ApiException e` |

### Generated docs

The fetch, Go, Java and Python SDKs include generated Markdown docs under `docs/`. The `typescript-angular` generator writes none; for Angular, use the API reference (HTML and AsciiDoc, capability `api-docs`).

## Compatibility

<!-- compat:start -->
| SDK | SDK version | Spec version | Server version | Generator | Minimum runtime |
|---|---|---|---|---|---|
| typescript-fetch | 0.1.4 | 0.1.1 | v0.1.3+0a3515d | 7.25.0 | not declared |
| typescript-angular | 0.1.4 | 0.1.1 | v0.1.3+0a3515d | 7.25.0 | Angular ^22.0.0 |
| go | 0.1.4 | 0.1.1 | v0.1.3+0a3515d | 7.25.0 | Go 1.23 |
| java | 0.1.4 | 0.1.1 | v0.1.3+0a3515d | 7.25.0 | Java 11 |
| python | 0.1.4 | 0.1.1 | v0.1.3+0a3515d | 7.25.0 | Python >=3.10 |
<!-- compat:end -->

## API reference

- AsciiDoc: [docs/api/asciidoc/index.adoc](docs/api/asciidoc/index.adoc)
- HTML: [docs/api/html/index.html](docs/api/html/index.html)

Both document every operation of the pinned server release, including the `health` and `ready` probes the SDKs leave out. `make docs` regenerates them and checks them. The AsciiDoc reference includes handwritten sections from `docs/asciidoc/includes/` (sources and staleness, paging, errors, OVAL releases) through attributes that hold the generator's container path, so render it with them set, from `docs/api/asciidoc/`:

```sh
asciidoctor -a specDir=../../asciidoc/includes/ -a snippetDir=../../asciidoc/includes/ index.adoc
```

GitHub's preview does not process includes, so it shows the operations without the handwritten sections.

## How it is built

```
server in this checkout
  ../server/api/openapi.yaml (3.1)     --make spec-intake--> spec/upstream/openapi.yaml
  ../server/api/openapi-3.0.yaml (3.0) --make spec-intake--> spec/upstream/openapi-3.0.yaml
                                             |
                       make spec: hashes, 3.0 validation, residual and parity checks
                                             v
                                  spec/derived/openapi-3.0.yaml
                                             |
                     make generate and make docs (openapi-generator 7.25.0)
                                             v
   go/ java/ python/ typescript-*/ (5 SDKs, make generate)   docs/api/* (HTML, AsciiDoc, make docs)
                |
     make test-contract (Prism on the 3.1 spec; in CI)
     make test-integration (server image built from this checkout, on generated data; not in make check)
```

## Testing

`test/` holds the shared harness (the Prism mock, the compose stack of the integration tests and their expected data), and `tests/<target>/` holds each SDK's handwritten tests.

- **In CI** (on pushes to `master` and pull requests into it; every job in [SPEC-005 section 4.5](docs/specs/SPEC-005-release-tooling-and-ci.md)): the branch flow check, the workflow lint, the `sdktool` checks (vet, lint, formatting and the repository checks), spec pinning and intake, generated SDK drift, build gates and unit tests for the five SDKs, contract tests against a Prism mock of the 3.1 contract with the added-field tests, the scenario coverage check, the API reference render, link and drift checks, and the release files (compatibility table, changelog, version rules).
- **Setup:** `mise trust && mise install` installs the pinned toolchains (`mise.toml`). The server's images on `ghcr.io` are public, so `make spec-intake` needs no login. A fork with private images needs `podman login ghcr.io` with a token that can read them.
- **Integration, outside `make check`:** `make test-integration` builds the server's `serve` image from `../server/Dockerfile`, generates the dataset with the server's `cmd/synthdata` and runs every client scenario in every SDK against it. It needs a container engine and no network access to any feed.

**Commands:** after `make build`, `make test-unit` runs the typed error helper tests, `make test-contract` the contract and added-field tests against a Prism mock it starts and stops itself, and `make scenarios-check` prints which client scenario each SDK implements. `make test-integration` builds the server image and the dataset, then runs every scenario and example against that server. `LANG=<target>` runs one SDK. [tests/README.md](tests/README.md) explains the layout, the markers and where the SDKs differ.

**Checks:** `make check` runs exactly what CI runs, in the same order; run it before opening a pull request.

Design: [ADRs](docs/adr/README.md), [requirements](docs/requirements/README.md), [design](docs/specs/README.md), [design docs and plans](docs/superpowers/), [project structure](docs/PROJECT_STRUCTURE.md).

## Changelog

[CHANGELOG.md](CHANGELOG.md) is written by [release-please](https://github.com/googleapis/release-please) from the Conventional Commits that touched `sdk/` ([ADR-0027](docs/adr/0027-release-please-owns-versions-changelog-and-tags.md)). What the commits do not show goes into the release pull request's comment: `make -s changelog` prints the API changes between the specs, the Requirements lines (each SDK requirement added, changed or removed, [ADR-0024](docs/adr/0024-changelog-lists-requirement-changes.md)) and the Tooling lines (tool versions and image digests), all since the latest `sdk/v*` tag. Nobody edits the changelog by hand.

## Releases

One version, in `VERSION`, covers all five SDKs. release-please keeps a release pull request open that sets `VERSION` from the commit types since the latest `sdk/v*` tag (the unprefixed `v*` tags in the monorepo are the server's) and adds the changelog entry. A job on that pull request runs `make release-pr`, which regenerates every SDK, the API references and the compatibility table for the new version, commits the result, and posts `make -s changelog` as a comment. A breaking API change needs a major bump (a minor one before 1.0), any other API change a minor bump, and tooling alone a patch; `make bump-check` fails the release pull request when release-please's bump is smaller and names the `Release-As:` commit footer that fixes it. Before merging the release pull request:

```sh
make test-integration             # local only; CI does not run it
```

`make release-pr` refuses every lock but a workspace intake of committed spec files (`make spec-intake`, [ADR-0025](docs/adr/0025-monorepo-in-tree-spec-intake.md)): a release is built from the server spec in the same commit. Merging the release pull request is the release: release-please tags `sdk/vx.y.z` and creates its GitHub Release, and the monorepo's release workflow tags `sdk/go/vx.y.z` on the same commit for the Go module. Nothing is published to a package registry.

Tag `sdk/v0.1.1` (imported from `v0.1.1`) was cut before its release commit was prepared, so its contents report version `0.1.0`. Use `0.1.2` or later.

## How this was built

I set the design before any code: the requirements in [`docs/requirements/`](docs/requirements/README.md), the decisions in [`docs/adr/`](docs/adr/README.md), and the gates `make check` runs. Coding agents (Claude Code) wrote the implementation, one change at a time, each planned as a design doc and then a plan: OpenSpec changes until 2026-12-08 (kept in [`docs/history/openspec/`](docs/history/openspec/)), Superpowers designs and plans since ([`docs/superpowers/`](docs/superpowers/)). Every change had to pass the same gates CI runs: the branch flow check, the workflow lint, the spec pipeline, the drift checks on generated output, the build gates, the unit and contract tests, the scenario coverage check and the release files. [`CLAUDE.md`](CLAUDE.md) holds the instructions the agents work from, and [`.claude/`](.claude/settings.json) enables the Superpowers plugin for the project. The commit history is the agents' task-level record, about 170 commits between 2026-11-20 and 2026-12-10.

## License

Apache-2.0. Vulnerability data served by the API comes from third party sources; see the server's README for attribution and terms.
