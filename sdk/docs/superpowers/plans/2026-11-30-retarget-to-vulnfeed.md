# Retarget to vulnfeed Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Rewrite every planning artifact in this repo so it describes `d-bryan/vulnfeed` v0.1.0 as published, with the SDK repo named `vulnfeed-sdk`.

**Architecture:** Documentation and OpenSpec planning edits only; no code, no generated files. Decisions first (ADRs), then durable design (SPEC-001 to SPEC-005), then the nine planned OpenSpec changes in plan order, then repo-wide documents, then a sweep. Each task is proved by grep checks that must come back empty and by `openspec validate --all --strict`.

**Tech Stack:** Markdown, YAML, OpenSpec CLI (`openspec` 2.2.0 installed locally), git.

**Spec:** `docs/superpowers/specs/2026-11-30-retarget-to-vulnfeed-design.md` (section numbers below, such as "design 6.4", point into it). The server facts are in its section 5; re-read `../vulnfeed` at tag `v0.1.0` when a fact matters for wording.

## Global Constraints

- Work in the worktree `/Users/dylan/dev/claude/lab/vulnfeed-sdk/.claude/worktrees/retarget-to-vulnfeed`, branch `worktree-retarget-to-vulnfeed`. Never `cd` to the main checkout. No push (there is no remote).
- No ellipses (three dots or the single ellipsis character) in any file, commit message or comment. ASCII file names only.
- Accepted ADR bodies are never edited. Only their `- Status:` line changes, to `Superseded by ADR-NNNN` or `Accepted, amended by ADR-NNNN`. ADR-0014 is Proposed and may be edited.
- `openspec/specs/` stays untouched (it is empty). Planned changes keep only `proposal.md` and `specs/`; no `design.md` or `tasks.md` is created.
- Requirement rules from `openspec/config.yaml`: one behaviour per requirement, one sentence with `SHALL` or `SHALL NOT`, description under 500 characters, GIVEN/WHEN/THEN bold list items, scenario titles unique within `sdk-scenarios`, identifiers in backticks.
- Commit messages name the change when one applies (`add-spec-pinning: retarget to vulnfeed`), otherwise start with `docs:`. Every commit message ends with:
  ```
  Co-Authored-By: Claude Opus 5.5 <noreply@anthropic.com>
  Claude-Session: https://claude.ai/code/session_01LhKTztG3pmzPpLnfdNwSV1
  ```
- Names: server repo `d-bryan/vulnfeed`, local checkout `../vulnfeed`, tag `v0.1.0`, images `ghcr.io/d-bryan/vulnfeed` and `ghcr.io/d-bryan/vulnfeed-ingest`, local images `localhost/vulnfeed:local` and `localhost/vulnfeed-ingest:local`, SDK repo `d-bryan/vulnfeed-sdk`, Go module `github.com/d-bryan/vulnfeed-sdk/sdks/go`.
- Tags: `cve`, `cpe`, `oval`, `msrc`, `meta`. Error schema: `ErrorModel`. Paging: `limit`, `cursor`, `nextCursor`.

The per-task check uses this pattern, called `STALE` below (run from the worktree root; `docs/history/`, the design and plan, and superseded or amended ADR bodies are excluded where the task says so):

