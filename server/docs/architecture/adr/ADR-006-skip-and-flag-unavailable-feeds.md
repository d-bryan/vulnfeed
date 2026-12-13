# ADR-006: Skip and flag unavailable feeds

- Status: Accepted
- Date: 2026-11-24
- Requirement IDs: NFR-006, NFR-008, BR-004, FR-011
- Supersedes: none

## Context

The rule is to include releases "as long as they are available" [explicit]. Vendors move or freeze feeds:
- Amazon Linux 2 reached end of support on 2026-06-30.
- Red Hat publishes no RHEL 10 OVAL file.
- SUSE changed its file naming for 16.

goval already logs a warning when Oracle's OVAL data is more than 3 days old [explicit, from code].

## Decision drivers

- One missing feed must not fail the run.
- Data must never be lost to a vendor outage.
- Users need to see the state of each feed.

## Options considered

1. Fail the whole run on any error.
2. Skip and flag per feed or release, keeping the old data.
3. Delete the data for unavailable releases automatically.

## Decision and rationale

Option 2:
- **On an error:** ingest skips that item, keeps its old rows, records `unavailable` with the error, and continues.
- **Old data:** shown as `stale` once it passes the configurable threshold.
- **Exit code:** a distinct partial-success value, 3 (Q-002, `add-ingest-framework` D2).
- **Removal:** taking a release out of service is a manual config change.

See `diagrams/ingest-flow.mmd` and `diagrams/source-status.mmd`.

## Consequences

- Positive: resilient runs; no silent data loss; `/v1/sources` becomes the health view.
- Negative: users may serve stale data unknowingly if they ignore `/v1/sources`.
- New risks: none significant.
- *Note, 2026-11-26 (`harden-ingest-runs` D3):* a panic in a load, on the goroutine that runs it, is handled as that item's failure and skipped and flagged like any other. A panic on a goroutine that upstream starts itself still ends the process. go-cpe's insert commits from a deferred call even during a panic, so a panic inside it can leave partial rows behind the `unavailable` status (`06-ARCHITECTURE.md`, Consistency).
- *Note, 2026-11-27 (`guard-empty-loads` D1, O2):* an empty fetch is a skip-and-flag case too, and a first load that yields nothing fails the same way. Where our code sees the fetch before the write (CPE, the CVE iterator and slice feeds, OVAL, and MSRC inside its transaction), the item is flagged and keeps its rows. For `nvd`, `mitre` and `jvn`, which download inside upstream's insert transaction, the rows are already deleted when the download proves empty, so only the flag is set; the owner accepted this (O2) (`06-ARCHITECTURE.md`, Consistency, "Empty loads").

## Validation and reversal trigger

- Missing-URL test (TEST-011).
- Revisit if users need hard failure; that could be an opt-in `--strict` flag.
