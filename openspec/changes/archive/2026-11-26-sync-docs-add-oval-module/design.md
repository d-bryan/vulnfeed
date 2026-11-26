# Design

## Context

See `proposal.md` (Why, What Changes). The current state that shapes the edits:

- **Evidence base:** the archived change `openspec/changes/archive/2026-11-26-add-oval-module/`:
  - its `design.md`: O1 to O10, D1 to D16, D14's doc list;
  - its `tasks.md`;
  - its `measurements.md`: the first run at `edbfdd7`, and the re-run after O9/O10 at `5714127`.
  - The code is on branch `add-oval-module` at `1fc6c36`. This worktree is based on that commit.
- **Inventory of `docs/architecture/` as it stands** (swept 2026-11-26 and spot-checked):
  - **Stale:** every OVAL item is still written as planned:
    - `06`: `listOvalByPackage` "no" paging; "`oval` will go before `msrc`"; three stores; "Fetches use TLS" with no exception; Fedora "data unverified", SLES 12 "unverified", AL2 "will show `stale`"; e2e "30 checks";
    - `04`: "Package fields TBD"; the `ingest oval` row "Same as above";
    - `02`: NFR-003 OVAL `TBD`; goval's transaction "unverified"; A-003 open;
    - `03`: OVAL TBD; the NFR-008 AL2 row; EXP-003 without a result;
    - `09`: TEST-003, 009, 011, 015 and 019 not run for OVAL; three "not verified" lines;
    - `10`: Q-006 open; Q-001's AL2 sentence;
    - ADR-007 Proposed; ADR-001 and ADR-005 without OVAL;
    - `README.md` "OVAL … is next".
  - **Already correct:**
    - `06`'s `serve` row and "`serve` drivers" (`cve`, `cpe`, `oval`);
    - the OVAL configuration defaults block;
    - BR-003, CON-001, CON-003, CON-005 and CON-007, OOS-005;
    - ADR-002, ADR-003 and ADR-006;
    - the diagrams `container.mmd`, `ingest-flow.mmd` and `roadmap.mmd`.
  - **Outside D14's list but stale:**
    - `06`'s configuration sentence ("only `sources.cve` exist today") and its upstream-globals sentence (only `cve` sets `config.Revision`);
    - `03`'s NFR-008 row and Q-001's AL2 sentence, both contradicting O6;
    - `01`'s A-003 row;
    - TEST-015, which `add-oval-module` covered but D14 did not list;
    - three `CLAUDE.md` gaps left by task 12.3, which ran before O9.
- **One evidence gap:** `make e2e` last ran at `edbfdd7` (task 12.2, 38 checks, all passed). Task 13.2 (`cb894ea`) then rewrote the `listOvalByPackage` check from `.definitions` to `.items` for the paged answer, and task 14.1 did not run e2e again. The count is still 38, but no full run has passed with the rewritten check.

## Goals / Non-Goals

**Goals:**
- Every statement in `docs/architecture/`, `openspec/config.yaml` and `CLAUDE.md` about OVAL matches the code at `1fc6c36`, the archived design and `measurements.md`.
- Each edit cites the design ID or owner decision behind it.

**Non-Goals:**
- Changing behaviour, specs or code. The msrc integration-test timeout is not fixed here: `TestLoadFailureKeepsRows/oversized_file` takes about 1,274 s alone under `-race`, on master too, against `go test`'s 10-minute default.
- Editing the frozen package snapshot or `machine-readable/*.json`.
- Reopening O1 to O10, or answering Q-008.

## Decisions

### Owner decisions

None needed. Every choice this change records was taken in `add-oval-module`:
- S3 D1 and O1 to O7 in planning;
- O8 to O10 at apply.

The choices below follow the precedent of `sync-docs-add-cpe-module` and `sync-docs-add-msrc-module`, or record facts.

### D1. ADR-007 becomes Accepted (O5)

The owner accepted ADR-007 on 2026-11-26 (`add-oval-module` O5): this change builds its "release scope in configuration" part, and bump PRs stay phase 4.

**Edits:**
- **ADR-007:**
  - Status: `Accepted (owner, add-oval-module O5, 2026-11-26)`;
  - the windows-vuln-feed note's clause "the rest of this ADR, which stays Proposed" is deleted, and the note is otherwise kept.
