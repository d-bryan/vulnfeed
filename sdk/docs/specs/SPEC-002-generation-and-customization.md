# SPEC-002: Generation and customization

Status: Draft for implementation
Related: ADR-0004, ADR-0005, ADR-0006, ADR-0007, ADR-0009, ADR-0011

## 1. Purpose

Generate five SDKs and two doc formats from `spec/derived/openapi-3.0.yaml` with a pinned openapi-generator, applying customization in the order set by ADR-0007.

## 2. System names

| Name | What it is |
|---|---|
| the generation step | `make generate` |
| sdktool | `tools/sdktool` (`render-config` subcommand here) |
| each generated SDK | every folder under `sdks/`, as written by the generation step |
| the generated Java SDK | `sdks/java/` |
| the generated TypeScript SDKs | `sdks/typescript-fetch/` and `sdks/typescript-angular/` |

## 3. Requirements

### 3.1 Running the generator

| ID | Requirement | Verified by |
|---|---|---|
| GEN-001 | When `make generate` is run without arguments, the generation step shall generate every target in section 4.1 from `spec/derived/openapi-3.0.yaml`. | CI `generate` job |
| GEN-002 | When `make generate` is run with `LANG=<target>` or `DOCS=<target>`, the generation step shall generate only that target. | Manual run in M2 |
| GEN-003 | The generation step shall run openapi-generator from the image and digest in `tools/versions.env`. | Inspection of `Makefile`; CI logs |
| GEN-004 | When the generation step starts a target, the generation step shall delete the target's output folder except its `.openapi-generator-ignore`. | Generation test: add a stray file, regenerate, assert it is gone |
| GEN-005 | When the generation step prepares a target, sdktool shall merge `config/common.yaml`, then `config/sdk-common.yaml` for SDK targets, then the target's own file, with later files replacing earlier values key by key. | sdktool golden test `TestRenderConfig` |
| GEN-006 | When the generation step runs a target, the generation step shall pass the server tag, the spec SHA-256, `VERSION` and the generator version as additional properties `specServerTag`, `specSha256`, `sdkVersion`, `generatorVersion`. | Spec version file check (GEN-020) |
| GEN-007 | The generation step shall produce byte identical output for identical inputs. | CI `generate` drift check |
| GEN-008 | If openapi-generator exits non-zero for a target, then the generation step shall exit non-zero and name the target. | Generation test with an invalid config |

### 3.2 SDK content

| ID | Requirement | Verified by |
|---|---|---|
| GEN-010 | Each generated SDK shall contain no operation tagged `service`. | sdktool test `TestNoServiceOps` that scans generated sources for `/healthz`, `/readyz`, `/metrics` |
| GEN-011 | Each generated SDK shall group operations into one API class or module per tag from `cves`, `cpes`, `oval`, `windows`, `feeds`. | Inspection in M2; contract suite imports |
| GEN-012 | Each generated SDK shall name the CVSS version enum members `V4_0`, `V3_1`, `V3_0` and `V2_0`, adjusted to the language's naming convention. | Build gate plus contract test that uses each member |
| GEN-013 | Each generated SDK shall carry the value of `VERSION` as its package version. | `make compat` reads it back (REL-031) |
| GEN-014 | Each generated SDK shall contain no CI configuration file and no `git_push.sh` in its folder. | sdktool test `TestNoCiFiles` |
| GEN-015 | Each generated SDK shall contain no generated test stubs in its folder. | sdktool test `TestNoTestStubs` |
| GEN-016 | Each generated SDK shall include generated API and model documentation in Markdown. | Inspection in M2 |
| GEN-017 | Where a generator supports a user agent option, each generated SDK shall send `vulnfeed-sdk-<target>/<VERSION>` as the `User-Agent` header. | Contract test against Prism request log |
| GEN-018 | The generated Java SDK shall use the JDK HTTP client through the `native` library with Jackson serialization. | Inspection of `sdks/java/pom.xml` |
| GEN-019 | The generated Java SDK shall not depend on `jackson-databind-nullable`. | Inspection of `sdks/java/pom.xml` |
| GEN-020 | Each generated SDK shall contain a spec version file (section 4.6) exposing `SERVER_TAG`, `SPEC_SHA256`, `SDK_VERSION` and `GENERATOR_VERSION`. | sdktool test `TestSpecVersionFiles` |
| GEN-021 | Each generated SDK shall hold values in its spec version file equal to `spec/spec.lock`, `VERSION` and `tools/versions.env`. | sdktool test `TestSpecVersionFiles` |
| GEN-022 | The generated TypeScript SDKs shall emit ES module output with `.js` extensions on relative imports. | Build gate (TST-001) |