```
STALE='vulnerability-feed|getCVE|listCVEs|listFeeds|getWindows|KB5034441|X-Cache|X-Feed-Generation|ETag|Redis|redis|invalid_params|feed-not-loaded|not-found|batch-too-large|unknown-release|LOSS_REPORT|loss report|down-convert|spec-conversion|fixtures\.dump|`windows`|`feeds`|`service`|`cpes`|Problem`|v0\.3\.0'
```

`` `cves` `` is deliberately absent: it is a real `vulnfeed` field (the batch answer `{cves}`).

## Review Focus

1. **Dangling references after the rename.** Anything still saying `add-spec-conversion` or `spec-conversion` after Task 6 breaks agents that follow `CLAUDE.md`. Test: Task 12 greps for both across the whole tree and expects only `docs/history/` and the design and plan.
2. **Section references that point at removed content.** SPEC-001 section 4.3 (conversion rules) and 4.6 (loss report) are referenced from other files. Section numbers stay stable; the sections get new content (4.3 parity check, 4.6 removal note). Test: Task 12 greps `SPEC-001 section 4.3` and `4.6` and reads each hit.
3. **Scenarios that `vulnfeed` cannot satisfy.** A THEN that names a slug, header or field `vulnfeed` does not declare. Test: Task 9 checks every backticked field name in `sdk-scenarios` against the vulnfeed spec.
4. **Duplicate or drifting scenario titles.** `scenario:` markers match by exact title. Test: Task 9 counts duplicate titles (expect none) and Task 12 checks every title in design 6.8 exists verbatim.
5. **Accepted ADR bodies edited by mistake.** Test: Task 1 and Task 12 diff ADRs 0001 to 0013 against `master` and expect only `- Status:` lines changed.

---

### Task 1: ADRs

**Files:**
- Create: `docs/adr/0015-server-is-vulnfeed-taken-as-published.md`, `docs/adr/0016-generate-from-the-servers-openapi-3-0-document.md`, `docs/adr/0017-sdk-built-ingest-snapshot-and-local-integration-tests.md`
- Modify: `docs/adr/0014-local-pin-mode-for-development.md` (whole body), status lines of `0001`, `0002`, `0003`, `0005`, `0008`, and `docs/adr/README.md`

**Interfaces:**
- Produces: ADR numbers 0015, 0016, 0017 that every later task cites.

- [ ] **Step 1: Write ADR-0015** with headings Context, Options, Decision, Consequences; `- Status: Proposed`, `- Date: 2026-11-30`, `- Supersedes: ADR-0001`. Content per design 2 (decision a), 5, 6.2 and 6.12: the server is `d-bryan/vulnfeed`, taken as published; the SDK repo is `d-bryan/vulnfeed-sdk`; a pin records the tag, its commit, both spec files read from the tagged commit, both image digests and the roles script hash, and no fixture asset; D7, D8, D12 carry over, the other D items are retired (history in `docs/history/`). Options: (a), (b), (c) from design 2.
- [ ] **Step 2: Write ADR-0016**, `- Supersedes: ADR-0003`, `- Amends: ADR-0002, ADR-0005`. Content per design 6.3: generate from `api/openapi-3.0.yaml` of the pinned tag; no converter, no conversion rules, no loss report; parity and residual checks instead.
- [ ] **Step 3: Write ADR-0017**, `- Amends: ADR-0008`. Content per design 6.7 and the decision rows "Where integration test data comes from" and "Where integration tests run": snapshot built by `make fixtures` with the pinned ingest image, two dumps, exact values in `expected.yaml` matched to `sources.json`, integration tests local only, CI runs the contract layer only. Options: (1), (2), (3) and (i), (ii), (iii).
- [ ] **Step 4: Rewrite ADR-0014** per design 6.1 and 6.2: amends ADR-0015 (not 0001); `../vulnfeed`; reads both spec files at the tag; records local image IDs for `SERVER_IMAGE` (default `localhost/vulnfeed:local`) and `SERVER_INGEST_IMAGE` (default `localhost/vulnfeed-ingest:local`); a local pin can build its snapshot with the local ingest image; CI and `release-prep` still refuse a local lock. Drop every mention of D1, D3 and missing remotes. Keep status Proposed, add `- Revised: 2026-11-30`.
- [ ] **Step 5: Change status lines only:** 0001 `Superseded by ADR-0015`; 0003 `Superseded by ADR-0016`; 0002 and 0005 `Accepted, amended by ADR-0016`; 0008 `Accepted, amended by ADR-0013 and ADR-0017`. Update `docs/adr/README.md` rows to match and add rows 0015 to 0017; the 0014 row says "amending ADR-0015".
- [ ] **Step 6: Verify**

Run: `git diff master -- docs/adr/000[1-9]* docs/adr/001[0-3]* | grep -E '^[-+][^-+]' | grep -v -- '- Status:'`
Expected: no output.
Run: `grep -nE "$STALE" docs/adr/0014* docs/adr/0015* docs/adr/0016* docs/adr/0017*`
Expected: hits only where an ADR names the retired server on purpose (ADR-0015 Context); read each.

- [ ] **Step 7: Commit** `docs: supersede the server, converter and fixture ADRs for vulnfeed`

### Task 2: SPEC-001 and the spec index

**Files:**
- Modify: `docs/specs/SPEC-001-spec-pipeline.md`, `docs/specs/README.md`

**Interfaces:**
- Consumes: ADR-0014 to ADR-0017.
- Produces: capability name `spec-intake`, change name `add-spec-intake`, SPEC-001 section numbers unchanged (4.1 lock, 4.2 subset rules, 4.3 parity check, 4.4 residual list, 4.5 header, 4.6 removal note, 4.7 pipeline order).

- [ ] **Step 1: Rewrite SPEC-001.** Related line: ADR-0002, ADR-0005, ADR-0013, ADR-0014, ADR-0015, ADR-0016. Section 2 row `spec-intake` / `add-spec-intake`. 4.1: the lock shape from design 6.2 plus a `roles` entry (`path: deploy/initdb/10-roles.sh`, `sha256`), implementation notes (`gh release view <tag> -R d-bryan/vulnfeed` for existence, `gh api repos/d-bryan/vulnfeed/contents/<path>?ref=<tag>` for files, `skopeo inspect` or `$(ENGINE) manifest inspect` for digests), local pin per ADR-0014. 4.2: the rule table from design 6.4 (removed rules gone; Problem row names `ErrorModel` and `default`). 4.3: the parity check from design 6.3 step 4. 4.4: unchanged. 4.5: header names the server repo `d-bryan/vulnfeed`. 4.6: one line, "Loss report: removed by ADR-0016." 4.7: the five-step order from design 6.3. Section 5 open questions: Prism and schema-level examples (design 6.4).
- [ ] **Step 2: Update `docs/specs/README.md`:** change list row 3 `add-spec-intake` / `spec-intake`; capability map row `spec-intake`, "The OpenAPI 3.0 document taken from the server, and its checks", SPEC-001 sections 4.3 to 4.7; `spec-pinning` row text "Pinning a server release, or a local server tag for development"; `integration-testing` row "The local fixture snapshot and stack, and how the suite runs".
- [ ] **Step 3: Verify**

Run: `grep -nE "$STALE|C[1-9]\b|converter" docs/specs/SPEC-001-spec-pipeline.md docs/specs/README.md`
Expected: no output.

- [ ] **Step 4: Commit** `docs: retarget SPEC-001 and the spec index to vulnfeed`

### Task 3: SPEC-002 to SPEC-005

**Files:**
- Modify: `docs/specs/SPEC-002-generation-and-customization.md`, `SPEC-003-testing.md`, `SPEC-004-api-docs.md`, `SPEC-005-release-tooling-and-ci.md`

- [ ] **Step 1: SPEC-002** per design 6.5 and 6.6: 4.4 `common.yaml` drops `enumNameMappings` entries and sets `infoUrl: https://github.com/d-bryan/vulnfeed`; `sdk-common.yaml` replaces the tag `FILTER` with `excludeOperations: [health, ready]` and a note that `sdktool render-config` turns it into an `operationId:` `FILTER` list; the `REMOVE_X_INTERNAL` note follows. 4.5 Go row: module path `github.com/d-bryan/vulnfeed-sdk/sdks/go`. Section 5 adds the M0 questions from design 6.5 and 6.11 (ErrorModel typing, `additionalProperties: true`, nullable arrays, method names, client-side validation of patterns and `maxItems`) and drops the `304`, batch-map and `httpUserAgent`-unrelated old items that no longer apply (keep `httpUserAgent`, `FILTER`, enum names, minimum runtimes).
- [ ] **Step 2: SPEC-003** per design 6.7, 6.8 and 6.8a: 4.1 notes the gates are vulnfeed's TEST-007; 4.3 Prism mounts `spec/upstream/openapi.yaml` (unchanged) and names the schema-level examples question; new 4.3a "Added-field test (TEST-020)"; 4.4 stack table without Redis, `api` and `api-partial` from `images.serve`, `stale_after` note, restores `fixtures.dump` and `fixtures-partial.dump`; new 4.4a "Snapshot build" (steps, `ingest-config.yaml` constraints, `REBUILD=1`, `sources.json` check, local only); 4.5 `expected.yaml` holds exact values for one snapshot; 4.7 examples default KB from `expected.yaml`.
- [ ] **Step 3: SPEC-004** per design 6.9: drop the `conversion-loss.adoc` row; the handwritten sections become sources and staleness, paging, errors, configured OVAL releases.
- [ ] **Step 4: SPEC-005** per design 6.10 and 6.3: remove `CONVERTER` from the versions example and its paragraph; make sure the versions example pins the `postgres:18` image by digest (the snapshot build and the stack use it) and drops any Redis image; sdktool table: drop `loss-report` and `convert`, add `parity` (`spec-intake`), rename `spec-conversion` to `spec-intake`, add `fixtures` and `snapshot-check` (`integration-testing`); CI job table: drop `integration`; compatibility table server column `d-bryan/vulnfeed`.
- [ ] **Step 5: Verify**

