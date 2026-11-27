# Design

## Context

See `proposal.md` (Why; review findings CR-002, CR-013, CR-030, CR-035). The code is `master` `d215b2c`. Upstream code was read at the pinned tags in the Go module cache (`go list -m`): go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0, goval-dictionary v0.15.3.

**CVE loads** (`internal/source/cve/load.go`)
- `feedSteps` (`load.go:26-75`) maps each feed to a step. `loadWith` (`:98-136`) runs `NewDB`, `GetFetchMeta`, the `OutDated` check, `UpsertFetchMeta`, the step, then stamps `LastFetchedAt`. Tests replace steps through `WithLoadSteps` (`source.go:49`) or `withSteps`, and `loadWith` runs around them too (`source.go:104-109`).
- **Fetch first, then insert:** `vulncheck`, `euvd`, `cisco` and `paloalto` get an `iter.Seq2[models.X, error]` from `fetcher/<feed>.FetchConvert`, and `fortinet` a `[]models.Fortinet` (`fetcher/fortinet/fortinet.go:22`). The iterators are lazy. `vulncheck` downloads in `FetchConvert`, then walks `*.json` while yielding and removes the directory when the walk ends (`fetcher/vulncheck/vulncheck.go:22-71`). An empty or renamed artifact therefore yields nothing, with no error.
- **Fetch inside the insert:** `InsertNvd`, `InsertMitre` and `InsertJvn` begin a transaction, delete the feed's tables, then download and insert (`db/rdb.go:956-1009`, `:1227-1280`, `:754-812`).
- **Every `Insert*` deletes first:** each deletes the feed's tables inside its transaction before it reads the first record (for example `InsertEuvd`, `db/rdb.go:908-912`). An empty input therefore commits an empty feed.
- **CR-030, confirmed at v0.16.2:** `InsertEuvd` (`db/rdb.go:916`, `:920`), `InsertPaloalto` (`:1428`, `:1432`), `InsertCisco` (`:1523`, `:1527`, `:1536`) and `InsertFortinet` (`:1185`, `:1194`) return on an iterator or insert error without `tx.Rollback()`. `InsertVulncheck` rolls back (`:1091`, `:1096`, `:1106`). The deletes stay uncommitted on a connection that is idle in transaction. `CloseDB` does not close a connection that a transaction holds (`database/sql` `DB.Close` closes free connections only), so the rows survive until the process exits and PostgreSQL rolls the transaction back. The comment at `load.go:17-20` and `add-cve-module` design (line 90, "every `Insert*` rolls back on error") are wrong.
- **Counts:** `db.DB` has `CountNvd`, `CountVulncheck`, `CountEuvd`, `CountCisco`, `CountPaloalto`, `CountMitre`, `CountFortinet` and `CountJvn` (`db/db.go:51-58`). Each counts the feed's parent table through the driver's connection, for example `CountNvd` (`db/rdb.go:947-953`).

**CPE loads** (`internal/source/cpe/load.go`)
- `fetchStep` (`load.go:50-67`) fetches the whole feed, counts every CPE string, current and deprecated, and calls `InsertCpes` even when the count is 0.
- `InsertCpes` deletes every row of the fetch type, inserts in chunks and ignores `Commit`'s result (`db/rdb.go:293-363`, commit at `:304`).
- `checkCommitted` (`load.go:108-126`) reads `max(id)` before the step and, after it, this fetch type's row count and the rows at or below that maximum. It fails on `old > 0 || (total == 0 && fetched > 0)` with `errNotCommitted`, "the new CPEs were not committed: the earlier rows are still in place" (`:81`). With `fetched == 0` the empty feed passes, and `load_integration_test.go:218-222` asserts this.
- `ConvertToModels` reads one result per `FetchedCPE` (`models/models.go:124-130`), whatever the number of CPE strings in it, and drops failed unbinds. The `nvd` and `jvn` fetchers put one CPE in each `FetchedCPE` (`fetcher/nvd/nvd.go:52-63`, `fetcher/jvn/jvn.go:59-63`). `vuls` puts a title's unique CPEs together (`fetcher/vuls/vuls.go:31-35`), so a repeated title would drop CPEs (`add-cpe-module` Risks, "vuls titles repeated").
- **Measured, 2026-11-25** (`add-cpe-module` `measurements.md`): `nvd` fetched 2,117,728 CPE strings and stored 2,014,993 current plus 102,735 deprecated rows, which is exactly 2,117,728. `vuls` fetched 506 and stored 506. `jvn` has never been measured.

