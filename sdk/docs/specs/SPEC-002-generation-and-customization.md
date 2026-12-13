# SPEC-002: Generation and customization

Status: Design reference
Related: ADR-0004, ADR-0005, ADR-0006, ADR-0007, ADR-0009, ADR-0021, ADR-0015, ADR-0016

## 1. Purpose

Generate five SDKs and two doc formats from `spec/derived/openapi-3.0.yaml` with a pinned openapi-generator, applying customization in the order set by ADR-0007.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `sdk-generation` | `add-sdk-generation` | `docs/requirements/sdk-generation.md` |
| `sdk-customization` | `add-sdk-customization` | `docs/requirements/sdk-customization.md` |

## 3. Requirements

Requirements live in `docs/requirements/`, not in this file (ADR-0021). This file holds the durable design that the requirements and the design docs in `docs/superpowers/specs/` refer to.

## 4. Design

### 4.1 Targets

| Target | Generator | Output folder | Kind |
|---|---|---|---|
| `typescript-fetch` | `typescript-fetch` | `typescript-fetch/` | SDK |
| `typescript-angular` | `typescript-angular` | `typescript-angular/` | SDK |
| `go` | `go` | `go/` | SDK |
| `java` | `java` | `java/` | SDK |
| `python` | `python` | `python/` | SDK |
| `html2` | `html2` | `docs/api/html/` | Docs (SPEC-004) |
| `asciidoc` | `asciidoc` | `docs/api/asciidoc/` | Docs (SPEC-004) |

### 4.2 Config layout and shape

```
codegen/config/
  common.yaml              all targets
  sdk-common.yaml          the five SDK targets
  sdk-<target>.yaml        five files
  docs-html2.yaml
  docs-asciidoc.yaml
```

`sdktool render-config <target>` writes `build/config/<target>.yaml` (the `-c` file: `additionalProperties`, `templateDir`, `files`) and `build/config/<target>.args` (CLI flags for normalizer rules, mappings, global properties and the git coordinates).

Each config file uses this shape:

```yaml
generator: go                  # target files only
additionalProperties: {}       # in the -c file
globalProperties: {}           # --global-property
normalizer: {}                 # --openapi-normalizer
excludeOperations: []          # sdk-common.yaml only; rendered into the normalizer FILTER (section 4.4)
enumNameMappings: {}           # --enum-name-mappings
parameterNameMappings: {}      # --parameter-name-mappings
inlineSchemaNameMappings: {}   # --inline-schema-name-mappings
git: {}                        # --git-host, --git-user-id, --git-repo-id (go only)
templateDir: codegen/templates/go      # optional
files: {}                      # optional, user defined templates
```

M0 found that `gitHost`, `gitUserId` and `gitRepoId` given as additional properties are ignored (the Go SDK then declares `module github.com/GIT_USER_ID/GIT_REPO_ID`); only the CLI flags set them, hence the `git` key.

### 4.3 Invocation

```
$(ENGINE) run --rm -v $(CURDIR):/local:Z $(OPENAPI_GENERATOR_IMAGE)@$(OPENAPI_GENERATOR_DIGEST) \
  generate -i /local/spec/derived/openapi-3.0.yaml \
  -g <generator> -o /local/<output folder> \
  -c /local/build/config/<target>.yaml $(shell cat build/config/<target>.args) \
  --additional-properties=specServerTag=<tag>,specSha256=<hex>,sdkVersion=<VERSION>,generatorVersion=<version>
```

### 4.4 Shared settings

`codegen/config/common.yaml`:

```yaml
normalizer:
  KEEP_ONLY_FIRST_TAG_IN_OPERATION: true
enumNameMappings: {}
additionalProperties:
  appName: vulnfeed
  infoUrl: https://github.com/d-bryan/vulnfeed
  licenseInfo: Apache-2.0
  licenseUrl: https://www.apache.org/licenses/LICENSE-2.0
```

`codegen/config/sdk-common.yaml`:

```yaml
excludeOperations: [health, ready]
globalProperties:
  apiTests: false
  modelTests: false
  apiDocs: true
  modelDocs: true
```

Notes:

