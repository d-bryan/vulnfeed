# ADR-0002: Generate from an OpenAPI 3.0 document converted down from the 3.1 source

- Status: Accepted, amended by ADR-0016
- Date: 2026-11-20

## Context

The server's contract is OpenAPI 3.1. openapi-generator lists OpenAPI 3.1 as "beta support", while 3.0 has no beta label. Open 3.1 defects exist in generators this repo uses. One example: `typescript-fetch` maps `type: 'null'` inside `oneOf` to a model named `Null` that it never generates, so the output does not compile.

Even with 3.0, support for some schema features differs by generator. The Java generator's feature table marks polymorphism, `oneOf`, `anyOf`, `allOf` and `not` as unsupported.

## Options

**A. Generate directly from 3.1.** No conversion step. Every SDK depends on a beta code path.

**B. Convert the 3.1 document down to 3.0 inside this repo, and generate from 3.0.** Uses the generator's fully supported input. Conversion loses some information, which must be made visible.

**C. Change the server to publish 3.0.** Pushes a tooling limitation into the product.

## Decision

Option B.

- The server keeps 3.1 as the only source. Nothing in the server knows about this conversion.
- `make spec` writes `spec/derived/openapi-3.0.yaml` from `spec/upstream/openapi.yaml` (SPEC-001).
- All SDKs and both doc outputs are generated from the derived 3.0 file.
- Contract tests run against the original 3.1 file (ADR-0008), so meaning lost in conversion shows up as a failing test.
- What 3.0 cannot express is listed in `spec/derived/LOSS_REPORT.md`, generated and reviewed.

Rule: a problem in the derived file is fixed in the converter, the conversion rules, or the server spec. The derived file is never edited by hand.

## Consequences

- The server spec should use only the 3.1 features the converter can map. A Spectral ruleset checks this at pin time (SPEC-001 section 3.2).
- OpenAPI 2.0 output is out of scope.