**OVAL loads** (`internal/source/oval/load.go`, `ubuntu.go`)
- After `build` and before any `InsertOval`, `definitionsFor` (`load.go:93-104`) counts the definitions for the item's release, service packs included. With none, the load fails with `no definitions loaded for <family> <release>` (`:76-78`; `add-oval-module` D6).
- The ported Ubuntu converter's `walkUbuntuCriterion` (`ubuntu.go:193-234`) logs `Failed to detect patch status.` once per unrecognised criterion and yields no package for it (`:223-225`). Under O8 that was 947,580 jammy criteria.
- `TestUbuntuPortMatchesUpstream` (`ubuntu_port_test.go:32`) hashes goval's declarations, not ours, so changing the port does not break it. The port's header (`ubuntu.go:7-25`) lists every change from upstream.
- **Build goldens** (`testdata/build/*.golden.json`): every release of every family has packages. Debian 12 has one definition without packages among five, so a per-definition rule would be wrong.

**MSRC loads** (`internal/source/msrc/load.go`, `decode.go`), added to the scope by O3
- `replace` (`load.go:102-135`) deletes both tables, then streams each file through `CopyFrom` inside one `pgx.BeginFunc` transaction, and ignores the row counts that `CopyFrom` returns (`:140-163`, `:165-185`).
- `newRecords` accepts any JSON array (`decode.go:28-39`), including `[]`. `newSupersedences` skips entries that have no successor (`:109-111`).
- An empty vulnerability array therefore commits an empty source, recorded `ok`: the same gap as CR-002. Measured on 2026-11-26: 40,496 vulnerabilities and 8,086 supersedence entries (`add-msrc-module` `measurements.md`).

**Caches:** `cve` and `cpe` list caches drop their entries when `fetch_meta.LastFetchedAt` changes (`internal/cache/lists.go:17`, `:35`). The `pagination` spec, "Lists follow the latest load", requires the next request to reflect any change an ingest made.

## Goals / Non-Goals

**Goals:**
- A fetch that yields nothing never replaces a CVE, CPE, OVAL or MSRC feed's data, wherever our code sees the fetch before the write.
- Where upstream fetches inside its own transaction, the status is truthful: a feed left empty is `unavailable`.
- A CPE insert that stores fewer rows than were fetched is reported, with both counts.
- The record of upstream's rollback behaviour is correct (CR-030).

**Non-Goals:**
- Keeping `nvd`, `mitre` or `jvn` rows when their download is empty (proposal, out of scope; see O2).
- Thresholds beyond "zero" and "fewer than fetched" (proposal, out of scope; see O1 for the Ubuntu phrase share).
- CR-034's CPE stamp rule (`fix-api-data-edge-cases`).
- Any upstream change.

## Decisions

### Owner decisions

Already decided (2026-11-26, recorded in `proposal.md`):
- "Empty loads fail" is adopted for `cve` and `cpe`, as `add-oval-module` D6 did for `oval`. The `cpe-source` wording "replace … with the feed's current content" changes accordingly (delta spec, and the same wording in `cve-source`).

Raised here and decided by the owner on 2026-11-26, all three as recommended:

- **O1. CR-013: how the OVAL check catches a Canonical phrase change.** Decided: (a), a package floor per release plus a counted unrecognised-phrase warning once per file (D7, D8).
  - **(a) Package floor plus a counted warning.** A release whose definitions name no affected package fails before any write (D7). Unrecognised phrases are counted, and one warning per file gives the count and examples (D8). This catches the O8 failure, where 0 of 947,580 criteria matched. A partial change, such as only the "fixed" phrase changing, still loads; the warning shows it, but the status stays `ok`.
  - **(b) Threshold on the share of unrecognised criteria**, counted in the converter. For example, fail when more than X % of a file's criteria are unrecognised. This catches partial changes too. X has no evidence behind it: how many criteria the current feeds leave unrecognised after the O8 port was not measured (UNVERIFIED). It is also the kind of heuristic the proposal lists as out of scope.
  - **(c) Both** (a) and (b).
  - **Why (a):** it extends D6's zero rule with no tuning value, and it matches the proposal's scope line. The count in the warning makes a partial change visible in the ingest log, and TEST-009's Ubuntu goldens also show a phrasing change at a goval bump. (b) can be added later on top of the same counter, once a real share has been measured.