- `excludeOperations` is this repo's key, not a generator option. The tag `meta` holds `health`, `ready` and `listSources`, so a tag filter cannot drop the probes and keep `listSources`. `sdktool render-config` reads every `operationId` from the pinned spec, removes the excluded ones, and writes the rest as the normalizer rule `FILTER: "operationId:<id-1>|<id-2>"`, one `|`-separated entry per kept operation, into `build/config/<target>.args`. An operation added by a later pin is therefore kept, not silently dropped. An `excludeOperations` entry that names no operation in the spec fails `render-config`.
- Default normalizer rules in 7.x (`SIMPLIFY_ONEOF_ANYOF`, `SIMPLIFY_BOOLEAN_ENUM`, `SIMPLIFY_ONEOF_ANYOF_ENUM`, `REFACTOR_ALLOF_WITH_PROPERTIES_ONLY`) stay on. `DISABLE_ALL` and `REMOVE_X_INTERNAL=true` are never set; the second would cancel the operation filter.
- `FILTER` syntax for an `operationId` list was confirmed in M0 (section 5).
- The Go and Java generators also write `api/openapi.yaml`, the input spec before the filter, which still lists the excluded probes; both `.openapi-generator-ignore` files leave it out, as nothing reads it at runtime.
- `enumNameMappings` is empty: `vulnfeed`'s three enums (`HealthStatus.status`, `ReadyStatus.status`, `SourceStatus.status`) have plain string values, and CVSS versions are plain strings, not enums.
- `parameterNameMappings` and `inlineSchemaNameMappings` stay empty while the server spec meets the subset rules for named schemas and camel case path parameters. Mappings are not validated by the generator, so each one added needs a build gate or test.

### 4.5 Per target settings

Option names confirmed with `config-help -g <generator>` at 7.25.0 in M0 (`docs/m0-findings.md`).

