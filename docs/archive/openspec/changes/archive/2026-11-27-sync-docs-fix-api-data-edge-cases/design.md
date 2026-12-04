# Design

## Context

`fix-api-data-edge-cases` is archived at `openspec/changes/archive/2026-11-27-fix-api-data-edge-cases/`. Its design ends with the doc-update list and the "Apply notes". What it built, from its commits (`git log --oneline --grep '^fix-api-data-edge-cases:'`, tasks 1.1 to 10.2, archived in `31aa727`), checked against the code on `master`:

| Finding | What the code does now |
|---|---|
| CR-031, CR-015: CVE lists | `enabledIDs` (`internal/source/cve/ids.go:122`) and `cpeRowIDs` (`cpe_rows.go:187`) keep an ID only when `cveid.Valid` holds, the function the cursors use (`order.go:14`). `advisoryList` (`advisories.go:42-54`) filters each advisory's IDs with `cveid.Valid`, sorts with `cveid.Sort`, compacts, and skips an advisory with none left (O1 (a)). Tests: `TestListIDsLeavesOutMalformedIDs`, `TestFeedIDReadsMatchUpstream` (filters upstream's set with `cveid.Valid`), `TestCpeListsKeepOnlyCveIDs`, `TestAdvisoryListKeepsCveIDsOnly` |
| CR-016: `/v1/sources` | `status.List` (`internal/status/store.go`) returns no records on `db.IsUndefinedTable`, which PostgreSQL 18 raises for a missing table and for a missing schema alike. `Register` (`endpoint.go`) takes `Endpoint.Logger`; any other `List` error is logged at ERROR with its cause and answered 503 with the same body; a cancelled request is logged at DEBUG and still answered 503 (apply note 5). Tests: `TestListBeforeFirstIngest`, `TestListSourcesFreshDeployment`, `TestListSourcesReadError`, `TestListSourcesCancelledLogsDebug`, and in `cmd/vulnfeed` `TestServeListSourcesFreshDeployment`, `TestServeListSourcesReadRefused` |
| CR-034: cache | `cache.Stamp{At, Seq}` replaces the bare time (`internal/cache/lists.go`). `Lists` remembers the last 8 stamps it replaced (`replacedMax`); a request holding one is answered from the current entries and never resets them. "Replaced" is the test, not "smaller". `cve`'s `listStamp` passes `Seq` 0. `cpe`'s `listStamp` (`internal/source/cpe/lists.go`) reads `GetFetchMeta` through the driver and then `SELECT COALESCE(MAX(id), 0)` of `categorized_cpes` through the pool (`maxID`, names from `tableNames()`). A 42P01 on `GetFetchMeta` is never loaded; a 42P01 on the `MAX(id)` read is a read failure (the D4 correction, apply note 6, which agrees with `bound-serve-database-access` D7). Tests: `TestListsReplacedStampKeepsNewer`, `TestListsUnseenEarlierStampResets`, `TestListsRemembersEightReplacedStamps`, `TestListsStampSeq`, `TestListsFollowCommittedInsertOfFailedLoad`, `TestListsFollowSuccessfulLoad` |
| CR-036: MSRC skip | Migration 2 (`internal/source/msrc/migrate.go`) adds `load_meta.code_version` (text, default `''`) and `load_meta.schema_version` (int, default 0). `Load` (`load.go:52-64`) skips only when `readLoadMeta` equals `loadMeta{sha, s.codeVersion, latestVersion()}` and the code version is not `buildinfo.Unknown` (`"unknown"`). `replace` writes all three in its transaction (`load.go:147`). `Source.codeVersion` defaults to `upstreamVersion()`. Tests: `TestLoadSkipsUnchangedCommit`, `TestLoadReloadsOnNewCodePin`, `TestLoadReloadsOnNewSchemaVersion`, `TestLoadReloadsDataStoredBeforePinOnce`, `TestLoadAlwaysReloadsWithUnknownCodeVersion`, `TestMigrateReachesVersion2`, `TestMigrateVersion1RowGetsDefaults`, `TestMigrateNewerSchemaFails` |
| CR-037: `kbIds` | `mapSupersedence` (`map.go`) drops the KB itself, sorts with `compareKB` (digit strings by length, then text; anything else after them, in byte order) and compacts. `Store.Supersedence` (`store.go:83-96`) answers not found when nothing is left, so the handler gives the existing 404. Tests: `TestMapSupersedenceOrder`, `TestGoldenKbSupersedence` (unchanged) |
| OpenAPI | Description text only, in `api/openapi.yaml` and `api/openapi-3.0.yaml` (`AdvisoryCves.cveIds`, `listCveAdvisories`, `listCveIds`, `KbSupersededBy.kbIds`). `info.version` stays `0.1.0` (`internal/api/api.go:24`) |