- **`06`'s Status line:** "ADR-007 remains Proposed until the owner signs it off" goes.
- **`README.md`:** the ADR table row reads Accepted.

This is a recorded owner decision, not a new one.

### D2. ADR-001 gains the amendment note in the wording O5 and O8 approved

- **The note:** the text in the archived design D4 is added under "Consequences", dated 2026-11-26. It records the two ports beyond command glue (the non-modular `fetcher/fedora` and the `models/ubuntu` converter) and their hash tests. The decision is unchanged.
- **Same ADR:**
  - "The `cve` and `cpe` modules each linkname their upstream's `newDB`" gains `oval`;
  - the direct-table-read paragraph gains the Debian advisory read and the paged package reads;
  - the validation list gains their tests;
  - "diff upstream `commands/fetch-*.go`" also names `fetcher/fedora` and `models/ubuntu`.

### D3. ADR-005 is amended, as `add-cpe-module` did, not edited in place

`listOvalByPackage` now pages without a cached sorted set: it reads matching definition IDs per request and pages them by `definitionId` (O9, D16). That is a new way to page under ADR-005's contract, so the Status line gains `amended 2026-11-26 (add-oval-module O9, O10)`, and FR-007 joins its Requirement IDs.

**Body edits:**
- an "OVAL" bullet: one cached advisory list per (family, release), stamped by the root's load time, an LRU of 64; Debian's list comes from a narrow read (O4); the package pages are not cached;
- the "Option 3's SQL is now used for matching only" sentence notes the package pages' ID read;
- the coupling list gains the two OVAL reads and their tests;
- risks gain O10's figures (111.4 MB of live list data, about 640 MB of container memory, recorded and not gated);
- validation gains the OVAL TEST-012 cases.

*Alternative:* edit in place, as `sync-docs-add-msrc-module` D2 did. Rejected: that case corrected a sentence, while this one adds a paging mechanism.

### D4. Figures come from `measurements.md`, with its sampling stated

- **Ingest:** 6 min 29 s for the 18 default releases. The `oval` schema is 3,771 MB. Peak memory was 6.72 GiB (7.217 GB), during SLES 15. It comes from `podman stats` sampled about every 3 s, not from the cgroup `memory.peak` the MSRC run used, so the docs say "sampled peak". Machine: Podman machine on macOS, 8 vCPUs, 12 GiB, PostgreSQL 18.7.
- **Serve, from the re-run after O9/O10:**
  - worst `listOvalByPackage` page: 1.88 MB, 0.157 s warm (SLES 15.7 `OES-release`, 1,203 pages);
  - `listOvalByCve`: at most 0.068 s warm;
  - advisory lists: 111.4 MB of live list data for all 30 roots; about 640 MB of `serve` container memory, recorded and not gated (O10).
- **Recorded, not gated:** a full walk of `OES-release` takes 238.5 s, because each page re-reads every matching ID.
- `06`'s "batch-size performance is measured in phase 1" sentence gains "OVAL at 25: 6 min 29 s".

### D5. Phase 2's gate is recorded as met

The gate (`08-IMPLEMENTATION-ROADMAP.md`): every configured release loads or shows `unavailable`, and the missing-URL test passes.

**Evidence:**
- all 18 default releases loaded `ok` in the measured run;
- TEST-011's OVAL case passes in `cmd/vulnfeed` (`TestIngestOvalReleaseFailsExit3`: a release at a 404 URL is `unavailable`, its rows kept, exit 3);
- the e2e check passes: alpine 3.99, a real 404, exits 1 and shows `unavailable`.

**The update note:**
- the gate is met, and phases 1 to 3 are complete;
- FR-007 and FR-008 are built, with O8 to O10 taken at apply;
- phase 4 is next: `harden-e2e-checks` and `review-security-pass`, which takes the AL2 plain-HTTP exception (D5 of the archived design, O6).

This records a fact against a written gate; it is not a decision.

### D6. FR-007's and FR-008's status column stays "Draft"

As `sync-docs-add-msrc-module` D6 did for FR-009, they gain acceptance detail but keep Draft, so the FR table stays consistent.

### D7. Stale statements outside D14's list are fixed while their files are edited

