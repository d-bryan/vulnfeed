# Design

## Context

`harden-ingest-runs` is archived at `openspec/changes/archive/2026-11-26-harden-ingest-runs/`. Its design ends with the doc-update list. What it built, from its commits (`git log --oneline --grep '^harden-ingest-runs:'`, tasks 1.1 to 8.4, archived in `ba0b67d`):

| Finding | What the code does now (at `ba0b67d`) |
|---|---|
| CR-001 | `ingest.Select` (`internal/ingest/source.go:140`): a source with no item and no flag returns nothing and no error, and `Run` logs `nothing to ingest`; with a flag it is a usage error, "source oval has no configured item" (D1) |
| CR-004 (ingest half) | `loadItem` (`internal/ingest/run.go:198`) recovers a panic on the goroutine that calls `Load` into `panicError` (`load panicked: <value>`). It is recorded like any failure and logged with a `stack` attribute (D3) |
| CR-005 | `Result.Stopped` (`run.go:40`): `Run` returns it with every run-level error. The `ingest` loop logs `source run stopped; continuing with the next source` and goes on (`cmd/vulnfeed/ingest.go:71`). `ingestOutcome` counts stopped sources as bad (`cmd/vulnfeed/errors.go:50`). A failed status write fails only its item while the connection is open, and stops the source once it is closed (`runStopped`, `run.go:179`; D2, D4) |
| CR-027 | `connectLock` (`run.go:162`) sets `idle_session_timeout=0` on the lock connection (D5) |
| CR-006 | `Prepare` (`internal/db/prepare.go:56`) starts its transaction with `pg_advisory_xact_lock` on `PrepareLockKeys()`: the `vfed` namespace, now `db.AdvisoryLockNamespace`, with the reserved key `0`. `ingest.CheckSources` rejects a source whose lock keys collide with it; tests reach that check through the package variable `reservedLockKeys` (`internal/ingest/lock.go:15`; D7) |
| CR-023 | `newRedactors` (`internal/ingest/redact.go:54`) returns `forLog` (secrets only; logs keep the host) and `forRecord`, which also removes the database location, by structure and by value. Host values starting with `/` (Unix socket directories) are not replaced by value. `Run` stores `forRecord`'s text (D6, O1) |
| CR-054 | `status.RecordFailure` (`internal/status/store.go:52`) has no version parameter and never changes `upstream_version`. An item that never loaded has `''` (D8, O2) |

- **Tests that reproduced a finding before its fix:**
  - `TestPrepareConcurrent`: `ALTER DEFAULT PRIVILEGES … duplicate key value violates unique constraint "pg_default_acl_role_nsp_obj_index"` (CR-006);
  - `TestLockSurvivesIdleSessionTimeout`: the idle lock session was ended (`57P05`), and a second run took the lock (CR-027).
- **Apply deviations, recorded at apply:**
  - the `reservedLockKeys` test seam;
  - `TestRunRecordsNoLocation` checks the stored row, which `/v1/sources` returns unchanged (`internal/status/endpoint.go:103`);
  - Unix socket hosts are not replaced by value.
- **Checks run:** lint, `make check`, `make test-integration` and strict validation. `make e2e` was not run, and `api/` is unchanged.
- **`CLAUDE.md`:** not touched by the change.

**The docs as they stand at `ba0b67d`:**
- **`06-ARCHITECTURE.md`:**
  - the `ingest` subcommand row (line 15);
  - the `internal/ingest` and `internal/db` component rows (lines 26-27). The `internal/ingest` row says `Run` "keeps the stored one when a load fails" for `LoadedVersioner` sources only. The `internal/db` row says "Preparation runs in one transaction";
  - "Database setup": the `Prepare` paragraph (line 266) and the status-table paragraph (line 277: the version is kept on failure "for `msrc`");
  - Consistency, Security and Observability bullets (lines 369-379).
- **`diagrams/ingest-flow.mmd`:** the lock, then fetch, then flag or insert, then the exit code. It has no panic, status-write or next-source path.
- **`04-DOMAIN-MODEL.md`:**
  - `SourceStatus` (line 62): `upstreamVersion` is "kept when a load fails" for `msrc` only;
  - the `ingest all` command row (line 74): "A failed or busy source does not stop the others".
- **`02-REQUIREMENTS.md`:**
  - the FR-010 notes (line 20);
  - the NFR-006 measure (line 36);
  - "Concurrent ingest of one source: blocked by a Postgres advisory lock per source" (line 64).
