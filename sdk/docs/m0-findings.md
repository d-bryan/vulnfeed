# M0 findings

Date: 2026-11-30
Server: `d-bryan/vulnfeed` `v0.1.0` (commit `efc64b5`); spec files `api/openapi.yaml` (SHA-256 `925564ae085313bea240693195c6bd00b301731b0dcc1f1abfeca12d66e41d5b`) and `api/openapi-3.0.yaml` (SHA-256 `21d03a1a8ce6f408123c67649091755b1272495e0cfe9268e27db8a58b000342`).
Images: `ghcr.io/d-bryan/vulnfeed:0.1.0` (digest `sha256:dd9f0c305c1ee38096edd6d47c875cb7dd5d65f515b76d652f4a295d4295cd24`) and `ghcr.io/d-bryan/vulnfeed-ingest:0.1.0` (digest `sha256:3d6d0292d06119492b2a40ba5ae8b5829d36cf2a9de8d6a153a7cbe0fd6b58d9`), both labelled revision `efc64b5`.
Generator: `docker.io/openapitools/openapi-generator-cli:v7.25.0`, digest `sha256:7e9378b58c055ad0efb6d93e364ddbf1584c2eb91bdfe1ac3f1b08362a76002e`.
Toolchains: `mise.toml` (Go 1.27.4, Temurin 21.0.13.1, Maven 3.10.2, Node 24.22.3, Python 3.13.18). Prism: `@stoplight/prism-cli` 5.16.0.

M0 is a throwaway spike (CLAUDE.md). Everything it generated lived in a scratch directory outside the repo; this file and `mise.toml` are the only things kept. Each finding ends with what it changes in the plans.

## 1. Summary

| Question | Answer | Plan impact |
|---|---|---|
| Do the five SDKs build from the server's 3.0 file? | Yes, all five pass their gates | Python gate needs `types-python-dateutil` |
| Do the 3.0 and 3.1 files agree (parity, residual)? | Yes, no difference, no 3.1 leftovers | None; ADR-0016 confirmed |
| Typed `ErrorModel` in every SDK? | No: Go and Python only | **Owner decision** (section 4) |
| Undeclared fields tolerated (TEST-020)? | Yes in all five | None; one enum risk noted |
| `FILTER` by `operationId` list? | Works | None; SPEC-002 4.4 confirmed |
| `httpUserAgent` honoured? | Go and Python only | Differences go to `tests/README.md` as planned |
| Client-side pattern and `maxItems` checks? | No pattern checks anywhere; Python checks `maxItems` | Scenario alternatives already cover it |
| Generation deterministic? | Yes, with `hideGenerationTimestamp=true` for Java | SPEC-002 4.5 Java row |
| Go module path | Needs `--git-host`, `--git-user-id`, `--git-repo-id` CLI flags | SPEC-002 4.2 and 4.5 |
| Prism on the 3.1 contract | Usable static mocks, `Prefer: code` honoured, invalid requests answered `422` | Contract test must not follow `nextCursor` |
| asciidoc include layout | Fits through `intro.adoc`; no template override | SPEC-004 4.2 |
| Angular under Vitest in Node | Works with zoneless change detection and a Vitest dedupe config | SPEC-003 5 |
| Trimmed snapshot ingest | See section 9 | See section 9 |

## 2. Spec intake (SPEC-001 sections 4.3, 4.4; ADR-0016)

- `openapi: 3.1.0` and `openapi: 3.0.3`; both `info.version` `0.1.0`, matching the tag.
- Parity: identical paths, methods, `operationId`s, tags, parameters and response codes; identical 66 component schema names.
- Residual: no type list, `const`, schema-level `examples` array or numeric exclusive bound in the 3.0 file. 86 `nullable: true`; no `allOf`, `anyOf` or `oneOf`.
- The 3.1 file has no top-level `tags`, no `info.description` and no `info.contact`, as SPEC-001 4.2 already expects (those `spectral:oas` rules are turned off).

ADR-0016 is confirmed.

## 3. Generation and builds

All seven targets generate with exit 0 from both files. Generation from the 3.1 file logs "OpenAPI 3.1 support is still in beta" in every target. The 3.1 output differs from the 3.0 output only in documentation: descriptions next to a `$ref` appear in 3.1, and `example` values are lost in 3.1 (docs fall back to `cveId_example`). No type, nullability, required field or method signature differs. Generating from the 3.0 file stays the right choice.

