# Proposal

## Why

Phase 3 puts Microsoft vulnerability and KB supersedence data behind the API (FR-009). It is the one source with no vulsio database layer: windows-vuln-feed publishes two gzipped JSON files, so this module owns its tables, migrations and loader (06-ARCHITECTURE.md components, `internal/source/msrc`). The phase depends only on phase 0 and can run beside phase 2; it follows `add-cpe-module`, which settles how compose passes `sources.*` settings (Q-009).

Reading upstream at a pinned commit (2026-11-25, `eaf98924d2a7`) showed four places where the design does not match what upstream publishes. Each became an owner decision (O1 to O6, answered 2026-11-25; recorded in design.md):
- Code and data share one repository, and the data is committed to `main` every day (`update.yml:4`, cron `0 0 * * *`; `git push origin main` at lines 45 and 296). A data pin at a commit freezes MSRC data.
- The supersedence file carries only `KBID` and `Supersededby.KBIDs`. Upstream's build keeps those two fields (`pkg/supercedence/builder/builder.go:49`), so the `updateId`, `product` and `supersededBy.updateIds` in 04-DOMAIN-MODEL.md:49 are always empty.
- 574 of the 40,496 vulnerability records have no CVE ID: 107 `ADV…`, 462 `CAN-…` and 5 malformed IDs.
- FR-009 has no list endpoint, yet 06-ARCHITECTURE.md:137 ("MSRC paginates in SQL") and the phase 3 row of 08 name SQL keyset pagination.

## What Changes

- **`internal/source/msrc`** (new), the fourth source module:
  - **Decoding:** upstream's own types, `pkg/vulnerability/model` and `pkg/supercedence/model`, imported as a library (ADR-001, CON-003). 06-ARCHITECTURE.md:31 and 04-DOMAIN-MODEL.md:12 name a `model` package, but upstream has none at the top level; those two are the packages. They import only `fmt` and have not changed since 2023-01-12 (`d496fd7d1c19`).
  - **Ingest:** an `ingest.Source` with one item, the whole feed, enabled by `sources.msrc.enabled`. A load fetches both files, decodes them as a stream, and replaces every `msrc` row in one transaction. Readers see the old data or the new, never a mix (04-DOMAIN-MODEL.md:62; answers the "MSRC unverified" note in 02-REQUIREMENTS.md:65). A failed fetch, decode or insert keeps the old rows and flags the item `unavailable` (ADR-006, BR-004). Input is untrusted: sizes are capped and parsing is defensive.
  - **Data source (O1):** the Go types are pinned in `go.mod`; the data comes from `sources.msrc.ref`, default `main`. Each ingest resolves the ref once to a commit SHA, fetches both files at that SHA from `raw.githubusercontent.com`, and records the SHA. A ref setting to a SHA pins the data; that is the rollback. A load whose resolved SHA equals the loaded one records success without rewriting the tables.
  - **Tables and migrations:** our own, in schema `msrc`: one row per vulnerability record holding its upstream JSON, and one row per superseded KB with its successors, applied by `ingest` as the ingest role before the load. `serve` never migrates or writes, and before the first load it answers as for an empty source.
  - **DTOs and mappers:** our own camelCase DTOs (ADR-003, BR-001), with golden tests (TEST-008) and a field-coverage test (ADR-003 mitigation). `MsrcVulnerability` maps every field upstream stores, as the CVE module did for seven of its feeds: CVE ID, title, description, FAQs, tag, CNA, exploit status, mitigation, workaround, URL, acknowledgments, revisions, and products with score set, impact, severity and KBs. That is more than the summary in 04-DOMAIN-MODEL.md:48 (new). Values stay as upstream states them: scores and dates are strings, and the HTML in descriptions, FAQs and acknowledgments is not changed. `KbSupersedence` holds `kbId` and `supersededBy.kbIds`, the full set of successors (O3).
- **API**, tag `msrc`, both unpaged (06-ARCHITECTURE.md:65-66):
  - `GET /v1/msrc/vulnerabilities/{cveId}` (`getMsrcVulnerability`): 200 with `MsrcVulnerability`, 404 problem+json when unknown.
  - `GET /v1/msrc/kbs/{kbId}/supersedence` (`getKbSupersedence`): 200 with `KbSupersedence`, 404 problem+json saying no supersedence is recorded when the file has no entry for the KB (O4).
  - Path parameters are checked before the handler runs and answer 422 when malformed: `cveId` matches `^CVE-\d{4}-\d{4,}$`, `kbId` is 5 to 8 digits (O5). Records with other IDs (`ADV…`, `CAN-…`) are stored but not reachable. New.
  - With `sources.msrc.enabled: false`, both answer 404 even when rows remain, and the spec files do not change (BR-002, TEST-014).
  - While PostgreSQL is unreachable, both answer 503 problem+json naming no host, role or password, and they recover without a restart. This is the CVE module's rule (new for `msrc`).
