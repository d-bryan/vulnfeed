# Decisions needed: server contract versus SDK prerequisites

> Historical. These decisions concern `d-bryan/vulnerability-feed`, which `d-bryan/vulnfeed` replaced. ADR-0015 lists what carried over.

Written 2026-11-22 from a read-only review of the server repository (`../vulnerability-feed`, local `master` 66efb2d) against this repository's prerequisites (`DEPENDENCIES.md` lines 9 to 20) and the subset rules of `openspec/changes/add-spec-pinning/specs/spec-subset-rules/spec.md`.

**Summary.**
- **Can start now:** M0 and M1, from a local copy of the server's `api/openapi.yaml`.
- **Blocked:** the pinned pipeline. That is `make pin`, which needs a GitHub release, and the Spectral subset rules, which the current document fails in seven areas.
- **Contract items:** most of the items below are not defects in either repository. They are places where this repository's rules and the server's frozen `v0.2.0` contract disagree, and someone has to choose.

**What the server already has and needs no decision:**
- `api/openapi.yaml` is OpenAPI 3.1.0. It is generated from the code, and `make openapi` regenerates it. A golden test catches drift, and CI's `contract` job checks it with oasdiff against the `v0.2.0` release base.
- There are 16 operations, all with unique lower-camel-case `operationId`s. They are frozen by `TestFrozenNames`.
- Errors use `Problem` (`type`, `title`, `status`, `detail`, `instance`, `invalid_params`) on `application/problem+json`.
- Lists use `limit` and `after`, and answer `{items, next}`.
- `BatchResponse` has `items`, `missing` and `deferred`.
- GoReleaser publishes `ghcr.io/d-bryan/vulnerability-feed:<version>` on `v*` tags. That starts once a remote exists.

Answer each item's questions by editing this file, or in the conversation. The server repository needs an OpenSpec change for any item resolved on its side. The SDK repository needs one (to `add-spec-pinning` or a new change) for any item resolved on its side.

---

## D1. Server remote and first release

**SDK expects:** `make pin TAG=<tag>` downloads files from the GitHub release `<tag>` of `d-bryan/vulnerability-feed` (`docs/specs/SPEC-001-spec-pipeline.md:45`).

**Server today:**
- There is no git remote, so there are no releases and no `ghcr.io` image yet.
- CI's `release` job (GoReleaser) is ready, but it has only been checked locally.
- The newest local tag is `v0.2.0`, made before the Huma migration, the GoReleaser setup and the pre-commit hooks.

**Questions:**
1. When will the GitHub remote `d-bryan/vulnerability-feed` be created and `master` pushed?
2. What is the first release tag: a pre-release such as `v0.3.0-rc.1` to prove the release workflow, or straight to `v0.3.0`?
3. Will the existing local tags `v0.1.0` and `v0.2.0` be pushed too, given that they have no GitHub release and no image? Or does the first pinned release start at `v0.3.0`?
4. Until a release exists, should M1 pin a copy of `api/openapi.yaml` by commit SHA (for example `spec/openapi.yaml` plus a lock entry naming the server commit), so the work can be reproduced?

## D2. `openapi.yaml` as a release asset

**SDK expects:** `openapi.yaml` attached to every `v*` release (`DEPENDENCIES.md:9`).

**Server today:** the GoReleaser release attaches the four binary archives and `checksums.txt` only (`.goreleaser.yaml`, `release` and `archives`).

**Options:**
- (a) **The server attaches `api/openapi.yaml`** as an extra release file (GoReleaser `release.extra_files`, with a checksum entry).
- (b) **The SDK reads the file from the tagged commit** instead: `gh api repos/d-bryan/vulnerability-feed/contents/api/openapi.yaml?ref=<tag>`, or a raw URL.
- (c) **Both.**

**Recommended:** (a). The asset carries a checksum in `checksums.txt`, which `spec/spec.lock` can record.