- **`09-VALIDATION-PLAN.md`:** the header paragraph (line 3) ends with `fix-integration-test-budget`; the TEST-011 (line 17) and TEST-016 (line 22) status cells.
- **`10-OPEN-QUESTIONS.md`, Q-002** (line 6): "3 when some items loaded and others failed or their source was busy".
- **ADR-006 Consequences** (lines 39-43): no word on panics.
- **`08-IMPLEMENTATION-ROADMAP.md`:** its last note is `lift-shared-module-code` (line 93), whose "Next" names `bound-serve-database-access`.
- **`CLAUDE.md` repo map:**
  - `internal/ingest/` (line 24) says the hook "keeps it on failure (`msrc`)";
  - `internal/db/` (line 31) says nothing about the preparation lock.

## Goals / Non-Goals

**Goals:**
- Every doc statement about ingest-run edges, the source lock, preparation, the recorded version and `lastError` matches the code at `ba0b67d`.

**Non-Goals:**
- Restating the requirements: the synced `openspec/specs/{ingest-runs,database-setup,source-status}` hold them, and the docs point there as they already do for FR-010.
- Re-deciding ADR-006, ADR-008 or Q-002. Each keeps its decision and its values.
- Documenting the sibling hardening changes before they are built.

## Decisions

### Owner decisions

None. Every item follows from what was built and from the owner's 2026-11-26 decisions O1 and O2, which the archived change records. The ADR-006 note and the diagram update follow the convention the earlier `sync-docs-*` changes set: implementation notes on an ADR without a Status change (`sync-docs-lift-shared-module-code` D2), and diagrams kept in step with the code.

### D1. `06` is edited in place

- **The `ingest` row:** after "takes a Postgres advisory lock", add:
  - the lock connection turns `idle_session_timeout` off;
  - preparation is serialized by a transaction advisory lock;
  - a source with no configured item has nothing to ingest;
  - a source whose run stops with its own error (connect, lock, a status write on a closed connection) is logged and counted, and `all` goes on.
- **`internal/ingest` row:**
  - a panic in `Load` on the calling goroutine is the item's failure, logged with `stack`; a panic on a goroutine upstream starts stays fatal;
  - an unrecorded outcome fails its item; a closed connection stops the source (`Result.Stopped`);
  - the `LoadedVersioner` sentence becomes: the hook sets the version recorded on success, and a failure keeps the stored version for every source (`harden-ingest-runs` D8, O2);
  - two redactors: logs keep the database location, `lastError` does not (D6, O1).
- **`internal/db` row:** `Prepare` runs under `pg_advisory_xact_lock` on `PrepareLockKeys()` (`vfed`, reserved key `0`; `AdvisoryLockNamespace`). The failure-handling cell becomes "Preparation runs in one transaction, serialized across processes".
- **"Database setup":**
  - the `Prepare` paragraph adds that the transaction first takes the preparation lock, which waits and ends with the transaction, so concurrent `ingest` processes prepare one after another (CR-006, reproduced);
  - the status-table paragraph says the upstream version is the data commit for `msrc` and the library version for the others, recorded on success and kept on every failure; an item that never loaded has none (O2). The last error is stored without the database's host, port, database or role (O1).
- **Consistency bullet:** one sentence with the two panic caveats from the archived design's Risks. go-cpe's `deleteAndInsertCpes` commits from a deferred call even during a panic (go-cpe-dictionary v0.10.0 `db/rdb.go:296-304`), so a panic there can leave partial rows behind an `unavailable` status. A panic inside goval's `InsertOval` (v0.15.3 `db/rdb.go:421`) leaves its transaction open until the process exits, and the transaction is rolled back then.
- **Security bullet:** `lastError`, which `/v1/sources` serves without authentication, names no database host, port, database or role; logs still do (O1, NFR-005, ADR-008).
- **Observability bullet:** a recovered panic is logged with a `stack` attribute, and a stopped source with an ERROR line naming it.

### D2. `diagrams/ingest-flow.mmd`

Keep the flowchart's shape and add:
- `Start → Items{"Any configured item?"}`, with "no" leading to "Log nothing to ingest";
- "or panics" on the fetch-fails edge;
- after Flag and Insert, a "Status recorded?" node:
  - yes: go on;
  - no, connection open: count the item failed and go on;
  - no, connection closed: stop the source, counted;
- before the exit decision, a "Next source (`all`)" loop;
- the exit labels count stopped sources with failed items.

It stays valid Mermaid `flowchart TD`.

### D3. `04` and `02`: the domain and requirement text