Run: `grep -nE "$STALE|CONVERTER|integration\` \| matrix" docs/specs/SPEC-00[2-5]*.md`
Expected: no output.

- [ ] **Step 6: Commit** `docs: retarget SPEC-002 to SPEC-005 to vulnfeed`

### Task 4: add-ci-foundation

**Files:**
- Modify: `openspec/changes/add-ci-foundation/proposal.md`, `specs/ci-pipeline/spec.md`, `specs/repo-tooling/spec.md` (only where they name the old server or an integration job)

- [ ] **Step 1:** Replace old-server and repo names; make sure no requirement says CI runs integration tests or downloads fixtures.
- [ ] **Step 2: Verify** `grep -nE "$STALE|fixture|integration" openspec/changes/add-ci-foundation -r` returns nothing that contradicts design 6.7, and `openspec validate add-ci-foundation --strict` passes.
- [ ] **Step 3: Commit** `add-ci-foundation: retarget to vulnfeed`

### Task 5: add-spec-pinning

**Files:**
- Modify: `openspec/changes/add-spec-pinning/proposal.md`, `specs/spec-pinning/spec.md`, `specs/spec-subset-rules/spec.md`

- [ ] **Step 1: spec-pinning** per design 6.2: "Pin downloads the release spec" becomes "Pin reads the release's spec files" (release `<tag>` of `d-bryan/vulnfeed` must exist; both files read from the tagged commit); "Pin records the release" lists the lock fields of SPEC-001 4.1; add "Pin refuses a version mismatch" (`info.version` differs from the tag without `v`: exit non-zero, print both, change nothing); local pin requirements use `../vulnfeed`, `v0.1.0`, both files, both local image IDs; remove "Fixture dump is verified" and "Local pin has no fixture dump"; scenario values `v0.1.0`.
- [ ] **Step 2: spec-subset-rules** per design 6.4: tag set `cve`, `cpe`, `oval`, `msrc`, `meta` (unknown-tag scenario keeps `misc`); operationId examples `getCve`; Problem rule names `#/components/schemas/ErrorModel` and covers `default`; delete "Declared cache headers" and "Examples on every response".
- [ ] **Step 3: proposal** names ADR-0015 and ADR-0014, out of scope no longer mentions a fixture download, Impact lists `spec/upstream/openapi-3.0.yaml` and no `make fixtures`.
- [ ] **Step 4: Verify** `grep -rnE "$STALE|fixtures" openspec/changes/add-spec-pinning` returns nothing; `openspec validate add-spec-pinning --strict` passes.
- [ ] **Step 5: Commit** `add-spec-pinning: retarget to vulnfeed`

