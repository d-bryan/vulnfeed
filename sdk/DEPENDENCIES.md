# Dependencies

Last reviewed: 2026-11-20

## Server prerequisites (blocking)

Work in `d-bryan/vulnerability-feed` that this repo needs. M1 can start before they are done with a local pin, `make pin TAG=<tag> SERVER_REPO=../vulnerability-feed`, for local development only (ADR-0014). CI, releases and M3b need all of them.

- [ ] **Release assets on every `v*` tag:** `openapi.yaml` attached to the GitHub release *(blocks `make pin`)*
- [ ] **Container image on every `v*` tag:** `ghcr.io/d-bryan/vulnerability-feed:<tag>`, already planned in the server's SPEC-006 *(blocks M3b)*
- [ ] **Fixture dump on every `v*` tag:** the server's CI loads its integration fixtures, runs `pg_dump --format=custom`, and attaches `fixtures.dump` to the release *(blocks M3b)*
- [ ] **Fixture content:** at least one CVE with NVD, OVAL and Windows parts; a KB supersedence chain of two or more steps (ideally starting at KB5034441); a CPE linked to CVEs; one product with at least five CVEs so `limit=2` paginates *(blocks M3b scenarios)*
- [ ] **Spec: one tag per operation** from `cves`, `cpes`, `oval`, `windows`, `feeds`, `service` *(SDK API class names and the operation filter depend on it)*
- [ ] **Spec: an `operationId` on every operation**, unique, lower camel case with acronyms allowed (`getCVE`) *(method names)*
- [ ] **Spec: enums and response objects as named components**, no inline schemas *(model names)*
- [ ] **Spec: lower camel case path parameters** (`cveId`, `advisoryId`, `cpeName`, `kb`) *(parameter names; URLs do not change)*
- [ ] **Spec: `Problem` schema** referenced with `application/problem+json` on every 4xx and 5xx response *(typed errors)*
- [ ] **Spec: declared response headers** `ETag`, `X-Cache`, `X-Feed-Generation` on 2xx and `304` responses *(header scenarios and docs)*
- [ ] **Spec: an example on every response body** *(Prism contract tests; bodyless responses such as `304` are exempt)*
- [ ] **Server CI adopts `spec/rules/.spectral.yaml`** from this repo *(recommended; catches problems before a release instead of at pin time)*

## Assumptions to check in M0

- [ ] openapi-down-convert 0.14.2 handles every 3.1 construct the server spec uses, per SPEC-001 section 4.3 *(if false: build `sdktool convert`, supersede ADR-0003)*
- [ ] All five SDK generators at 7.25.0 produce code that builds from the derived 3.0 file *(if false: fix through the ADR-0007 order and record each fix)*
- [ ] `application/problem+json` error bodies deserialize into a typed `Problem` in each SDK *(if false: per target workaround, recorded in SPEC-002 section 5)*
- [ ] The `FILTER` normalizer accepts several tags in one rule *(if false: use one rule per tag or mark `service` operations differently)*
- [ ] Each generator turns acronym operationIds (`getCVE`, `listCVEsOfCPE`, `getWindowsKBSupersededBy`) into idiomatic method names, such as `get_cve` in Python and `GetCVE` in Go *(if false: set `operationIdNameMappings` per target, recorded in SPEC-002)*
- [ ] Each generator's user agent option exists under the name `httpUserAgent` *(if false: set the header in tests and examples)*
- [ ] Angular's HttpClient runs under Vitest in Node with `provideHttpClient(withFetch())` *(if false: minimal Angular test app)*
- [ ] Prism can reject invalid requests and honour `Prefer: code=404` against the 3.1 spec *(if false: drop the error contract test, keep it in integration)*
- [ ] The `asciidoc` generator's include layout for `snippetDir` and `specDir` fits the four handwritten sections *(if false: candidate template override, recorded first)*
- [ ] Generation is deterministic: two runs give identical output *(if false: find and fix the source before M2 closes)*

## Tool versions

- [ ] openapi-generator 7.25.0 *(latest stable on 2026-11-20, released 2026-08-24; 7.26.0 is announced with breaking changes)*
- [ ] openapi-down-convert 0.14.2 *(latest on npm; last release about three years old)*
- [ ] Spectral, Prism, oasdiff, asciidoctor, Node, JDK, Python *(fill in `tools/versions.env` with the latest stable at M1, by digest for images)*
- [ ] OpenSpec CLI 2.1.1 (`@fission-ai/openspec`) *(latest on npm, published 2026-11-19; after a version bump run `openspec update` to refresh the generated `.claude/` files)*
- [ ] Go 1.27 *(matches the server)*
- [ ] PostgreSQL 18 and Redis 8 images *(match the server's runtime)*

## Open decisions (owner)

- [ ] Where the HTML docs are hosted, if anywhere. GitHub Pages from `master` is the simplest option. No workflow until decided.
- [ ] Whether the README mentions the Technica work that inspired the server project, and in what words.

## Notes

- The SDK repo never changes server code. Anything the server must change is listed above.
- C# and PowerShell SDKs were considered and deferred (ADR-0006).