- **Owner decisions in the archived change** (2026-11-26, each as recommended): O1 drop CVE-less advisories, O2 extend the MSRC skip rule to the code pin and schema version, O3 sort `kbIds` numerically, O4 add `MAX(id)` to the CPE stamp and amend the ADR-005 and ADR-001 text through this follow-up. `info.version` stays `0.1.0`.
- **Checks run there:** lint, `go test ./...`, `make check` (including the spec diff and `hooks-test`), `make test-integration` and `openspec validate fix-api-data-edge-cases --strict` (apply note 10). `make e2e` was not run. The archived tasks (10.1) ran `openspec validate --all --strict`, which fails for five other changes that had no spec deltas yet; that is not this change's.
- **`CLAUDE.md`:** the design invariants for `cpe` (the `MAX(id)` read) and `msrc` (the reload on a bump) were added by tasks 6.2 and 7.3. The repo-map rows were not touched.
- **Merged with it, not documented here:** `guard-empty-loads` (its docs are in), `bound-serve-database-access` (its docs are in), `harden-serve-http`, `harden-deployment-config` and `fix-oval-read-consistency`.

**The docs as they stand on `master` (`6dd22a6`):**
- **`06-ARCHITECTURE.md`:**
  - **Components table:** `internal/status` (line 25) knows `GET /v1/sources` and "Never deletes history"; `internal/cache` (line 29) says "A failed build is not kept"; `internal/source/cve` (line 31), `cpe` (line 32) and `msrc` (line 34) say nothing of the ID filter, the stamp or the skip rule.
  - **CVE operations:** `listCveIds` (line 95) says CPE lists hold CVE IDs only, and nothing on the full list; `listCveAdvisories` (line 98) says only "the `AdvisoryCves` of ...".
  - **CPE operations:** the "Every CPE operation" bullet (line 114) says never loaded is decided by the cache stamp.
  - **MSRC operations:** `getKbSupersedence` (line 124) says `kbIds` come "in ascending order (O3)". There is no operation block for `listSources`.
  - **Pagination, Cache bullet** (line 163): "Every paged request reads `fetch_meta.LastFetchedAt` through upstream's `GetFetchMeta`; when it changes, the whole cache is dropped", and `cpe`'s instance "dropped when `cpe.fetch_meta.LastFetchedAt` changes".
  - **"MSRC migrations"** (lines 297-302): version 1 only, "which holds the commit loaded".
  - **"Database setup", "Never loaded" bullet** (line 359): decided by the list cache's stamp.
  - **"Consistency"** (line 400): "A load whose resolved commit is already loaded changes nothing (`add-msrc-module` D6, O8)". **"The cache stamp"** (line 408) names `LastFetchedAt` only.
- **ADR-005:** the Cache bullet (line 29), the CPE lists "IDs" bullet (line 33), the CPE module "Entries" bullet (line 37, "The cache is dropped when `cpe.fetch_meta.LastFetchedAt` changes") and the Consequences bullet on the `cpe` reads. The Status line already lists four amendments.
- **ADR-001:** the "CPE operations" bullet (line 52) names the pairs, the CPEs of one pair, the titles and the CPEs of chosen titles.
- **`02-REQUIREMENTS.md`:** FR-003 (line 13), FR-004 (14), FR-005 (15), FR-009 (19) and FR-011 (21).
- **`04-DOMAIN-MODEL.md`:** `AdvisoryCves` (line 54), `KbSupersedence` (60; "in ascending order"), the `ingest msrc` row (73) and the `never-loaded` lifecycle row (87).
- **`09-VALIDATION-PLAN.md`:** the header paragraph (line 3) ends its change list with `guard-empty-loads`; TEST-012 is at line 18.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the last note is `guard-empty-loads`; the phase 3 note (line 59) says "an unchanged commit is not reloaded (O1, O6, O8)".
- **`CLAUDE.md` repo map:** `internal/buildinfo/…` (line 23), `internal/source/cve/` (25), `cpe/` (26), `msrc/` (29) and `internal/status/` (30).