These are corrections of fact in paragraphs this change edits anyway:
- **`06`, Configuration:** "`sources.cve` exist today; the other `sources` sections arrive with their modules" becomes "every source has its section".
- **`06`, upstream globals:** "`cve` sets go-cve's in `internal/source/cve/version.go`" names `cpe` and `oval` too (D2 of the archived design).
- **`03`, NFR-008's AL2 row; Q-001's "Frozen feeds (Amazon Linux 2) will always show `stale`":** both contradict O6. `stale` is measured from `lastSuccessAt` (`internal/status/status.go`), so AL2 stays `ok` while it loads. They are reworded to say so, and Q-008 stays open.
- **`01`, A-003's row:** it matches `02`'s new A-003 status. `01` is approved but open to change, and `sync-docs-catch-up` edited it before (`3bc4072`). *Corrected at apply:* `01` has no A-003 row. Its "Evidence and uncertainties" table is a ledger from when the problem statement was written, and its S1 and S2 rows still name their spikes as the planned confirmation, although both ran. The outcomes are recorded in `02`'s assumptions, so `01` is left unchanged.
- **`09`, TEST-015 (BR-003):** it gains its OVAL coverage: `TestOvalNotConfigured`, `TestServeOvalRemovedRelease`, and the e2e `debian/11` → 404 check. D14 omitted it.

*Alternative:* leave them for a separate change. Rejected: each sits in a paragraph this change edits, and leaving it would keep the file wrong.

### D8. `06`'s goval bump checks sit beside the reads they guard

`06` keeps no bump checklist for `cve` or `cpe`; it names each guard test inline, in "`serve` drivers" and "Narrow reads". The goval checks follow that shape:
- `TestNewDBName` is already covered by "`serve` drivers";
- a new "Narrow reads" paragraph for `oval` names:
  - `TestDebianAdvisoriesMatchUpstream` and `TestOvalTableNames` (Debian advisories, O4);
  - `TestPackagePagesMatchUpstream` and `TestReleaseRulesMatchUpstream` (package pages, O9);
- the component row names `TestFedoraPortMatchesUpstream`, `TestUbuntuPortMatchesUpstream` and `TestOvalFieldCoverage`;
- "Consistency" names `InsertOval`'s one transaction per root with a checked commit.

The single list lives in `CLAUDE.md` (D9). *Alternative:* a separate goval checklist section in `06`, as D14 put it. Rejected: it would be the only such list in `06`, and the same checks would be kept in two places there.

### D9. `openspec/config.yaml` and `CLAUDE.md`

- **`openspec/config.yaml`:** the first `serve` invariant in `context` gains one sentence about the `oval` module:
  - goval's `newDB` is linknamed (`TestNewDBName`);
  - it reads goval's tables itself, as the read-only role, in two places: Debian advisories (`debian_advisories.go`; `TestDebianAdvisoriesMatchUpstream`) and the paged package reads (`pages.go`; `TestPackagePagesMatchUpstream`), names from `table.go`;
  - its ported Fedora fetcher and Ubuntu converter are held to upstream by hash tests.
- **`CLAUDE.md`:**
  - the repo-map `internal/source/oval/` row gains `pages.go`;
  - the invariant "reads goval's tables itself in one place" becomes two places, and the bump list gains `TestPackagePagesMatchUpstream` and `TestReleaseRulesMatchUpstream`;
  - "`cve` and `cpe` set it in their `version.go`" names `oval` too.
  - The rest of task 12.3's rows match the files: `third_party/goval-dictionary/`, `driver.go`, the ports and the Debian read.

### D10. `make e2e` runs again before the docs say it passes

**The task:**
- the first task runs `make e2e` in this worktree, at `1fc6c36` (the archived code), with ports 5432 and 8080 checked free first.
- `09`'s TEST-017 and `06`'s "Local deployment" then say "38 checks, passed on <date> at `1fc6c36`".

**If a check fails:**
- the docs say what failed;
- apply stops for the owner, because a code fix belongs to a new change, not this one.

**The edits** add the OVAL bullet to `06`'s e2e list:
- `ingest oval --family alpine --release 3.24`;
- the three operations, the package one paged;
- `debian/11` → 404;
- alpine 3.99 → exit 1 and `unavailable`.

