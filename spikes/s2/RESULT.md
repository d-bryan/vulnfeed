# Spike S2 result: generic `Page[T]` schemas and the 3.0.3 output through an SDK generator

Run 2026-11-24 on branch `spike/s2`. Throwaway module `spikes/s2/` (module `vulnfeed.spike/s2`). Generated SDKs go to `out/` (git-ignored); specs, logs and test output are in `evidence/`.

## Question

TEST-002 / EXP-002, assumption A-002, NFR-002, ADR-004, ADR-005: how does Huma name a generic `Page[T]` response schema, and does the 3.0.3 document `spec` writes generate an SDK cleanly?

Pass criterion (EXP-002): schema names are readable and the generator succeeds without errors. Expected result (TEST-002): readable `Page` schema names; generator succeeds. Fallback (package snapshot, "Spikes (phase 0)"): a concrete page type per endpoint.

ADR-004's "New risks" line names two more constructs that might trip a generator: nullable fields and `additionalProperties` maps. The spike covers them too.

## Method as run

Versions, all checked on 2026-11-24:

| Tool | Version | Source |
| --- | --- | --- |
| Huma | `github.com/danielgtaylor/huma/v2` v2.41.0 | Latest release, published 2026-11-17 (GitHub releases); its `go.mod` needs Go 1.26.10 |
| Go | go1.27.4 darwin/arm64 | Local toolchain |
| openapi-generator | `docker.io/openapitools/openapi-generator-cli@sha256:2ab0a9680222de65dc9d3baf861aa02b99e1b80c211d8221ebf3ae8f8a102524` (tag `v7.25.0`, index digest; the arm64 manifest is `sha256:7e9378b5…`) | The SDK repo's generator and version (`../vulnerability-feed-sdk` ADR-0004: 7.25.0, container image pinned by digest, run under podman). Tag `v7.25.0` released 2026-08-24; `version` prints `7.25.0` |
| TypeScript (extra check only) | 5.9.3, the last 5.x (2025-09-30) | npm. My choice: the default typescript-fetch output has no `package.json` to pin one |
| Python (extra check only) | 3.9.6 | Local |

What `api/api.go` builds, following `06-ARCHITECTURE.md` and ADR-004/ADR-005:
- `huma.DefaultConfig("vulnfeed", "0.0.1")` with `CreateHooks = nil`, on `humago.New` over a `http.ServeMux`.
- One generic `Page[T any]` with `items` (required) and `nextCursor` (`omitempty`), the ADR-005 shape.
- Two paged operations from the API surface table, each with an explicit `OperationID` and `Tags: ["cve"]`:
  - `GET /v1/cves/ids` (`listCveIds`, `limit` 1 to 50, default 50) returning `Page[string]`.
  - `GET /v1/cves/by-cpe` (`listCvesByCpe`, required `cpe`, `limit` 1 to 25, default 25) returning `Page[Cve]`.
- `Cve` carries a nullable `*float64` (`nullable:"true"`), a `map[string]string`, a `time.Time` and a nested `[]CveReference`.
- The handlers serve a five-item fixture through a real keyset cursor (the base64url-encoded last sort key, as ADR-005 says), so the SDK can walk pages.

`cmd/spec` writes `openapi.yaml` (`OpenAPI().YAML()`, 3.1) and `openapi-3.0.yaml` (`OpenAPI().DowngradeYAML()`, 3.0.3) with no database, as the real `spec` will.

`run.sh <variant>` runs the method: `spec`, then `openapi-generator validate --recommend` on the 3.0.3 file, then `generate` for all five of the SDK repo's targets (`go`, `typescript-fetch`, `typescript-angular`, `java` with `--library native` because the SDK repo requires the JDK HTTP client, and `python`). Generating one SDK is the method as written; the other four cost seconds, so they ran too. Generator options are otherwise defaults (package names only), not the SDK repo's eventual config.

The first run surfaced a contract problem that is not about names (finding 2 below), so the spike compares three variants of schema generation:

| Variant | What changes |
| --- | --- |
| `as-written` | Huma defaults |
| `tuned` | `huma.DefaultArrayNullable = false`, and `additionalProperties: false` removed from every registered schema |
| `open` | As `tuned`, but every object schema says `additionalProperties: true` explicitly |

`run.sh` also generates Go a second time per variant with `disallowAdditionalPropertiesIfNotPresent=false`, a generator option that would be set in the SDK repo; it is here only as evidence.