- **O2. `nvd`, `mitre` and `jvn`: confirm "truthful status only".** Decided: (a). `CountNvd`, `CountMitre` and `CountJvn` run after the load, and zero fails the item; the rows are lost (D5).
  - The proposal keeps their data loss out of scope because saving it "would need an upstream change". That premise is not quite right: two routes exist without one.
  - **(a) As proposed:** count after the load (D5). The status is truthful, the rows are lost.
  - **(b) Pre-flight fetch:** call the exported `fetcher/nvd.Fetch` and `Convert` (`fetcher/nvd/nvd.go:24`, `:33`), `fetcher/mitre.Fetch` and `Convert` (`fetcher/mitre/mitre.go:28`, `:97`) or `fetcher/jvn.FetchConvert` (`fetcher/jvn/jvn.go:75`) first, and skip the insert when they yield nothing. Every load then downloads twice: the five GHCR artifacts are about 2.7 GB compressed plus 209 MiB for MITRE (`add-cve-module` `measurements.md`), and NVD's insert already takes 4 min 51 s. It is also not a guarantee, because the second download inside `Insert*` can differ from the first.
  - **(c) Port the three insert bodies** so the fetch runs before the transaction, as `oval` ports goval's command glue. Our code would then delete and insert upstream's tables itself: a new write coupling beyond ADR-001's bounded read couplings, with port hash tests to maintain. That deserves its own change.
  - **Why (a):** it is the scope the owner approved. The status becomes truthful at no cost. (b) doubles the largest downloads for a partial guard, and (c) is a separate design decision. Either can follow in a later change.
