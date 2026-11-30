# Decisions interview: server contract versus SDK prerequisites

> Historical. These decisions concern `d-bryan/vulnerability-feed`, which `d-bryan/vulnfeed` replaced. ADR-0015 lists what carried over.

Written 2026-11-24 from the open items in `DECISIONS_NEEDED.md` (D1 to D12), re-checked against the server's local `master` b075469 (that file was written against 66efb2d).

**Status: answered by the owner on 2026-11-24.** The biggest change from the plan: the SDK generates from the server's OpenAPI 3.0 document and drops openapi-down-convert (Q7.1).

**How to use it.** Answer each question on its `Answer:` line, with a letter, "rec" (take the recommendation), or free text. Part 0 comes first because its three answers settle about a third of the questions after it. Each item ends with **Changes**: what each answer sets in motion, and in which repository.

**What changed since `DECISIONS_NEEDED.md` was written:**
- **D9 is resolved on the server.** `add-response-examples` (cba7400, merged) puts a recorded example on every response body in `api/openapi.yaml`. `make examples` records them from the running stack, and the golden test keeps them stable. Q9.1 below only confirms that.
- **D3 has a gap.** KB5034441 appears nowhere in the server's `test/testdata/`. The server's PostgreSQL is `postgres:18-alpine`.
- **Still accurate:** everything else. There are 16 operations, tagged `service`/`cve`/`cpe`/`oval`/`windows`, with `listFeeds` under `service`. Path parameters still include `cveID`, `advisoryID` and `{id}`. `/v1/feeds` `200` is still inline, `family` is still an inline enum, there are three `oneOf` nullables and three OVAL `anyOf` 404s, `/readyz` `503` is `application/json`, and `info.version` is `0.2.0`. There is no remote, and the only tags are `v0.1.0` and `v0.2.0`. No OpenSpec change is open on the server.

---

## Part 0. Framing (answer these first)

**Q0.1 Is the server contract still open to change before the first public release?**
No server release has been published, so no external client depends on `v0.2.0`. Renames now cost one server change. After the first public release, they need the breaking-change process.
- (a) Yes. Treat `v0.2.0` as internal, and change the contract freely until the first published release (`v0.3.0`).
- (b) No. `v0.2.0` stays frozen, and the SDK adapts on its side (the SDK options in D4 to D7).
- *Recommended: (a).*

Answer: (a), owner, 2026-11-24: the contract stays open. Server and SDK release together; the server is tagged `v0.3.0` once everything is ready for the SDK, with local development (ADR-0014 local pin) until then.

**Q0.2 If the server changes, should every server-side item go into one OpenSpec change (for example `align-sdk-contract`), or one change per item?**
- (a) One change for every contract rename and component (D4, D5, D6, D7-404, D11 if on the server), plus a separate one for the release assets (D2, D3).
- (b) One change per item.
- *Recommended: (a).* The contract items all regenerate the same `api/openapi.yaml`, and they move the oasdiff release base together.

Answer: (a). Two server changes: one for the contract (D4, D5, D6, D7 nullables and 404), one for the release assets (D2, D3).

**Q0.3 Does an oasdiff "breaking" result on a path parameter rename block a change, or is it accepted by moving the release base (`internal/api/testdata/openapi-v0.2.0.yaml`) in the same change?**
- (a) It is accepted, with a note in the change's proposal and the release notes. The release base moves to the new document.
- (b) It blocks. Keep the parameter names, which means D5 option (b) or (c).
- *Recommended: (a), if Q0.1 is (a).*

Answer: (a). Accept the oasdiff breaking result and move the release base to the new document in the same change.

---

## Part 1. Contract shape: decides SDK class, method and model names (blocks M1 generation)

### D4. Operation tags

**Q4.1 Which tag names should the SDK API classes come from?**
- (a) Plural, renamed on the server: `cve`→`cves`, `cpe`→`cpes`. The classes become `CvesApi`, `CpesApi`, and so on. The tag then matches the URL segment (`/v1/cves`).
- (b) The server's current singular names: `CveApi`, `CpeApi`, `OvalApi`, `WindowsApi`, `ServiceApi`.
- (c) A mapping in the SDK configuration only. The document is unchanged.
- *Recommended: (a).* Nothing changes on the wire, and oasdiff does not treat tags as breaking.