## Goals / Non-Goals

**Goals:**
- Every doc statement about listed CVE IDs, advisory `cveIds`, `/v1/sources` before the first ingest, the list cache's stamp, the MSRC skip rule and `kbIds` matches the code on `master`.
- The ADR-005 and ADR-001 text the owner marked for amendment (O4) says what `serve` now reads.

**Non-Goals:**
- Restating the requirements. The synced specs (`cve-source`, `cpe-source`, `msrc-source`, `source-status`) hold them, and the docs point there.
- The sibling changes merged beside it, and the CVE cache's own stamp gap (a non-goal of the archived design).
- Re-deciding O1 to O4.

## Decisions

### Owner decisions

None. Every item follows from what was built and from the owner's decisions O1 to O4, which the archived change records. Two choices are this follow-up's own and follow a convention, so they are not stops:
- ADR amendments are dated notes in the body, as `sync-docs-lift-shared-module-code` D2 and `sync-docs-harden-ingest-runs` D5 did for ADR-002 and ADR-006.
- ADR-005's Status line is not edited (see "ADR check").

### D1. `06`, Components table: five rows appended in place

Each edit appends a clause to the row's existing cell; no row is rewritten.
- **`internal/status`:**
  - Responsibility: before the first ingest, when neither `meta.source_status` nor its schema exists (SQLSTATE 42P01), the store reads no records, so `GET /v1/sources` answers 200 with every item `never-loaded` or `disabled` (`fix-api-data-edge-cases` D3).
  - Failure handling: after "Never deletes history", any other read error is answered 503 and logged at ERROR with its cause; a cancelled request is still 503, logged at DEBUG.
- **`internal/cache`:**
  - Responsibility: the stamp is a `Stamp`, a time and a sequence number, and a stamp the cache has already replaced never resets it (D4).
  - Failure handling: after "A failed build is not kept", a request holding a replaced stamp is answered from the current entries, or built without being kept.
- **`internal/source/cve`:** every listed CVE ID and every advisory `cveIds` entry passes `cveid.Valid`, and an advisory with none left is not listed (D1, D2, O1).
- **`internal/source/cpe`:** the list stamp is `LastFetchedAt` plus `MAX(categorized_cpes.id)` (D4, O4).
- **`internal/source/msrc`:** a load skips only when the commit, the code pin and the schema version all match; `kbIds` come once each in numeric order and never the KB (D5, D6, O2, O3).

### D2. `06`, the operation blocks

- **CVE operations:**
  - `listCveIds` gains: every list holds only IDs of the form `^CVE-\d{4}-\d{4,}$`, the rule the cursors use, so a malformed stored ID such as `CVE-2024-123` is left out of the full list too and every `nextCursor` the operation returns is accepted (CR-031).
  - `listCveAdvisories` gains: `cveIds` hold CVE IDs only, each once in numeric order. An advisory's own ID, which upstream's Cisco and Palo Alto tables store where it names no CVE, is dropped. An advisory left with none is not listed, as upstream's `euvd` and `fortinet` reads already leave such advisories out (O1 (a); CR-015).
- **CPE operations:** the "Every CPE operation" never-loaded sentence gains: the `GetFetchMeta` read decides it, and a missing `categorized_cpes` at the stamp's `MAX(id)` read is a 500 too (apply note 6).
- **MSRC operations:** `getKbSupersedence` gains: `kbIds` lists each KB once, in numeric order (digit strings by length, then text; anything that is not all digits last, in byte order), and never the requested KB. Upstream's publisher stores the successors in byte order and, where its graph has a cycle, with the KB itself, so the mapper sorts and filters at read time. An entry left with no successor answers 404 like a KB with no entry (D6, O3).
- **New "Source status operation" block**, after the OVAL block, in the same form: `listSources` answers 200 with one `SourceStatus` per configured item. Before the first ingest the status table and its schema do not exist, PostgreSQL reports both as SQLSTATE 42P01, and the store reads that as no records, so every item is `never-loaded`, or `disabled`. Any other read error is a 503 whose body names no host, role or password and whose cause is logged at ERROR. A cancelled request is still 503, logged at DEBUG: unlike the module operations it has no 499 (apply note 5). Spec `source-status`; D3.