- **O3. MSRC has the same gap; include it here?** Decided: (a). The load fails when either file stores 0 records, inside MSRC's own transaction (D10). `proposal.md` now lists `msrc-source` and `internal/source/msrc/load.go`.
  - The proposal names `cve`, `cpe` and `oval` only, and the review did not report MSRC. But an empty array in either MSRC file commits an empty source and records `ok` (Context).
  - **(a) Include it:** the fourth capability, `msrc-source`, gains "An empty MSRC file fails the load" (delta spec written on this default), and D10 below. The check runs inside MSRC's own transaction, so the rows are fully kept. It is about ten lines plus one integration test.
  - **(b) Leave it to a follow-up change.** This change keeps the proposal's three capabilities. The MSRC delta spec and D10 are then dropped.
  - **Why (a):** it is the same rule the owner adopted on 2026-11-26, with the full keep-the-rows guarantee and no upstream involved, and it closes the rule across all four sources. The cost is one more file shared with siblings: `msrc/load.go` with `fix-api-data-edge-cases` (CR-036, which changes `Load`'s skip rule, not `replace`). `proposal.md` was updated accordingly on 2026-11-26.

### D1. One rule: a load must leave the feed non-empty, checked as early as our code can see it

- **Before the write, where our code holds the fetch result:** CPE (D2), the CVE iterator and slice feeds (D4) and OVAL (D7). The feed keeps its rows, and the item is `unavailable` (ADR-006, BR-004). MSRC checks inside its own transaction (D10, O3), with the same result.
- **After the write, where upstream fetches inside its insert:** the CVE count (D5). The status is truthful, but the rows are lost (O2).
- The rule also fails a first load whose fetch is empty. A feed that has never loaded and then loads nothing gets an error instead of an `ok` with no data. This follows from "empty loads fail". `oval` already does this today (D6 fails `oracle/8.9` whether or not it loaded before).
- **Error texts** name the feed (or the family and release) and never the DSN. `ingest` redacts recorded errors as before (`add-ingest-framework` D12, "Errors"; `internal/ingest/redact.go`).

### D2. CPE: an empty fetch fails before `InsertCpes`

`fetchStep` already computes `n` (`load.go:56-61`). When `n == 0`, it returns `errNoCPEs` ("no CPEs fetched") without calling `InsertCpes`, so the step fails, `loadWith` returns before the commit check, and nothing is deleted.
- **Owner:** `cpe` module, ingest role. **Upstream calls:** none new.
- **Test seam:** tests replace whole steps (`WithLoadSteps`), so the check sits in `fetchStep`, and the tests build `fetchStep` with a fake fetcher. `TestFetchStepEmptyFails` uses a fake `cpedb.DB` (the interface embedded, `InsertCpes` recorded) to show that `InsertCpes` is never called. The integration test `TestLoadEmptyFetchKeepsRows` runs `fetchStep(emptyFetcher, models.NVD)` over earlier `nvd` rows.
- **Alternative:** checking `fetched == 0` in `loadWith`, after the step. That is too late, because `InsertCpes` has already committed. Rejected.

### D3. CPE: the commit check compares counts (CR-035)

`checkCommitted` keeps its query and decides in this order:
1. `old > 0`: `errNotCommitted`, as today. The earlier rows are in place, so its text stays true.
2. `total < fetched` for `nvd` and `vuls`, or `total == 0` for any feed (`fetched > 0` always holds after D2): a `shortInsertError` with "inserted X of Y CPEs". It no longer claims that the earlier rows are still in place. `old == 0` means the earlier rows of this fetch type are gone, or there were none.
3. Otherwise: success.
- **Why the exact check covers only `nvd` and `vuls`:** both were measured equal on real data (Context). `jvn` is off by default and has never been measured. Its 2.2 URIs go through `naming.UnbindURI`, and whether every JVN URI unbinds is UNVERIFIED. An exact check could then fail every `jvn` load, so `jvn` gets only the zero rule. The proposal names `nvd` and `vuls` for the same reason.
- **The cache:** a short insert has committed new data, so D6 stamps `LastFetchedAt` before the error is returned.
- **Tests:** `TestLoadDetectsShortInsert`, with steps that report more CPEs than they insert (3 reported, 2 inserted, for `vuls`; 2 reported, 0 inserted, for `jvn`). `TestLoadDetectsUncommittedInsert` keeps its two cases. Its "over an empty table" case (a step reporting 1 and writing nothing) now gets "inserted 0 of 1 CPEs", because over an empty table a lost commit and a dropped row look the same. Its "reloads pass" case loses the empty reload, which D2 now refuses; `TestLoadEmptyFetchKeepsRows` covers that.
- **Alternative:** comparing with the count before the load. A feed may shrink legitimately, so this was rejected.

### D4. CVE iterator and slice feeds: peek before the insert

- **`fortinet`:** if `len(advs) == 0`, fail with "no fortinet records fetched" before `InsertFortinet`.
- **`vulncheck`, `euvd`, `cisco`, `paloalto`:** a generic helper in `load.go`, `nonEmpty[T any](feed string, seq iter.Seq2[T, error]) (iter.Seq2[T, error], func(), error)`.
  - It pulls the first pair with `iter.Pull2` (Go 1.23+, the module is on go 1.27, `go.mod:3`).
  - When the sequence is empty, it returns "no <feed> records fetched". When the first pair carries an error, it returns that error as a fetch error. Either way upstream's insert is never called.
  - Otherwise it returns a sequence that yields the first pair and then the rest from `next`. The step defers `stop`, so the fetcher's own clean-up runs (for example `vulncheck`'s deferred `os.RemoveAll`) even when the insert stops early.
  - Upstream ranges over the sequence on its own goroutine, so `next` is never called concurrently (an `iter.Pull2` requirement). A panic in the fetcher's iterator comes back out of `next` (`iter.Pull2`'s documented behaviour), so `harden-ingest-runs`' item-level recover still sees it.