Answer: (a). The server renames `cve`→`cves`, `cpe`→`cpes`.

**Q4.2 Should `listFeeds` (`GET /v1/feeds`) get its own `feeds` tag, or stay under `service` with `healthz`, `readyz` and `metrics`?**
- (a) Its own `feeds` tag.
- (b) Stay under `service`.
- *Recommended: (a).* `listFeeds` is a data route under `/v1`, while `service` is operational routes that the SDK may filter out (see the `FILTER` normalizer assumption in `DEPENDENCIES.md`).

Answer: (a). `listFeeds` gets its own `feeds` tag.

**Changes:** (a)/(a) gives a server change that edits the tag registration in `internal/api`, plus `openapi.yaml` and `openapi-3.0.yaml` regenerated. `DEPENDENCIES.md` in the SDK keeps its tag list. (b) or (c) gives an SDK change to the tag list in `DEPENDENCIES.md`, the subset rule and SPEC-002.

### D5. Path parameter names

**Q5.1 Should the published parameter names be `cveId`/`advisoryId` (SDK rule) or `cveID`/`advisoryID` (Go style, today)?**
- (a) `cveId`/`advisoryId`, renamed in the server's router wildcards and the document.
- (b) Keep `cveID`/`advisoryID`, and relax the SDK subset rule. TypeScript and Go then see `cveID`, and Python sees `cve_id`.
- (c) Keep them on the server, and rename in an SDK processing step after conversion.
- *Recommended: (a)* if Q0.1 and Q0.3 are (a). Otherwise (b): it is less work than (c) and needs no extra rewrite step to maintain.

Answer: (a). `cveId`/`advisoryId`, renamed in the server's wildcards and document.

**Q5.2 Should `{id}` in `GET /v1/windows/vulnerabilities/{id}` get a specific name?**
- (a) `vulnerabilityId`
- (b) `cveId`, since the values are CVE, CAN and ADV identifiers
- (c) Keep `id`.
- *Recommended: (a).* The IDs include `CAN-` and `ADV` values, so `cveId` would mislead.

Answer: (a). `vulnerabilityId`.

**Q5.3 Are `family`, `release`, `name` (OVAL) and `kb`, `cpeName` acceptable as they are?**
- (a) Yes, all of them.
- (b) No. Rename `name` to `packageName` (on `/v1/oval/{family}/{release}/packages/{name}`) for clarity in SDK method signatures.
- *Recommended: (b).* A bare `name` parameter reads poorly in `listOVALByPackage(family, release, name)`. This is minor; (a) is fine too.

Answer: (b). The OVAL `{name}` becomes `packageName`; `family`, `release`, `kb`, `cpeName` stay.

**Changes:** (a) gives a server change (ServeMux wildcards, the Huma path parameter tags, the parameter text in `info.description`, the documents regenerated, and the release base moved per Q0.3). Also update `docs/app/user/` examples that quote parameter names. (b) gives an SDK change to the subset rule and to `DEPENDENCIES.md`.

### D6. Inline schemas and enums

**Q6.1 Should the `GET /v1/feeds` `200` body become a named component? If so, under which name?**
- (a) Yes, `FeedList` (holding `FeedState` items).
- (b) Yes, `FeedsResponse`.
- (c) No. The SDK accepts a generated name such as `ListFeeds200Response`.
- *Recommended: (a).* `FeedList` matches the `{items}` shape and reads well in every SDK. This removes the exception in the server's `Frozen component schema names` requirement.

Answer: (a). `FeedList`.

**Q6.2 Should the OVAL `family` parameter enum (`debian`, `ubuntu`, `redhat`) become a named component?**
- (a) Yes, `OVALFamily`, so the SDKs get a typed enum.
- (b) No. The SDK rule "enums only in components" applies to schemas in bodies, not to parameters.
- *Recommended: (a).* Otherwise each generator makes its own inline enum type, and some (Java) name it after the operation.

