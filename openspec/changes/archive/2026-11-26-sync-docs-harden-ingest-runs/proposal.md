# Proposal

## Why

`harden-ingest-runs` was archived on 2026-11-26 (commit `ba0b67d`). It changed how an ingest run behaves at its edges:
- a source with no configured item has nothing to ingest;
- a panic in a load is that item's failure;
- a run that stops with its own error no longer stops `ingest all`, and counts against the exit code;
- an outcome that cannot be recorded fails only its item;
- the lock connection survives `idle_session_timeout`;
- concurrent preparations are serialized;
- `lastError` names no database location (owner decision O1);
- a failure keeps the stored `upstream_version` for every source (owner decision O2).

`docs/architecture/` still describes the earlier rules. For example, the version is "kept when a load fails" for `msrc` only, `Prepare` runs "in one transaction" with nothing serializing it, and a failed or busy source is the only kind that does not stop `all`. This follow-up brings the documentation in line with what was built.

## What Changes

Documentation and `CLAUDE.md` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-26-harden-ingest-runs/`: its design (D1 to D8, O1, O2, Risks, the doc-update list) and its `tasks.md`;
- its commits (`git log --oneline --grep '^harden-ingest-runs:'`, tasks 1.1 to 8.4) and the archive commit.

- **`06-ARCHITECTURE.md`:**
  - **The `ingest` row of the subcommand table** (FR-010):
    - preparation is serialized by an advisory lock;
    - the lock connection turns `idle_session_timeout` off;
    - a source with no configured item has nothing to ingest;
    - a source whose run stops does not stop `all`.
  - **Components table:**
    - **`internal/ingest` row** (ADR-006, NFR-006):
      - a panic in `Load`, on the calling goroutine, is the item's failure, logged with its stack; panics on goroutines that upstream starts stay fatal;
      - an unrecorded outcome fails its item, and a closed connection stops the source;
      - `Result.Stopped`;
      - a failure keeps the stored version for every source (O2);
      - two redactors: logs keep the database location, `lastError` does not (O1).
    - **`internal/db` row:** `Prepare` runs under a transaction advisory lock, and `AdvisoryLockNamespace` and `PrepareLockKeys` are named.
  - **"Database setup":**
    - the `Prepare` paragraph adds the lock, which waits and ends with the transaction;
    - the status-table paragraph says the upstream version is kept on every failure and that an item that never loaded has none (O2), and that `lastError` is stored without the database location (O1).
  - **"Consistency, recovery, security and observability":**
    - **Consistency:** the two panic caveats from the archived design's Risks. go-cpe's `deleteAndInsertCpes` commits partial rows if it panics; goval's `InsertOval` leaves its transaction open until the process exits.
    - **Security:** `lastError` names no database host, port, database or role (O1, NFR-005, ADR-008).
    - **Observability:** a recovered panic's `stack` attribute, and the ERROR line for a stopped source.
  - **`diagrams/ingest-flow.mmd`:**
    - a source with no configured item;
    - a panic on the failure edge;
    - the status write that fails while the connection is still open (count the item failed and go on) or after it closed (stop the source);
    - the next source after `all`.
- **`04-DOMAIN-MODEL.md`:**
  - **`SourceStatus`:** `upstreamVersion` is kept on any failure for every source, and absent before the first success (O2). `lastError` names no database location (O1).
  - **Commands table, `ingest all` row:** a source with no configured item, or whose run stops, does not stop the others; a stopped source counts like a failed item.
- **`02-REQUIREMENTS.md`:**
  - **FR-010 notes:** a source with no configured item, run without flags, has nothing to ingest (with a flag it is a usage error); a source whose run stops counts against the exit code (3, or 1 when nothing loaded).
  - **NFR-006 measure:** a panic in a load is a failed item.
  - **"Exceptions, data ownership and race cases", concurrent ingest of one source:**
    - the lock connection turns `idle_session_timeout` off;
    - a lost session stops that source;
    - concurrent preparations are serialized.
- **`09-VALIDATION-PLAN.md`:**
  - **Header paragraph:** one sentence on `harden-ingest-runs` and its checks: lint, `make check`, `make test-integration` and strict validation. It did not run `make e2e`.
  - **TEST-011 status:**
    - the panic case (`TestRunRecoversPanic`, `TestIngestPanicExit3`) and the unrecorded-outcome case (`TestRunUnrecordedOutcomeContinues`);
    - the go-cpe partial-commit caveat.
  - **TEST-016 status:**
    - the idle-session case (`TestLockSurvivesIdleSessionTimeout`), which reproduced CR-027 before the fix;
    - the lost-session case (`TestRunStopsWhenSessionLost`, `TestIngestAllSourceStopsOthersRun`);
    - concurrent preparation (`TestPrepareConcurrent`), which reproduced CR-006 before the fix.
- **`10-OPEN-QUESTIONS.md`, Q-002:** a note that a source whose run stops counts like a failed item (`harden-ingest-runs` D2). The answer and its values are unchanged.
- **ADR-006:** an implementation note in Consequences:
  - a panic in a load is handled as an item failure;
  - panics on goroutines that upstream starts stay fatal;
  - a panic inside go-cpe's insert can commit partial rows.

  The decision and the Status are unchanged.
- **`08-IMPLEMENTATION-ROADMAP.md`:** a dated note.
  - `harden-ingest-runs` is done (review CR-001, CR-004 ingest half, CR-005, CR-006, CR-023, CR-027, CR-054).
  - CR-006 and CR-027 were reproduced by their tests before the fix.
  - No OpenAPI change; no gate moves.
- **`CLAUDE.md`, repo map:**
  - **`internal/ingest/`:** "keeps it on failure (`msrc`)" becomes "a failure keeps the stored version for every source". Add the panic recovery, stopped sources, the idle-session setting and the two redactors.
  - **`internal/db/`:** `Prepare` is serialized by an advisory lock.
- **No change needed:**
  - **`03-QUALITY-ATTRIBUTES.md`:** NFR-006's scenario still holds as written.
  - **`05`, `07`:** nothing they state changed.
  - **`diagrams/source-status.mmd`:** the states and transitions are unchanged. An unrecorded outcome leaves the record as it was.
  - **ADR-008:** its decision and mitigation are unchanged; the `lastError` redaction is recorded in `06`'s Security bullet. The Host-header gap (CR-024) belongs to `harden-serve-http`.
  - **`openspec/config.yaml`:** its context states no ingest-run, lock or status-version rule.
  - **The OpenAPI contract:** unchanged. The `upstreamVersion` description already reads "the data served".
  - **The review report:** dated, never updated.
  - **The frozen package snapshot and `machine-readable/`:** never edited.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`. The archive already synced the three delta specs into `openspec/specs/`.

## Impact

- **Design IDs:** FR-010, NFR-005, NFR-006, BR-004, ADR-006 (implementation note), ADR-008 (unchanged), Q-002 (note only), TEST-011, TEST-016; the phase 4 roadmap entry. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents a finished change and moves no gate.
- **OpenAPI output:** none.
- **Files:**
  - `docs/architecture/02-REQUIREMENTS.md`, `04-DOMAIN-MODEL.md`, `06-ARCHITECTURE.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md` and `10-OPEN-QUESTIONS.md`;
  - `adr/ADR-006-skip-and-flag-unavailable-feeds.md` and `diagrams/ingest-flow.mmd`;
  - `CLAUDE.md`.

  Nothing in the frozen package snapshot or `machine-readable/`.
- **Out of scope:** any code, and the sibling hardening changes:
  - `bound-serve-database-access`, which holds the serve half of CR-004;
  - `guard-empty-loads`;
  - `harden-ingest-fetch`;
  - `strengthen-test-suite`.
