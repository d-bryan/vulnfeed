# Dependencies

Last reviewed: 2026-11-30

The server is `d-bryan/vulnfeed` (ADR-0015), taken as it publishes its API. Its first release, `v0.1.0`, has a GitHub release and serve and ingest images on `ghcr.io`.

## Server prerequisites (blocking)

None. Every milestone can run against `vulnfeed` `v0.1.0` as published. `make pin TAG=<tag> SERVER_REPO=../vulnfeed` pins an unreleased local tag for development only (ADR-0014).

## Recommended server work (not blocking)

Work in `d-bryan/vulnfeed` that would make this repo simpler or safer. None of it is needed for M0 to M6.

- [ ] **Spec files as release assets:** attach `api/openapi.yaml` and `api/openapi-3.0.yaml` to each GitHub release and list them in `checksums.txt`. Until then `make pin` reads them from the tagged commit (SPEC-001 section 4.1).
- [ ] **Public images:** keep `ghcr.io/d-bryan/vulnfeed` and `ghcr.io/d-bryan/vulnfeed-ingest` public, so `make pin` and `make fixtures` need no registry login.
- [ ] **Server CI adopts `spec/rules/.spectral.yaml`** from this repo, so a contract change that breaks a subset rule fails in the server's pull request instead of at pin time.
- [ ] **Response-level examples:** if M0 shows Prism cannot build usable mock bodies from schema-level `examples`, a media-type `example` on each response body would let the contract suite use static mocks.

## Tests this repo runs for the server

`vulnfeed`'s `docs/architecture/09-VALIDATION-PLAN.md` hands two of its tests to this repo (owner, 2026-11-27):

- **TEST-007**, the five SDKs compile from `openapi-3.0.yaml`: capability `sdk-build-gates` (`add-sdk-generation`).
- **TEST-020**, an SDK generated from the current spec decodes a response with an added page-level field and an added item-level field: capability `contract-testing` (`add-contract-testing`).

## Assumptions to check in M0

- [ ] All five SDK generators at 7.25.0 produce code that builds from `vulnfeed`'s `api/openapi-3.0.yaml` *(if false: fix through the ADR-0007 order and record each fix)*
- [ ] The 3.0 and 3.1 files pass the parity and residual checks of SPEC-001 sections 4.3 and 4.4 *(if false: report to the server as a defect in its own conversion)*
- [ ] `application/problem+json` error bodies deserialize into a typed `ErrorModel` in each SDK, including for a status the operation does not declare *(if false: per target workaround, recorded in SPEC-002 section 5)*
- [ ] Each SDK decodes objects with undeclared fields, given `additionalProperties: true` on every object *(if false: a fix through the ADR-0007 order before M3 closes, because TEST-020 depends on it)*
- [ ] Each generator handles nullable arrays without wrapper types or decode failures on `null`
- [ ] The `FILTER` normalizer accepts an `operationId` list, so `health` and `ready` can be dropped while `listSources` stays *(if false: mark the probes with `x-internal` in a normalizer step, or document them as present)*
- [ ] Each generator turns `vulnfeed`'s operationIds (`getCve`, `listOvalByPackage`, `getKbSupersedence`) into idiomatic method names *(if false: set `operationIdNameMappings` per target, recorded in SPEC-002)*
- [ ] Which generators validate path patterns and `maxItems` on the client side *(decides the alternative outcomes in the `sdk-scenarios` error scenarios)*
- [ ] Each generator's user agent option exists under the name `httpUserAgent` *(if false: set the header in tests and examples)*
- [ ] Angular's HttpClient runs under Vitest in Node with `provideHttpClient(withFetch())` *(if false: minimal Angular test app)*
- [ ] Prism can reject invalid requests, honour `Prefer: code=404`, and build bodies from schema-level `examples` against the 3.1 spec *(if false: Prism dynamic mode, or the recommended server change above)*
- [ ] A trimmed snapshot ingest (SPEC-003 section 4.4a) fits a developer machine, and its feeds meet the content rules *(record time, peak memory and disk)*
- [ ] The `asciidoc` generator's include layout for `snippetDir` and `specDir` fits the five handwritten sections *(if false: candidate template override, recorded first)*
- [ ] Generation is deterministic: two runs give identical output *(if false: find and fix the source before M2 closes)*

## Tool versions

- [ ] openapi-generator 7.25.0 *(latest stable on 2026-11-20, released 2026-08-24; 7.26.0 is announced with breaking changes)*
- [ ] Spectral, Prism, oasdiff, asciidoctor, Node, JDK, Python *(fill in `tools/versions.env` with the latest stable at M1, by digest for images)*
- [ ] OpenSpec CLI 2.1.1 (`@fission-ai/openspec`) *(latest on npm, published 2026-11-19; after a version bump run `openspec update` to refresh the generated `.claude/` files)*
- [ ] Go 1.27 *(matches the server)*
- [ ] PostgreSQL 18 image *(matches the server's runtime; used by the snapshot build and the integration stack)*

## Open decisions (owner)

- [ ] Where the HTML docs are hosted, if anywhere. GitHub Pages from `master` is the simplest option. No workflow until decided.
- [ ] Whether the README mentions the Technica work that inspired the server project, and in what words.

## Notes

- The SDK repo never changes server code. Anything the server should change is listed above as recommended.
- C# and PowerShell SDKs were considered and deferred (ADR-0006).
- `d-bryan/vulnerability-feed`, the server this repo was first planned for, is retired. Its prerequisites and decisions are in `docs/history/`.
