# Design

## Context

`guard-empty-loads` is archived at `openspec/changes/archive/2026-11-27-guard-empty-loads/` (commit `4b3bf9d`). Its design ends with the doc-update list, followed by "Apply notes". What it built, from its commits (`git log --oneline --grep '^guard-empty-loads:'`, tasks 1.1 to 9.2) and the code on `master` (checked by symbol; the archived design's line numbers are stale):

| Finding | What the code does now |
|---|---|
| CR-002, CPE (D2) | `fetchStep` (`internal/source/cpe/load.go`) counts every fetched CPE string, current and deprecated, and returns `errNoCPEs` ("no CPEs fetched") when the count is 0, so `InsertCpes` never runs and the feed keeps its rows. Entries without CPE strings count as empty; a feed holding only deprecated CPEs is not empty (`TestFetchStepEmptyFails`; integration `TestLoadEmptyFetchKeepsRows` over earlier `nvd` rows) |
| CR-035, CPE (D3) | `checkCommitted` fails with `errNotCommitted` when an earlier row survives (`old > 0`), and with `shortInsertError` ("only part of the fetched CPEs were stored: inserted X of Y CPEs") when the feed holds none, or, for `exactCount` (`nvd`, `vuls`), fewer than were fetched. `jvn` fails on none only: its count was never measured (`TestLoadDetectsShortInsert`, `TestLoadDetectsUncommittedInsert`) |
| CR-002, CVE before the write (D4) | `nonEmpty` (`internal/source/cve/load.go`) pulls the first pair with `iter.Pull2` and fails an empty sequence ("no <feed> records fetched") or a first-pair error before the insert. The five insert functions `vulncheckInsert`, `euvdInsert`, `ciscoInsert`, `paloaltoInsert` and `fortinetInsert` use it; `fortinetInsert` checks its slice's length. Upstream's `Insert*`, which opens its transaction and deletes the feed's rows first, is never called on an empty fetch (`TestNonEmpty`, `TestLoadEmptyFetchKeepsRows`) |
| CR-002, CVE after the load (D5, O2) | `loadWith` calls `checkNotEmpty` after every step. `feedCounts` maps each feed to upstream's `Count*` (`CountNvd`, `CountVulncheck`, `CountEuvd`, `CountCisco`, `CountPaloalto`, `CountMitre`, `CountFortinet`, `CountJvn`); zero fails with `errEmptyAfterLoad` ("<feed> holds no records after the load"). It is the only check for `nvd`, `mitre` and `jvn`, which download inside their insert, so their rows are already gone (`TestLoadEmptyAfterInsertFails`, with a real `InsertFortinet(nil)` standing in) |
| Stamp (D6) | `loadWith` of `cve` stamps `fetch_meta.LastFetchedAt` before returning when the count is zero (`errors.Is(err, errEmptyAfterLoad)`), and `loadWith` of `cpe` does the same for a `shortInsertError`. A failed or empty fetch, an insert error, `errNotCommitted` and a failed count query do not stamp (`TestLoadFailureKeepsRows` asserts the stamp unchanged; the apply notes record both rules) |
| CR-013, OVAL (D7, D8, O1) | `load` (`internal/source/oval/load.go`) fails with "no affected packages loaded for <family> <release>" when `packagesFor` is 0, after the definitions check and before any `InsertOval`. The floor is per release, since Debian 12 has a definition without packages. `ubuntuConvertToModel` returns a `ubuntuTally` (count and up to `ubuntuMaxExamples` = 3 distinct examples), and `buildUbuntu` logs one `Failed to detect patch status.` warning per file with `File`, `Count` and `Examples` (`TestPackagesFor`, `TestLoadNoPackagesFailsBeforeWrite`, `TestLoadKeepsDefinitionsWithoutPackages`, `TestUbuntuConvertUnknownPhrase`, `TestUbuntuTallyCapsExamples`, `TestBuildUbuntuLogsOnce`) |
| MSRC (D10, O3) | `copyVulnerabilities` and `copySupersedence` (`internal/source/msrc/load.go`) keep `CopyFrom`'s count and return `errNoRecords` ("<file>: no records") on 0, so `pgx.BeginFunc` rolls the transaction back and the earlier rows and recorded commit stay. A supersedence file whose entries all lack successors counts as empty (`TestLoadFailureKeepsRows`: "empty vulnerability file", "supersedence file without successors") |
| CR-030 (D9) | The comment on `feedStep` in `cve/load.go` and the go-cve bump paragraph in `CLAUDE.md` now say that `InsertEuvd`, `InsertCisco`, `InsertPaloalto` and `InsertFortinet` return on an iterator or insert error without `tx.Rollback()` (`db/rdb.go:916`, `:1428`, `:1523`, `:1185` at v0.16.2, rechecked), while `InsertVulncheck` rolls back. The rows survive because the transaction never commits (`TestLoadIteratorErrorKeepsRows`) |

- **Checks run** (`9e7b740`): golangci-lint 0 issues, `make check` (`api/` unchanged), `make test-integration` and strict validation; `cmd/vulnfeed`'s `TestIngestCveFeedFailsExit3` and `TestIngestCpeFeedFailsExit3` pass unchanged. `make e2e` was not run.
- **Apply deviations** (archived design, "Apply notes"): names chosen, the two stamp rules, `nonEmpty` calling `stop` itself on failure, `Examples` joined into one string. No spec behaviour was narrowed or dropped.
- **`CLAUDE.md`:** tasks 2.4 and 5.2 edited the `cpe` and `cve` invariant paragraphs and the go-cve bump line (lines 100, 104, 108). The repo-map rows were not touched.

**The docs as they stand on `master`:**
- **`06-ARCHITECTURE.md`:**
  - **Components table:** the `internal/source/cve` row (line 31) has the mapper and worker-panic text; the `cpe` row (32) ends "a lost commit is a failed load"; the `oval` row (33) ends "an empty load fails before any write"; the `msrc` row (34) ends "a failed load keeps the rows".
  - **`cpe` paragraph** (line 340): the load "fails … when none exists although the fetch returned CPEs"; it knows no short insert and no empty-fetch check.
  - **Consistency** (line 400): the MSRC sentence says "a failed check rolls everything back"; the two sub-bullets (401-402) are about panics. Line 403 is Recovery.
- **`04-DOMAIN-MODEL.md`:** the Commands table rows for `ingest cve`, `cpe`, `oval` and `msrc` (lines 70-73) and the invariant (line 78): "an ingest never deletes data for a source, feed or release it failed to fetch (BR-004)".
- **`02-REQUIREMENTS.md`:** NFR-006 (line 36), "Concurrent ingest and serve" (65) and "Vendor feed missing or frozen" (68).
- **ADR-006 Consequences:** one note, dated 2026-11-26 (line 44).
- **`09-VALIDATION-PLAN.md`:** the header paragraph (line 3) ends with the `bound-serve-database-access` sentence; TEST-009 is line 15 and TEST-011 line 17, whose last sentence is the go-cpe panic caveat.
- **`08-IMPLEMENTATION-ROADMAP.md`:** the last note is `bound-serve-database-access` (from line 116). The `guard-empty-loads` entry at line 77 is only the list of the review's changes.
- **`CLAUDE.md` repo map** (lines 25-29): the `cve`, `cpe`, `oval` and `msrc` rows name loads without their checks.

## Goals / Non-Goals

**Goals:**
- Every doc statement about what a failed ingest keeps, how an empty fetch is handled per source, the CPE commit check, the OVAL empty-load check, the MSRC replace, the `LastFetchedAt` stamp and go-cve's rollback behaviour matches the code on `master`.

**Non-Goals:**
- Restating the requirements. The synced specs (`cve-source`, `cpe-source`, `oval-source`, `msrc-source`) hold them, and the docs point there.
- Re-deciding O1 to O3 (the owner decided all three as recommended on 2026-11-26).
- Documenting the other changes merged on 2026-11-27 (`fix-api-data-edge-cases`, `harden-serve-http`, `harden-deployment-config`, `fix-oval-read-consistency`, `bound-serve-database-access`). Where a row or sentence below also holds their text, only `guard-empty-loads`'s words are added.

## Decisions

### Owner decisions

None. Every item follows from what was built and from O1 to O3, which the archived change records. Two points need a note, and neither is a decision:
- **The BR-004 exception.** For `nvd`, `mitre` and `jvn` the rows are lost on an empty download. That is O2 (a), decided by the owner, so the docs record it as the exception it is rather than leave "old rows kept" without qualification. BR-004's own text and its test column are not changed: they speak of a release that becomes unavailable, and every other source and feed still keeps its rows.
- **The ADR-006 note** follows the convention of earlier `sync-docs-*` changes: an implementation note on an ADR without a Status change (`sync-docs-harden-ingest-runs` D5, `sync-docs-bound-serve-database-access` D6).

### D1. `06`, Components table: four failure cells appended

Each row keeps its column count; text is appended to the last cell, never rewritten, except for the `oval` cell's one clause.
- **`internal/source/cve`:** append "; ingest: an empty load fails, before any write for the iterator and slice feeds and after it for `nvd`, `mitre` and `jvn` (`guard-empty-loads` D4, D5)".
- **`internal/source/cpe`:** append "; an empty fetch fails before any write, and a short insert is a failed load (`guard-empty-loads` D2, D3)".
- **`internal/source/oval`:** "an empty load fails before any write" becomes "an empty load, or a release whose definitions name no affected package, fails before any write (`guard-empty-loads` D7)".
- **`internal/source/msrc`:** append "; a file that stores no record fails the load (`guard-empty-loads` D10)".

### D2. `06`, the `cpe` commit-check paragraph

In "Database setup" (line 340), the sentence on the check is split in two and extended:
- the "not committed" failure stays tied to a surviving earlier row;
- an insert that leaves none, or for `nvd` and `vuls` fewer than were fetched, fails with "inserted X of Y CPEs"; `jvn` fails on none only, because its count was never measured;
- `fetchStep` first refuses a fetch with no CPE ("no CPEs fetched"), because `InsertCpes` deletes the feed's rows before it inserts.

The citation list gains `TestLoadDetectsShortInsert`, `TestFetchStepEmptyFails`, `TestLoadEmptyFetchKeepsRows` and `guard-empty-loads` D2, D3.

### D3. `06`, "Consistency": one sentence and a new bullet

- **MSRC sentence:** "a failed check rolls everything back" gains ", and a file that stores no record fails the load the same way (`guard-empty-loads` D10)".
- **New top-level bullet "Empty loads"** after the Consistency bullet and its two panic sub-bullets, before Recovery. It carries:
  - the rule: a load that leaves its feed with no record fails and the item is `unavailable`; every `Insert*` and `InsertCpes` deletes first, so an empty input would commit an empty feed; a first load that yields nothing fails too (D1);
  - one sub-bullet per module: `cpe` (D2, D3), `cve` (the peek for the iterator and slice feeds, D4; the post-load count for `nvd`, `mitre` and `jvn`, whose rows are already deleted by then, so the status is truthful and the rows are lost, O2, D5), `oval` (the package floor per release, D7; the counted Ubuntu phrases and one warning per file, which a partial phrase change survives with the count visible, D8, O1) and `msrc` (D10);
  - the stamp rule (D6): a check that fails after a commit still stamps `fetch_meta.LastFetchedAt`, so `serve`'s list caches rebuild, while a failed or empty fetch, an insert error and a lost commit do not;
  - the CR-030 correction (D9): four go-cve inserts return on a mid-stream error without rolling back, so their earlier rows survive because the transaction never commits and PostgreSQL rolls it back when `ingest` exits; peeking means the empty-fetch path never opens it. This is the same outcome the panic sub-bullet records for goval's `InsertOval`.
- **The two panic sub-bullets stay.** They are about panics, which `guard-empty-loads` did not examine for go-cve's four inserts. The new bullet says only what the archived design verified (an error return). Whether a panic in those four behaves like goval's is UNVERIFIED here and is not claimed.

### D4. `04`, Commands table and invariant

Failure cells (lines 70-73), appended:
- **`ingest cve`:** "A fetch that yields nothing fails before the insert for `vulncheck`, `euvd`, `cisco`, `paloalto` and `fortinet`, so their rows stay. For `nvd`, `mitre` and `jvn`, an empty download commits an empty feed inside upstream's insert; the post-load count fails the item, so the status is `unavailable` and the rows are lost (`guard-empty-loads` D4, D5, O2)".
- **`ingest cpe`:** "Same as above" gains "A fetch with no CPE fails before `InsertCpes`, so the rows stay. An insert that stores none, or for `nvd` and `vuls` fewer than were fetched, fails with \"inserted X of Y CPEs\" (`guard-empty-loads` D2, D3)".
- **`ingest oval`:** after the sentence on a load that stores no definition: "So does a load whose definitions name no affected package, checked per release (`guard-empty-loads` D7)".
- **`ingest msrc`:** "Same as above; the whole feed is the one item" gains "; a file that stores no record fails the load and the transaction rolls back (`guard-empty-loads` D10)".

The invariant gains: "The one exception is `nvd`, `mitre` and `jvn`, which download inside upstream's transaction: an empty download there replaces the feed's rows with nothing and is flagged `unavailable` (`guard-empty-loads` O2)."

### D5. `02`

- **NFR-006 measure:** after "a panic in a load counts as a failed item (`harden-ingest-runs` D3)" add "; so does an empty load (`guard-empty-loads`)". The row keeps its column count.
- **"Concurrent ingest and serve":**
  - after "Readers therefore see either old or new data." (go-cve): the CR-030 correction, naming the four inserts and `InsertVulncheck`'s rollback;
  - after the go-cpe sentence on the commit check: the empty-fetch refusal and the short-insert failure;
  - after the MSRC sentence: "A file that stores no record fails the load inside that transaction, so the rows stay".
- **"Vendor feed missing or frozen":** appended: an empty fetch is a missing feed. Where our code sees the fetch before the write the rows stay; for `nvd`, `mitre` and `jvn` the status is truthful and the rows are lost until the next good load (O2).

### D6. ADR-006

After the 2026-11-26 note in Consequences, add one note dated 2026-11-27 (`guard-empty-loads` D1, O2): an empty fetch is a skip-and-flag case; the rows are kept wherever our code sees the fetch before the write; for `nvd`, `mitre` and `jvn` they are deleted before the download proves empty, so only the flag is set, which the owner accepted; a first load that yields nothing fails too (`06-ARCHITECTURE.md`, Consistency). The decision, the options and the Status are unchanged.

### D7. `09` and `08`

- **`09` header:** before the sentence on the CI-typed tests, add one sentence: `guard-empty-loads` (2026-11-27; review findings CR-002, CR-013, CR-030 and CR-035) added empty-load cases to TEST-011 for all four sources and extended TEST-009 with the Ubuntu tally; lint, `make check`, `make test-integration` and strict validation passed, and `make e2e` was not run for it.
- **TEST-011 status:** a new sentence before "Caveat:", listing the cases with their test names (the CPE, CVE, OVAL and MSRC tests in Context) and noting that the exit-code tests pass unchanged.
- **TEST-009 status:** appended: the converter's tally and the one warning per file (`TestUbuntuConvertUnknownPhrase`, `TestUbuntuTallyCapsExamples`, `TestBuildUbuntuLogsOnce`); the goldens are unchanged, and `TestUbuntuPortMatchesUpstream` still holds because it hashes goval's code, not the port's.
- **`08`:** "Update 2026-11-27, `guard-empty-loads`" after the `bound-serve-database-access` note, in the same shape: what is fixed (CR-002, CR-013, CR-030, CR-035), the owner's decisions (O1 to O3), no OpenAPI change, `make e2e` not run, no gate moves. The entry names no "next".

### D8. `CLAUDE.md`: the four repo-map rows

- **`internal/source/cve/`:** "per-feed loads" becomes "per-feed loads with the empty-load checks (`load.go`)".
- **`internal/source/cpe/`:** "per-feed loads with the commit check (`load.go`)" becomes "per-feed loads with the empty-fetch and commit checks (`load.go`)".
- **`internal/source/oval/`:** "The shared load with the empty-load check (`load.go`)" becomes "The shared load with the empty-load and package-floor checks (`load.go`)".
- **`internal/source/msrc/`:** "a one-transaction DELETE plus COPY replace that skips an unchanged commit (`load.go`)" gains "and fails on a file with no record".

The invariant paragraphs and the bump checklist stay as tasks 2.4 and 5.2 wrote them.

### Items checked that need no change

- **`01`, `03`, `05`, `07`, `10`:** nothing they state changed, and no Q is touched. `03`'s NFR-006 scenario (a missing RHEL 8 file keeps its rows) still holds.
- **`README.md`:** its status paragraph names no hardening change.
- **FR-001 to FR-010, BR-004's text, CON-003:** unchanged; the behaviour refines FR-010, NFR-006 and ADR-006 on the ingest side only.
- **`02` assumptions:** A-005 (anonymous GHCR reads) is unaffected, and no assumption's status moved.
- **TEST-019, TEST-021, TEST-016:** no figure changed, and the new checks add one `COUNT(*)` per CVE load, which is negligible next to the load.
- **TEST-010, TEST-021:** modules still import no other module, and no new upstream coupling was added: the new calls are the exported `Count*` and `CopyFrom`'s own result.
- **The diagrams:** `ingest-flow.mmd` shows the general keep-old-rows outcome; the three-feed exception is written in 04, 06 and ADR-006, and the node would need a sub-branch for one case of one source.
- **`openspec/config.yaml`:** its context states no empty-load rule and no go-cve rollback claim.
- **The OpenAPI contract:** unchanged; `lastError` texts change, its type does not.
- **The archived `add-cve-module` design (its wrong rollback claim):** an archived change is not edited. `02` and `06` carry the correction.
- **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

### ADR check

- **ADR-006** gains a note only. Its decision ("skip and flag per feed or release, keeping the old data") holds; the note records the one case where our code cannot keep the rows (O2), which the archived design already weighed.
- **ADR-001** (embed upstream; bounded read couplings) is unchanged: the CVE checks call exported `Count*`, the CPE count reuses the commit check's existing reads, and the OVAL and MSRC checks read in-memory or `CopyFrom` results.
- **ADR-002, ADR-003, ADR-004, ADR-005, ADR-008:** unchanged. The API and the schemas do not change.
- **ADR-007:** pins unchanged.

No decision or Status changes.

### Sources

- The archived change's design (D1 to D10, O1 to O3, Risks, Apply notes) and tasks.
- Its commits and the archive commit `4b3bf9d`.
- The code on `master`: `internal/source/cve/load.go`, `internal/source/cpe/load.go`, `internal/source/oval/{load.go,ubuntu.go,glue_ubuntu.go}`, `internal/source/msrc/load.go`, and their unit and integration tests (the names above were each found with `grep -rn 'func <Test>('`).
- go-cve-dictionary v0.16.2 in the module cache: `db/rdb.go` lines 916, 1428, 1523 and 1185 (error returns without `tx.Rollback()`), and `InsertVulncheck`'s `tx.Rollback()` calls (lines 1071 to 1106).

## Risks / Trade-offs

- **[Siblings edit the same text.]** `fix-oval-read-consistency` and `fix-api-data-edge-cases` have follow-ups that touch the `oval` and `cpe` rows, the 04 Commands rows, the 08 notes and the 09 header and TEST rows. → Each edit here appends to a cell or adds a sentence rather than rewriting, and whichever follow-up merges later rebases.
- **[The "Empty loads" bullet repeats facts that the rows and 04 state in shorter form.]** → The rows and 04 name the case in one clause each and point to `guard-empty-loads` design IDs. 06's bullet is the one place that gives the mechanism, so a later change edits one paragraph.
- **[The panic sub-bullets in Consistency say "two upstream inserts".]** The four go-cve inserts without a rollback may belong with goval's `InsertOval` there. → Not claimed: the archived design verified an error return only (D3 above, UNVERIFIED for panics). A later review can widen the sub-bullet.

## Migration Plan

None: documentation only.

## Open Questions

None. No Q ID is touched, and no new question arises.
