# Retarget the SDK plans from vulnerability-feed to vulnfeed

Date: 2026-11-30
Status: Approved by the owner, 2026-11-30

## 1. Intent

The server this repo was planned around, `d-bryan/vulnerability-feed`, has been replaced by `d-bryan/vulnfeed` (local checkout `../vulnfeed`). `vulnfeed` is a rewrite, not a new version: a single Go binary that embeds the vulsio dictionaries, with its own API, names, error model and data loading. Every planning artifact in this repo (ADRs, SPEC-001 to SPEC-005, the nine OpenSpec changes, `DEPENDENCIES.md`, the D1 to D12 decision log, `CLAUDE.md`, `README.md`, `openspec/config.yaml`, `docs/PROJECT_STRUCTURE.md`) still describes the old server.

This work rewrites the plans so that they describe `vulnfeed` v0.1.0 accurately, before any code is written. Nothing is implemented here; M0 and then M1 follow on the corrected plans.

## 2. Owner decisions (2026-11-30)

| Decision | Choice | Alternatives considered |
|---|---|---|
| Whose rules win when the SDK plans and `vulnfeed`'s API disagree | **(a) Take `vulnfeed`'s API as it is.** Subset rules, scenarios and names are rewritten to match v0.1.0. Nothing waits on server API work. | (b) keep the SDK rules and list server changes as prerequisites: SDKs closer to the original design, but M1 to M3 wait on a breaking `vulnfeed` v0.2.0. (c) take the API shape but require release assets and a fixture dump from the server. |
| Where integration test data comes from | **(1) The SDK repo builds its own snapshot.** `make fixtures` runs the pinned `vulnfeed-ingest` image with a trimmed config and dumps the database. | (2) `vulnfeed` attaches a fixture dump to each release: most reproducible, but server work, and M3b waits on it. (3) live ingest on every integration run, shape-only assertions: simplest, but slow, network bound, no fixed known values. |
| Where integration tests run, given rolling upstream data and heavy ingests | **(iii) Locally only.** Exact values against the developer's local snapshot; CI runs build gates and contract tests, not integration. | (i) property assertions and CI rebuilds the snapshot on demand: any rebuild works, but loses exact values and may not fit a hosted runner. (ii) build once by hand, store the dump as a release asset, CI downloads it: exact values in CI, but a manual refresh step and storage outside git |
| How to carry out the retarget | **(A) Retarget the plans now, then run M0 against `vulnfeed`.** Edits are grounded in facts readable from `vulnfeed`'s committed spec and repo; generator behaviour stays as M0 open questions. | (B) M0 first, then one retarget with findings: one edit pass, but plans stay pointed at a dead server meanwhile. (C) rename only now, rewrite contract material after M0: fastest, but leaves rule and scenario files knowingly wrong. |

## 3. Goals, non-goals, anti-goals

**Goals**

- Every planning artifact names `d-bryan/vulnfeed`, its tags, images and operations correctly.
- Every requirement in the nine planned OpenSpec changes is something `vulnfeed` v0.1.0 can satisfy as published, or is explicitly an M0 question.
- `openspec validate --all --strict` passes after the retarget.
- A reader can trace each superseded decision to the ADR that replaced it.

**Non-goals**

- Implementing anything (`make pin`, `sdktool`, configs, SDKs). That is M1 onward.
- Running M0. M0 runs after this, on the corrected plans.
- Asking for server changes to the API. Server work appears only as recommended, non-blocking items in `DEPENDENCIES.md`.
- Changing the milestone order, the five SDK targets, the two doc formats, or the tooling choices that do not depend on the server (openapi-generator 7.25.0 in a container, Spectral, Prism, oasdiff, OpenSpec).

**Anti-goals** (failure even if the files validate)

- A requirement or scenario that silently assumes old-server behaviour: problem-type slugs, cache headers, Redis, `include`, `after`/`next`, a 200-ID batch, Windows parts in a CVE.
- Editing an accepted ADR's body. Accepted ADRs are superseded or marked amended, never rewritten.
- Hand-editing `openspec/specs/` (it is empty; nothing is archived) or any generated path.
- Plans that promise exact data values the snapshot cannot guarantee.