- **`04`:**
  - **`SourceStatus`:** "`upstreamVersion` is the data commit for `msrc` and the upstream library version for the other sources, recorded on success and kept when a load fails, for every source (`harden-ingest-runs` O2); absent before the first success. `lastError` names no database host, port, database or role (O1)."
  - **`ingest all` row, failure cell:** "A failed, busy or stopped source, or one with no configured item, does not stop the others; a stopped source counts like a failed item; exit 3 for partial success, 1 when nothing loaded."
- **`02`:**
  - **FR-010 notes:** two clauses on the source with no configured item and the stopped source.
  - **NFR-006 measure:** "a panic in a load counts as a failed item".
  - **The race bullet:** the idle-session setting, the lost-session stop, and the preparation lock.

  No status column changes.

### D4. `09`: header sentence and two status cells

- **Header paragraph:** after the `fix-integration-test-budget` sentence, add: "`harden-ingest-runs` (2026-11-26; review findings CR-001, CR-004, CR-005, CR-006, CR-023, CR-027 and CR-054) added TEST-011's panic and unrecorded-outcome cases and TEST-016's idle-session, lost-session and concurrent-preparation cases. CR-006 and CR-027 were reproduced by their tests before the fix. Lint, `make check`, `make test-integration` and strict validation passed; `make e2e` was not run for it."
- **TEST-011 and TEST-016 status cells:** append the test names from the proposal, and the go-cpe caveat for TEST-011. The method and pass criteria stay as they are, since they still describe the tests.

### D5. `10` Q-002 and ADR-006: notes, not new answers

- **Q-002:** append to the answer cell: "A source whose run stops with its own error counts like a failed item (`harden-ingest-runs` D2)." The values stay 3 and 1.
- **ADR-006 Consequences:** add one line, an implementation note dated 2026-11-26 (`harden-ingest-runs` D3):
  - a panic in a load is handled as an item failure;
  - panics on goroutines that upstream starts stay fatal;
  - a panic inside go-cpe's insert can commit partial rows.

  The decision and the Status are unchanged.

### D6. `08`: a dated note

"Update 2026-11-26, `harden-ingest-runs`":
- the run-edge findings are fixed (CR-001, CR-004 ingest half, CR-005, CR-006, CR-023, CR-027, CR-054), with O1 and O2 as decided;
- CR-006 and CR-027 were reproduced before the fix;
- no OpenAPI change;
- no gate moves.

The note does not name a "next" change: the remaining review changes run in the owner's order, and the last note's "Next: `bound-serve-database-access`" is still standing.

### D7. `CLAUDE.md`: the two repo-map rows

- **`internal/ingest/`:**
  - "keeps it on failure (`msrc`)" becomes "a failure keeps the stored version for every source";
  - add "a panic in `Load` is the item's failure; a source whose run stops is counted and `ingest all` goes on; the lock connection turns `idle_session_timeout` off; `lastError` is stored without the database location".
- **`internal/db/`:** "`Prepare` (… run by `ingest`, serialized by a transaction advisory lock)".

The design-invariants section needs no change: it states no rule this change altered.

### D8. Items checked that need no change

- **`03`:** NFR-006's scenario holds.
- **`05`, `07`:** nothing they state changed.
- **`diagrams/source-status.mmd`:** the states are unchanged.
- **ADR-008:** the redaction is recorded in `06` Security; CR-024 is `harden-serve-http`'s.
- **`openspec/config.yaml`:** no ingest-run rule in its context.
- **The OpenAPI contract:** unchanged.
- **The review report:** dated.
- **The frozen package snapshot and `machine-readable/`:** never edited.

### ADR check

ADR-006 gains a note only. ADR-002 (preparation as the ingest role) and ADR-008 (no auth, loopback default) are consistent with what was built and need no edit. No decision or Status changes.

### Sources

- The archived change's design (D1 to D8, O1, O2, Risks) and tasks, with their apply notes.
- Its commits and the archive commit `ba0b67d`.
- The code at `ba0b67d`: `internal/ingest/{run.go,source.go,lock.go,redact.go}`, `internal/db/prepare.go`, `internal/status/store.go`, `cmd/vulnfeed/{ingest.go,errors.go}`.

## Risks / Trade-offs

- **[The panic caveats name upstream line numbers that move on a bump.]** → They carry the pinned versions, like the other upstream citations in `06`.
- **[Siblings will edit the same rows.]** `strengthen-test-suite` and `guard-empty-loads` will touch TEST-011, and `bound-serve-database-access` the `internal/db` row. → Each sync appends to the rows rather than rewriting them, and the later one rebases.

## Migration Plan

None: documentation only.

## Open Questions

None. Q-002 gets a note and stays answered; no new question.