Build gates (SPEC-003 4.1) on the 3.0 output:

| Target | Gate | Result |
|---|---|---|
| `typescript-fetch` | `npm install`, `tsc --noEmit`, `npm run build` | Pass |
| `typescript-angular` | `npm install`, `npm run build` (ng-packagr) | Pass, with `ngVersion` 20, 21 and 22 |
| `go` | `go mod tidy`, `go vet ./...`, `go build ./...` | Pass |
| `java` | `mvn -B verify -DskipTests` | Pass (Temurin 21, Maven 3.10.2) |
| `python` | venv install, `mypy`, import | Pass once `types-python-dateutil` is installed; without it `mypy` reports the missing `dateutil` stubs |

Plan changes:

- SPEC-003 4.1: the Python gate installs `types-python-dateutil` with `mypy`. The gates use `npm install` until each SDK has a lockfile; the generator writes none.
- SPEC-002 4.5: `typescript-angular` sets `ngVersion: 22.0.0` (the generator's default and the current Angular major, 22.3.0). `typescript-fetch` drops `supportsES6`, which 7.25.0 no longer lists. `java` adds `hideGenerationTimestamp: true`.
- `mise.toml` now pins the local toolchains. `tools/versions.env` (SPEC-005 4.1) must carry the same versions when M1 creates it.

Generated names, before any mapping:

| Target | API classes | Methods (examples) |
|---|---|---|
| `typescript-fetch` | `CveApi`, `CpeApi`, `OvalApi`, `MsrcApi`, `MetaApi` | `getCve({cveId})`, `listCveIds({})`, `getCveRaw` |
| `typescript-angular` | `CveService` and so on | `getCve(cveId, observe?)` |
| `go` | `client.CveAPI` (`*CveAPIService`) and so on | `GetCve(ctx, cveId).Execute()` |
| `java` | `io.github.dbryan.vulnfeed.api.CveApi` and so on | `getCve(String)`, `getCveWithHttpInfo` |
| `python` | `vulnfeed_sdk.CveApi` and so on | `get_cve`, `get_cve_with_http_info` |

All idiomatic; no `operationIdNameMappings` needed. Every target generates exactly the 66 component models and no `*_200_response`. Extra names are only the inline status enums: `SourceStatusStatusEnum` (TypeScript), `SourceStatus.StatusEnum` (Java). `enumNameMappings` stays empty.

Raw access exists everywhere: `*Raw` (fetch), `observe: 'response'` (Angular), the `*http.Response` return (Go), `*WithHttpInfo` (Java), `*_with_http_info` (Python). The "Raw response access" scenario is implementable in all five.

## 4. Errors: only two SDKs give a typed ErrorModel

| Target | On a `404` or `422` problem+json response the caller gets | Typed `ErrorModel` | HTTP status |
|---|---|---|---|
| `typescript-fetch` | `ResponseError` with the raw `Response`; `ErrorModel` is imported but never used | No: caller runs `ErrorModelFromJSON(await e.response.json())` | `e.response.status` |
| `typescript-angular` | `HttpErrorResponse`; `err.error` is parsed JSON typed `any` | No: cast only | `err.status` |
| `go` | `*GenericOpenAPIError`; `Model()` holds a decoded `ErrorModel` for declared statuses, `nil` for undeclared ones | Yes, as `interface{}` | `*http.Response` |
| `java` | `ApiException` with the body as a `String` | No: caller parses with Jackson | `e.getCode()` |
| `python` | `NotFoundException`, `UnprocessableEntityException` and so on; `e.data` is an `ErrorModel` for declared statuses, `None` for undeclared ones | Yes | `e.status` |

The planned requirements say every SDK raises a **typed** `ErrorModel` (contract-testing "Errors surface as typed problems"; eight `sdk-scenarios` scenarios). Three generators do not do that by default. Owner answer D8 (map undeclared statuses to the error model "where M0 shows the generator can") is met by none for undeclared statuses, except operations that declare `default` (`health`, `ready`, `listSources`).

Owner decision (section 10, question 1): a generated typed error helper per SDK (SPEC-002 4.6a), added in `add-sdk-generation`.

## 5. Added fields (TEST-020), nullable arrays, enums

- **Added fields:** every target keeps or ignores undeclared fields. TypeScript models have an index signature and copy extras; Go has `AdditionalProperties map[string]interface{}` filled by `UnmarshalJSON`; Java has `@JsonAnySetter` and disables `FAIL_ON_UNKNOWN_PROPERTIES`; Python copies extras into `additional_properties`. TEST-020 should pass in all five without a fix.
- **Nullable arrays:** decode `null` in all five (`Array<T> | null`, nil slice, `@Nullable List`, `Optional[List]`).
- **Enums:** Java (`IllegalArgumentException`) and Python (`ValueError`) reject an unknown `SourceStatus.status` value. A new status added by the server would break `listSources` in those two SDKs. My recommendation for `add-sdk-customization`: set `enumUnknownDefaultCase: true` where the generator offers it (fetch, Angular, Go, Java), and record Python as a difference. Whether the server treats a new enum value as additive is a question for the server's contract rules.
- Prism's dynamic mode adds random undeclared properties to every object (because of `additionalProperties: true`), which gives TEST-020 a source of added fields without a stub; it is random, so the planned doctored response stays the deterministic test.

## 6. User agent and client-side validation

- `httpUserAgent` is not a per-generator option in any target's `config-help`, but the general property works in Go (`Configuration.UserAgent`) and Python (`default_headers['User-Agent']`). `typescript-fetch` and Java (`native`) ignore it; Angular runs in browsers, which forbid setting `User-Agent`. The planned requirement already allows this ("listed in `tests/README.md`"). Java could set it through `ApiClient.setRequestInterceptor` in tests; that is a test detail, not an SDK change.
- No target checks the `cveId` or `kbId` patterns before sending. Only Python enforces the 50-ID batch limit (pydantic `max_length=50`). The `sdk-scenarios` alternatives ("or the SDK's own validation error") cover exactly this: Python's "Batch over the limit" raises a pydantic `ValidationError`; every other case reaches the server and gets a `422`.

## 7. Operation filter, determinism, Go module path

- `--openapi-normalizer FILTER=operationId:<list of 14>` removes `health` and `ready` from the Go SDK and keeps `ListSources` in `MetaAPIService`. SPEC-002 4.4's `excludeOperations` design works.
- Determinism: two runs give identical output for `typescript-fetch`, `typescript-angular`, `go` and `python`. Java differs in 83 files, only in the `date` of the `@Generated` annotation and the README build date; `hideGenerationTimestamp=true` makes two Java runs identical.
- Go module path: `gitHost`, `gitUserId` and `gitRepoId` passed as additional properties are ignored, giving `module github.com/GIT_USER_ID/GIT_REPO_ID`. The CLI flags `--git-host github.com --git-user-id d-bryan --git-repo-id vulnfeed-sdk/sdks/go` give `module github.com/d-bryan/vulnfeed-sdk/sdks/go`. SPEC-002 4.2 config shape needs a place for these flags (they go into `build/config/go.args`). Package name `vulnfeed` as planned.
- Log noise: Python logs "Failed to get the schema name: null" once, with no visible effect (all 66 models generated). asciidoc logs "base part for include markup lambda not found" when `specDir` and `snippetDir` are unset.

## 8. Prism 5.16.0 and the asciidoc layout

Prism mock on `api/openapi.yaml` (3.1):

- Static mode builds bodies from schema-level `examples` and type placeholders (`"string"`); usable for shape and status assertions. The recommended server change for response-level examples (`DEPENDENCIES.md`) is not needed.
- `Prefer: code=404` returns `404` with an `ErrorModel` body whose `status` is `400` and `title` `Bad Request` (the schema examples). The contract scenario already asserts the HTTP status, not the body's `status`.
- Request validation: a missing required `title` (`searchCpes`), a `cveId` of `CVE-12`, `limit=0` and a 51-ID batch each get `422` with a problem body. The "Requests conform to the contract" scenario works.
- Static `nextCursor` is the literal `"string"`, so a contract test must never follow it.
- 3.1 support: Prism loads and serves the 3.1 file without errors.

asciidoc (`specDir`, `snippetDir`):

- The generator emits `include::{specDir}intro.adoc[opts=optional]` and, per operation, `spec.adoc`, `implementation.adoc`, `http-request.adoc` and `http-response.adoc` under `{specDir}` or `{snippetDir}` plus the path and method. An include is written only if the file exists at generation time; otherwise it becomes a "markup not found" comment.
- There is one global hook, `intro.adoc`. The five handwritten sections fit without a template override: `intro.adoc` holds the introduction and includes the other four files. SPEC-004 4.2 should say so.
- `specDir` and `snippetDir` are written into `index.adoc` as attributes with the path the generator saw (a container path). The render step must override them (`asciidoctor -a specDir=<path>`), or generation must use a path that also resolves from `docs/api/asciidoc/`.
- The html2 `appDescription` default comes from `info.description`, which `vulnfeed` lacks; set it in `config/docs-html2.yaml`.

## 8a. Angular under Vitest in Node

The generated Angular 22 SDK runs under Vitest 3 in Node against the Prism mock without a test app: `TestBed.initTestEnvironment(BrowserTestingModule, platformBrowserTesting())`, providers `provideZonelessChangeDetection()`, `provideHttpClient(withFetch())` and `BASE_PATH`, and `import '@angular/compiler'` first, because ng-packagr publishes a partially compiled library. With the SDK linked from its build folder (its own `node_modules`), the first run failed with `NG0203`: two copies of `@angular/core`. A `vitest.config` with `resolve.dedupe` for `@angular/core`, `@angular/common`, `@angular/platform-browser` and `rxjs`, and `server.deps.inline` for the SDK, fixed it. Recorded in SPEC-003 section 5.

## 9. Trimmed snapshot ingest

Settings (shared by ingest and serve): CVE feeds `nvd` and `paloalto`; CPE feed `nvd`; OVAL `debian` `12` only, every other family `[]`; MSRC pinned to `vulsio/windows-vuln-feed` commit `be0cda9a1595f6a83bfaa57ca6efa47dbc52a506`; `stale_after: 87600h`. PostgreSQL `18-alpine`, roles from `deploy/initdb/10-roles.sh` and `deploy/sql/roles.sql` at `v0.1.0`. Podman machine: 8 CPUs, 14.9 GiB.

| Step | Wall time | Peak memory (container) |
|---|---|---|
| `ingest cve` (`nvd`, `paloalto`) | 345 s | 2.06 GB |
| `ingest cpe` (`nvd`) | 398 s | 4.41 GB |
| `ingest msrc` (pinned commit) | 6 s | 6 MB |
| `pg_dump` partial | about 20 s | |
| `ingest oval` (`debian` `12`) | 16 s | 0.94 GB |
| `pg_dump` full | about 20 s | |
| Total | about 13.5 min | |

Database 3.5 GB; `fixtures-partial.dump` 294 MB; `fixtures.dump` 307 MB. Every enabled item reports `ok`, every disabled feed `disabled`. A developer machine handles it comfortably; a standard hosted CI runner probably would too, but ADR-0017 keeps it local regardless.

`listSources` `upstreamVersion` reads `v0.16.2` (CVE), `v0.10.0` (CPE), `v0.15.3` (OVAL) and the commit SHA (MSRC): library versions, as the final review found. Dump SHA-256 is the right snapshot identity (SPEC-003 4.5).

Content against the scenario needs (SPEC-003 4.4a), all met by this trimmed set:

| Need | Found |
|---|---|
| CVE with records in two feeds | `CVE-2017-7529`: one `nvd` and one `paloalto` record |
| CPE matched by three or more CVEs | `cpe:/o:paloaltonetworks:pan-os`: more than 50 (first page full, `nextCursor` present) |
| Paging with `limit=2` | `items` of two, opaque `nextCursor` |
| CPE title search | The full title `Palo Alto Networks PAN-OS` returns `cpe:/o:paloaltonetworks:pan-os:-` first (score 1). Short queries such as `PAN-OS` rank other products first; `expected.yaml` must hold a full title |
| OVAL package | `debian` `12` `openssl` has definitions, more than one page at `limit=3` |
| Unconfigured release | `debian` `11` answers `404` |
| KB with supersedence | `5034441` is superseded by `5042320` and `5046400`, so the old preferred example KB works |
| Current KB | to be picked from the data when `expected.yaml` is written (any KB without an entry answers `404`) |
| MSRC CVE with product and KB | `CVE-2024-21412`: 20 products, for example `Windows 10 Version 1809 for x64-based Systems` with KB `5034768` |

Real server answers, for the scenarios:

- Unknown CVE: `404`, `Content-Type: application/problem+json`, body `{"title":"Not Found","status":404,"detail":"no enabled CVE feed has CVE-1999-99999"}`. There is no `type` member.
- `CVE-12`: `422` with `errors[0]` = `{"message":"expected string to match pattern ^CVE-\\d{4}-\\d{4,}$","location":"path.cveId","value":"CVE-12"}`.
- `KB5034441`: `422`, location `path.kbId`.
- 51-ID batch: `422`. Known plus unknown ID: `cves` holds only the known CVE.
- `listSources`: `Content-Type: application/json`.
- A disabled CVE feed's array is JSON `null`, not `[]`; the scenarios already say "empty or null".

Not measured: the partial server's answers. The partial dump was taken before the OVAL ingest; its `listSources` should report `debian` `12` as `never-loaded`, which M3b confirms.

## 10. Questions for the owner

1. **Typed errors in the three SDKs without one.** Answer (owner, 2026-11-30): (a), a generated helper file per SDK through a user defined template. Applied: requirement "Typed error access" in capability `sdk-generation` (`add-sdk-generation`), SPEC-002 section 4.6a; `contract-testing` and `sdk-scenarios` accept the `ErrorModel` "directly or through the SDK's typed error access".
2. **Registry login.** Answer (owner, 2026-11-30): the images stay private for now; making them public is not decided. Applied: `make pin` and `make fixtures` need `podman login ghcr.io` and fail with that instruction without it (scenarios in `spec-pinning` and `integration-testing`); `DEPENDENCIES.md` lists it as a local prerequisite and no longer recommends public images.
   Update 2026-12-11: the images were made public on 2026-12-10. `make pin` and `make fixtures` pull them without a login and print the `podman login ghcr.io` instruction only when the registry refuses an anonymous pull (SDK-04).

## 11. Plan corrections to make with `/opsx:update`

Applied on 2026-11-30 together with the answers above (`/opsx:update` on `add-sdk-generation`, `add-contract-testing`, `add-integration-testing`, `add-spec-pinning` and `add-sdk-customization`, plus the SPEC, ADR-0015 and repo documents):

| Where | Correction |
|---|---|
| SPEC-002 4.2, 4.5 | Go module path through `--git-host`, `--git-user-id`, `--git-repo-id` CLI flags (written to `build/config/go.args`), not additional properties |
| SPEC-002 4.5 | `typescript-angular` `ngVersion: 22.0.0`; `typescript-fetch` drops `supportsES6`; `java` adds `hideGenerationTimestamp: true`; `httpUserAgent` noted as honoured by Go and Python only |
| SPEC-002 4.5, `add-sdk-customization` | `enumUnknownDefaultCase: true` for fetch, Angular, Go and Java; Python's rejection of unknown enum values recorded as a difference |
| SPEC-002 5 | Close the answered questions; keep the error one until question 1 is answered |
| SPEC-003 4.1 | Python gate installs `types-python-dateutil`; gates use `npm install` (no lockfile from the generator) |
| SPEC-003 4.3 | Prism 5.16.0 confirmed: static mocks usable, `Prefer: code` honoured, invalid requests answered `422`; contract tests never follow `nextCursor` |
| SPEC-003 4.4a | Record the measured trimmed set (`nvd` and `paloalto` CVE feeds, `nvd` CPE, `debian` `12`, MSRC pinned) as the starting point for `test/fixtures/vulnfeed-config.yaml`, with the measurements |
| SPEC-003 4.5 | `expected.yaml` stores a full CPE title for the search scenario |
| SPEC-004 4.1, 4.2 | Set html2 `appDescription` explicitly; `intro.adoc` includes the other four sections; render overrides `specDir` |
| SPEC-001 5, SPEC-003 5, SPEC-004 5, DEPENDENCIES.md | Close the open questions (no response-level examples needed); drop that recommended server item; tick every M0 assumption |
| SPEC-005 4.1 | `tools/versions.env` lists the `mise.toml` versions; Prism 5.16.0 |
| `add-sdk-generation` | Requirement "Go module path" |
| `add-sdk-customization` | Requirement "Unknown enum values are accepted" |

ADR-0015, ADR-0016 and ADR-0017 are confirmed by M0: the server's 3.0 file is fit for generation, all five SDKs build from it, and the trimmed snapshot is practical on a developer machine. No superseding ADR is needed.