## 4. Constraints

- `CLAUDE.md` hard rules apply: no ellipses, ASCII file names, `master` default branch, pin everything, commit messages name the change.
- Planned changes are revised the way `/opsx:update` revises them: planning artifacts only, kept coherent with each other. Each change still has only `proposal.md` and delta `specs/`.
- ADR-0014 has status Proposed, so it may be edited in place. All other ADRs are Accepted (or Superseded) and are only superseded or marked amended in their status line.
- `openspec validate --all --strict` must pass at the end (OpenSpec CLI 2.2.0 is installed locally; `DEPENDENCIES.md` still lists 2.1.1 as the pinned version, which this work does not change).
- The SDK repo has no git remote. Work is committed on a branch, not pushed.

## 5. Facts about vulnfeed v0.1.0 that the plans rest on

Read from `../vulnfeed` at tag `v0.1.0` and from GitHub on 2026-11-30. The builder re-reads them at implementation time and corrects this table if the tag moved.

| Area | Fact |
|---|---|
| Repository | `github.com/d-bryan/vulnfeed`, default branch `master`, tag and GitHub release `v0.1.0` (2026-11-28) |
| Release assets | Six binary archives and `checksums.txt`. No `openapi.yaml`, no `openapi-3.0.yaml`, no fixture dump |
| Images | `ghcr.io/d-bryan/vulnfeed` (serve) and `ghcr.io/d-bryan/vulnfeed-ingest` (ingest), multi-arch, tagged with the version and its minor, never `latest`. Local builds: `localhost/vulnfeed:local`, `localhost/vulnfeed-ingest:local` (`make image`) |
| Spec files | `api/openapi.yaml` (3.1.0, the contract) and `api/openapi-3.0.yaml` (3.0.3), both generated by `vulnfeed spec` from the registered operations, golden-tested, CI fails on drift. `info.version` is `0.1.0` |
| Server contract rules | Server capability `api-contract`: frozen operation identity, unique schema names, `additionalProperties: true` on every object, every array nullable, generic page schema, errors are problem+json, contract version |
| Tags | `cve`, `cpe`, `oval`, `msrc`, `meta`. No top-level `tags` list |
| Operations (16) | `meta`: `health`, `ready`, `listSources`. `cpe`: `searchCpes`, `listCpeVendorProducts`, `listCpes`. `cve`: `listCveAdvisories`, `getCvesBatch`, `listCvesByCpe`, `listCveIds`, `getCve`. `msrc`: `getKbSupersedence`, `getMsrcVulnerability`. `oval`: `listOvalAdvisories`, `listOvalByCve`, `listOvalByPackage` |
| Path parameters | `vendor`, `product`, `feed`, `cveId`, `kbId`, `family`, `release`, `name`: all lower camel case |
| Errors | `ErrorModel` (Huma's RFC 9457 model: `type`, `title`, `status`, `detail`, `instance`, `errors[]` of `ErrorDetail {location, message, value}`) on `application/problem+json` for every 4xx, 5xx and `default` response. No problem-type slugs. Validation failures are `422` |
| Pagination | Query `limit` and `cursor`; pages are `{items, nextCursor}`, `nextCursor` absent on the last page |
| Batch | `POST /v1/cves/batch`, body `{cveIds}` with 1 to 50 IDs (`maxItems: 50`), answer `{cves}`; unknown IDs are left out, there is no `missing` list |
| CVE detail | `getCve` returns one array per CVE feed: `nvd`, `vulncheck`, `euvd`, `cisco`, `paloalto`, `mitre`, `fortinet`, `jvn`. A disabled feed or a feed with no record gives an empty array. No OVAL or Windows parts, no `include` |
| KB | `getKbSupersedence` takes `kbId` of 5 to 8 digits, no `KB` prefix (`^\d{5,8}$`). Returns every superseding KB, transitive, ascending; a KB with no entry is `404` |
| OVAL | Unknown family or unconfigured release is `404`. Before a release loads, queries answer an empty page. Version comparison is left to the client (no `affected` flag) |
| Sources | `listSources` reports each configured source, feed and release with `status` in `disabled`, `never-loaded`, `ok`, `stale`, `unavailable` |
| Headers | No response headers declared. No `ETag`, `X-Cache`, `X-Feed-Generation`, `X-Request-ID`. No Redis |
| Enums | Three, all inside component schemas: `HealthStatus.status`, `ReadyStatus.status`, `SourceStatus.status` |
| Examples | Schema-level `examples` on properties only. No response has a media-type `example` or `examples` (71 response bodies) |
| Data loading | Only by `vulnfeed ingest` from live upstream sources (GHCR artifacts, vendor sites, GitHub). No offline mode, no fixture dump. The config can disable CVE and CPE feeds, list OVAL releases per family, and pin MSRC data to a commit SHA (`sources.msrc.ref`) |
| Database | PostgreSQL 18; roles created by `deploy/initdb/10-roles.sh` (ingest role writes and migrates, serve role is read-only). Settings from a YAML config file plus `VULNFEED_*` environment variables |

Checked against the planned subset rules (SPEC-001 section 4.2), the 3.1 spec has no inline enums, no inline request or response objects, no non-problem error responses, no `oneOf`/`anyOf` with `null`, no disallowed keywords and no `$ref` siblings. It fails only the tag list, the `Problem` schema name, the cache header rule and the response example rule.

## 6. Design

### 6.1 New and changed ADRs

| ADR | Title | Status | Effect |
|---|---|---|---|
| 0015 | The server is `d-bryan/vulnfeed`, taken as published | Proposed | Supersedes ADR-0001. Same separate-repo decision, new server. Pins the spec files from the tagged commit (no release asset needed), both image digests, no fixture asset. Records owner decision (a) and that D1 to D12 are retired (section 6.12) |
| 0016 | Generate from the server's published OpenAPI 3.0.3 document | Proposed | Supersedes ADR-0003 (openapi-down-convert and the own-converter fallback). ADR-0002's status becomes "Accepted, amended by ADR-0016": generation still runs on a 3.0 document converted from the 3.1 source, but the server does the conversion. Carries forward the 2026-11-24 owner answer D7, which already chose this |
| 0017 | Integration data from an SDK-built ingest snapshot, integration tests run locally | Proposed | Amends ADR-0008 (its status becomes "Accepted, amended by ADR-0013 and ADR-0017"). Records owner decisions (1) and (iii), the reproducibility trade-off, and that CI runs the contract layer only |
| 0014 | Local pin mode for development | Proposed, edited in place | `../vulnfeed`, local images `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local`, reads both spec files at the tag. The rule "make fixtures refuses a local lock" goes away: a local pin builds its snapshot with the local ingest image. CI and `release-prep` still refuse a local lock. Now amends ADR-0015 instead of ADR-0001 |

`docs/adr/README.md` gets the three new rows and the status changes for 0001, 0002, 0003 and 0008.

### 6.2 Pinning (`spec-pinning`, SPEC-001 section 4.1)

- `make pin TAG=<tag>` checks that the GitHub release `<tag>` of `d-bryan/vulnfeed` exists, then reads `api/openapi.yaml` and `api/openapi-3.0.yaml` from the commit the tag points to (through the GitHub API, for example `gh api repos/d-bryan/vulnfeed/contents/<path>?ref=<tag>`), runs the subset rules on the 3.1 file and, when accepted, writes both to `spec/upstream/` byte for byte.
- `make pin` refuses a spec whose `info.version` differs from the tag without its `v` (owner answer D12, kept).
- `spec/spec.lock` new shape:

```yaml
server:
  repo: d-bryan/vulnfeed
  source: release
  tag: v0.1.0
  commit: "<40 hex>"
openapi:
  path: spec/upstream/openapi.yaml
  sha256: "<64 hex>"
  info_version: "0.1.0"
openapi30:
  path: spec/upstream/openapi-3.0.yaml
  sha256: "<64 hex>"
images:
  serve:
    name: ghcr.io/d-bryan/vulnfeed
    digest: "sha256:<64 hex>"
  ingest:
    name: ghcr.io/d-bryan/vulnfeed-ingest
    digest: "sha256:<64 hex>"
pinned_at: "2026-11-30"
```

- No `fixtures` entry; fixtures are the SDK's own (section 6.7).
- Requirements removed: "Fixture dump is verified" and "Local pin has no fixture dump" move out of `spec-pinning`; the snapshot requirements live in `integration-testing` (section 6.7).
- The local pin (ADR-0014) reads both files at the tag from `SERVER_REPO`, records `source: local` and the commit, and records local image IDs for `SERVER_IMAGE` (default `localhost/vulnfeed:local`) and `SERVER_INGEST_IMAGE` (default `localhost/vulnfeed-ingest:local`) when present.
- Example scenario values change from `v0.3.0` and `../vulnerability-feed` to `v0.1.0` and `../vulnfeed`.

### 6.3 Spec intake (`add-spec-conversion` becomes `add-spec-intake`, SPEC-001 sections 4.3 to 4.7)

My call: rename the change directory to `openspec/changes/add-spec-intake/` and the capability to `spec-intake`, because the change no longer converts anything and a name that misleads future agents costs more than the rename. Every reference (capability map, SPEC-001, SPEC-002, `CLAUDE.md` milestone table, other proposals) follows.

`make spec` runs, in order, stopping before `spec/derived/` changes on any failure:

1. Hash check of both upstream files against `spec/spec.lock`.
2. OpenAPI 3.0 validation of `spec/upstream/openapi-3.0.yaml`.
3. Residual check (`sdktool check30`, SPEC-001 section 4.4 kept as is): no `openapi: 3.1`, type list, `const`, schema-level `examples` array or numeric exclusive bound.
4. Parity check (`sdktool parity`, new): the 3.0 and 3.1 files declare the same paths, methods, `operationId`s, tags, parameters and component schema names. A difference fails with the JSON Pointers that differ.
5. Write `spec/derived/openapi-3.0.yaml`: the upstream 3.0 file with the derived-file header (SPEC-001 section 4.5) prepended, otherwise byte identical.

Removed: conversion rules C1 to C9 (SPEC-001 section 4.3), the converter, the loss report (`LOSS_REPORT.md` and `.adoc`) and `sdktool loss-report`. My call: no replacement report. The server owns the down-conversion and golden-tests it; what 3.1 says that 3.0 cannot is visible by diffing the two pinned files, and the parity check covers the parts generation depends on.

Requirements kept with new wording: upstream integrity (both files), invalid output not written, no 3.1 constructs remain, derived file names its source, reproducible derived files, spec drift checked. The ADR-0002 rationale (generator 3.1 support is beta) stays in the proposal's Why.

### 6.4 Subset rules (`spec-subset-rules`, SPEC-001 section 4.2)

The rules stay as a check on what the SDKs depend on, rewritten so that `vulnfeed` v0.1.0 passes:

| Rule | Change |
|---|---|
| One tag per operation | Tag set becomes `cve`, `cpe`, `oval`, `msrc`, `meta` |
| Stable operation identifiers | Kept. Examples become `getCve`, `listCveIds`; the acronym allowance stays harmless |
| Named schemas only | Kept |
| Named enums only | Kept |
| Camel case path parameters | Kept. Example error case stays `cveID` suggesting `cveId` |
| Problem responses for errors | Schema becomes `#/components/schemas/ErrorModel`; applies to 4xx, 5xx and `default` responses |
| Declared cache headers | Removed |
| Nullable values use type lists | Kept |
| Supported keywords only | Kept |
| Examples on every response | Removed. My call: the server puts examples on schema properties, not on responses. Whether Prism builds usable mock bodies from them is an M0 question (section 6.11); if it cannot, M0 proposes the fix (Prism dynamic mode, or a recommended server change) through `/opsx:update` |

Each removed requirement disappears from the delta (the capability is not archived yet, so no REMOVED section is needed). Spectral fixtures under `spec/rules/testdata/` follow the table.

### 6.5 Generation (`sdk-generation`, SPEC-002)

- One API class or module per tag: `cve`, `cpe`, `oval`, `msrc`, `meta`. The scenario "Windows operations" becomes "MSRC operations". The model documentation scenario names `ErrorModel` instead of `Problem`.
- `config/common.yaml`: `infoUrl: https://github.com/d-bryan/vulnfeed`. The CVSS `enumNameMappings` (`"4.0": V4_0` and the rest) are removed: CVSS versions are plain strings in `vulnfeed`, so owner answer D11 is moot.
- The SDK repo is renamed `d-bryan/vulnfeed-sdk` (owner decision, 2026-11-30). The Go module path becomes `github.com/d-bryan/vulnfeed-sdk/sdks/go`. The npm names (`@d-bryan/vulnfeed-sdk-fetch`, `@d-bryan/vulnfeed-sdk-angular`), Maven coordinates (`io.github.dbryan:vulnfeed-sdk`) and Python names (`vulnfeed_sdk`, `vulnfeed-sdk`) already use `vulnfeed-sdk` and stay. See section 6.12.
- New M0 questions for SPEC-002 section 5: how each generator models `additionalProperties: true` on every object; how each handles nullable arrays; method names from `getCve`, `listOvalByPackage` and the rest before any mapping.

### 6.6 Customization (`sdk-customization`, SPEC-002 sections 4.4 to 4.6)

- The operation filter no longer filters by tag, because `meta` holds both the probes and `listSources`. Requirement: the SDKs SHALL NOT expose `health` and `ready`; `listSources` stays.
- Mechanism (design-level, settled in `add-sdk-customization`'s design.md after M0): openapi-generator's `FILTER` normalizer keeps a positive list (`operationId:a|b|c`). `sdktool render-config` builds that list from the pinned spec minus an exclusion list in `config/sdk-common.yaml` (`excludeOperations: [health, ready]`), so a new operation in a later pin is kept, not silently dropped. M0 confirms the `FILTER` syntax.
- User agent and spec version file: unchanged.
- The CVSS open enum (D11) is removed from this change's scope.

### 6.7 Integration testing, fixtures and examples (`integration-testing`, `sdk-examples`, SPEC-003 sections 4.4 to 4.7)

**Snapshot build** (`make fixtures`, owned by `add-integration-testing`):

1. Start PostgreSQL 18 (image pinned by digest in `tools/versions.env`) with the server's roles script, read at the pinned commit like the spec files and checked against a hash in `spec/spec.lock` (`make pin` records it under a `roles` entry).
2. Run the pinned ingest image (`images.ingest` from the lock) with the handwritten config `test/fixtures/ingest-config.yaml`, in this order: `cve`, `cpe`, `msrc`, then `pg_dump --format=custom` to `test/fixtures/fixtures-partial.dump`; then `oval`, then dump to `test/fixtures/fixtures.dump`.
3. Write `test/fixtures/sources.json` (committed): the `listSources` answer of the full snapshot, so the upstream versions behind the current `expected.yaml` are on record.

`ingest-config.yaml` constraints (exact feeds chosen in `add-integration-testing`'s design after M0 measures time and size): MSRC pinned to a commit SHA by `sources.msrc.ref`; exactly one OVAL family with one release; the smallest set of CVE and CPE feeds that still gives a CVE with records in at least two feeds, a CPE matched by at least three CVEs, and a KB with a supersedence chain.

**Integration tests run locally only** (owner decision, 2026-11-30, option iii of the snapshot follow-up). Only MSRC data can be pinned; CVE, CPE and OVAL data come from rolling upstream sources, so every rebuild differs, and the build is heavy (`vulnfeed` NFR-003: about 8.7 GiB peak memory and 8.7 GiB of `/tmp` for the NVD CPE feed alone). So:

- CI has no `integration` job and builds no snapshot. `make check` (everything CI runs) does not include `make fixtures` or `make test-integration`. CI keeps the build gates, contract tests (TEST-007, TEST-020) and `make scenarios-check`, which is static and still proves every scenario has a test in every SDK.
- The dumps are git-ignored and live only on the developer's machine. `make fixtures` builds them when absent and refuses to replace existing ones unless `REBUILD=1` is given.
- Tests keep exact values. `test/fixtures/expected.yaml` and `test/fixtures/sources.json` are committed together and describe one snapshot: the one they were written from.
- `make test-integration` first compares the local snapshot's `listSources` upstream versions with the committed `sources.json`, and stops with a message naming the differing sources if they differ. The message says to refresh `expected.yaml` and `sources.json` from the local snapshot in one commit, or to use the snapshot they were written from. A snapshot mismatch never shows up as scattered scenario failures.
- The scenario check still flags literals duplicated from `expected.yaml` in tests.
- `make release-prep` does not run the integration suite. The owner runs `make test-integration` before a release; `CONTRIBUTING`-level guidance (README section on testing) says so. My call: a reminder line printed by `release-prep`, not a gate.

**Stack** (`test/compose.yaml`): `postgres` restoring both dumps into `vulnfeed` and `vulnfeed_partial`; `api` and `api-partial` from `images.serve`, with the serve role DSN and listen address set through `vulnfeed`'s settings (names read from its `deploy/compose.yaml` and `deploy/.env.example` at the pinned tag); ports `127.0.0.1:8080` and `127.0.0.1:8081`. No Redis. Readiness on `/readyz` as today. My call: the stack's serve config sets `stale_after` far beyond any snapshot's age (for example `87600h`), so a cached snapshot older than the default 168h still reports `ok` and the source listing scenario does not depend on the dump's age.

**Requirements removed:** the partial database made with `UPDATE core.feed` (replaced by the two-step dump), "Redis stopped", and the CI `integration` job. **Requirements added:** "Snapshot is built once" (`make fixtures` refuses to replace dumps without `REBUILD=1`) and "Snapshot mismatch stops the suite" (the `sources.json` comparison above).

**Examples:** `examples/<target>/kb-superseded/` stays, calling `getKbSupersedence`. Default KB from `expected.yaml`; the KB5034441 preference is dropped.

### 6.8 SDK scenarios (`sdk-scenarios`)

Old to new mapping. Scenario titles stay unique; each THEN names a status or field `vulnfeed` declares.

| Old requirement | New requirement and scenarios |
|---|---|
| Feed listing | **Source listing.** "Every configured source is listed": every source in `ingest-config.yaml` appears; enabled ones `ok`, disabled ones `disabled` |
| CVE lookup | **CVE lookup.** "Known CVE has records from its feeds": the known CVE returns non-empty arrays for the feeds `expected.yaml` names and empty arrays for disabled feeds. "Unknown CVE ID is not found": `404`, readable `status` and `title`. "Malformed CVE ID is rejected": `CVE-12` gives `422` with at least one entry in `errors`, or the SDK's own validation error where the generator validates path patterns client-side (difference recorded in `tests/README.md`). "Include limits the parts returned" is removed |
| CVE batch lookup | **CVE batch lookup.** "Batch leaves out unknown IDs": known plus unknown returns only the known CVE in `cves`. "Batch over the limit": 51 IDs gives `422`, or the SDK's own validation error where it enforces `maxItems` (recorded in `tests/README.md`) |
| CVE listing by product | **CVE ID paging.** "Paging with a small limit": `listCveIds` with the known CPE and `limit=2`, following `nextCursor` until absent, returns every expected ID exactly once |
| CPE search | Kept: "Title search finds the known CPE" |
| CVEs for a CPE | Kept, via `listCvesByCpe`: "Known CPE lists its CVEs" |
| OVAL package query | **OVAL package query.** "Known package lists its definitions": expected `definitionId`s. "Unconfigured release is not found": `404` |
| Windows KB lookup | **KB supersedence.** "Superseding KBs in ascending order": expected `kbIds`. "KB prefix is rejected": `KB<n>` gives `422` or the SDK's own validation error. "Current KB has no supersedence": `404` |
| (none) | **MSRC vulnerability lookup.** "Known CVE lists fixing KBs": the known MSRC CVE has the expected product with the expected KB |
| Response metadata | **Raw response access.** "Raw response exposes status and content type": status `200` and `Content-Type: application/json`. The cache hit and `304` scenarios are removed |
| Unloaded feed | **Source not loaded.** "Partial server reports OVAL never loaded": `listSources` on `api-partial` reports the OVAL release `never-loaded`. "OVAL query before load is empty": `listOvalByPackage` on `api-partial` returns an empty page |

Contract tests (`contract-testing`): the invalid-request scenario uses a `vulnfeed` operation (my call: `listCveIds` with `limit=0`, which the spec bounds at 1 to 50); the documented-404 scenario uses `getCve` and asserts a readable `ErrorModel` `status` instead of a `type` slug. Owner answer D8 carries over: an SDK maps an undeclared problem+json status to `ErrorModel` where M0 shows the generator can. D8's `/readyz` `503` exemption is not needed: in `vulnfeed` that response is already an `ErrorModel` problem.

### 6.8a Server tests handed to this repo

`vulnfeed`'s `docs/architecture/09-VALIDATION-PLAN.md` records that the owner moved two of its tests here on 2026-11-27. Both become explicit:

- **TEST-007** (the five SDKs compile from `openapi-3.0.yaml`) is what capability `sdk-build-gates` already requires. The `add-sdk-generation` proposal names TEST-007 as the server test it covers, so the server's plan points at a requirement here.
- **TEST-020** (NFR-001, the additive-change guarantee: an SDK generated from the current spec decodes a response with one added page-level field and one added item-level field without error) gets a new requirement in `contract-testing`, "Added response fields are tolerated", with one scenario per added-field case, tested in all five SDKs with `op:` markers. Prism only serves what the spec declares, so the test serves a doctored response (my call: a small stub server or a recorded body per SDK, settled in `add-contract-testing`'s design). The M0 question on `additionalProperties: true` (section 6.11) becomes a gate: a generator that rejects unknown fields needs a fix through the ADR-0007 order before M3 closes.

### 6.9 API docs (`api-docs`, SPEC-004)

- The loss report include is removed.
- The handwritten sections become: sources and staleness (`listSources` states, data refreshed only by `ingest`), paging with `cursor`/`nextCursor`, errors as `ErrorModel` with `422` for validation, and the configured OVAL releases. Caching, feed generations and update channels go.
- "Including the operations tagged `service`" becomes "including `health` and `ready`".

### 6.10 Release tooling and CI (`release-versioning`, `changelog`, `compatibility-table`, `ci-pipeline`, SPEC-005)

- The compatibility table's server column names `d-bryan/vulnfeed` and its tag. SDK `0.1.0` is planned against `vulnfeed` `v0.1.0`; the D1 plan of a joint `v0.3.0` release with the old server is dropped.
- `release-prep` and `CI=true` refusal of a local lock: unchanged.
- The changelog's API change entries keep coming from oasdiff over the pinned 3.1 files.
- CI (SPEC-005 section 4.5, `add-integration-testing` proposal): the `integration` job and its `GITHUB_TOKEN` fixture download are removed; `add-integration-testing` no longer adds a CI job. The `scenarios` job stays.

### 6.11 M0 scope (CLAUDE.md milestone table, `DEPENDENCIES.md` assumptions)

M0 pins `vulnfeed` v0.1.0 locally, runs the five SDK generators and both doc generators at 7.25.0 on the server's 3.0 file (and on the 3.1 file for comparison), tries each build, and answers:

- `ErrorModel` deserializes as a typed error in each SDK, including undeclared statuses (D8).
- How each generator handles `additionalProperties: true` on every object and nullable arrays.
- Generated method names for the 16 operations; whether any needs `operationIdNameMappings`.
- The `FILTER` syntax for an `operationId` list.
- Whether each generator validates path patterns and `maxItems` client-side (decides the "or the SDK's own validation error" branches in section 6.8).
- Whether Prism serves usable bodies from schema-level `examples` and honours `Prefer: code=404`.
- How long and how large the trimmed snapshot ingest is on a developer machine, and whether the chosen feeds meet the content constraints in section 6.7.
- Angular's HttpClient under Vitest, the asciidoc include layout, and generation determinism (unchanged from today).

openapi-down-convert leaves the M0 scope and `DEPENDENCIES.md` tool list.

### 6.12 Decision log and repo-wide documents

- `DECISIONS_NEEDED.md` and `DECISIONS_INTERVIEW.md` move to `docs/history/` (my call: kept for the record, not deleted), each with a short header: they concern the retired server; ADR-0015 lists what carried over.
- Carried over into the new plans: D7 (generate from the server's 3.0 file, now ADR-0016), D8 (undeclared statuses map to the error model), D12 (`info.version` must equal the tag). Moot: D1 to D6, D9 to D11 (their subject was renaming parts of the old server, or headers and enums `vulnfeed` does not have). D3's intent is replaced by ADR-0017.
- `DEPENDENCIES.md`: no blocking server prerequisites. Recommended, non-blocking: attach both spec files to each release and list them in `checksums.txt` (then `make pin` may prefer the assets); keep the GHCR images public; adopt `spec/rules/.spectral.yaml` in the server's CI. Assumptions and tool versions updated per sections 6.3 and 6.11.
- `CLAUDE.md`, `README.md`, `openspec/config.yaml` context, `docs/PROJECT_STRUCTURE.md` (adds `docs/history/`, `spec/upstream/openapi-3.0.yaml`, `test/fixtures/ingest-config.yaml` and `sources.json`, drops the loss reports), `docs/specs/README.md` (capability map, change list with `add-spec-intake`).
- Every `../vulnerability-feed` becomes `../vulnfeed`, every `ghcr.io/d-bryan/vulnerability-feed` becomes the two `vulnfeed` images.
- Every `d-bryan/vulnerability-feed-sdk` and `vulnerability-feed-sdk` becomes `d-bryan/vulnfeed-sdk` and `vulnfeed-sdk` (`CLAUDE.md`, `README.md` title, `docs/PROJECT_STRUCTURE.md` tree root, ADR-0015 decision, SPEC-002 Go module path). The local checkout is already `vulnfeed-sdk`; there is no remote to rename.

### 6.13 Order of work and commits

One branch from `master`. A commit per area, each message naming its change where one applies:

1. ADRs 0015 to 0017, ADR-0014 edit, ADR index (`docs: supersede the server, converter and fixture ADRs for vulnfeed`).
2. SPEC-001 to SPEC-005 and `docs/specs/README.md`.
3. One commit per planned change, in plan order (`add-spec-pinning: retarget to vulnfeed`, `add-spec-intake: rename from add-spec-conversion and take the server's 3.0 file`, and so on).
4. `DEPENDENCIES.md`, decision files to `docs/history/`, `CLAUDE.md`, `README.md`, `openspec/config.yaml`, `docs/PROJECT_STRUCTURE.md`.
5. Final check: `openspec validate --all --strict`, and a grep showing no remaining `vulnerability-feed`, `X-Cache`, `X-Feed-Generation`, `Redis`, `invalid_params`, `windows` tag, `KB5034441` or `LOSS_REPORT` outside `docs/history/` and superseded ADRs.

## 7. Left to the builder, and open items

1. SDK repo name: decided, `vulnfeed-sdk` (section 6.5).
2. Exact wording of each requirement and scenario, within section 6 and the rules in `openspec/config.yaml`.
3. Which ingest feeds the snapshot uses: settled in `add-integration-testing`'s design after M0, within section 6.7's constraints.
4. Anything M0 disproves is corrected by M0 itself through `/opsx:update`, as `CLAUDE.md` already requires.