- **Configuration:** `sources.msrc.enabled` (default true), `sources.msrc.ref` (default `main`; a branch, tag or commit SHA; O1), and an optional `sources.msrc.stale_after`, unset by default so the global value applies (Q-001, as answered).
- **`vulnfeed ingest msrc`** becomes valid. `ingest all` runs it after `cve` and `cpe`. `--feed`, `--family` and `--release` are usage errors for it, since it has a single item.
- **Version recorded in `/v1/sources` (O6):** `upstreamVersion` for `msrc` is the data commit SHA it loaded. A small, optional `internal/ingest` hook lets a source report the version it loaded after `Load`; sources without it, `cve` and the fake source, keep recording their library version unchanged. New.
- **End-to-end check:** `deploy/e2e.sh` runs `ingest msrc` (about 11 MB) and calls both operations with IDs taken from the loaded rows (TEST-017, MSRC part). The `ingest` image already has everything this needs; `msrc` runs no `git`.
- **Measurement:** one full `ingest msrc`, timed, with disk use and peak memory recorded (TEST-019, NFR-003).

## Capabilities

### New Capabilities

- `msrc-source`: the MSRC source: its single item and where its data comes from, the replace-in-one-transaction load and its failure rule, its own tables migrated only by `ingest`, the read-only reads, the MSRC DTOs and their mapping, and the two MSRC endpoints with their answers when disabled, before the first load and while the database is down.

### Modified Capabilities

- `service-config`: adds `sources.msrc.enabled`, `sources.msrc.ref` and `sources.msrc.stale_after`. The new requirements are added; no existing one changes.
- `source-status`: "Ingest records each item's outcome" now says that the recorded upstream version is the source's data revision, where the source has one, and the library version otherwise.

`service-cli` is not modified. Its requirement already says each source module adds its own name, and the `msrc` scenario goes into `msrc-source`, so it cannot collide with `add-cpe-module`'s edits.

## Impact

