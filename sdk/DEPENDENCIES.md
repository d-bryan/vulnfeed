# Dependencies

Last reviewed: 2026-12-08 (vulnfeed v0.1.1: SQLite storage, ADR-0022)

The server is `d-bryan/vulnfeed` (ADR-0015), taken as it publishes its API. Its releases (`v0.1.0`, and `v0.1.1`, which replaced PostgreSQL with SQLite files the server owns) have GitHub releases and serve and ingest images on `ghcr.io`. Since the monorepo, the SDK reads the spec from `../server/api/` instead of a release (ADR-0025).

## Server prerequisites (blocking)

None. The SDK is generated from the server's spec in the same checkout (`make spec-intake`, ADR-0025), so a server change needs no release first.

## Local prerequisites

- **Toolchains:** `mise trust && mise install` installs the versions pinned in `mise.toml` (Go, Temurin JDK, Maven, Node, pnpm, Python).
- **Registry login:** none. `ghcr.io/d-bryan/vulnfeed` and `ghcr.io/d-bryan/vulnfeed-ingest` are public (since 2026-12-10; private from 2026-11-30 until then), so `make pin` and `make spec-intake` (image digests) pull them anonymously. A fork whose images are private needs `podman login ghcr.io` with a token that can read the packages; both commands print that when the registry refuses an anonymous pull. `make test-integration` pulls nothing from there: it builds the server image from `../server/Dockerfile`.
- **Container engine:** `make server-image` and `make test-integration` need Podman (rootless) or Docker (`ENGINE=docker`); `make dataset` needs only the Go toolchain of `mise.toml` (ADR-0028).

## Recommended server work (not blocking)

Work in `d-bryan/vulnfeed` that would make this repo simpler or safer. None of it is needed for M0 to M6.

- [ ] **Spec files as release assets:** attach `api/openapi.yaml` and `api/openapi-3.0.yaml` to each GitHub release and list them in `checksums.txt`. Until then `make pin` reads them from the tagged commit (SPEC-001 section 4.1).
- [ ] **Release notes:** the `v0.1.1` GitHub release has an empty body, though it moved storage from PostgreSQL to SQLite, removed the role files this repo used to pin, and changed some HTTP behaviour without a contract change (NVD CPE rows that are not storable are skipped, some list orders are now fixed, an unreadable generation answers 503). Notes that name such changes would let this repo plan a re-pin without reading the server's history.
- [ ] **Server CI adopts `spec/rules/.spectral.yaml`** from this repo, so a contract change that breaks a subset rule fails in the server's pull request instead of at pin time.
- [ ] **`info.description` and `info.contact` in the spec:** without a description, openapi-generator 7.25.0 writes its placeholder ("No description provided") into the head of both API references and ignores the `appDescription` setting (M5 found this; M0 had expected the setting to work). A contact replaces the empty author line `make docs` now writes.
- [ ] **Bounds on `CpeMatch.score`:** the description says "above 0 and at most 1", but the schema (`number`, `float`) has no `exclusiveMinimum`, `maximum` or example, so Prism's static mock fills it with `-3.4028236692e+38`, outside float32's range, and the Go SDK cannot decode it. Until then the `searchCpes` contract test asks Prism for a seeded dynamic body (`tests/README.md`).

## Tests this repo runs for the server

`vulnfeed`'s `docs/architecture/09-VALIDATION-PLAN.md` hands two of its tests to this repo (owner, 2026-11-27):

- **TEST-007**, the five SDKs compile from `openapi-3.0.yaml`: capability `sdk-build-gates` (`add-sdk-generation`).
- **TEST-020**, an SDK generated from the current spec decodes a response with an added page-level field and an added item-level field: capability `contract-testing` (`add-contract-testing`).

## Assumptions checked in M0

All checked on 2026-11-30 against `vulnfeed` `v0.1.0`; details in `docs/m0-findings.md`.