### D3. `06`, Pagination, the Cache bullet, and the two "never loaded" and "cache stamp" lines

- **Cache bullet** (line 163): after "when it changes, the whole cache is dropped." add the stamp text:
  - the stamp is a `Stamp`, a time and a sequence number; `cve` uses `LastFetchedAt` alone, `cpe` adds `MAX(id)` of `categorized_cpes`, read through its read-only pool, one primary-key lookup per request, so its lists follow every insert that commits rows, even when the load then fails before it writes `LastFetchedAt` (D4, O4);
  - a request holding a stamp the cache has already replaced (it remembers the last 8) is answered from the current entries and never resets them, so a request that read its stamp before a load cannot roll a newer build back; "replaced" is the test, not "smaller", so a clock that steps back, or a `MAX(id)` that falls when a feed is emptied, cannot freeze the cache.

  Then `cpe`'s clause "its own instance dropped when `cpe.fetch_meta.LastFetchedAt` changes" becomes "its own instance, dropped when its stamp changes (`LastFetchedAt` and `MAX(id)`, above)".
- **"Database setup", "Never loaded" bullet** (line 359): append: for `cpe` the `GetFetchMeta` read decides it, and a missing `categorized_cpes` at the `MAX(id)` read is a read failure too (D4).
- **"Consistency", "The cache stamp"** (line 408): append: for `cpe` the stamp also holds `MAX(id)`, which moves at the insert's own commit, so a commit whose check or metadata write then fails still moves it (D4).

### D4. `06`, "MSRC migrations" and the Consistency clause

- **"MSRC migrations":** after the version 1 bullet add three bullets.
  - **Version 2:** adds `load_meta.code_version` (text, default `''`) and `load_meta.schema_version` (int, default 0): the windows-vuln-feed code pin and the schema version the rows were stored with. A row stored before version 2 holds the defaults (D5, O2).
  - **The skip rule:** `Load` records success with nothing downloaded only when the stored commit, code pin and schema version equal the resolved commit, the binary's pin and its latest schema version. A pin of `unknown` (no build info) never matches. The first run after version 2, a windows-vuln-feed bump or a later migration therefore reloads once (3.1 s at the measured commit, NFR-003). A change to what `Load` stores beyond upstream's model must come with a migration step, which may be a no-op, so the version moves (`migrate.go`).
  - **Rollback:** this is the first migration whose rollback needs a note. A binary at schema version 1 refuses a database at version 2 ("use a newer vulnfeed"), so going back to an older binary needs the `msrc` tables dropped and a fresh `ingest msrc`. Setting `sources.msrc.ref` to an earlier commit, the phase 3 rollback, needs no binary change.
- **"Consistency":** after "A load whose resolved commit is already loaded changes nothing (`add-msrc-module` D6, O8)" add ", unless the code pin or schema version recorded with it differs, which reloads once (D5, O2)".

### D5. ADR-005 and ADR-001: dated notes, no decision change

- **ADR-005:**
  - after the Cache bullet: "*Amended 2026-11-27 (`fix-api-data-edge-cases` D4, O4):* a stamp is `internal/cache.Stamp`, a time plus a sequence number, and a stamp the cache has already replaced never resets it (the last 8 are remembered)";
  - the CPE lists "IDs" bullet gains "(the full pattern `^CVE-\d{4}-\d{4,}$` since 2026-11-27, as for every CVE list; `fix-api-data-edge-cases` D1)";
  - the CPE module "Entries" bullet gains the amendment: the stamp is `LastFetchedAt` plus `MAX(categorized_cpes.id)`, read by `serve` as the read-only role, one primary-key lookup per request, so the cache is dropped at every insert that commits rows, even when the load then fails before it writes `LastFetchedAt`; a missing `fetch_meta` is never loaded, a missing `categorized_cpes` at the `MAX(id)` read is a read failure (`bound-serve-database-access` D7);
  - the Consequences bullet on the `cpe` reads gains "and `MAX(id)`, the cache stamp (`TestListsFollowCommittedInsertOfFailedLoad`)".
  The decision, a stamp-scoped cache of sorted sets, stands.
