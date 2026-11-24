# ADR-004: Server emits OpenAPI 3.1 and 3.0.3

- Status: Accepted
- Date: 2026-11-24
- Requirement IDs: FR-012, NFR-001, NFR-002
- Supersedes: the earlier SDK-repo decision to down-convert 3.1 to 3.0 itself

## Context

The SDK repo generates its SDKs from OpenAPI 3.0 [explicit]. Huma already supports this [explicit, from docs]:
- It serves `/openapi-3.0.json` and `/openapi-3.0.yaml`.
- It offers `api.OpenAPI().Downgrade()` for programmatic access.
- By default it adds a `$schema` field and a `Link` header to responses, unless `config.CreateHooks = nil`.

## Decision drivers

- One owner for the conversion.
- A committed, diffable contract file.

## Options considered

1. The server emits both versions; the SDK repo consumes 3.0.3 directly.
2. The server publishes 3.1 only; the SDK repo converts.

## Decision and rationale

Option 1, chosen explicitly in review. `spec` writes `api/openapi.yaml` (3.1) and `api/openapi-3.0.yaml` (3.0.3) without a database, and both are committed. The SDK repo drops its converter. Every operation sets `OperationID` and `Tags`, and `CreateHooks = nil` removes the `$schema` field from response models.

## Consequences

- Positive: one conversion path; the contract is diffable in this repo; the SDK repo gets simpler.
- Negative: we depend on how accurately Huma downgrades the spec.
- Every object schema in both spec files says `additionalProperties: true` explicitly (spike S2, decision D1). Huma's default, `false`, makes the generated Go SDK reject any response field added later (`DisallowUnknownFields`). Omitting the keyword isn't enough, because the Go generator treats a missing keyword as `false` by default. The cost: every generated model gets a catch-all (an `AdditionalProperties` map in Go and Java, `additional_properties` in Python), and TypeScript models get `[key: string]: any`, which weakens compile-time checks on property names.
- Arrays stay nullable, as Huma generates them by default (`huma.DefaultArrayNullable = true`; S2 decision D2). A nil slice encodes as `null`, and the SDKs type lists as nullable (`Array<T> | null` in TypeScript, `Optional[List[T]]` in Python).
- New risks: nullable fields, `additionalProperties` maps and generic page names did not trip openapi-generator 7.25.0 in spike S2. The remaining risk is a future Huma or generator change that breaks additive decoding, which TEST-020 checks.

## Validation and reversal trigger

- Spike S2 (TEST-002): **passed 2026-11-24** (`spikes/s2/RESULT.md`). `Page[Cve]` becomes `PageCve`; `validate` reports no issues; all five SDK targets generate.
- SDK compile gate (TEST-007); additive-field decoding (TEST-020).
- Revisit if Huma's 3.0.3 output breaks a generator in a way configuration can't fix.