`check.sh` builds every generated Go SDK and runs `sdkcheck/walk_test.go.tmpl` against each:
- `TestCursorWalk` walks both endpoints with `limit=2` through the SDK against the spike server and checks that every item comes back once and that the null score decodes as null.
- `TestAdditiveField` serves a response from a "newer server" with one extra page-level field (`totalHint`) and one extra item-level field (`epss`), and checks that the SDK still decodes it.

`compile-extra.sh` type-checks typescript-fetch (`tsc --strict`) and byte-compiles the Python package.

Commands:

```sh
cd spikes/s2
go vet ./...
for v in as-written tuned open; do ./run.sh "$v"; done
./check.sh
./compile-extra.sh > evidence/compile-extra.log 2>&1
```

## Evidence

**Schema names.** From `evidence/as-written/spec/openapi-3.0.yaml` (identical names in the 3.1 file and in every variant):

```text
components.schemas: Cve, CveReference, ErrorDetail, ErrorModel, PageCve, PageString
listCveIds    200 -> $ref: "#/components/schemas/PageString"
listCvesByCpe 200 -> $ref: "#/components/schemas/PageCve"
```

That matches Huma's `DefaultSchemaNamer` at v2.41.0 (`registry.go:42-77`): it splits the Go type name on `[`, `]`, `*` and `,`, drops package paths and uppercases each part, so `Page[vulnfeed.spike/s2/api.Cve]` becomes `PageCve`.

The same names in each SDK (`evidence/*/model-files.txt`):

| SDK | Page models |
| --- | --- |
| go | `model_page_cve.go` (`PageCve`), `model_page_string.go` (`PageString`) |
| typescript-fetch | `PageCve.ts`, `PageString.ts` |
| typescript-angular | `pageCve.ts`, `pageString.ts` |
| java | `PageCve.java`, `PageString.java` |
| python | `page_cve.py` (`PageCve`), `page_string.py` (`PageString`) |

**Validation and generation**, identical for all three variants (`evidence/*/validate.log`, `evidence/*/summary.txt`):

```text
Validating spec (/local/evidence/<variant>/spec/openapi-3.0.yaml)
No validation issues detected.

go: generate exit 0                  WARN lines: 0
typescript-fetch: generate exit 0    WARN lines: 0
typescript-angular: generate exit 0  WARN lines: 0
java: generate exit 0                WARN lines: 0
python: generate exit 0              WARN lines: 1
go-compliant: generate exit 0
```

The one Python warning is `[main] WARN o.o.codegen.utils.ModelUtils - Failed to get the schema name: null`, logged just before `cve.py` is written. It persists when the map field, the nullable field, the `default` error response, the `example` or either `format` is removed from the spec, so its cause is not identified. Every model file is still written, and the package byte-compiles.

**Go SDK runtime check** (`evidence/go-sdkcheck.log`):

| Spec variant | `TestCursorWalk` | `TestAdditiveField`, default Go generator | `TestAdditiveField`, `disallowAdditionalPropertiesIfNotPresent=false` |
| --- | --- | --- | --- |
| `as-written` (`additionalProperties: false`) | PASS: 5 IDs, 5 CVEs, 1 null score | **FAIL:** `json: unknown field "totalHint"`, `json: unknown field "epss"` | **FAIL:** same errors |
| `tuned` (keyword absent) | PASS | **FAIL:** same errors | PASS |
| `open` (`additionalProperties: true`) | PASS | PASS | PASS |

**What each variant does to the models**, read from the generated code:

| | `as-written` | `tuned` | `open` |
| --- | --- | --- | --- |
| `items` in TypeScript | `Array<Cve> \| null` | `Array<Cve>` | `Array<Cve>` |
| `items` in Python | `Optional[List[Cve]]` | `List[Cve]` | `List[Cve]` |
| Go decoding | `decoder.DisallowUnknownFields()` (`model_page_cve.go:152`) | the same by default; with the option, an `AdditionalProperties map[string]interface{}` field | an `AdditionalProperties map[string]interface{}` field |
| Java (native, Jackson) | `FAIL_ON_UNKNOWN_PROPERTIES` off (`ApiClient.java:201`): tolerant | tolerant | adds an `additionalProperties` map |
| Python | tolerant (`from_dict` reads known keys only) | tolerant | adds `additional_properties: Dict[str, Any]` |
| TypeScript | tolerant | tolerant | adds an index signature `[key: string]: any` to every model |

In the first run, Java used the generator's default library (okhttp-gson). Its `validateJsonElement` throws `The field ... is not defined in the PageCve properties` on any unknown field. With `--library native`, which the SDK repo requires, Java is tolerant.

**Extra compile checks** (`evidence/compile-extra.log`): typescript-fetch passes `tsc 5.9.3 --strict` and the Python package passes `compileall` in all three variants. The Go SDKs compile and pass `go vet` as part of `check.sh`.