- [x] All five SDK generators at 7.25.0 produce code that builds from `vulnfeed`'s `api/openapi-3.0.yaml` *(true; the Python gate needs `types-python-dateutil`)*
- [x] The 3.0 and 3.1 files pass the parity and residual checks of SPEC-001 sections 4.3 and 4.4 *(true, no finding)*
- [x] `application/problem+json` error bodies deserialize into a typed `ErrorModel` in each SDK, including for undeclared statuses *(false: only Go and Python, and only for declared statuses; closed by the typed error helper, SPEC-002 section 4.6a, owner decision)*
- [x] Each SDK decodes objects with undeclared fields *(true in all five)*
- [x] Each generator handles nullable arrays without wrapper types or decode failures on `null` *(true)*
- [x] The `FILTER` normalizer accepts an `operationId` list *(true)*
- [x] Each generator turns `vulnfeed`'s operationIds into idiomatic method names *(true; no `operationIdNameMappings`)*
- [x] Which generators validate path patterns and `maxItems` on the client side *(no pattern checks anywhere; Python checks `maxItems`)*
- [x] Each generator's user agent option exists under the name `httpUserAgent` *(a general property; Go and Python honour it, the other three are recorded in `tests/README.md`)*
- [x] Angular's HttpClient runs under Vitest in Node with `provideHttpClient(withFetch())` *(true, with zoneless change detection and a Vitest dedupe config; SPEC-003 section 5)*
- [x] Prism can reject invalid requests, honour `Prefer: code=404`, and build bodies from schema-level `examples` against the 3.1 spec *(true; the `404` body's `status` field reads `400`)*
- [x] A trimmed snapshot ingest fits a developer machine, and its feeds meet the content rules *(true: about 13.5 minutes, 4.4 GB peak, 3.5 GB database)*
- [x] The `asciidoc` generator's include layout fits the five handwritten sections *(true through `intro.adoc`; no template override)*
- [x] Generation is deterministic *(true with `hideGenerationTimestamp: true` for Java)*

## Tool versions

- [x] openapi-generator 7.25.0 *(image digest `sha256:7e9378b58c055ad0efb6d93e364ddbf1584c2eb91bdfe1ac3f1b08362a76002e`, used in M0)*
- [x] Node 24.22.3, Temurin JDK 21.0.13.1, Maven 3.10.2, Python 3.13.18 *(pinned in `mise.toml`, used in M0)*
- [x] Prism 5.16.0 *(used in M0; npm package only, no image, so it runs from the package, pinned by `test/prism/pnpm-lock.yaml`, ADR-0018, ADR-0020)*
- [x] pnpm 12.22.0 *(released 2026-11-17; `tools/versions.env`, `mise.toml` and the root `package.json` `packageManager`, ADR-0020)*
- [x] Spectral 6.17.1, oasdiff 1.41.0, asciidoctor 1.108.1 *(pinned in `tools/versions.env`, images by digest; SPEC-005 section 4.1)*
- [x] superpowers Claude Code plugin 7.0.2 (`superpowers@claude-plugins-official`) *(the development workflow since ADR-0021, which replaced OpenSpec; enabled for the project in `.claude/settings.json`. Plugin settings cannot pin a version, so a new release reaches every machine without a change here; 7.0.2 is the version `CLAUDE.md` was written against)*
- [x] Go 1.27.5 *(matches the server; pinned in `mise.toml`)*

## Open decisions (owner)

- [ ] Where the HTML docs are hosted, if anywhere. GitHub Pages from `master` is the simplest option. No workflow until decided.
- [ ] Whether the README mentions the Technica work that inspired the server project, and in what words.

## Notes

- The SDK repo never changes server code. Anything the server should change is listed above as recommended.
- C# and PowerShell SDKs were considered and deferred (ADR-0006).
- `d-bryan/vulnerability-feed`, the server this repo was first planned for, is retired. Its prerequisites and decisions are in `docs/history/`.