*Alternative:* cite the `edbfdd7` run. Rejected: that run predates the rewritten check, so it would claim a pass that never happened.

### Module ownership and DB roles

No code changes. The docs record:
- **`oval` module:** owns `internal/source/oval`.
- **`ingest`:** calls goval's `db.NewDB` (migrates the `oval` schema), `GetFetchMeta`, `UpsertFetchMeta` and `InsertOval`, as the migrating ingest role.
- **`serve`:** calls the linknamed `db.newDB`, then `OpenDB`, `GetByCveID`, `GetAdvisories` (every family but Debian) and `GetLastModified` through it, as the read-only role. It reads `roots`, `definitions`, `packages`, `debians`, `advisories` and `cves` itself, through its read-only `pgxpool`.

All were verified at goval v0.15.3 in the archived design's Context.

### ADR check

| ADR | Status | This change |
|---|---|---|
| ADR-001 embed upstream libraries | Accepted | Amendment note for the two ports; `oval` linkname and reads (D2); no conflict |
| ADR-002 schema per source | Accepted | Unchanged; `search_path=oval` as designed |
| ADR-003 own versioned DTOs | Accepted | Unchanged; the `Oval*` DTOs are recorded in `04` |
| ADR-004 server emits 3.0 | Accepted | Unchanged |
| ADR-005 cursor pagination | Accepted | Amended for OVAL (D3) |
| ADR-006 skip and flag | Accepted | Unchanged; per-root rollback and empty-load failure are recorded under it |
| ADR-007 pinned upstream, config release scope | Proposed → Accepted | Records O5 (D1) |
| ADR-008 no auth, loopback default | Accepted | Unchanged |

No conflict, so no superseding ADR is needed.

### Sources for versions, names and keys

| Item | Source |
|---|---|
| goval-dictionary v0.15.3, tag commit `2f5e347e8c3a` | `go.mod` at `1fc6c36`; archived design, Context |
| `sources.oval.*`, `sources.oval.suse.*`, `stale_after`; `VULNFEED_SOURCES_OVAL_*`; the `-` to `_` mapping | `internal/config/config.go` (`OVALSource`, `SetEnvKeyReplacer`) at `1fc6c36`; spec `service-config` |
| Operation IDs, paths, schema names (`PageOvalDefinition`, `PageOvalAdvisoryCves`, `OvalDefinitions` and the rest) | `api/openapi.yaml` at `1fc6c36` |
| Test names | `internal/source/oval/*_test.go`, `cmd/vulnfeed/*_test.go` at `1fc6c36` |
| Figures | archived `measurements.md` |
| `make e2e` count (38) | `deploy/e2e.sh` at `1fc6c36`; pass/fail from task 1.1's run (D10) |
| AL2 extras catalog URL, no HTTPS endpoint | archived design D5 (checked 2026-11-26) |
| Leap 15.6 EOL 2026-04-30, file frozen since 2026-06-25; AL2 end of support 2026-06-30 | archived design O6; `spikes/s3/RESULT.md` |

## Risks / Trade-offs

- **[`06` grows long]** → The OVAL operations section mirrors the MSRC one in shape. The figures stay in `measurements.md`, and `06` quotes only the gated values and the walk time.
- **[`make e2e` needs the network and free ports]** → Task 1.1 checks ports 5432 and 8080 first and uses project `vulnfeed-e2e`. If the network is down, apply pauses; it does not cite the old run.
- **[The peak memory is a 3-second sample]** → Stated as "sampled" (D4); a shorter spike could be missed. The gate (8 GiB) has 1.3 GiB of headroom.

## Migration Plan

None: documentation only. To undo, revert the follow-up's commits.

## Open Questions

- **Q-001:** touched. `oval` has its own optional `stale_after`, unset; Q-001's AL2 sentence is corrected (D7).
- **Q-005:** related, not answered. goval is a third vulsio library.
- **Q-006:** answered by spike S3 and S3 D1; recorded here.
- **Q-007:** touched, not answered. Ubuntu 26.04, SLES 16 and RHEL 10 stay out (OOS-005).
- **Q-008:** touched, not answered. Leap 15.6 and AL2 stay in the defaults and show `ok` while they load (O6).
- **New:** none. The msrc integration-test timeout is a defect for its own change, not an open question.