### Task 6: add-spec-conversion becomes add-spec-intake

**Files:**
- Move: `openspec/changes/add-spec-conversion/` to `openspec/changes/add-spec-intake/`, and `specs/spec-conversion/` to `specs/spec-intake/` (`git mv`)
- Modify: the moved `proposal.md` and `specs/spec-intake/spec.md`

**Interfaces:**
- Produces: change `add-spec-intake`, capability `spec-intake`, requirement names used by Task 12's checks.

- [ ] **Step 1:** `git mv` both paths; confirm with `openspec list` that `add-spec-intake` appears and `add-spec-conversion` does not.
- [ ] **Step 2: proposal** per design 6.3: Why keeps the generator-3.1-beta rationale and says the server publishes the 3.0 file; What Changes lists the five `make spec` steps and the drift check; capability `spec-intake`; Impact `sdktool check30`, `sdktool parity`; references ADR-0002, ADR-0016.
- [ ] **Step 3: spec-intake delta:** Purpose rewritten (at least 50 characters); requirements "Upstream spec integrity" (both files), "Derived file is the server's 3.0 file" (byte identical after the header), "Invalid 3.0 document is not written", "No 3.1 constructs remain", "3.0 and 3.1 files agree" (parity, scenario: an operationId present in one file only exits non-zero naming its pointer), "Derived file names its source", "Reproducible derived files", "Spec drift is checked". Remove the conversion and loss report requirements.
- [ ] **Step 4: Verify** `grep -rnE "$STALE|convert|LOSS" openspec/changes/add-spec-intake` returns nothing; `openspec validate add-spec-intake --strict` passes.
- [ ] **Step 5: Commit** `add-spec-intake: rename from add-spec-conversion and take the server's 3.0 file`

### Task 7: add-sdk-generation

**Files:**
- Modify: `openspec/changes/add-sdk-generation/proposal.md`, `specs/sdk-generation/spec.md`, `specs/sdk-build-gates/spec.md`

