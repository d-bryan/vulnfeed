# Proposal

## Why

The ingest framework handles item failures well, but at the edges of a run it falls short of ADR-006's skip-and-flag rule and of the `ingest-runs` spec ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md)):
- An OVAL configuration with no release makes `ingest all` a usage error that loads nothing (CR-001, high; reproduced).
- A panic in one item ends the whole process with exit status 2 (CR-004).
- A connection or status-write error in one source stops the sources after it (CR-005).
- Two concurrent `ingest` processes can collide in `db.Prepare` (CR-006).

Cron and compose depend on these exit codes.

## What Changes

- **CR-001:** a source with no items, and no selection flag given, is "nothing to ingest" (INFO, exit 0), not a selection error. This applies to `ingest <source>` and to each source of `ingest all`. A selection flag that matches nothing stays a usage error (exit 2).
- **CR-004 (ingest half):** a panic inside `Source.Load` is recovered and recorded as that item's failure, with a stack trace in the log. The item is flagged `unavailable` and the run continues. Panics in goroutines that upstream starts itself stay fatal, and this is documented. The serve half is `bound-serve-database-access`.
- **CR-005:** in `ingest all`, a run-level error in one source (connect, lock, status write) is logged with the source, counted as a failed unit, and the remaining sources still run. The exit code follows the existing rules: 3 if anything loaded, otherwise 1. Inside `Run`, a status-write failure after a committed load fails that item instead of the run, while the connection is still usable.
- **CR-006:** `db.Prepare` serializes concurrent preparations with a transaction-scoped advisory lock on a reserved key, so two `ingest` processes for different sources never fail on catalog races.
- **CR-027:** the lock connection sets `idle_session_timeout=0`, so a site setting cannot end the session (and release the lock) during a long item.
- **CR-023:** `lastError`, which `/v1/sources` serves without authentication, no longer carries the database host, port, database or user from upstream's `dbpath:` error text.
- **CR-054:** whether a failed load keeps the previously recorded `upstream_version` for every source, not only for those that report a loaded version.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ingest-runs`: a source with no items is "nothing to ingest"; a panic is an item failure; a run-level error in one source does not stop `ingest all`; the lock survives an idle session timeout.
- `database-setup`: concurrent preparations are serialized.
- `source-status`: `lastError` names no host, database or role, and the version recorded on failure (CR-054, per the owner's decision).

## Impact

- **Design IDs:** FR-010, FR-011, NFR-006, NFR-007, BR-004, ADR-006; Q-002 (exit codes, answered; unchanged); TEST-011, TEST-016.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), ahead of the final pre-push step (`harden-e2e-checks`, `review-security-pass`). It moves toward "All CI checks in `09-VALIDATION-PLAN.md` green". Its `docs/architecture/` updates go through `sync-docs-harden-ingest-runs`.
- **OpenAPI output:** none. `lastError` keeps its type; only its text is redacted further.
- **Code:** `internal/ingest/{source.go,run.go,redact.go}`, `internal/db/prepare.go`, `cmd/vulnfeed/ingest.go`, `internal/status/store.go`, and their tests.
- **Out of scope:** an enable switch for OVAL (BR-003 keeps the release lists as the switch); signal handling in `ingest` (the transactions and the session lock already make SIGTERM safe); empty-load detection (`guard-empty-loads`).
- **Owner decisions (raised here, settled in design):**
  - CR-023: redact host, database and role from `lastError` (recommended), or accept them and say so in the spec.
  - CR-054: keep the stored `upstream_version` on every failure, so it always means "the version of the data served" (recommended), or keep today's behaviour for library-versioned sources.
- **Planning:** specs, design and tasks are written when this change starts.
