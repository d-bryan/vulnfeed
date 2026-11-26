# Design

## Context

`add-cpe-module` is archived at `openspec/changes/archive/2026-11-26-add-cpe-module/`. Its doc-update list is design D17. What it built, from its commits (`git log --oneline --grep '^add-cpe-module:'`, 32 commits, 2ec8586 to 38d05d9), its design and `measurements.md`:

- **The `cpe` source** (`internal/source/cpe`, go-cpe-dictionary v0.10.0):
  - three feeds, `nvd`, `vuls` and `jvn`, with `jvn` off by default;
  - each load ports upstream's `commands/fetch<feed>.go` through the ingest DSN, so it runs as the migrating `ingest` role;
  - after each insert, a commit check reads `max(id)` and `fetch_type` itself, because upstream ignores `tx.Commit()`'s result (D3, O5; `db/rdb.go:304` at v0.10.0);
  - `serve` builds its driver through the linknamed `db.newDB` (`db/db.go:60`) and calls `OpenDB` only (D4).
- **The reads** (D5, O1): `serve`'s four narrow reads of `categorized_cpes` run as the read-only role, filtered by the enabled `fetch_type` and matched with `=`. Names come from `models.CategorizedCpe` (`table.go`).
  - Upstream's `GetCpesByVendorProduct` (`db/rdb.go:246`) matches with `LIKE`, so `%` and `_` act as wildcards.
  - Found in apply (design D5): `\` is `LIKE`'s escape character, so a WFN-escaped name such as `multi\-tool` never matches itself through upstream's read.
- **The operations** (D6 to D10):
  - `listCpeVendorProducts` and `listCpes` page 50 at a time, sorted in Go in byte order, with `\x00`-joined cursor keys;
  - `searchCpes` scores the cached distinct titles of enabled feeds with Jaro, in `GOMAXPROCS` chunks; `title` takes 1 to 128 characters (O7) and `limit` 1 to 50, default 50. The response is `CpeSearchResult {matches}`;
  - the DTOs are `CpeVendorProduct`, `CpeEntry` (`uri`, `formattedString`, `deprecated`; O2), `CpeMatch` (`title`, `score`, `uri`, `formattedString`, `deprecated`) and `CpeSearchResult`, with the pages `PageCpeVendorProduct` and `PageCpeEntry`.
- **Q-009** (D13, owner decision 2026-11-25):
  - `deploy/config.yaml` is committed with every setting commented out;
  - compose mounts `${VULNFEED_CONFIG_FILE:-./config.yaml}` read-only at `/etc/vulnfeed/config.yaml` in `vulnfeed` and `ingest`, and both get `--config`;
  - environment variables still win over the file.
- **Tests:** TEST-004 (`TestServeReadsReadOnly`, `TestServeEmptySchemaCreatesNothing`), TEST-008 (three golden files, `TestFieldCoverage`), TEST-011 (`TestIngestCpeFeedFailsExit3`), TEST-012 (`TestServeCpeOperations` walks), TEST-014 (`TestServeCpeDisabledFeedWithOldRows`, `TestSpecIgnoresCpeConfig`), TEST-021 (`internal/source/cpe` `TestNewDBName`).
  - Also: `TestReadsMatchUpstream`, `TestLoadDetectsUncommittedInsert`, `TestServeCpeDatabaseDown`.
  - `make e2e`: 22 checks, including `ingest cpe --feed vuls` and the settings file.
- **Measured** (`measurements.md`; 8-vCPU, 12 GiB Podman machine, 2026-11-25 and 26):

  | What | Value |
  |---|---|
  | Full default `ingest cpe` | 392 s (`nvd` 6 min 28 s, `vuls` 0.5 s); peak 4.79 GiB; peak `/tmp` 8.68 GiB; 677,682 goroutines left by upstream's `ConvertToModels` |
  | `cpe` schema | 913 MB; 2,117,728 `nvd` rows (102,735 deprecated), 506 `vuls` rows; 204,421 pairs; 2,093,696 titles |
  | `listCpeVendorProducts` | 0.42 s first, about 1 ms warm |
  | `listCpes` | `linux/linux_kernel` 33 ms first, `vim/vim` 111 ms first, about 1 ms warm |
  | `searchCpes` `limit=50` | 1.42 to 1.44 s first after a load; warm 0.18 to 0.22 s for typical titles, at most 0.84 s at 128 characters |
  | `serve` memory | 379 to 424 MB with every CPE cache built (7.9 MB fresh) |

- **Owner decisions in apply:** O6 sets the CPE cache budget at 512 MB (it was 256 MB). O7 caps `title` at 128 characters (it was 256).

## Goals / Non-Goals

**Goals:**
- Every `docs/architecture/` statement about CPE, Q-009, go-cpe's insert behaviour and TEST-019 matches what is on branch `add-cpe-module` at 38d05d9.
- Each edited line cites the archived change's decision or measurement it comes from.

**Non-Goals:**
- No new decision about CPE behaviour; every figure and rule comes from the archived change.
- No edits to the MSRC paging lines ("MSRC paginates in SQL", phase 3's "SQL keyset pagination"), which `add-msrc-module` handles.

## Decisions

### Owner decisions

None needed. Every choice this change records was taken in `add-cpe-module`: O1 to O5 in planning, and O6 and O7 in apply. The choices below follow the precedent of `sync-docs-speed-up-cpe-matching` and `sync-docs-add-cursor-pagination`.

### D1. ADR-005 is amended in place, not superseded

The `cpe` module's reads of `categorized_cpes` are a third kind of bounded read, beside the CVE-ID columns and the CPE rows. ADR-005's decision (cached sorted sets, keyset cursors) is unchanged; only its Consequences list and its Validation figures grow.
- **Edits:** the Status line gains "CPE module reads amended 2026-11-26, `add-cpe-module` O1". Consequences, Positive, adds the third read with `TestReadsMatchUpstream` and `TestCpeTableName`. New risks adds the CPE cache figures and the 512 MB budget (O6). Validation adds the CPE list and search figures.
- *Alternative:* a superseding ADR. Rejected for the same reason as before: the decision is unchanged, and the owner chose the reads explicitly (O1).

### D2. Figures come from `measurements.md`, including the re-check after O7

- **Search:** the warm figure is "at most 0.84 s, `title` up to 128 characters". The 1.28 to 1.35 s figure at 256 characters is history, stated only beside O7.
- **Memory:** `serve` memory is the measured range, 379 to 424 MB. 399 MB is the re-check value after O7.
- **Ingest:** 392 s, 4.79 GiB peak, 913 MB on disk, 8.68 GiB peak `/tmp`.
- **Sampling caveat:** memory was sampled about every 4.5 s. NFR-003 and TEST-019 say "sampled", as `measurements.md` does.

### D3. Q-009 is answered

The row takes the answered form used for Q-001, Q-002, Q-003 and Q-010: **Answered 2026-11-25** (owner), a mounted config file read through `--config`, implemented by `add-cpe-module` D13 (`deploy/config.yaml`, `VULNFEED_CONFIG_FILE`, environment wins). The alternatives move to history. The answer was taken before planning `add-cpe-module`, hence 2026-11-25.

### D4. Where O6 and O7 go

- **O7** (`title` 1 to 128 characters) goes into FR-006's acceptance, the 06 "CPE operations" section and `04-DOMAIN-MODEL.md`'s `CpeSearchResult` row, which describes the search input (applied there rather than in the `CpeMatch` row, verify 2026-11-26).
- **O6** (512 MB) goes into ADR-005's New risks, the 06 "Pagination" measured bullet, and TEST-019.
- Both cite `add-cpe-module` O6 and O7.

### D5. `04-DOMAIN-MODEL.md`'s TBD is closed by O2

The `CpeEntry` note "which form `uri` exposes, or both, is decided in phase 2" becomes: both, `uri` (2.2) and `formattedString` (2.3), as `CveCpe` names them (`add-cpe-module` O2). The `CpeVendorProduct` note says its values are the WFN values upstream stores, special characters escaped with a backslash. This is what the API returns (design D10), and why `listCpes` matches exactly.

### D6. Wording of the invariants

- **`openspec/config.yaml`:** the `serve` invariant gains one clause: the `cpe` module reads go-cpe's `categorized_cpes` itself (`serve`'s narrow reads, `ingest`'s commit check), each pinned by a test.
- **`CLAUDE.md`:** already says this (`add-cpe-module` task 14.1, commit 8547fb1). This change only checks that its file names still exist: `table.go`, `rows.go`, `load.go`, `TestReadsMatchUpstream`, `TestCpeTableName`, `TestLoadDetectsUncommittedInsert`, `TestFieldCoverage`.

### D7. Items that need no change

- **06 "`serve` drivers":** it already names `cpe` among the modules that linkname `newDB`. Nothing to change.
- **06 viper table:** the `threads` and `wait` rows already name go-cpe.
- **CON-001, CON-003, CON-007:** they already name go-cpe v0.10.0 and its need for `git` (`fetcher/nvd`).
- **Q-001:** already answered. The `cpe` source implements the per-source override it describes (`sources.cpe.stale_after`); 06's configuration block gains the key (proposal), and the Q-001 row stays.
- **ADR-007:** stays Proposed. `add-cpe-module` used only the CON-003 pin.
- **`diagrams/`:** the container diagram already shows the `cpe` module and schema.

## Risks / Trade-offs

- **[A figure copied wrong]** → Each task's check `grep`s the figure against `measurements.md`.
- **[Lines the MSRC change also edits (06, 08, 09, 10, README)]** → This change edits only CPE and Q-009 lines. The `sync-docs-add-msrc-module` follow-up rebases on it; the files differ by section, so conflicts stay small.
- **[`CLAUDE.md` already says this]** → D6 only checks it; no duplicate edit.

## Migration Plan

None: documentation only. Rollback is reverting the commits.

## Open Questions

- **Q-009:** answered (D3).
- **Q-001:** touched; already answered, no change (D7).
- **Q-005:** touched; `add-cpe-module` adds a second vulsio library, and the question stays open.
- **New:** none.