Answer: (a). `OVALFamily`.

**Changes:** (a) gives part of the server change (Huma type names in `internal/api`, the requirement exception removed from `openspec/specs/`). It changes no bytes on the wire. (b)/(c) gives SDK subset rule exemptions, listed in SPEC-001.

### D7. Nullable unions and the OVAL `404`

**Q7.1 For `CombinedCVE.nvd`, `.oval` and `.windows` (`oneOf: [$ref or array, {type: null}]`): decide now, or after M0 measures it?**
This is not purely an owner question. M0 has to run openapi-down-convert 0.14.2 on these three schemas and see what the five generators make of the result.
- (a) Wait for M0. If the conversion yields `nullable: true` that every generator accepts, nothing changes on either side.
- (b) Decide now on the server: a plain `$ref` with "null when the part is not loaded" in the description.
- (c) Decide now on the SDK: a conversion rule `oneOf: [$ref, null]` → `allOf: [$ref]` + `nullable: true` (needs `allOf` in Java).
- *Recommended: (a).* Add the measurement as an explicit M0 task in `add-spec-conversion`.

Answer: Superseded (none of a to c): the SDK generates from OpenAPI 3.0 and does not use openapi-down-convert. It pins the server's `api/openapi-3.0.yaml`, which becomes a published, strictly valid 3.0 artifact (3.1 `api/openapi.yaml` stays the source and oasdiff base). In that 3.0 document the server writes the nullable parts as `allOf: [$ref]` + `nullable: true`; M0 checks all five generators accept it (ADR-0002 flags Java and `allOf`). This supersedes SDK ADR-0003 and SPEC-001 conversion rules C1 to C9.

**Q7.2 What should the OVAL `404` (`anyOf: [UnknownReleaseProblem, Problem]`) become?**
- (a) `valid_releases` becomes an optional property of `Problem`, and the response is a plain `$ref: Problem`.
- (b) Document only `Problem`. `valid_releases` still arrives as an extension member that the SDKs ignore.
- (c) Keep the `anyOf`, and the SDK types the error as `Problem`.
- *Recommended: (a).* Every generator handles it, and users keep the typed release list. `Problem` gains one optional field that is absent on other errors.

Answer: (a). `valid_releases` becomes an optional property of `Problem`; the OVAL `404` is a plain `$ref: Problem`.

**Q7.3 Do the SDK scenarios (`sdk-scenarios` line 88) need `valid_releases` typed?**
- (a) Yes. A scenario asserts the list of valid releases on an unknown release.
- (b) No. It only asserts status `404` and `type`.

Answer: (a). A scenario asserts the typed `valid_releases` list.

**Changes:** Q7.2 (a)/(b) gives part of the server change (the `Problem` struct and the `UnknownReleaseProblem` component removed or kept). Q7.1 (a) gives a new M0 task in the SDK's `add-spec-conversion`. (c) gives an SDK conversion rule added to SPEC-001 C1 to C9.

### D11. CVSS `version`

**Q11.1 Where should the CVSS version enum (`"4.0"`, `"3.1"`, `"3.0"`, `"2.0"`) live?**
- (a) Server: a named enum component `CVSSVersion` on `CVSSMetric.version`.
- (b) SDK: the customization layer (SPEC-002) adds the enum. The server keeps `type: string`.
- *Recommended: (b).* The value comes from upstream NVD data that the server does not control, and a closed enum in the contract invites the failure in Q11.2.

Answer: (b). SDK customization layer (SPEC-002); the server keeps `type: string`.

**Q11.2 If NVD publishes a new CVSS version (for example `5.0`) before the SDKs update, what should happen?**
- (a) The SDKs must still deserialise it: an open enum (known constants, unknown values passed through as strings).
- (b) The SDKs may fail on unknown values until a new release.
- *Recommended: (a).* A vulnerability client that breaks on new upstream data is worse than one with a loose type.

