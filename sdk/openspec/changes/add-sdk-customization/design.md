# Design

## Context

See proposal.md for why. What this change builds on:

- `sdktool render-config` (`internal/genconfig`, `add-sdk-generation` D1) merges `config/common.yaml`, `config/sdk-common.yaml` and `config/sdk-<target>.yaml`, substitutes `${VERSION}`, and writes the `-c` file (`additionalProperties`, `templateDir`, `files`) and the `.args` lines (global properties, normalizer rules, mappings, git flags) for each target.
- Each SDK already carries one supporting file from `templates/<target>/`, the typed error helper, wired through `files` entries; typescript-fetch's is imported as `dist/problem.js` and Angular's is a secondary entry point (SPEC-002 section 4.6a). No default template is overridden, and the register in SPEC-002 section 4.8 stays empty.
- `sdktool contract-coverage` already subtracts `excludeOperations` from the operations it requires (`add-contract-testing` D5), so the contract tests for `health` and `ready` stop being required as soon as the list names them, and stop compiling once the operations are gone.
- M0 (`docs/m0-findings.md` sections 5 and 6): the `FILTER` normalizer accepts an `operationId` list; `httpUserAgent` works in Go and Python only; Java and Python reject an unknown `SourceStatus.status`; `enumUnknownDefaultCase` exists for fetch, Angular, Go and Java.

## Goals / Non-Goals

**Goals:**

- Every customization through config and supporting files (ADR-0007), with no template override.
- The operation filter computed from the pinned spec on every render, so a new operation needs no config change.

**Non-Goals:**

- Setting `User-Agent` where the generator has no option (fetch, Java `native`, Angular in browsers): that would need template overrides or caller code, and the requirement accepts a recorded difference.
- An unknown enum value in Python, which has no generator option for it.

## Decisions

### D1. The operation filter is rendered from the spec

`excludeOperations: [health, ready]` goes into `config/sdk-common.yaml` (SPEC-002 section 4.4). `render-config` reads every `operationId` of `spec/derived/openapi-3.0.yaml`, fails naming any excluded ID the spec does not declare, and adds `--openapi-normalizer FILTER=operationId:<id>|<id>` with every remaining ID, sorted, next to the existing normalizer rules. `excludeOperations` itself is a repo key and is not passed to the generator. The operation list comes from the same file the generator reads, so the filter cannot name an operation the generator does not see.

The contract tests of `health` and `ready` are deleted in all five languages in the same change; `contract-coverage` requires 14 operations after it.

Alternative: the tag filter (`FILTER=tag:`) cannot drop two operations of `meta` and keep `listSources`.

### D2. Generation inputs for the version constants

`render-config` adds four `additionalProperties`, read at render time:

| Property | Source | Constant |
|---|---|---|
| `vulnfeedServerTag` | `server.tag` in `spec/spec.lock` | `SERVER_TAG` |
| `vulnfeedSpecSha256` | `openapi30.sha256` in `spec/spec.lock`: the 3.0 file the SDK is generated from (ADR-0016) | `SPEC_SHA256` |
| `vulnfeedSdkVersion` | `VERSION` | `SDK_VERSION` |
| `vulnfeedGeneratorVersion` | the tag of `OPENAPI_GENERATOR_IMAGE` in `tools/versions.env`, without `v` | `GENERATOR_VERSION` |

A new pin, a version bump or a generator update therefore changes the version file at the next `make generate`, which the drift check enforces.

### D3. The spec version file per SDK

One supporting file per target, beside the typed error helper, exposed so callers can import it:

| Target | Template | Destination | Imported as |
|---|---|---|---|
| `typescript-fetch` | `specVersion.mustache` | `src/specVersion.ts` | `@d-bryan/vulnfeed-sdk-fetch/dist/specVersion.js` |
| `typescript-angular` | `specVersion.mustache`, `spec-version-ng-package.mustache` | `spec-version/index.ts`, `spec-version/ng-package.json` | `@d-bryan/vulnfeed-sdk-angular/spec-version` (secondary entry point, like `problem`) |
| `go` | `spec_version.mustache` | `spec_version.go` | `vulnfeed.SERVER_TAG` |
| `java` | `SpecVersion.mustache` | `src/main/java/io/github/dbryan/vulnfeed/SpecVersion.java` | `SpecVersion.SERVER_TAG` |
| `python` | `spec_version.mustache` | `vulnfeed_sdk/spec_version.py` | `vulnfeed_sdk.spec_version.SERVER_TAG` |

The constant names are the requirement's, in every language, including Go (exported, upper case). SPEC-002 section 4.6's Angular destination moves to the secondary entry point, because a root `specVersion.ts` is not part of the package's public API.

### D4. User agent and unknown enum values

- `httpUserAgent: vulnfeed-sdk-<target>/${VERSION}` in each `config/sdk-<target>.yaml` (it names the target). Go and Python send it; fetch, Java and Angular are listed in `tests/README.md` with their reasons.
- `enumUnknownDefaultCase: true` in the fetch, Angular, Go and Java configs. Python is listed in `tests/README.md`.

### D5. Tests

- `genconfig` tests (first): the filter lists every non-excluded operation of a fixture spec, including one a new pin adds (`listMsrcKbs`); an unknown exclusion (`getMetrics`) fails naming it; the four version properties come from fixture lock, `VERSION` and `versions.env` files.
- `repocheck` (first): no SDK contains `/healthz` or `/readyz`, every SDK still contains `listSources`; each SDK's version file holds the lock's tag and 3.0 hash, `VERSION` and the generator version.
- Unit tests in `tests/<target>/` with a local server, like the helper tests: Go and Python check the `User-Agent` header; Java, Go, fetch and Angular decode a `listSources` item with status `paused`. They carry `sdk-customization: <title>` labels.

## Risks / Trade-offs

- [`enumUnknownDefaultCase` changes the generated enum types (an extra member)] → the regenerated SDKs build through the existing gates, and the contract and integration tests show nothing else changed.
- [A pin whose spec drops an excluded operation makes `render-config` fail] → intended: the requirement asks for the failure, and the fix is to edit `excludeOperations`.
- [Removing operations changes the public API of the SDKs] → this is the point of the change; no SDK is published, and `CHANGELOG.md` arrives with `add-release-tooling`.
