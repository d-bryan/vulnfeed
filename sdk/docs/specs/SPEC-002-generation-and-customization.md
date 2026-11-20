# SPEC-002: Generation and customization

Status: Design reference
Related: ADR-0004, ADR-0005, ADR-0006, ADR-0007, ADR-0009, ADR-0013

## 1. Purpose

Generate five SDKs and two doc formats from `spec/derived/openapi-3.0.yaml` with a pinned openapi-generator, applying customization in the order set by ADR-0007.

## 2. Capabilities

| Capability | Created by change | Requirements |
|---|---|---|
| `sdk-generation` | `add-sdk-generation` | `openspec/changes/add-sdk-generation/specs/sdk-generation/spec.md`, then `openspec/specs/sdk-generation/spec.md` once archived |
| `sdk-customization` | `add-sdk-customization` | `openspec/changes/add-sdk-customization/specs/sdk-customization/spec.md`, then `openspec/specs/sdk-customization/spec.md` once archived |

## 3. Requirements

Requirements live in OpenSpec, not in this file (ADR-0013). This file holds the durable design the changes and their `design.md` files refer to.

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

- Default normalizer rules in 7.x (`SIMPLIFY_ONEOF_ANYOF`, `SIMPLIFY_BOOLEAN_ENUM`, `SIMPLIFY_ONEOF_ANYOF_ENUM`, `REFACTOR_ALLOF_WITH_PROPERTIES_ONLY`) stay on. `DISABLE_ALL` and `REMOVE_X_INTERNAL=true` are never set; the second would cancel the operation filter that removes `service` operations.
- `FILTER` syntax for several tags is confirmed in M0.
- `parameterNameMappings` and `inlineSchemaNameMappings` stay empty while the server spec meets the subset rules for named schemas and camel case path parameters. Mappings are not validated by the generator, so each one added needs a build gate or test.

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

Decisions: `openApiNullable: false` avoids an extra dependency. `defaultToEmptyContainer` is not set, because only Java supports it and the five SDKs should behave the same.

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

Record answers in `docs/m0-findings.md`, then turn each answer into a design note here, or into a change to the relevant OpenSpec change with `/opsx:update`:

- How each generator handles `application/problem+json` errors: typed or untyped.
- How each generator handles the `POST /v1/cves/batch` response, whose `items` is a map from CVE ID to CVE.
- How each SDK surfaces a `304`: return value, exception, or raw response only.
- Which generators accept `httpUserAgent`.
- The `FILTER` syntax for several tags.
- Generated enum and model names before any mapping.
- Minimum runtimes in generated build files, for the compatibility table.