- [ ] **Step 1:** API classes per tag `cve`, `cpe`, `oval`, `msrc`, `meta`; "Windows operations" scenario becomes "MSRC operations" (`getKbSupersedence`, `getMsrcVulnerability`); model doc scenario names `ErrorModel`; proposal names vulnfeed's TEST-007 as covered by `sdk-build-gates` and the Go module path.
- [ ] **Step 2: Verify** `grep -rnE "$STALE" openspec/changes/add-sdk-generation` returns nothing; `openspec validate add-sdk-generation --strict` passes.
- [ ] **Step 3: Commit** `add-sdk-generation: retarget to vulnfeed`

### Task 8: add-contract-testing

**Files:**
- Modify: `openspec/changes/add-contract-testing/proposal.md`, `specs/contract-testing/spec.md`, `specs/scenario-coverage/spec.md`

- [ ] **Step 1: contract-testing** per design 6.8 and 6.8a: invalid request scenario uses `listCveIds` with `limit=0`; documented 404 scenario uses `getCve` and asserts a readable `status` of `404` on `ErrorModel`; add requirement "Added response fields are tolerated" (`Each SDK SHALL decode a response that carries fields the pinned spec does not declare, without error.`) with scenarios "Added page-level field is ignored" (a `listCveIds` page with one extra top-level field) and "Added item-level field is ignored" (a `getCve` body with one extra field in an `nvd` record); proposal names vulnfeed TEST-020 and the doctored-response stub.
- [ ] **Step 2: scenario-coverage:** only name changes, if any.
- [ ] **Step 3: Verify** `grep -rnE "$STALE" openspec/changes/add-contract-testing` returns nothing; `openspec validate add-contract-testing --strict` passes.
- [ ] **Step 4: Commit** `add-contract-testing: retarget to vulnfeed and take over TEST-020`

### Task 9: add-integration-testing

**Files:**
- Modify: `openspec/changes/add-integration-testing/proposal.md`, `specs/integration-testing/spec.md`, `specs/sdk-scenarios/spec.md`, `specs/sdk-examples/spec.md`

- [ ] **Step 1: integration-testing** per design 6.7: snapshot requirements "Snapshot has a full and a partial database" (two dumps from one build), "Snapshot is built once" (`REBUILD=1`), "Snapshot mismatch stops the suite" (scenario: a `sources.json` upstream version differs, the command exits non-zero naming the source before any test runs); stack runs `images.serve` from `spec/spec.lock`; ports, readiness, timeout, `expected.yaml` only, stop-on-exit kept; remove "Redis stopped"; partial instance reports the OVAL release `never-loaded`.
- [ ] **Step 2: sdk-scenarios:** replace with the requirements and scenario titles of design 6.8 verbatim. Purpose unchanged in intent.
- [ ] **Step 3: sdk-examples:** `kb-superseded` calls `getKbSupersedence` with a digits-only KB from `expected.yaml`; no `KB5034441` preference.
- [ ] **Step 4: proposal:** no CI job, local only, ADR-0017, no Redis, Impact lists `test/fixtures/ingest-config.yaml`, `sources.json`, `make fixtures`.
- [ ] **Step 5: Verify**

Run: `grep -rnE "$STALE|CI \`integration\`" openspec/changes/add-integration-testing`
Expected: no output.
Run: `grep -h '^#### Scenario:' openspec/changes/add-integration-testing/specs/sdk-scenarios/spec.md | sort | uniq -d`
Expected: no output.
Run: `openspec validate add-integration-testing --strict`
Expected: valid.
Then read each backticked field in `sdk-scenarios` (`cves`, `kbIds`, `definitionId`, `nextCursor`, `errors`, `status`) and confirm it exists in `../vulnfeed/api/openapi.yaml`.

- [ ] **Step 6: Commit** `add-integration-testing: retarget to vulnfeed with an SDK-built snapshot, local only`

### Task 10: add-sdk-customization, add-api-docs, add-release-tooling

**Files:**
- Modify: the `proposal.md` and `specs/` of each of the three changes