- **ADR-001:** the "CPE operations" bullet gains a dated parenthetical: the module also reads `MAX(id)` of `categorized_cpes`, the list cache's stamp, named from the same model (`table.go`; `TestCpeTableName`), as the read-only role (`fix-api-data-edge-cases` D4, O4). No new linkname.

### D6. `02`, `04`

- **`02`:** each addition goes at the end of the measure cell, before the risk and status columns.
  - FR-003: every listed ID matches `^CVE-\d{4}-\d{4,}$`, so no malformed stored ID is listed and no `nextCursor` is refused (D1; TEST-012).
  - FR-004: the full pattern applies to the `cpe` lists too (D1).
  - FR-005: `cveIds` hold CVE IDs only, each once in numeric order; an advisory's own ID is dropped and an advisory with none left is not listed (D2, O1).
  - FR-009: `kbIds` lists each KB once, in ascending numeric order and never the requested KB, and an entry that names only the KB is 404 (D6, O3); an unchanged commit is skipped only when the recorded code pin and schema version are also the binary's (D5, O2).
  - FR-011: before any ingest has created the status table or its schema the answer is 200 with every item `never-loaded` (or `disabled`); any other read error is 503, logged with its cause (D3; spec `source-status`).
- **`04`:**
  - `AdvisoryCves`: CVE IDs only; an advisory's own ID is dropped; an advisory with no CVE is not listed (D2, O1).
  - `KbSupersedence`: "in ascending order" becomes "in ascending numeric order, each once, and never `kbId` itself", with the reason (upstream's byte order and cycle) in a clause (O3, D6). This corrects a statement the code did not satisfy.
  - `ingest msrc` row: the skip clause gains "and the code pin and schema version recorded with it are the binary's (D5, O2); otherwise it reloads".
  - Lifecycle `never-loaded` row: "Item enabled, never ingested" gains "including before any ingest has created the status table, when `/v1/sources` still answers 200 (D3)".

### D7. `09` and `08`

- **`09` header:** after the `guard-empty-loads` sentence add: `fix-api-data-edge-cases` (2026-11-27; review findings CR-015, CR-016, CR-031, CR-034, CR-036 and CR-037) extended TEST-012 with a malformed stored ID in the CVE lists and added tests for the cache stamp, `/v1/sources` on a fresh deployment and the MSRC skip rule. Lint, `make check`, `make test-integration` and strict validation passed; `make e2e` was not run for it.
- **TEST-012 status:** append the 2026-11-27 sentence naming `TestListIDsLeavesOutMalformedIDs`, `TestCpeListsKeepOnlyCveIDs` and `TestAdvisoryListKeepsCveIDsOnly`. The method and pass criteria stay.
- **TEST-008, TEST-011, TEST-017:** no change (see below).
- **`08`:** the phase 3 note's "an unchanged commit is not reloaded (O1, O6, O8)" gains "with the same code pin and schema version (`fix-api-data-edge-cases` O2)". A new "Update 2026-11-27, `fix-api-data-edge-cases`" follows `guard-empty-loads`'s:
  - the six findings are fixed (CR-015, CR-016, CR-031, CR-034, CR-036, CR-037; FR-003, FR-005, FR-009, FR-011, ADR-005), each in one bullet;
  - the owner's decisions O1 to O4, with `info.version` staying `0.1.0`;
  - the upgrade reloads MSRC once;
  - description text only in OpenAPI; `make e2e` was not run; no gate moves.

### D8. `CLAUDE.md`: five repo-map rows

- **`internal/buildinfo/…` (the shared-code row):** "the stamp-scoped list cache `Lists` of `cve` and `cpe`" gains "(its `Stamp` is a time and a sequence number; a replaced stamp never resets it)".
- **`internal/source/cve/`:** after the list-operations clause add "every listed ID and every advisory `cveIds` entry passes `cveid.Valid`, and an advisory left with none is not listed".
- **`internal/source/cpe/`:** "the list cache (`lists.go`)" becomes "the list cache, stamped by `LastFetchedAt` and `MAX(id)` (`lists.go`)".
- **`internal/source/msrc/`:** "skips an unchanged commit" becomes "skips a load only when the commit, the code pin and the schema version all match (`load.go`; migration 2 in `migrate.go`)", and the mapper clause adds `kbIds` order and self-exclusion (`map.go`).
- **`internal/status/`:** gains "a missing status table or schema reads as no records, so a fresh deployment gets 200; any other read error is logged and answered 503".

The design-invariants bullets from tasks 6.2 and 7.3 stay as written.

### D9. `openspec/config.yaml`: one clause in the `cpe` invariant

The context's `cpe` sentence says what `serve`'s narrow reads of `categorized_cpes` are: "serve's narrow reads, filtered by fetch_type and matched with =". With the stamp, `serve` also reads `MAX(id)` of the same table. Add the clause "and the MAX(id) that, with LastFetchedAt, stamps its list cache (lists.go; TestListsFollowCommittedInsertOfFailedLoad)" after `TestReadsMatchUpstream`. The comment's rule ("short and stable, no status snapshots") holds: it names a read and its test, as the sentence already does for the others. Nothing else in the context changes: it states no skip, list or status rule.

### Items checked that need no change

- **`03-QUALITY-ATTRIBUTES.md`:** the cache figures (NFR-003) were measured before the stamp change, which adds one index read per CPE request and changes no size; no scenario covers the stamp.
- **`02`, NFR-003 (MSRC figure):** an unchanged run still skips (0.2 s); the reload on upgrade is the measured 3.1 s, which the table already states.
- **`02`, FR-006, FR-007, FR-008, BR-001, BR-002, BR-004, NFR-008, CON-003:** their text holds. A dropped advisory is not served and its rows stay (BR-004, ADR-006).
- **`05`, `07`, `10`, `README.md` and the diagrams:** nothing they state changed. No Q is touched; Q-008 (`stale` trigger) is unaffected.
- **TEST-008:** the MSRC golden tests are unchanged (`TestGoldenKbSupersedence` passes as it was).
- **TEST-011, TEST-017:** no new case in either; `make e2e` was not run.
- **`06`, "Huma settings" and the API table:** `info.version` stays `0.1.0`; operation IDs, tags and paths are unchanged.
- **The OpenAPI contract:** unchanged here; no SDK type changes.
- **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

### ADR check

- **ADR-005:** amended by dated notes (O4, owner-approved 2026-11-26). The decision stands: cursors, page sizes and stamp-scoped caches are unchanged; the stamp gains a part. **Status line:** the archived design says to add the amendment there, as `add-oval-module` O9 and O10 did. This run's instructions say never to change a Status line, so the Status line is left as it is and the amendment is recorded in the body, where earlier amendments are also recorded inline. The owner can add `; CPE stamp amended 2026-11-27, fix-api-data-edge-cases O4` to the line in one edit if the trail should also sit there. This is a convention question, not a decision on the ADR.
- **ADR-001:** a dated note only; no new linkname and no write path.
- **ADR-003, 004:** unchanged: DTO names and the 3.0.3 output did not change.
- **ADR-006:** unchanged: nothing is deleted.
- **ADR-002, 007, 008:** unchanged.

No decision or Status changes.

### Sources

- The archived change's design (D1 to D7, O1 to O4, Risks, Apply notes), specs and tasks.
- Its commits and the archive commit `31aa727`.
- The code on `master` (`6dd22a6`):
  - `internal/cache/lists.go`, `internal/status/{store.go,endpoint.go}`;
  - `internal/source/cve/{ids.go,cpe_rows.go,advisories.go,order.go,lists.go}`;
  - `internal/source/cpe/{lists.go,table.go}`;
  - `internal/source/msrc/{load.go,migrate.go,map.go,store.go}`;
  - `internal/buildinfo/buildinfo.go`, `internal/api/api.go`, `api/openapi.yaml`.

## Risks / Trade-offs

- **[Siblings edit the same text.]** `harden-serve-http` edits the `internal/api` row, `harden-deployment-config` the roles recipe, and the earlier follow-ups the status and cache rows. → Each edit here appends a clause to a cell or adds a sentence, and the later follow-up rebases.
- **[The "Source status operation" block is new text, not an append.]** → It follows the form of the four existing operation blocks, and its facts are the synced `source-status` spec's.
- **[The `kbIds` correction in `04` changes a sentence rather than appending.]** → The old sentence stated an order the code did not give; the new one is true of the code.

## Migration Plan

None: documentation only.

## Open Questions

None. No Q ID is touched, and no new question arises.