- **Owner:** `cve` module, ingest role. **Upstream calls:** the same `FetchConvert` and `Insert*` as today.
- **Alternative (the proposal's wording):** count the yields and yield an error at the end of an empty sequence. That calls `Insert*`, which opens a transaction and deletes the feed's rows first. For `euvd`, `cisco` and `paloalto` the transaction then stays open with row locks until `ingest` exits (CR-030), and only `vulncheck` rolls back. The outcome in the specs is the same, but peeking never opens the transaction, so it does not depend on CR-030's behaviour at all. Recorded here, not raised: the proposal's outcome is kept, and only the mechanism differs.
- **Tests:** `TestNonEmpty` (unit: empty, first error, one pair, many pairs, early stop calls the iterator's clean-up). `TestLoadEmptyFetchKeepsRows` (integration: real `InsertPaloalto` and `InsertFortinet` behind empty inputs over earlier rows; rows unchanged, error names the feed).

### D5. CVE: every load is followed by a count; zero fails

After the step succeeds, `loadWith` calls the feed's `Count*` (D-table below) through the same driver. With 0 rows, it fails with "<feed> holds no records after the load".
- It is the only check for `nvd`, `mitre` and `jvn`, and a backstop for the other five.
- It lives in `loadWith`, keyed by feed, so it runs for test steps as well.
- `CountNvd` counts `nvds`, about 412,728 rows (`add-cve-module` `measurements.md`). One `COUNT(*)` per load is negligible next to the load itself.

| Feed | Count |
|---|---|
| `nvd` | `CountNvd` |
| `vulncheck` | `CountVulncheck` |
| `euvd` | `CountEuvd` |
| `cisco` | `CountCisco` |
| `paloalto` | `CountPaloalto` |
| `mitre` | `CountMitre` |
| `fortinet` | `CountFortinet` |
| `jvn` | `CountJvn` |

- **Owner:** `cve` module, ingest role. **Upstream calls:** `db.DB.Count*` (`db/db.go:51-58`, v0.16.2).
- **Alternative:** our own `SELECT COUNT(*)` with table names from upstream's models, as `ids.go` does for serve. Upstream already exports the counts, so no new coupling is needed. Rejected.
- **Alternative:** fail only when the count dropped to 0 from above 0 (the review's wording). D1 covers why a first empty load fails too.
- **Test:** `TestLoadEmptyAfterInsertFails`. The real `InsertNvd`, `InsertMitre` and `InsertJvn` download inside their transaction and cannot run without the network. The test instead replaces the `fortinet` step with `drv.InsertFortinet(nil)`: a real upstream delete-and-commit of an empty feed, as the three in-insert feeds do on an empty download. Replaced steps skip D4, so only D5 can catch it. The test runs over earlier rows and checks the error, that `CountFortinet` is 0, and that `LastFetchedAt` moved (D6).

### D6. A failed check after a commit still stamps `LastFetchedAt`

When the data has changed but the item fails, `loadWith` stamps `fetch_meta.LastFetchedAt` (`UpsertFetchMeta`, as on success) before returning the check's error. That is D5's zero count, and D3's short insert with `old == 0`.
- **Why:** the `cve` and `cpe` list caches follow `LastFetchedAt` (Context). Today these loads are recorded `ok` and stamped, so `serve` rebuilds its lists. Without the stamp, this change would leave `serve` listing IDs and pairs that are no longer stored until the next successful load, against the `pagination` requirement "Lists follow the latest load".
- `LastFetchedAt` is upstream's metadata and our cache key only. `/v1/sources` reads `meta.source_status`, which the framework writes from the item's error, so the status stays `unavailable`.
- A stamp error is joined to the check's error.
- **Not stamped:** a failed fetch, an empty fetch (D2, D4), an insert error, and `errNotCommitted`. The data is unchanged in each case, as today (`TestLoadDetectsUncommittedInsert` asserts this).
- **Overlap:** `fix-api-data-edge-cases` (CR-034) changes the CPE stamp rule itself, to include `max(id)`. The two compose: either makes the CPE cache follow a committed short insert.

### D7. OVAL: a package floor next to D6 (O1 a)

`load` gains `packagesFor(f, rel, roots)`. It sums `len(d.AffectedPacks)` (`models/models.go:44`, v0.15.3) over the same roots `definitionsFor` selects. After the definitions check, a zero sum fails with "no affected packages loaded for <family> <release>", before any `InsertOval`.
- **Every family:** the floor is per release, and every release in the build goldens has packages. It is not per definition, because Debian legitimately has definitions without packages (Context).
- **Owner:** `oval` module, ingest role. **Upstream calls:** none new.
- **Tests:**
  - `TestPackagesFor` (unit, beside `TestDefinitionsFor`, with service-pack roots);
  - `TestLoadNoPackagesFailsBeforeWrite` (integration). An Ubuntu 24.04 sample whose criterion comments are rewritten to an unknown phrase fails over a loaded `ubuntu/24.04`, and the stored definitions are unchanged;
  - `TestLoadEmptyFailsBeforeWrite` unchanged.

### D8. OVAL: unknown Ubuntu phrases are counted, and logged once per file

- `walkUbuntuCriterion` stops logging. It records each unrecognised comment in a small tally (`count`, up to 3 distinct examples) passed down from `ubuntuConvertToModel`. That function returns the tally beside the definitions.
- `buildUbuntu` (`glue_ubuntu.go:17-46`) logs one `log15.Warn("Failed to detect patch status.", "File", …, "Count", n, "Examples", …)` per file when `n > 0`. The message is upstream's, so a log search for it still matches.
- The port's header gains this as a listed change from upstream. `TestUbuntuPortMatchesUpstream` is unaffected.
- **Under O1 (b) or (c),** the same tally would also fail the build above the threshold.
- **Tests:** `TestUbuntuConvertUnknownPhrase` (two unknown criteria give no package and a tally of 2 with the phrase as an example). `TestBuildUbuntuLogsOnce` captures log15's root handler, as `cve/driver_test.go:101` and `cmd/vulnfeed/upstreamlog_test.go` already set it, and restores it.

### D9. CR-030: the record is corrected; the behaviour is pinned by outcome

- **`load.go:17-20`:** the comment states that upstream deletes and inserts in one transaction, and that four `Insert*` return without rolling back on a mid-stream error. Their earlier rows survive because the transaction never commits, and PostgreSQL rolls it back when `ingest` exits.
- **`CLAUDE.md`:** the go-cve bump checklist gains a line. It names the four functions and the tests that pin the outcome. `CLAUDE.md` is not under `docs/`, so this change updates it, as `add-cpe-module` and `lift-shared-module-code` did.
- **Test:** `TestLoadIteratorErrorKeepsRows`. An `euvd` step whose iterator yields one record, then an error, over earlier rows: the load fails and `CountEuvd` still sees the earlier rows. It must be the test's last load of `euvd`, because the open transaction keeps its row locks. The test pins the outcome, so a bump that adds the rollback still passes.
- **Doc updates:** listed below for `sync-docs-guard-empty-loads`.

### D10. MSRC: each file must store at least one record (O3 a)

`copyVulnerabilities` and `copySupersedence` keep the `int64` that `tx.CopyFrom` returns (pgx v5.13.0, `go doc github.com/jackc/pgx/v5.Tx`). When it is 0, they return "<file>: no records". `pgx.BeginFunc` then rolls back the deletes, so the earlier rows and `load_meta`'s commit stay. The `LoadedVersioner` hook keeps the recorded commit on failure, as for any other MSRC failure (`add-msrc-module` O6).
- **Counted after the checks:** for the supersedence file the rule counts kept entries, so a file whose entries all lack successors also fails. That matches the spec scenario: such a file carries no supersedence.
- **Owner:** `msrc` module, ingest role. **Upstream calls:** none (MSRC has no upstream driver).
- **Test:** `TestLoadFailureKeepsRows` gains two cases: an empty vulnerability array, and a supersedence file with no successors. Each keeps the earlier rows and names its file. The cases use `msrctest`'s fake upstream, as the existing ones do.

### ADR and invariant check

- **ADR-006 and BR-004:** strengthened. An empty fetch is now a skip-and-flag case, and the earlier rows are kept wherever our code sees the fetch. For `nvd`, `mitre` and `jvn` the rows cannot be kept (O2), but the flag is now set.
- **ADR-001:** no new upstream coupling. The new calls are the exported `Count*`. The CPE count reuses `checkCommitted`'s existing reads of `id` and `fetch_type`. The OVAL checks read our in-memory roots. The MSRC check reads `CopyFrom`'s own result.
- **ADR-007:** pins unchanged.
- **Invariants:**
  - `serve` is untouched. Upstream globals are unchanged.
  - Modules still import no other module. The helper `nonEmpty` lives in `cve`, the only module with iterators.
  - Only `ingest` writes.
- **DB roles:** every new read runs as the ingest role, inside `ingest`.
- **OpenAPI:** none. `lastError` texts change, and its type does not.

### Sources

- go-cve-dictionary v0.16.2: `db/db.go:43-58`, `db/rdb.go` (lines above), `db/util.go:12-45` (`chunk`), `fetcher/*/` (`FetchConvert` signatures).
- go-cpe-dictionary v0.10.0: `db/rdb.go:293-363`, `models/models.go:77-132`, `fetcher/{nvd,vuls,jvn}`.
- goval-dictionary v0.15.3: `models/models.go:44`.
- `go doc iter.Pull2` and `$GOROOT/src/iter/iter.go:259-260` (panics propagate), with the go1.27.4 toolchain from `go.mod`.
- `add-cpe-module` and `add-cve-module` `measurements.md`.

## Risks / Trade-offs

- **[`nvd`, `mitre` and `jvn` still lose their rows on an empty download.]** → The status is now `unavailable` with a clear error, and `serve`'s lists follow the stored data (D6). Recovery is the next good load. O2 records the routes that would keep the rows.
- **[A partial Canonical phrase change still records `ok`.]** → Under O1 (a), the per-file warning carries the count. TEST-009's goldens and TEST-019's manual counts are the other guards.
- **[The exact CPE count could fail every `nvd` load if go-cpe starts dropping rows.]** → This is intended (CR-035). The error gives both counts, and the earlier measurement shows equality today.
- **[`TestLoadIteratorErrorKeepsRows` leaves a transaction open until the test's container ends.]** → It is the test's last load of that feed, and the container is per test (`dbtest.Start`).
- **[Shared files with sibling changes planned in parallel]:**
  - `internal/source/cpe/load.go` with `fix-api-data-edge-cases` (CR-034, the stamp, same `loadWith`/`checkCommitted` region; see D6);
  - `internal/source/cve/load.go` and `internal/source/{cpe,oval}/load.go` with `harden-ingest-runs` (CR-004's recover wraps `Source.Load`; CR-054's version-on-failure applies to the new failure kinds too) and `harden-ingest-fetch` (its watchdog fails items the same way);
  - `internal/source/msrc/load.go` with `fix-api-data-edge-cases` (CR-036 changes `Load`'s skip rule and `load_meta`; D10 changes `copyVulnerabilities` and `copySupersedence`), and `msrc` with `harden-ingest-fetch` (CR-010's per-record budget in `decode.go`).

  → Each change stays in its own functions. Whichever lands second rebases, and `make test-integration` covers the merged result.
- **[`TestLoadDetectsUncommittedInsert` changes expectations (D3).]** → The change is listed in tasks and follows from the specs.

## Migration Plan

None. The next `ingest` applies the new checks, and no data or schema changes. Rollback is reverting the change's commits.

## Open Questions

- No Q ID is touched (Q-002's exit codes are unchanged: an empty load is one more failed item).
- O1, O2 and O3 were decided by the owner on 2026-11-26 (Owner decisions).

Doc updates this change implies, for `sync-docs-guard-empty-loads`:
- **`02-REQUIREMENTS.md`, "Concurrent ingest and serve":** go-cve's `Insert*` delete and insert in one transaction, but four do not roll back on a mid-stream error (CR-030). An empty fetch fails before any write for the iterator and slice feeds and for CPE. `nvd`, `mitre` and `jvn` are checked after the load.
- **`06-ARCHITECTURE.md`, Components:**
  - the `internal/source/cve` row gains the empty-fetch and post-load checks ("an empty load fails; for `nvd`, `mitre` and `jvn` after the write");
  - the `internal/source/cpe` row: "an empty fetch fails before any write; a short insert is a failed load";
  - the `internal/source/oval` row: the empty-load check includes the package floor.
- **`06`, "Consistency":** the same three points, and that a failed check after a commit still moves `fetch_meta.LastFetchedAt`. The MSRC sentence gains "an empty file fails the load and rolls back".
- **`09-VALIDATION-PLAN.md` TEST-011:** the new CVE, CPE, OVAL and MSRC cases with their test names, once run.
- **`add-cve-module` design line 90:** an archived change, so it is not edited. `02` and `06` carry the correction.

## Apply notes

Choices and deviations made while applying. No spec behaviour was narrowed, dropped or deferred.

- **Line references.** The `file:line` references in this design were stale after master moved; code was located by symbol.
- **Names chosen.**
  - `cpe`: `errNoCPEs` ("no CPEs fetched"), `shortInsertError{inserted, fetched}` with the text "only part of the fetched CPEs were stored: inserted X of Y CPEs", and `exactCount` (the fetch types `nvd` and `vuls`) in `load.go`.
  - `cve`: `nonEmpty`, the per-feed insert functions `vulncheckInsert`, `euvdInsert`, `ciscoInsert`, `paloaltoInsert` and `fortinetInsert` (the factoring task 3.2 asked for), `feedCounts` (a map of the interface method expressions `cvedb.DB.CountNvd` and the others), `checkNotEmpty` and `errEmptyAfterLoad`.
  - `oval`: `packagesFor`, plus a small `releaseRoots` helper that `definitionsFor` now shares with it, and `ubuntuTally{count, examples}` (`ubuntuMaxExamples` is 3).
  - `msrc`: `errNoRecords`.
- **D5/D6, which errors stamp.** `loadWith` stamps `LastFetchedAt` only when the count is zero (`errors.Is(err, errEmptyAfterLoad)`), not when the count query itself fails: a failed read says nothing about the stored rows.
- **D3, the CPE stamp.** The same rule applies to `shortInsertError` only (`errors.As`); `errNotCommitted` and the empty fetch do not stamp.
- **D4, `nonEmpty` on failure.** On an empty sequence or a first-pair error it calls `stop` itself and returns a no-op `stop`, so callers may `defer stop()` only after the error check, as the five insert functions do.
- **D8, the warning.** `Examples` is the examples joined with " | " as one string, so the JSON logger shows it as text; `File` is `fileName(url)`, as the neighbouring "Fetched" line uses. An example is the whole criterion comment, not the bare phrase.
- **Tests added beyond the tasks.**
  - `TestLoadKeepsDefinitionsWithoutPackages` (Debian 12, five definitions stored) for the scenario "Some definitions without packages", which no existing test asserted.
  - `TestUbuntuTallyCapsExamples` (count 5, three distinct examples).
  - The `TestFetchStepEmptyFails` cases for entries without CPE strings, and for a feed holding only deprecated CPEs (not empty).
  - `TestLoadEmptyFetchKeepsRows` (`cve`) also covers `vulncheck` and `euvd`.
- **Tests changed.**
  - `TestLoadDetectsUncommittedInsert`: "over an empty table" expects "inserted 0 of 1 CPEs", and "reloads pass" lost its empty reload (it asserts the stored CPEs instead), as D3 and task 2.1 said.
  - `TestLoadFailureKeepsRows` (`cve`) also asserts `LastFetchedAt` is unchanged.
- **D9.** `TestLoadIteratorErrorKeepsRows` passed on today's code, as planned. The four line numbers in the new comment in `load.go` (`db/rdb.go:916`, `:1428`, `:1523`, `:1185`) were checked against v0.16.2.
- **`CLAUDE.md`.** Tasks 2.4 and 5.2 edited the `cpe` and `cve` invariant paragraphs and the bump checklist. The repo map rows were not changed.
- **Process.** `EnterWorktree` refused to switch (the session started at the repo root), so the work ran in the worktree by absolute path.
- **Not run.** `make e2e` (no task required it).