## Verdict

**PASS.**

- **Readable names:** `Page[string]` and `Page[Cve]` become `PageString` and `PageCve` in the spec and in all five SDKs, in each language's idiom.
- **The generator succeeds:** `validate` reports no issues, and all five targets generate with exit 0. The only warning (Python, unidentified cause) is not an error, and its output compiles.
- **The fallback** (a concrete page type per endpoint) **is not needed.**

The spike also found a contract problem that the pass criterion does not cover: with Huma's defaults, the Go SDK rejects any response field the server adds later (finding 2). That needs an owner decision before the skeleton.

## Consequences

### Findings

1. **Generic page names hold up.** `Page[T]` gives `Page<T's type name>`. The rule that names must be unique across the API still matters, because `DefaultSchemaNamer` drops the package and two Go types with the same name would collide in the registry; the old repo hit exactly this with two `Product` types. Two endpoints that both return `Page[string]` share one `PageString` schema, which is correct, since the shape is the same.
2. **Huma's default `additionalProperties: false` makes generated SDKs reject additive response fields.** The Go generator turns it into `DisallowUnknownFields`, and so does Java's default library. This contradicts "future additions are additive" (`06-ARCHITECTURE.md`): a client on the SDK for v0.1.0 would fail on any field v0.2.0 adds. Removing the keyword is not enough for Go, because the Go generator's `disallowAdditionalPropertiesIfNotPresent` defaults to `true`, which treats a missing keyword as `false` (the generator's own help calls this "the old (incorrect) behaviour"). Only an explicit `additionalProperties: true` (`open`) makes every SDK tolerant whatever the generator config. Owner decision below.
3. **Huma makes every array nullable by default.** `huma.DefaultArrayNullable = true` (`schema.go:27-31`), so `items` becomes `Array<Cve> | null` in TypeScript and `Optional[List[Cve]]` in Python, although ADR-005 always returns a list. Setting it to `false` fixes the schema, but Huma's own comment warns that a nil slice still encodes as `null`. So `false` needs a rule that DTO mappers never emit nil slices, enforced by the golden tests (TEST-008).
4. **There is no exported switch for additional properties.** The registry option `AllowAdditionalPropertiesByDefault` is unexported at v2.41.0 (`registry.go:25-33`, set to `false` in `NewMapRegistry`). The spike edits the registered schemas after `Register` instead (`api.go`, `setAdditionalProperties`). Two other routes exist: a blank field `_ struct{} \`additionalProperties:"true"\`` in every DTO struct (`schema.go:1165-1169` reads the tag from the field named `_`), or a custom `huma.Registry` wrapper. Because Huma validates request bodies against the same schemas, `open` and `tuned` also accept unknown fields in request bodies. Only `POST /v1/cves/batch` has a body.
5. **Huma's error schema is named `ErrorModel` (with `ErrorDetail`)** and attached as a `default` response with `application/problem+json`. The SDK repo's `DEPENDENCIES.md` expects a schema named `Problem` on every 4xx and 5xx response. This was outside S2's question, but the generated output shows the gap.
6. **The SDK repo's expectations don't match this design.** `../vulnerability-feed-sdk/DEPENDENCIES.md` expects tags `cves`, `cpes`, `oval`, `windows`, `feeds`, `service` and operation IDs with acronyms (`getCVE`, `listCVEsOfCPE`). `06-ARCHITECTURE.md` uses tags `cve`, `cpe`, `oval`, `msrc`, `meta` and IDs like `getCve`, `listCvesByCpe`. That file was written for the old server. Which side changes is a cross-repo contract decision; it is not settled here.
7. **The spec has no `servers` entry,** so every generator defaults to `http://localhost` (Python log: `'servers' (OAS 3.0) not defined in the spec. Default to [http://localhost]`). Since `serve` binds `127.0.0.1:8080` by default, the real spec may want a `servers` entry. Minor.

### Proposed doc updates (nothing under `docs/` was edited)