**Questions:**
1. Should the server attach `api/openapi.yaml` to each GitHub release? If so, under which name: `openapi.yaml`, as `make pin` expects, or `vulnfeed-openapi-<version>.yaml`?
2. Should `api/openapi-3.0.yaml` (the server's own 3.0.3 downgrade, golden-tested) be attached too? This repository does its own conversion and does not use it today.
3. Should the asset's SHA-256 appear in the server's `checksums.txt`, so `spec.lock` can check it against the release?

## D3. `fixtures.dump` and the fixture content

**SDK expects:**
- the server's CI loads its integration fixtures, runs `pg_dump --format=custom`, and attaches `fixtures.dump` to each release (`DEPENDENCIES.md:11`);
- the fixtures include one CVE with NVD, OVAL and Windows parts, a KB supersedence chain of two or more steps (ideally from KB5034441), a CPE linked to CVEs, and a product with at least five CVEs (`DEPENDENCIES.md:12`);
- the partial database is made with `UPDATE core.feed SET active_generation = NULL WHERE name = 'oval'` (`docs/specs/SPEC-003-testing.md:71,76`).

**Server today:**
- Nothing produces a dump.
- The integration fixtures live in `testdata/` and are loaded by tests through testcontainers, not as one database.
- Whether the fixtures meet the content list has not been checked.

**Options:**
- (a) **A server CI step (or `make fixtures-dump`) builds the dump.** It starts PostgreSQL, runs `vulnfeed migrate` and `vulnfeed sync` against the fixture files served locally, then runs `pg_dump`.
- (b) **The SDK builds its own database** at test time, by running the server image's `sync` against fixture files from the server repository.
- (c) **The SDK runs against a real `make up` database** and drops the reproducible dump.

**Questions:**
1. Which repository owns building the fixture database: the server, as a release asset, or the SDK, at test time?
2. If it's the server: are the existing `testdata/` fixtures acceptable as the source? Or should the server add fixtures for the content list, such as a two-step KB chain from KB5034441 and a product with five CVEs?
3. Is `core.feed.active_generation` acceptable as a stable test hook for the partial database? It is internal schema, governed by the server's `core` migrations. Or should the server offer a supported way to unload one feed?
4. Should the dump match the server's PostgreSQL major version exactly (18), and be rebuilt on every release?

## D4. Operation tags

**SDK expects:** exactly one tag per operation, from `cves`, `cpes`, `oval`, `windows`, `feeds`, `service` (`DEPENDENCIES.md:13`; SDK API class names derive from tags).

**Server today:** the tags are `service`, `cve`, `cpe`, `oval` and `windows`. `listFeeds` (`GET /v1/feeds`) is tagged `service`. Every operation has exactly one tag.

**Options:**
- (a) **Server:** rename `cve`→`cves` and `cpe`→`cpes`, and move `listFeeds` to a new `feeds` tag. A server OpenSpec change is needed. Nothing on the wire changes.
- (b) **SDK:** accept the server's tags, so the API classes become `CveApi`, `CpeApi`, `OvalApi`, `WindowsApi` and `ServiceApi`, with `listFeeds` in `ServiceApi`.
- (c) **SDK:** map the tags in its own configuration, without changing the document.

**Questions:**
1. Which set of tag names should the SDK API classes come from: the server's current singular names, or the SDK's plural names plus `feeds`?
2. Should `listFeeds` be its own `feeds` group, or stay with the service routes (`healthz`, `readyz`, `metrics`)?
3. If the server renames: is a tag rename acceptable before the first public release, without the server's breaking-change approval process? oasdiff does not treat tags as breaking.

## D5. Path parameter names

**SDK expects:** lower-camel-case path parameters: `cveId`, `advisoryId`, `cpeName` and `kb` (`DEPENDENCIES.md:16`). These become SDK method parameter names; URLs do not change.

**Server today:**
- The parameters are `cveID`, `advisoryID`, `cpeName`, `kb`, `id`, `family`, `release` and `name`.
- The server's document says path parameter names are its ServeMux wildcards (`api/openapi.yaml`, `info.description`).
- `cveID` and `advisoryID` use Go initialism style. The SDK list does not mention `id`, `family`, `release` or `name`.

**Options:**
- (a) **Server:** rename `cveID`→`cveId` and `advisoryID`→`advisoryId`, in the document and the router wildcards. Also decide on `id` in `GET /v1/windows/vulnerabilities/{id}`, for example `vulnerabilityId`.
- (b) **SDK:** the subset rule accepts the server's names, so the parameters are `cveID` and `advisoryID`. Generators turn these into `cveID` (TypeScript and Go) or `cve_id` (Python).
- (c) **SDK:** rename parameters after conversion, in its own processing step.

**Questions:**
1. Should the published names be `cveId`/`advisoryId` (the SDK rule) or `cveID`/`advisoryID` (the server's Go style)?
2. Should `{id}` on the Windows vulnerability route be renamed to something specific, such as `vulnerabilityId`? Are `family`, `release` and `name` acceptable as they are?
3. If the server renames: is this a contract change that needs the server's owner approval and a note in the next release, even though URLs are unchanged? oasdiff may report renamed path parameters.

## D6. Inline schemas and enums

**SDK expects:** request and response bodies, and enums, only as named components (`DEPENDENCIES.md:15`; subset rules lines 36 and 44). Model names derive from them.

**Server today:**
- The `200` body of `GET /v1/feeds` is an inline object. The server's requirement `Frozen component schema names` names it as the one allowed exception, because it was inline in `v0.1.0`.
- The path parameter `family` (`debian`, `ubuntu`, `redhat`) is an inline enum on the three OVAL operations.

**Options:**
- (a) **Server:** give the feeds body a named component (for example `FeedList`, holding `FeedState` items) and the `family` enum a component (for example `OVALFamily`). Nothing on the wire changes. The server's requirement's exception would be removed.
- (b) **SDK:** allow these two cases and accept generator names such as `ListFeeds200Response`.

**Questions:**
1. Should the `GET /v1/feeds` body become a named component? If so, which name: `FeedList`, `FeedsResponse` or another?
2. Should `family` become a named enum component (`OVALFamily`)? Is a parameter enum covered by the SDK's "enums only in components" rule at all?
3. Are named components acceptable to the server before the first public release, given that the requirement froze the inline body for `v0.1.0` compatibility?

## D7. Nullable unions and `anyOf` on errors

**SDK expects:** nullable values as type lists, never `oneOf`/`anyOf` with `type: 'null'` (subset rules line 76). typescript-fetch generates a missing `Null` model, and the Java generator does not support `oneOf`, `anyOf`, `allOf` or polymorphism (`docs/adr/0002`, lines 8 to 10).

**Server today:**
- `CombinedCVE.nvd`, `.oval` and `.windows` are `oneOf: [<$ref or array>, {type: "null"}]`. A type list cannot hold a `$ref`, which is why the server uses `oneOf`.
- The `404` of the three OVAL operations is `anyOf: [UnknownReleaseProblem, Problem]`. `UnknownReleaseProblem` adds `valid_releases`.

**Options for the nullable references:**
- (a) **Server:** keep `oneOf` with null, and the SDK's down-conversion turns it into `nullable: true` on the 3.0 side. It is not checked whether openapi-down-convert 0.14.2 does this, or which of SPEC-001's conversion rules C1 to C9 would cover it.
- (b) **Server:** write `$ref` plus a sibling description, without nullability, and document "null when the part is not loaded".
- (c) **SDK:** a conversion rule rewrites `oneOf: [$ref, null]` into `allOf: [$ref]` with `nullable: true`. That needs `allOf` support in Java.

**Options for the OVAL `404`:**
- (a) **Server:** make `valid_releases` an optional property of `Problem` itself, so the response is a plain `$ref: Problem`.
- (b) **Server:** document only `Problem`, and let `valid_releases` arrive as an extension member the SDKs ignore.
- (c) **SDK:** accept `anyOf` here and type the error as `Problem`.

**Questions:**
1. Can M0 confirm what openapi-down-convert 0.14.2 produces for `oneOf: [$ref, {type: "null"}]`? Is the result usable by typescript-fetch, Go, Java and Python? This decides whether the server needs to change at all.
2. If a change is needed, which side makes it: the server's document, or the SDK's conversion?
3. For the OVAL `404`: should `valid_releases` move into `Problem` as an optional field, or should `UnknownReleaseProblem` stay a separate component? Do the SDK scenarios (`sdk-scenarios` line 88) need `valid_releases` typed?

## D8. Problem responses on every 4xx and 5xx

**SDK expects:** every 4xx and 5xx response uses `application/problem+json` with `$ref: '#/components/schemas/Problem'` (subset rules line 60).

**Server today:**
- Every 4xx and 5xx is a problem, except two cases:
  - `GET /readyz` answers `503` with `application/json`, the same readiness body as its `200`, listing each feed. That is by design (server requirement `Readiness reflects database state`).
  - The three OVAL `404`s use the `anyOf` of D7.
- A `405`, and a `404` for an unknown path, are problems on every route, but are documented once in `info.description`, not on each operation.

**Questions:**
1. Should the subset rule exempt `GET /readyz` `503`, whose body is the readiness report rather than an error? Or should the server document it as a problem? That would change the server's behaviour, since clients read the feed list from it.
2. Should the server declare the generic `404` and `405` problems on every operation, so the SDKs type them? Or is the description enough?

## D9. Response examples

**SDK expects:** an example on every response, because Prism serves them in the contract tests (`DEPENDENCIES.md:19`; subset rules line 92).

**Server today:**
- None of the 65 response bodies in `api/openapi.yaml` has an example.
- The document is generated from Go types (Huma). Examples would come from `example` struct tags or from the post-processing in `internal/api/huma_schemadocs.go`.
- The server's golden test would hold them stable.

**Options:**
- (a) **Server:** add examples to every response, either generated from the parity recordings in `internal/api/testdata/parity/` or written by hand. A server OpenSpec change is needed. It adds content to the document, not a contract change.
- (b) **SDK:** let Prism generate responses from the schemas (dynamic mode), and drop the rule.
- (c) **SDK:** keep its own example overlay, applied after pinning.

**Questions:**
1. Should the examples live in the server's document, or in the SDK repository as an overlay?
2. If they live in the server: one example per response, or per media type? Should the examples be taken from the recorded real answers in the server's parity recordings, so they stay true to the server's behaviour?
3. Is Prism's dynamic mode acceptable for the first contract tests, so this item does not block M3a?

## D10. Feed headers on 2xx and 304

**SDK expects:** `ETag`, `X-Cache` and `X-Feed-Generation` declared on every 2xx and `304` response (`DEPENDENCIES.md:18`).

**Server today:**
- The feed data routes declare all three, matching the server's behaviour.
- `GET /healthz`, `/readyz` and `/metrics` have none of them. `POST /v1/cves/batch` and `GET /v1/feeds` have no `ETag`. That is real behaviour: the batch is a `POST`, and the service routes are not cached feed answers.

**Questions:**
1. Should the rule apply only to the cached feed routes (the `cves`, `cpes`, `oval` and `windows` operations), and exempt the service routes and the batch? The server would then need no change. This is the recommendation.
2. Should `X-Request-ID`, which the server sends on every response and declares, be part of the rule?

## D11. CVSS `version` as an enum

**SDK expects:** a CVSS version enum with the values `"4.0"`, `"3.1"`, `"3.0"` and `"2.0"` (`docs/specs/SPEC-002-generation-and-customization.md`, lines 79 to 83).

**Server today:** `CVSSMetric.version` is `type: string`. The four values appear only in the description.

**Questions:**
1. Should the server declare `version` as a named enum component (for example `CVSSVersion`)? That changes the document, and oasdiff may report it for clients that send the field, but responses do not change.
2. Or should the SDK add the enum in its customization layer (SPEC-002)?
3. Is a future CVSS version (such as `5.0`) appearing in data before both sides update acceptable to break SDK deserialisation? If not, the enum must allow unknown values.

## D12. Spec version and the conversion path

**Server today:**
- `info.version` is `0.2.0`, tied to the `apiVersion` constant in `internal/api/huma.go`. The server's release checklist (`CONTRIBUTING.md`, "Making a release") bumps it before tagging.
- The server also ships `api/openapi-3.0.yaml`, its own golden-tested 3.0.3 downgrade, which this repository does not use.

**Questions:**
1. Should `spec.lock` record the server's `info.version` and refuse a pin whose `info.version` does not match the tag (`v0.3.0` against `0.3.0`)? That would check the server's release checklist.
2. Should M0 compare openapi-down-convert's output with the server's `api/openapi-3.0.yaml`, as a cross-check of the conversion rules C1 to C9?
3. Should the server's CI run this repository's `spec/rules/.spectral.yaml` (recommended in `DEPENDENCIES.md:20`)? If so, how is the ruleset shared: copied with a version, or fetched from a pinned commit of this repository?

---

## Decision log

| Item | Decision | Side that changes | Decided by and when |
|---|---|---|---|
| D1 remote and first release | Q4: a local pin mode, `make pin TAG=<tag> SERVER_REPO=<path>`, for local development (ADR-0014, Proposed). Q1 to Q3 (2026-11-24): the remote is created later, once both repositories are tested and working together; server and SDK release together; the first tag is `v0.3.0` (no release candidate), after the contract changes; `v0.1.0`/`v0.2.0` are not pushed | SDK (`add-spec-pinning`, `add-release-tooling`); server (release at the end) | Owner, 2026-11-22 and 2026-11-24 |
| D2 `openapi.yaml` asset | (a): each release attaches `openapi.yaml` (3.1, the contract) and `openapi-3.0.yaml` (the SDK's generation input), both listed in `checksums.txt` | Server (release-assets change) | Owner, 2026-11-24 |
| D3 `fixtures.dump` | (a): the server builds `fixtures.dump` and `fixtures-partial.dump` (OVAL never synced) with PostgreSQL 18 on every release; content uses an existing KB chain of two or more steps from `test/testdata/windows`, with excerpts added only for missing items. Assumption: in local pin mode, the dumps come from the server's `make fixtures-dump` | Server (release-assets change); SDK (SPEC-003, `add-integration-testing`) | Owner, 2026-11-24 |
| D4 tags | (a): the server renames `cve`→`cves`, `cpe`→`cpes`; `listFeeds` gets its own `feeds` tag | Server (contract change) | Owner, 2026-11-24 |
| D5 path parameters | (a): `cveId`, `advisoryId`, `vulnerabilityId` (was `id`), `packageName` (was `name`); the oasdiff break is accepted and the release base moves in the same change | Server (contract change) | Owner, 2026-11-24 |
| D6 inline schemas and enums | (a): `FeedList` for the `/v1/feeds` body, `OVALFamily` for `family`; the requirement's exception is removed | Server (contract change) | Owner, 2026-11-24 |
| D7 nullable unions, OVAL `404` | The SDK generates from the server's `api/openapi-3.0.yaml`, promoted to a published, strictly valid 3.0 artifact; it does not use openapi-down-convert (supersedes ADR-0003 and SPEC-001 C1 to C9). Nullable parts are `allOf: [$ref]` + `nullable: true` in the 3.0 document, and M0 checks all five generators. OVAL `404`: (a), `valid_releases` becomes an optional field of `Problem`, and an SDK scenario asserts it | Server (contract change); SDK (new ADR, `add-spec-conversion` rescoped, `add-spec-pinning`) | Owner, 2026-11-24 |
| D8 problem responses | Exempt `/readyz` `503` in the subset rule; no per-operation `404`/`405`. SDKs map undeclared problem+json statuses to `Problem`, if M0 confirms each generator can | SDK | Owner, 2026-11-24 |
| D9 examples | Closed: the server's `add-response-examples` put a recorded example on every response; contract tests assert shapes and status codes only | None (server done) | Owner, 2026-11-24 |
| D10 feed headers | Feed headers are required only on the cached feed routes' 2xx and `304`; `X-Request-ID` is required on every response | SDK (subset rule) | Owner, 2026-11-24 |
| D11 CVSS version enum | Open enum in the SDK customization layer (SPEC-002); the server keeps `type: string` | SDK (`add-sdk-customization`) | Owner, 2026-11-24 |
| D12 spec version, conversion check | `spec.lock` refuses a pin whose `info.version` differs from the tag (SDK only); Q2 is moot (no down-convert); the server's CI does not run Spectral yet | SDK (`add-spec-pinning`) | Owner, 2026-11-24 |