- [ ] **Step 1: add-sdk-customization** per design 6.6: requirement "SDKs omit the probe operations" (`The SDKs SHALL NOT expose the operations health and ready.`) with scenarios for an omitted probe and for `listSources` present, plus "A newly pinned operation is kept" (an operation not on the exclusion list appears in every SDK); proposal drops the tag filter wording and D11.
- [ ] **Step 2: add-api-docs** per design 6.9: remove "Current loss report included"; "every operation including `health` and `ready`"; handwritten sections named as in SPEC-004.
- [ ] **Step 3: add-release-tooling** per design 6.10: compatibility table server column and examples use `d-bryan/vulnfeed` and `v0.1.0`; `release-prep` prints a reminder to run `make test-integration` (a scenario that asserts the line).
- [ ] **Step 4: Verify** `grep -rnE "$STALE" openspec/changes/add-sdk-customization openspec/changes/add-api-docs openspec/changes/add-release-tooling` returns nothing; `openspec validate --all --strict` passes.
- [ ] **Step 5: Commit** one commit per change, each named after it.

### Task 11: Repo-wide documents

**Files:**
- Move: `DECISIONS_NEEDED.md` and `DECISIONS_INTERVIEW.md` to `docs/history/` (`git mv`)
- Modify: both moved files (a header block only), `DEPENDENCIES.md`, `CLAUDE.md`, `README.md`, `openspec/config.yaml`, `docs/PROJECT_STRUCTURE.md`

- [ ] **Step 1:** Prepend to each history file: `> Historical. These decisions concern d-bryan/vulnerability-feed, which d-bryan/vulnfeed replaced. ADR-0015 lists what carried over.` Leave the rest as is.
- [ ] **Step 2: DEPENDENCIES.md** per design 6.12 and 6.11: no blocking prerequisites; recommended items; assumptions list from design 6.11; tool list without openapi-down-convert; Redis removed; PostgreSQL 18 kept.
- [ ] **Step 3: CLAUDE.md:** repo `d-bryan/vulnfeed-sdk`, server `d-bryan/vulnfeed`; "converted down to 3.0 first" becomes "generation runs on the server's published 3.0 file"; local pin example `../vulnfeed`; `make spec` row "Verify, validate, residual and parity checks"; `make fixtures` row "Build the local snapshot with the pinned ingest image (`REBUILD=1` to replace)"; `make test-integration` row notes local only; milestone table M0 text per design 6.11 and M1 lists `add-spec-intake`.
- [ ] **Step 4: README.md:** title `vulnfeed-sdk`, server link `https://github.com/d-bryan/vulnfeed`, pipeline diagram without conversion and loss report, testing section says integration tests run locally.
- [ ] **Step 5: openspec/config.yaml** context: server `d-bryan/vulnfeed`, generation on the server's 3.0 file, integration tests local only.
- [ ] **Step 6: docs/PROJECT_STRUCTURE.md:** tree root `vulnfeed-sdk/`; add `spec/upstream/openapi-3.0.yaml`, `test/fixtures/ingest-config.yaml`, `test/fixtures/sources.json`, `docs/history/`; drop the loss reports; dumps listed as git-ignored local files.
- [ ] **Step 7: Verify** `grep -nE "$STALE|convert" DEPENDENCIES.md CLAUDE.md README.md openspec/config.yaml docs/PROJECT_STRUCTURE.md` returns nothing; `openspec validate --all --strict` passes.
- [ ] **Step 8: Commit** `docs: retarget repo documents to vulnfeed and rename the repo vulnfeed-sdk`

### Task 12: Sweep

- [ ] **Step 1:** `grep -rnE "$STALE|add-spec-conversion" . --exclude-dir=.git --exclude-dir=.claude --exclude-dir=history --exclude-dir=superpowers | grep -vE 'docs/adr/000[1-9]|docs/adr/001[0-3]'` returns nothing except deliberate mentions of the retired server in ADR-0015 and the history header; read each hit.
- [ ] **Step 2:** `grep -rn 'SPEC-001 section 4\.[36]' . --exclude-dir=.git --exclude-dir=.claude` and read each hit against the new section content.
- [ ] **Step 3:** Every scenario title in design 6.8 appears verbatim: extract the quoted titles from the design table and `grep -F` each in `sdk-scenarios/spec.md`.
- [ ] **Step 4:** `git diff master -- docs/adr/000[1-9]* docs/adr/001[0-3]*` shows only `- Status:` lines.
- [ ] **Step 5:** `grep -rnP '\.\.\.|\x{2026}' . --exclude-dir=.git --exclude-dir=.claude` and `git ls-files | grep -P '[^\x00-\x7F]'` return nothing new.
- [ ] **Step 6:** `openspec validate --all --strict` and `openspec validate --archived` pass.
- [ ] **Step 7:** Commit any fixes as `docs: fix references after the vulnfeed retarget`.