## 4. Design

### 4.1 Targets

| Target | Generator | Output folder | Kind |
|---|---|---|---|
| `typescript-fetch` | `typescript-fetch` | `sdks/typescript-fetch/` | SDK |
| `typescript-angular` | `typescript-angular` | `sdks/typescript-angular/` | SDK |
| `go` | `go` | `sdks/go/` | SDK |
| `java` | `java` | `sdks/java/` | SDK |
| `python` | `python` | `sdks/python/` | SDK |
| `html2` | `html2` | `docs/api/html/` | Docs (SPEC-004) |
| `asciidoc` | `asciidoc` | `docs/api/asciidoc/` | Docs (SPEC-004) |

### 4.2 Config layout and shape

```
config/
  common.yaml              all targets
  sdk-common.yaml          the five SDK targets
  sdk-<target>.yaml        five files
  docs-html2.yaml
  docs-asciidoc.yaml
```

`sdktool render-config <target>` writes `build/config/<target>.yaml` (the `-c` file: `additionalProperties`, `templateDir`, `files`) and `build/config/<target>.args` (CLI flags for normalizer rules, mappings and global properties).

Each config file uses this shape:

```yaml
generator: go                  # target files only
additionalProperties: {}       # in the -c file
globalProperties: {}           # --global-property
normalizer: {}                 # --openapi-normalizer
enumNameMappings: {}           # --enum-name-mappings
parameterNameMappings: {}      # --parameter-name-mappings
inlineSchemaNameMappings: {}   # --inline-schema-name-mappings
templateDir: templates/go      # optional
files: {}                      # optional, user defined templates
```

### 4.3 Invocation

```
$(ENGINE) run --rm -v $(CURDIR):/local:Z $(OPENAPI_GENERATOR_IMAGE)@$(OPENAPI_GENERATOR_DIGEST) \
  generate -i /local/spec/derived/openapi-3.0.yaml \
  -g <generator> -o /local/<output folder> \
  -c /local/build/config/<target>.yaml $(shell cat build/config/<target>.args) \
  --additional-properties=specServerTag=<tag>,specSha256=<hex>,sdkVersion=<VERSION>,generatorVersion=<version>
```

### 4.4 Shared settings

`config/common.yaml`:

```yaml
normalizer:
  KEEP_ONLY_FIRST_TAG_IN_OPERATION: true
enumNameMappings:
  "4.0": V4_0
  "3.1": V3_1
  "3.0": V3_0
  "2.0": V2_0
additionalProperties:
  appName: vulnfeed
  infoUrl: https://github.com/d-bryan/vulnerability-feed
  licenseInfo: Apache-2.0
  licenseUrl: https://www.apache.org/licenses/LICENSE-2.0
```

`config/sdk-common.yaml`:

```yaml
normalizer:
  FILTER: "tag:cves|cpes|oval|windows|feeds"
globalProperties:
  apiTests: false
  modelTests: false
  apiDocs: true
  modelDocs: true
```

Notes:

- Default normalizer rules in 7.x (`SIMPLIFY_ONEOF_ANYOF`, `SIMPLIFY_BOOLEAN_ENUM`, `SIMPLIFY_ONEOF_ANYOF_ENUM`, `REFACTOR_ALLOF_WITH_PROPERTIES_ONLY`) stay on. `DISABLE_ALL` and `REMOVE_X_INTERNAL=true` are never set; the second would cancel the operation filter behind GEN-010.
- `FILTER` syntax for several tags is confirmed in M0.
- `parameterNameMappings` and `inlineSchemaNameMappings` stay empty while the server prerequisites hold (SP-023, SP-025). Mappings are not validated by the generator, so each one added needs a build gate or test.