| ID | Now | Proposed |
| --- | --- | --- |
| TEST-002 (`09-VALIDATION-PLAN.md`) | not-run | pass (2026-11-24, `spikes/s2/RESULT.md`) |
| A-002 (`02-REQUIREMENTS.md`) | assumption, medium | Validated: `Page[T]` becomes `PageT` (for example `PageCve`), and all five openapi-generator 7.25.0 targets generate from it |
| ADR-004 New risks | "nullable fields, `additionalProperties` maps, or generic page names may trip a generator" | Generation is not tripped by any of them. The real risks are strict decoding of additive fields (finding 2) and nullable arrays (finding 3); record the chosen mitigations |
| ADR-005 | Response shape `{ "items": [...], "nextCursor": "..." }` | Holds as generated. Add that `items` is never `null` (finding 3) |
| NFR-001 | Contract stability | Add: additive response changes must not break SDKs generated from an older spec. `TestAdditiveField` is a candidate CI check |
| NFR-002 / TEST-007 | 5 of 5 SDKs compile | Generation: 5 of 5. Compiled here: Go, typescript-fetch and Python (syntax only). Java and Angular remain for TEST-007 |
| Risk register (package snapshot) | "Huma's 3.0.3 output trips a generator" (medium) | Lower it; add "SDKs reject additive fields" with the finding 2 mitigation |
| Phase 0 gate (`08-IMPLEMENTATION-ROADMAP.md`) | S1, S2, S4 pass or fallback chosen | S1 pass, S4 resolved (D1), S2 pass. All three spikes are done; the skeleton remains |

## Not covered by this spike

- Only openapi-generator 7.25.0, the SDK repo's generator, with near-default options. The SDK repo's real config and its 3.1-to-3.0 converter (it may stop needing one, per ADR-004) were not used.
- Java and Angular were generated but not compiled (no JDK here; Angular needs its dependency tree). Python was byte-compiled, not imported.
- Only the Go SDK was exercised at runtime.
- `Page[T]` with a named element type (for example `Page[CveID]`, which should become `PageCveID`) was not tried.
- The Python warning's cause is not identified.

## Open questions

No existing Q- ID is touched. For the owner:

- **`additionalProperties` policy (finding 2).** It decides whether additive server changes break existing SDK clients.

  | Option | Server change | SDK-side change | Cost |
  | --- | --- | --- | --- |
  | A. Keep Huma's default (`false`) | none | none | Go clients (and Java on its default library) break on every added response field. Clients are safe only if they always use the SDK built from the exact server release |
  | B. Omit the keyword (`tuned`) | Clear `false` on every schema | The SDK repo sets `disallowAdditionalPropertiesIfNotPresent=false` for Go | Clean TypeScript, Python and Java models. Go stays tolerant only while the SDK repo keeps that option, a coupling across repos |
  | C. Explicit `true` (`open`) | Set `true` on every object schema | none | Every SDK tolerates added fields under any generator config. Every model gets a catch-all (`AdditionalProperties` map in Go and Java, `additional_properties` in Python), and TypeScript models get `[key: string]: any`, which weakens compile-time checks on property names |

  Recommended default: **C**. The server owns the contract (ADR-004's "one owner" driver), and `additionalProperties: true` states the truth about a contract that grows additively. It works without a matching setting in another repo. Choose B if strict TypeScript typing matters more than independence from the SDK repo's config. Either way, keep `TestAdditiveField` as a check.
- **Array nullability (finding 3).** Recommended default: `huma.DefaultArrayNullable = false`, plus a mapper rule and golden tests that no DTO slice is nil.
- **Error schema name and tag/operation-ID alignment with the SDK repo (findings 5 and 6).** Raise these in the `add-service-foundation` design. They are contract decisions, not spike results.

## Owner decisions (2026-11-24, on review of this result)

| # | Question | Decision | Doc updates it implies (owner) |
| --- | --- | --- | --- |
| D1 | `additionalProperties` policy (finding 2) | **C.** Every object schema in both spec files says `additionalProperties: true` explicitly, so SDKs generated from an older spec tolerate response fields added later, whatever the generator config. The mechanism (post-registration edit as in this spike, a `_` field tag per DTO, or a registry wrapper) is chosen in `add-service-foundation`. `TestAdditiveField` becomes a CI check there. | ADR-004 Consequences: record explicit `additionalProperties: true` and its cost (catch-all fields; `[key: string]: any` in TypeScript). NFR-001: additive response changes must not break older SDKs. `06-ARCHITECTURE.md` "Huma settings that shape the SDKs": add the setting. |
| D2 | Array nullability (finding 3) | **Encode as null.** Keep Huma's default, `huma.DefaultArrayNullable = true`: a nil slice encodes as `null`, and every array schema says so (`nullable: true` in 3.0.3, `type: [array, "null"]` in 3.1). The SDKs type lists as nullable, as in the `as-written` variant (`Array<Cve> \| null` in TypeScript, `Optional[List[Cve]]` in Python), so clients null-check lists, including a page's `items`. No non-nil-slice rule is needed. The recommended default (`false` plus that rule) was not taken. | ADR-005: state that `items` may be `null`. `06-ARCHITECTURE.md` "Huma settings that shape the SDKs": record that arrays are nullable. |

S2 counts as passed for the phase 0 gate.
