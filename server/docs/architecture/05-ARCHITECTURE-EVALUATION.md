# Architecture Evaluation: vulnerability-feed

Recommendation: **A, a modular monolith embedding the upstream libraries**. It is the only candidate that doesn't fail a hard constraint. Its feasibility was provisional until TEST-001 proved schema isolation (CON-002), which it did on 2026-11-24. The weighted numbers below are declared judgments, not measurements.

## Architecturally significant requirements

- **NFR-001, NFR-002:** the contract must survive upstream churn and generate five SDKs. This drives own DTOs and adapters.
- **CON-002:** SQLite files in `storage.dir`, one generation per item and load (ADR-009). At this evaluation (2026-11-24) it was PostgreSQL with one schema per source, needed because upstream table names collide (ADR-002, superseded).
- **CON-003:** upstream code used as libraries. This rules out B and C.
- **NFR-004:** one-command local run. This counts against C and D.
- **NFR-006, BR-004:** skip-and-flag resilience. This drives service-owned status records, the status files `status/<source>.json` (a table until 2026-12-05).
- **FR-012:** spec export without a database, so the API must be buildable with no DB.

## Hard-constraint feasibility

| Candidate | Hard constraints passed | Failed | Unknown | Status |
|---|---|---|---|---|
| A. Modular monolith embedding upstream libraries | CON-001, CON-002 (TEST-001, 2026-11-24), CON-003 | none | none | feasible |
| B. Upstream CLIs build the DBs; Huma API reads them | CON-001 | CON-003 | CON-002 | infeasible |
| C. Huma proxy in front of the upstream echo servers | CON-001 | CON-003 | CON-002 | infeasible |
| D. One microservice per source behind a gateway | CON-001, CON-003 | none | CON-002 | provisional |

## Distinct architecture dimensions

- **Deployment:** one binary, with its data in `storage.dir` (a compose volume); no database service (ADR-009).
- **Internal structure:** four source modules, each with an adapter (store and mapper) and its Huma operations, and no imports between them.
- **Communication:** synchronous HTTP reads; `ingest` is a separate CLI run with no messaging.
- **Data ownership:** every file under `storage.dir`, the status files included, is this service's: its schemas, written by `ingest` only. No upstream schema remains (ADR-009).
- **Consistency:** each item is replaced whole, by publishing a new generation; readers see the old or the new data (ADR-009).

## Evaluated options

| Candidate | Strengths | Costs | Key risk | Confidence |
|---|---|---|---|---|
| A (simplest viable baseline) | One deployable; contract isolated by DTOs; one upstream version for writing and reading | Port goval's unexported fetch glue; manage global viper keys; skip `MigrateDB()` in `serve` | Schema isolation (TEST-001); copied glue drifting from upstream | medium |
| B | Least code; upstream fetch commands stay authoritative | Two toolchains; writer and reader versions can drift unnoticed | Silent schema mismatch after an upstream bump | medium |
| C | Fastest first response | Four or more processes; upstream's untyped HTTP contract leaks into the API | Contract instability (NFR-001) | high |
| D | Isolated failures and scaling | Several deployables for one maintainer and one user | Overengineering; operational burden | high |

## Weights, evidence and sensitivity

These are declared weights and scores on a 1 to 5 scale, from `machine-readable/architecture-evaluation.json`, run through `scripts/evaluate_candidates.py`.

| Criterion | Weight | A | B | C | D |
|---|---:|---:|---:|---:|---:|
| Contract stability | 35 | 5 | 4 | 2 | 4 |
| Local operability | 25 | 4 | 3 | 2 | 1 |
| Delivery effort | 20 | 3 | 4 | 5 | 1 |
| Upstream evolvability | 20 | 4 | 2 | 3 | 4 |
| **Weighted fit** | | **4.15** | 3.35 | 2.80 | 2.65 |

The script's built-in sensitivity check didn't run, because no candidate is confirmed feasible while CON-002 is unknown. A manual check, shifting each weight ±20% one at a time, left A in first place in all eight cases, with a margin over B of at least 0.70. TEST-001 has since confirmed A feasible; the script's sensitivity check has not been re-run.

## Recommendation and reversal conditions

Adopt A (ADR-001), on the condition that TEST-001 passes. The condition was met on 2026-11-24.

Revisit if:
- **TEST-001 fails and the fallback also fails.** The fallback is one database per source on the same server. (Moot since 2026-12-05: ADR-009 replaced PostgreSQL.)
- **The copied goval fetch glue grows larger than the rest of the service.** That would favour B.
- **The service ever needs independent deployment or scaling per source.** That would favour D, and it is not expected.

*Note, 2026-12-10 (ADR-009):* the feasibility table and the scores above are the 2026-11-24 evaluation, when CON-002 was PostgreSQL. ADR-009 changed the storage inside candidate A, not the candidate: A stays the modular monolith embedding the upstream fetchers, converters and models, and needs no schema isolation now that each source writes its own SQLite files. The evaluation was not re-run.