| Target | `additionalProperties` |
|---|---|
| `typescript-fetch` | `npmName: "@d-bryan/vulnfeed-sdk-fetch"`, `npmVersion: <VERSION>`, `importFileExtension: ".js"`, `stringEnums: true`, `useSingleRequestParameter: true`, `enumUnknownDefaultCase: true` (M4). `supportsES6` is no longer an option in 7.25.0 and is not set. |
| `typescript-angular` | `npmName: "@d-bryan/vulnfeed-sdk-angular"`, `npmVersion: <VERSION>`, `ngVersion: 22.0.0` (the generator's default and the current Angular major; 20, 21 and 22 all build), `fileNaming: kebab-case`, `stringEnums: true`, `enumUnknownDefaultCase: true` (M4) |
| `go` | `packageName: vulnfeed`, `packageVersion: <VERSION>`, `enumUnknownDefaultCase: true` (M4); `git: {host: github.com, userId: d-bryan, repoId: vulnfeed-sdk/sdks/go}`, giving `module github.com/d-bryan/vulnfeed-sdk/sdks/go` |
| `java` | `library: native`, `serializationLibrary: jackson`, `dateLibrary: java8`, `useJakartaEe: true`, `openApiNullable: false`, `hideGenerationTimestamp: true`, `groupId: io.github.dbryan`, `artifactId: vulnfeed-sdk`, `artifactVersion: <VERSION>`, `invokerPackage: io.github.dbryan.vulnfeed`, `apiPackage: io.github.dbryan.vulnfeed.api`, `modelPackage: io.github.dbryan.vulnfeed.model`, `enumUnknownDefaultCase: true` (M4) |
| `python` | `packageName: vulnfeed_sdk`, `projectName: vulnfeed-sdk`, `packageVersion: <VERSION>`. No `enumUnknownDefaultCase` option: Python rejects unknown enum values, recorded in `tests/README.md`. |
| All SDKs | `httpUserAgent: "vulnfeed-sdk-<target>/<VERSION>"` (M4). It is a general property, not listed by any `config-help`; Go and Python honour it, `typescript-fetch` and Java (`native`) ignore it, and Angular runs in browsers, which forbid the header. The three are recorded in `tests/README.md`. |

Docs target settings are in SPEC-004 section 4.1.

Decisions: `hideGenerationTimestamp: true` makes Java generation deterministic (M0: two runs otherwise differ in 83 files, only in the `@Generated` date; the other four targets are deterministic by default). `openApiNullable: false` keeps `JsonNullable` wrappers out of the model types. The `native` library's `pom.mustache` still declares `jackson-databind-nullable` unconditionally (7.25.0), unused by the generated code; the owner accepted that over a template override (2026-11-30), so there is no requirement against it. `defaultToEmptyContainer` is not set, because only Java supports it and the five SDKs should behave the same.

### 4.6 Spec version file (user defined template)

| Target | Template | Destination |
|---|---|---|
| `typescript-fetch` | `codegen/templates/typescript-fetch/specVersion.mustache` | `src/specVersion.ts` |
| `typescript-angular` | `codegen/templates/typescript-angular/specVersion.mustache`, `spec-version-ng-package.mustache` | `spec-version/index.ts` and `spec-version/ng-package.json`, the secondary entry point `@d-bryan/vulnfeed-sdk-angular/spec-version` (a root file is not part of the package's public API) |
| `go` | `codegen/templates/go/spec_version.mustache` | `spec_version.go` |
| `java` | `codegen/templates/java/SpecVersion.mustache` | `src/main/java/io/github/dbryan/vulnfeed/SpecVersion.java` |
| `python` | `codegen/templates/python/spec_version.mustache` | `vulnfeed_sdk/spec_version.py` |

Config entry example:

```yaml
templateDir: codegen/templates/go
files:
  spec_version.mustache:
    templateType: SupportingFiles
    destinationFilename: spec_version.go
```

Each file declares `SERVER_TAG` (`server.tag` in `spec/spec.lock`: the server version, `vX.Y.Z` when the spec is that server release's, else `vX.Y.Z+<short commit>` of the last commit that changed the spec, SPEC-001 section 4.1; MR-SDK-023), `SPEC_SHA256` (`openapi30.sha256`, the 3.0 file the SDK is generated from), `SDK_VERSION` (`VERSION`) and `GENERATOR_VERSION` (the tag of `OPENAPI_GENERATOR_IMAGE`). `sdktool render-config` passes them to the templates as the `additionalProperties` `vulnfeedServerTag`, `vulnfeedSpecSha256`, `vulnfeedSdkVersion` and `vulnfeedGeneratorVersion`, so an intake, a version bump or a generator update shows in the next generation. typescript-fetch's file is imported as `@d-bryan/vulnfeed-sdk-fetch/dist/specVersion.js`.

Template file names must not match a default template name, or they replace it.

### 4.6a Typed error helper (user defined template, M2)

M0 found that only Go (`GenericOpenAPIError.Model()`) and Python (`ApiException.data`) decode a problem+json error body into `ErrorModel`; `typescript-fetch` (`ResponseError`), `typescript-angular` (`HttpErrorResponse`) and Java (`ApiException` with a `String` body) leave it raw, and none decodes it for a status the operation does not declare. The owner chose a generated helper over relaxing the requirement or overriding templates (2026-11-30). Each SDK gets one supporting file, added in `add-sdk-generation` so the M3 contract tests can use it:

| Target | Template | Destination | Offers |
|---|---|---|---|
| `typescript-fetch` | `codegen/templates/typescript-fetch/problem.mustache` | `src/problem.ts`, imported as `@d-bryan/vulnfeed-sdk-fetch/dist/problem.js` | `async function toProblem(e: unknown): Promise<Problem>`, `Problem = { status: number; error?: ErrorModel }`; recognises a `ResponseError` by name, so the CommonJS and ESM builds both work, and rethrows anything else |
| `typescript-angular` | `codegen/templates/typescript-angular/problem.mustache`, `problem-ng-package.mustache` | `problem/index.ts` and `problem/ng-package.json`: an ng-packagr secondary entry point, `@d-bryan/vulnfeed-sdk-angular/problem` (the primary `index.ts` cannot be extended without an override) | `function toProblem(e: HttpErrorResponse): Problem` |
| `go` | `codegen/templates/go/problem.mustache` | `problem.go` | `func AsProblem(err error, resp *http.Response) (int, *ErrorModel)`, decoding `Body()` when `Model()` is not an `ErrorModel` |
| `java` | `codegen/templates/java/Problems.mustache` | `src/main/java/io/github/dbryan/vulnfeed/Problems.java` | `static int status(ApiException e)`, `static Optional<ErrorModel> errorModel(ApiException e)` with the SDK's default `ObjectMapper` |
| `python` | `codegen/templates/python/problem.mustache` | `vulnfeed_sdk/problem.py` | `def to_problem(e: ApiException) -> Tuple[int, Optional[ErrorModel]]`, decoding `e.body` when `e.data` is not an `ErrorModel` |

Each helper returns no `ErrorModel`, rather than raising, when the body is not a problem document. The requirement is "Typed error access" in capability `sdk-generation`; `tests/<target>/` holds one test per SDK covering a declared `404`, an undeclared `418` and a plain text `502`.

### 4.7 Ignore files

Each `<target>/.openapi-generator-ignore` lists only unwanted generator files:

```
git_push.sh
.travis.yml
.gitlab-ci.yml
.github/**
```

M0 adds any other generator CI file it finds. Upstream rules to remember: the file sits in the output root, patterns follow gitignore syntax, and a file cannot be included again once its parent directory is excluded. Handwritten files never live in generated folders, so no `!` rules are needed.

### 4.8 Template override register

Each override of a stock template gets a row: target, template path, upstream version copied from, reason, and the requirement and test that cover it. Review before every generator upgrade. Added templates that produce new files (the typed error helper and the spec version file under `codegen/templates/<target>/`) are supporting files, not overrides, and are not listed. `tools/sdktool/repocheck/overrides_test.go` (run by `make check`) fails when a template that its config does not list under `files` has no row here, and when a row's "Copied from" version is not the openapi-generator version in `tools/versions.env`, so a generator upgrade fails until each override is copied again from the new stock template (capability `sdk-customization`, "Template overrides are registered and pinned"). The generated output of every override is covered by the SDK and docs drift checks (ADR-0005).

| Target | Template | Copied from | Reason | Requirement and tests |
|---|---|---|---|---|
| `asciidoc` | `codegen/templates/docs-asciidoc/model.mustache` | openapi-generator 7.25.0, `author template -g asciidoc`; only line 23 (the property type cell) differs | The stock line writes `<<type>>` for every array item type and every enum property, so `List of <<string>>` and inline enums point at sections that do not exist. The override writes a cross-reference only for a `$ref` to a component schema. No config option, mapping or normalizer changes it (change `fix-asciidoc-xrefs`, design D1). | `api-docs`, "No broken internal links": `sdktool docs-check` on the rendered page in `make docs`; `tools/sdktool/repocheck/docs_test.go` `TestAsciiDocReferenceDoesNotCrossReferencePrimitives` |
| `go` | `codegen/templates/go/client.mustache` | openapi-generator 7.25.0, `author template -g go`; only `formatErrorMessage` and the added `formatErrorField` at the end differ, plus a Mustache comment header that renders nothing | `formatErrorMessage` prints `ErrorModel`'s `Title` and `Detail` with `%s`, and both are `*string`, so `err.Error()` read `422 Unprocessable Entity %!s(*string=0x78c14ef93e40)`. The override reads each field through its pointer and leaves out a nil one. No config option, mapping or normalizer changes the field types or the function; a supporting file cannot redeclare a function of the package, and the server spec keeps the RFC 9457 members optional (SDK-13). | `sdk-customization`, "Readable Go error text": `tests/go/problem_test.go` `TestProblemErrorTextIsReadable`; "Template overrides are registered and pinned": `tools/sdktool/repocheck/overrides_test.go` |

## 5. Answers from M0

M0 answered every open question of this section (`docs/m0-findings.md`, 2026-11-30):

- Errors: typed `ErrorModel` only in Go and Python, and only for declared statuses; closed by the typed error helper (section 4.6a).
- `additionalProperties: true`: modelled as an index signature (TypeScript), an `AdditionalProperties` map (Go), `@JsonAnySetter` with `FAIL_ON_UNKNOWN_PROPERTIES` off (Java) and `additional_properties` (Python). Every SDK decodes undeclared fields; TEST-020 needs no fix.
- Nullable arrays: decode JSON `null` in all five.
- Method names: idiomatic in all five (`getCve`, `GetCve`, `get_cve`); no `operationIdNameMappings`.
- Client-side validation: no target checks the `cveId` or `kbId` patterns; only Python checks the batch `maxItems` (pydantic). The `sdk-scenarios` error scenarios allow the SDK's own validation error for exactly this.
- `httpUserAgent`: Go and Python only (section 4.5).
- `FILTER: "operationId:<id-1>|<id-2>"` keeps exactly the listed operations; with the 14 non-probe IDs, `health` and `ready` disappear and `listSources` stays (section 4.4).
- Model names: exactly the 66 component schemas; the only extra names are the inline status enums (`SourceStatusStatusEnum` in TypeScript, `SourceStatus.StatusEnum` in Java). `enumNameMappings` stays empty.
- Minimum runtimes in the generated build files: Java 11 (`maven.compiler.source`), Python 3.10 (`requires-python`), Go 1.23 (`go.mod`), `typescript-fetch` TypeScript 4 or 5, `typescript-angular` `@angular/core` `^22.0.0` with `ngVersion: 22.0.0`.