### 4.5 Per target settings

Values marked "confirm" are checked with `config-help -g <generator>` in M0.

| Target | `additionalProperties` |
|---|---|
| `typescript-fetch` | `npmName: "@d-bryan/vulnfeed-sdk-fetch"`, `npmVersion: <VERSION>`, `supportsES6: true`, `importFileExtension: ".js"`, `stringEnums: true`, `useSingleRequestParameter: true` |
| `typescript-angular` | `npmName: "@d-bryan/vulnfeed-sdk-angular"`, `npmVersion: <VERSION>`, `ngVersion` (confirm name) set to the Angular major in the compatibility table, `fileNaming: kebab-case`, `stringEnums: true` |
| `go` | `packageName: vulnfeed`, `packageVersion: <VERSION>`, module path `github.com/d-bryan/vulnerability-feed-sdk/sdks/go` (confirm how `gitUserId`, `gitRepoId` and any submodule option shape `go.mod`) |
| `java` | `library: native`, `serializationLibrary: jackson`, `dateLibrary: java8`, `useJakartaEe: true`, `openApiNullable: false`, `groupId: io.github.dbryan`, `artifactId: vulnfeed-sdk`, `artifactVersion: <VERSION>`, `invokerPackage: io.github.dbryan.vulnfeed`, `apiPackage: io.github.dbryan.vulnfeed.api`, `modelPackage: io.github.dbryan.vulnfeed.model` |
| `python` | `packageName: vulnfeed_sdk`, `projectName: vulnfeed-sdk`, `packageVersion: <VERSION>` |
| All SDKs | `httpUserAgent: "vulnfeed-sdk-<target>/<VERSION>"` where the generator supports it (confirm per generator) |

Docs target settings are in SPEC-004 section 4.1.

Decisions: `openApiNullable: false` avoids an extra dependency (GEN-019). `defaultToEmptyContainer` is not set, because only Java supports it and the five SDKs should behave the same.

### 4.6 Spec version file (user defined template)

| Target | Template | Destination |
|---|---|---|
| `typescript-fetch` | `templates/typescript-fetch/specVersion.mustache` | `src/specVersion.ts` |
| `typescript-angular` | `templates/typescript-angular/specVersion.mustache` | `specVersion.ts` |
| `go` | `templates/go/spec_version.mustache` | `spec_version.go` |
| `java` | `templates/java/SpecVersion.mustache` | `src/main/java/io/github/dbryan/vulnfeed/SpecVersion.java` |
| `python` | `templates/python/spec_version.mustache` | `vulnfeed_sdk/spec_version.py` |

Config entry example:

```yaml
templateDir: templates/go
files:
  spec_version.mustache:
    templateType: SupportingFiles
    destinationFilename: spec_version.go
```

Template file names must not match a default template name, or they replace it. M0 confirms destination paths for each generator.

### 4.7 Ignore files

Each `sdks/<target>/.openapi-generator-ignore` lists only unwanted generator files:

```
git_push.sh
.travis.yml
.gitlab-ci.yml
.github/**
```

M0 adds any other generator CI file it finds. Upstream rules to remember: the file sits in the output root, patterns follow gitignore syntax, and a file cannot be included again once its parent directory is excluded. Handwritten files never live in generated folders, so no `!` rules are needed.

### 4.8 Template override register

None. Each override added later gets a row: target, template path, upstream version copied from, reason, and the requirement and test that cover it. Review before every generator upgrade.

## 5. Open questions (M0)

Record answers in `docs/m0-findings.md`, then turn each answer into a requirement or a design note here:

- How each generator handles `application/problem+json` errors: typed or untyped.
- How each generator handles the `POST /v1/cves/batch` response, whose `items` is a map from CVE ID to CVE.
- How each SDK surfaces a `304`: return value, exception, or raw response only.
- Which generators accept `httpUserAgent` (GEN-017).
- The `FILTER` syntax for several tags (GEN-010).
- Generated enum and model names before any mapping (GEN-012).
- Minimum runtimes in generated build files (REL-031).