- **Design IDs:**
  - Implemented: FR-009; FR-010, BR-001, BR-002, BR-004 and ADR-006 for `msrc`; ADR-003 (MSRC mapper).
  - Touched: CON-002 (the `msrc` schema), CON-003 and ADR-007 (Proposed; the owner signs off its windows-vuln-feed pin read as a code pin, O1; ADR-007 as a whole stays Proposed), CON-004 (MIT module added; its LICENSE goes into phase 4's `third_party/` bundle), CON-007 and A-005 (anonymous `api.github.com` and `raw.githubusercontent.com` reads), ADR-005 (MSRC paging, O2), NFR-003, NFR-005, NFR-006, Q-001 (the per-source override), Q-008 (see O1).
  - Tests: TEST-008, TEST-011, TEST-014 and TEST-017 (MSRC parts), TEST-016 (re-run with `msrc`), TEST-019 (MSRC). TEST-021 does not apply: there is no upstream driver and no linkname.
- **Roadmap:** phase 3, "MSRC module". It moves the gate items "MSRC endpoints in the spec" and "golden tests pass". The phase's "SQL keyset pagination" is dropped (O2), and its rollback becomes setting `sources.msrc.ref` to the previous data commit (O1).
- **Merge order:** `add-cpe-module` merged first (owner, 2026-11-25). This change was rebased onto it on 2026-11-26 (`master` 8dad650, `make check` passing). It depends on that change's mounted config file for compose (Q-009, answered: a file read with `--config`) and adds no per-module environment pass-through to compose. It regenerates `api/` with `spec`, never merging it by hand.
- **OpenAPI output:** yes, additive. Two operations, plus schemas `MsrcVulnerability`, `MsrcProduct`, `MsrcScoreSet`, `MsrcKb`, `MsrcAcknowledgment`, `MsrcRevision`, `KbSupersedence` and `KbSupersededBy`. No existing schema changes its fields or types, so no SDK breaks. One existing description changes: `SourceStatus.upstreamVersion` now says it holds the data commit for `msrc` (the `source-status` modification; task 3.2). `info.version` stays `0.1.0` until the v0.1.0 tag (`add-service-foundation` design D6, the convention every archived change has followed). `add-cpe-module` kept it at `0.1.0` (checked at rebase).
- **Dependencies:** `github.com/vulsio/windows-vuln-feed` at pseudo-version `v0.0.0-20261125090156-eaf98924d2a7` (MIT; `go 1.23`). On 2026-11-25 proxy.golang.org served that version, as an 11,058,549-byte zip that includes the `dist/` data. The proxy timed out on the older commit `adc140d46bbd`, the last code change (repository 7.6 GB). The pin is therefore a commit the proxy serves. The model packages import only `fmt`, so none of upstream's own dependencies (goquery, retryablehttp, xlsx, x/exp) is compiled in; `go mod tidy` confirms this at apply time.
- **Network per ingest:** at `eaf98924d2a7`, 10,501,511 + 397,068 bytes gzipped (244 MB + 5.2 MB of JSON), plus one `api.github.com` call that resolves the ref. No `git` is needed.
- **Code:** new `internal/source/msrc/`. Changes to `cmd/vulnfeed/modules.go` (`newSources`, `moduleDeps`, `modules`), `internal/config` (`sources.msrc`), `deploy/e2e.sh` and the regenerated `api/`. `internal/ingest` gains the optional loaded-version hook and `internal/status` keeps the recorded version on such a source's failure (O6); the PostgreSQL error helpers that `cve` and `cpe` each hold as identical copies move to `internal/db`, so all three modules share one implementation (design D9). `CLAUDE.md` and `deploy/README.md` are updated here, since they are not under `docs/`.
- **Documentation updates implied** (listed in design.md for `sync-docs-add-msrc-module`; no `docs/` edit here): 06 (components row, "MSRC paginates in SQL", the `sources.msrc` block, the API notes), 04 (MSRC row and DTOs), 02 (FR-009 acceptance, CON-003 wording, the concurrency note), 08 (phase 3 row), 09 (tests and the unverified MSRC replacement claim), ADR-007 (O1).

### Out of scope

- A merged cross-source view (OOS-003) and authentication (OOS-002).
- New queries such as CVEs by KB or by product.
- An MSRC list endpoint and its paging (O2: none).
- Bundling LICENSE and NOTICE in `third_party/`, and the `/readyz` schema-version check: phase 4.
- The weekly upstream-bump PRs: phase 4.
- The compose config-file mount: `add-cpe-module` (Q-009).

## Owner decisions (answered 2026-11-25)

Raised by this proposal; the answers and evidence are recorded in design.md. Chosen: O1 (a), O2 no list endpoint, O3 (b), O4 (a), O5 as recommended, O6 (b). All six were re-checked after the rebase on 2026-11-26 and still hold; none changed (design, "Rebase review").

- **O1. Which commit the data comes from.** CON-003, ADR-007 (Proposed) and 06-ARCHITECTURE.md:189 (`ref: <pinned windows-vuln-feed commit>`) treat one pin as both code and data. Staleness is measured from the last successful load (04-DOMAIN-MODEL.md, Q-008), so a re-ingest of a frozen commit reports `ok` while serving old data. Options:
  - (a) Pin the code in `go.mod`. At each ingest, fetch the data at `sources.msrc.ref`, default `main`, resolved once to a commit SHA so that both files come from one commit, and record that SHA. Setting `ref` to a SHA pins the data, which is the rollback.
  - (b) Pin the data to a commit compiled into the binary and bumped by the weekly PRs. Those PRs do not exist before phase 4, so the data is frozen until then.
  - (c) Always fetch `main`, with no setting and no rollback.

  **Recommended: (a).** It needs ADR-007's sign-off with the windows-vuln-feed pin read as a code pin, and CON-003 reworded to match.
- **O2. Paging.** FR-009 has no list endpoint. **Recommended:** none here. 06-ARCHITECTURE.md:137 and the phase 3 row drop "SQL keyset pagination". Alternative: add a list endpoint (new scope, new FR).
- **O3. `KbSupersedence` shape.** Options: (a) as 04-DOMAIN-MODEL.md:49, with `updateId`, `product` and `updateIds` that are never filled; (b) `kbId` plus `supersededBy.kbIds`, where adding the other fields later is additive (NFR-001). **Recommended: (b).** The field doc says `kbIds` is the full set of successors, transitive (`builder.go:66-70`).
- **O4. A KB with no supersedence entry.** Of 8,554 numeric KBs in the vulnerability file, 2,286 have no supersedence entry, mostly current KBs. Options: (a) 404 for any KB without an entry; (b) 200 with an empty `kbIds` when the vulnerability file names the KB, and 404 otherwise. Option (b) needs a KB index. **Recommended: (a).** It is faithful to the supersedence file and needs no extra table. The 404 detail says no supersedence is recorded.
- **O5. Path parameter formats.** `cveId`: (a) the CVE module's `^CVE-\d{4}-\d{4,}$`, so the 574 `ADV`, `CAN` and malformed records are stored but cannot be reached; (b) also accept `ADV\d{6}` and `CAN-\d{4}-\d{4,}`. `kbId`: digits only, 5 to 8 (supersedence IDs have 5 to 7 digits, vulnerability KBs 5 to 8, and upstream's `KBIDPattern` is `\d{5,7}`); or also accept a `KB` prefix. **Recommended:** (a) for `cveId`, and digits only, 5 to 8, for `kbId`. Either pattern can be loosened later without breaking a client.
- **O6. What `/v1/sources` records as `upstreamVersion` for `msrc`.** Options: (a) the pinned module pseudo-version, which needs no framework change; the data commit then goes only to logs and an `msrc` meta row; (b) the data commit SHA, which needs a small optional `internal/ingest` hook so that a source can report the version it loaded after `Load`. **Recommended: (b).** Under O1 (a) the data commit is what tells a user which data is served.