Answer: (a). Open enum: known constants, unknown values passed through.

**Changes:** (b)+(a) gives an SDK change to SPEC-002 with per-target open enum handling, plus an "unknown value" scenario. (a) on Q11.1 gives part of the server change, but only safe if the enum is open, which OpenAPI 3.0 generators handle unevenly.

---

## Part 2. Release pipeline: decides how `make pin` gets the spec (blocks CI and releases)

### D1. Remote and first release (Q4 already decided: local pin mode, ADR-0014)

**Q1.1 When will the GitHub remote `d-bryan/vulnerability-feed` be created and `master` pushed?**
Give a date, or "after <condition>" (for example after the SDK's M1 works with a local pin).

Answer: Later, once both repositories are tested and working together. Until then everything is local.

**Q1.2 What is the first release tag?**
- (a) `v0.3.0-rc.1`, to prove the GoReleaser release, the image push to `ghcr.io` and the asset upload, then `v0.3.0`.
- (b) Straight to `v0.3.0`.
- *Recommended: (a).* The release job has only been checked locally (`make release-check`, `make release-snapshot`), never on GitHub.

Answer: (b). Straight to `v0.3.0`, no release candidate.

**Q1.3 Should the local tags `v0.1.0` and `v0.2.0` be pushed?**
- (a) Push them for history, without GitHub releases. `make pin` supports only releases that carry the assets (from `v0.3.0`).
- (b) Do not push them. History starts at `v0.3.0`.
- *Recommended: (a).* oasdiff's release base already refers to `v0.2.0`, so the tag should exist where CI can see it.

Answer: (b). Do not push `v0.1.0`/`v0.2.0`. The oasdiff base is a file in `testdata/`, so no tag is needed.

**Q1.4 Should the contract changes from Part 1 land before the first release, so that the first pinnable release already passes the subset rules?**
- (a) Yes: Part 1 server change → `v0.3.0-rc.1` → SDK pins it.
- (b) No. Release first, and fix the contract in `v0.4.0`.
- *Recommended: (a).*

Answer: (a), implied by Q0.1: the Part 1 contract changes land before `v0.3.0`.

**Changes:** server: push, tags, release per `CONTRIBUTING.md` "Making a release" (bump `apiVersion` in `internal/api/huma.go` to `0.3.0` first). SDK: the `make pin` default `TAG` and `DEPENDENCIES.md` boxes ticked.

### D2. `openapi.yaml` as a release asset

**Q2.1 Should the server attach `api/openapi.yaml` to each GitHub release? If so, under which name?**
- (a) Yes, as `openapi.yaml` (what `make pin` expects).
- (b) Yes, as `vulnfeed-openapi-<version>.yaml`, and `make pin` changes to match.
- (c) No. The SDK reads it from the tagged commit (`gh api .../contents/api/openapi.yaml?ref=<tag>`).
- *Recommended: (a).*

Answer: (a). `openapi.yaml` (3.1, the contract).

**Q2.2 Should `api/openapi-3.0.yaml` (the server's own golden-tested 3.0.3 downgrade) be attached too?**
- (a) Yes, as `openapi-3.0.yaml`. The SDK can then cross-check its conversion against it (ties to Q12.2).
- (b) No. The SDK does its own conversion.
- *Recommended: (a) if Q12.2 is yes, otherwise (b).*

Answer: (a). `openapi-3.0.yaml` too, as the SDK's generation input (required now, not a cross-check).

**Q2.3 Should the attached files' SHA-256 sums appear in the server's `checksums.txt`, so `spec.lock` can check them against the release?**
- (a) Yes (GoReleaser `checksum.extra_files` as well as `release.extra_files`).
- (b) No. `spec.lock` records its own hash at pin time.
- *Recommended: (a).*

Answer: (a). Both files in `checksums.txt`.

**Changes:** (a) gives a server change: `.goreleaser.yaml` `release.extra_files` + `checksum.extra_files`, the release requirement in `openspec/specs/`, and SPEC-006. (c) gives an SDK change: `make pin` fetches by ref, and SPEC-001 line 45 is updated.

### D12. Spec version and conversion cross-check

**Q12.1 Should `spec.lock` record `info.version` and refuse a pin whose `info.version` does not match the tag (`v0.3.0` against `0.3.0`)?**
- (a) Yes. This also enforces the server's release checklist step that bumps `apiVersion`.
- (b) No. Record it for information only.
- *Recommended: (a).* Also consider a server-side check: a test or the release job fails when the tag and `apiVersion` differ.

Answer: (a), SDK only: `spec.lock` refuses a pin whose `info.version` does not match the tag, since the SDK generates clients against one specific version. No server-side release check.

**Q12.2 Should M0 compare openapi-down-convert's output with the server's `api/openapi-3.0.yaml`, as a cross-check of conversion rules C1 to C9?**
- (a) Yes, once, in M0, with the differences recorded in SPEC-001.
- (b) Yes, on every pin (needs Q2.2 (a)).
- (c) No.
- *Recommended: (a).*

Answer: Moot: no openapi-down-convert (Q7.1).

**Q12.3 Should the server's CI run the SDK's `spec/rules/.spectral.yaml`? If so, how does the server get it?**
- (a) Yes, a copy vendored in the server with its source commit recorded, refreshed by hand.
- (b) Yes, fetched from a pinned commit of the SDK repository at CI time.
- (c) Not yet. Revisit once both remotes exist.
- *Recommended: (c).* Spectral is a Node tool, and the server pins its tools in `tools/go.mod` with no Node toolchain, so adopting it is a separate decision about CI dependencies.

Answer: (c). Not yet; revisit once both remotes exist.

---

## Part 3. Test data and contract tests (blocks M3a and M3b)

### D3. `fixtures.dump`

**Q3.1 Which repository builds the fixture database?**
- (a) The server: a CI step or `make fixtures-dump` starts PostgreSQL 18, runs `vulnfeed migrate` and `vulnfeed sync` against the fixture files served locally, runs `pg_dump --format=custom`, and attaches `fixtures.dump` to the release.
- (b) The SDK: at test time, it runs the released image's `sync` against fixture files from the server repository.
- (c) Neither: the SDK runs against a real `make up` database, with no reproducible dump.
- *Recommended: (a).* The server owns the schema and the loader, and a release asset ties the data to the exact image version.

Answer: (a). The server builds the dump and attaches `fixtures.dump`.

**Q3.2 The fixtures do not include KB5034441 (checked: nothing in `test/testdata/` mentions it). What should the fixture content be?**
- (a) The server adds fixture excerpts for the full content list: a KB chain of two or more steps from KB5034441, one CVE with NVD, OVAL and Windows parts, a CPE linked to CVEs, and one product with five or more CVEs.
- (b) Any two-step KB chain already in `test/testdata/windows/supersedence.json` is acceptable, and the SDK scenarios use whatever KB it holds.
- (c) A separate fixture set only for the dump, kept apart from the unit test fixtures.
- *Recommended: (b) for the chain, plus (a) for whatever else is missing.* Someone still has to check the other four content items against `test/testdata/`. Changing the unit fixtures also changes the golden files.

Answer: (b) + (a): use a two-step-or-longer KB chain already in `test/testdata/windows`; add excerpts only for missing content items.

**Q3.3 How should the SDK get the partial database (OVAL not loaded)?**
- (a) The SDK runs `UPDATE core.feed SET active_generation = NULL WHERE name = 'oval'` (internal schema, governed by the server's `core` migrations).
- (b) The server also attaches `fixtures-partial.dump`, built with OVAL never synced.
- (c) The server adds a supported command to unload a feed (new CLI behaviour that needs its own spec).
- *Recommended: (b).* The SDK never touches internal schema, and the server builds the variant in the same step as the full dump.

Answer: (b). The server also attaches `fixtures-partial.dump` (OVAL never synced).

**Q3.4 Should the dump match PostgreSQL 18 exactly and be rebuilt on every release?**
- (a) Yes, both.
- (b) Rebuild only when the fixtures or the schema change.
- *Recommended: (a).* Rebuilding is cheap, and it removes any doubt about which version made the dump.

Answer: (a). PostgreSQL 18, rebuilt every release.

**Changes:** (a) gives a server change: a `make fixtures-dump` target, CI release step, GoReleaser `extra_files`, possibly fixture additions with `SOURCE.md`, and the testing requirement. SDK: SPEC-003 lines 71 and 76 follow Q3.3.

### D8. Problem responses on every 4xx and 5xx

**Q8.1 `GET /readyz` answers `503` with the readiness report (`application/json`), not a problem. Should the SDK subset rule exempt it?**
- (a) Yes, exempt it in the subset rule. The server's behaviour stays as its `Readiness reflects database state` requirement says.
- (b) No. The server changes the `503` to a problem, so clients lose the per-feed list.
- *Recommended: (a).*

Answer: (a). Exempt `/readyz` `503` in the SDK subset rule.

**Q8.2 Unknown-path `404` and `405` are problems on every route, but are documented once in `info.description`. Should every operation declare them?**
- (a) Yes. The server declares `404` and `405` problems on all 16 operations.
- (b) No. The SDKs map any undeclared status with `application/problem+json` to the generic `Problem` error.
- *Recommended: (b),* if M0 confirms each generator can do that (it is already an M0 assumption in `DEPENDENCIES.md`). Otherwise (a).

Answer: (b). SDKs map undeclared `application/problem+json` statuses to `Problem`, if M0 confirms each generator can; otherwise fall back to (a).

**Changes:** (a) on Q8.1 gives an SDK change: the subset rule gets an exemption list. Q8.2 (a) gives part of the server change. Q8.2 (b) gives an SDK task in SPEC-002 section 5.

### D9. Response examples (resolved on the server)

**Q9.1 The server now ships a recorded example on every response body (`add-response-examples`). Is D9 closed?**
- (a) Yes. Tick the box in `DEPENDENCIES.md`, keep the SDK rule as written, and Prism serves the recorded examples.
- (b) No, something is missing. Say what (for example, several examples per response for Prism `Prefer: example=`).
- *Recommended: (a).*

Answer: (a). Closed.

**Q9.2 The examples come from a live stack (`make examples`), so they change when upstream data changes and the owner re-records. Should the SDK contract tests assert example values, or only shapes?**
- (a) Only shapes and status codes. Exact values belong to M3b against the fixture dump.
- (b) Values too, re-pinned whenever the examples change.
- *Recommended: (a).*

Answer: (a). Shapes and status codes only.

### D10. Feed headers on 2xx and 304

**Q10.1 Should the `ETag`/`X-Cache`/`X-Feed-Generation` rule apply only to the cached feed routes, and exempt `healthz`, `readyz`, `metrics`, `listFeeds` and `POST /v1/cves/batch`?**
- (a) Yes. The server needs no change, since this matches its behaviour.
- (b) No. The server adds the headers to those routes too (a behaviour change).
- *Recommended: (a).*

Answer: (a). Feed headers only on the cached feed routes.

**Q10.2 Should `X-Request-ID` (sent and declared on every response today) be part of the rule?**
- (a) Yes, required on every response. The server passes this today, and the rule prevents it from regressing.
- (b) No.
- *Recommended: (a).*

Answer: (a). `X-Request-ID` required on every response.

**Changes:** SDK only: the subset rule and the `DEPENDENCIES.md` header line are reworded.

---

## After the interview

1. Fill the decision log in `DECISIONS_NEEDED.md` from the answers.
2. Server: one OpenSpec change for the Part 1 items (per Q0.2), and one for D2/D3 release assets. Each runs `make openapi`, `make contract` (with the release base moved per Q0.3) and `make test`.
3. SDK: fold the SDK-side answers into `add-spec-pinning` (subset rules, `spec.lock`), `add-spec-conversion` (the D7 measurement, the D12 cross-check), `add-sdk-customization` (D11) and `add-integration-testing` (D3).
4. Update `DEPENDENCIES.md` in both repositories.
