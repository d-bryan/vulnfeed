# Validation Plan: vulnerability-feed

Spikes retire the unproven assumptions: S1, S2 and S4 in phase 0, and S3 in phase 2. CI gates then protect the contract on every PR to `master`. S1, S2 and S4 ran on 2026-11-24; each result is in `spikes/<id>/RESULT.md`. `add-service-foundation` (2026-11-25) ran TEST-010 and parts of TEST-005 and TEST-018; their rows say how far. Nothing else here has been run yet.

| Test ID | Requirement / ADR | Test method | Input and failure injection | Expected observed result | Status |
|---|---|---|---|---|---|
| TEST-001 (S1) | CON-002 / ADR-002 | Spike | Three upstream drivers on one Postgres with `search_path` set to cve, cpe and oval; run `MigrateDB()` | Each upstream's tables exist only in its own schema; no shared `fetch_meta` | pass (2026-11-24, `spikes/s1/RESULT.md`) |
| TEST-002 (S2) | NFR-002 / ADR-004, ADR-005 | Spike | Two paged endpoints; run `spec`; generate one SDK | Readable `Page` schema names; generator succeeds | pass (2026-11-24, `spikes/s2/RESULT.md`) |
| TEST-003 (S3) | CON-005, FR-007 | Spike | Ported glue for SLES 15 and 12, Leap 16.0 and 15.6, Fedora 45 and 44 | Definitions load for every release | not-run |
| TEST-004 (S4) | NFR-005 | Spike | Construct `RDBDriver`, call `OpenDB()` only, as a read-only role | Queries succeed; no write attempted | partial (2026-11-24, `spikes/s4/RESULT.md`): the property holds, but only through upstream's unexported `db.newDB`; mechanism chosen (`//go:linkname`, S4 D1). Becomes pass when the skeleton implements it with the role recipe in `06-ARCHITECTURE.md` |
| TEST-005 | NFR-001, FR-012 | CI | Run `spec`, then `git diff --exit-code api/` | No diff unless the PR changes the spec on purpose | implemented (2026-11-25, `.github/workflows/ci.yml` job `spec`; `make check` runs it locally and passes); pass after the first CI run |
| TEST-006 | NFR-001 | CI | Breaking-change diff of `openapi-3.0.yaml` against `master` (oasdiff is one option, not yet evaluated) | Breaking changes flagged for review | not-run |
| TEST-007 | NFR-002 / ADR-004 | CI | Generate and compile the five SDKs from `openapi-3.0.yaml` | 5 of 5 compile | not-run |
| TEST-008 | ADR-003, BR-001 | Unit (golden) | Fixture upstream structs mapped to DTO JSON | Output matches the golden files | not-run |
| TEST-009 | ADR-001 | Unit (golden) | Ported ingest glue against small sample feed files per distro | Expected definitions per release; Oracle filter by release correct | not-run |
| TEST-010 | Module boundaries | Unit | Import graph of `internal/source/*` and `internal/api` | No module imports another; `internal/api` imports no module | pass (2026-11-25, `internal/archtest`; a fixture proves it catches both violations) |
| TEST-011 | ADR-006, NFR-006, BR-004 | Integration | Point one loaded release at a missing URL, re-ingest | Run continues; old rows kept; status `unavailable`; partial-success exit code | not-run |
| TEST-012 | ADR-005, FR-003 | Integration | Cursor walk over every paged endpoint; `limit` above the maximum | Each item returned exactly once; limit above maximum gives 422 | not-run |
| TEST-013 | FR-002 | Integration | `POST /v1/cves/batch` with 50 and 51 IDs | 200 and 422 | not-run |
| TEST-014 | BR-002 | Integration | Disable a feed; regenerate the spec; call its endpoint | No spec diff; empty result | not-run |
| TEST-015 | BR-003 | Integration | Request an unconfigured OVAL release | 404 problem+json | not-run |
| TEST-016 | FR-010 | Integration | Two concurrent `ingest cve` runs | Second waits or exits with a lock message | not-run |
| TEST-017 | NFR-004 | End to end | `docker compose up`; ingest one small feed per source; call every endpoint | All return 200 or the expected 404 | not-run |
| TEST-018 | NFR-005, ADR-008 | End to end | With the default configuration, connect to `serve`, and to the compose-published port, from another host | Connection refused | partial (2026-11-25): `serve` binds `127.0.0.1:8080` by default (unit tests in `cmd/vulnfeed`); the remote and compose checks wait for `add-local-deployment` |
| TEST-019 | NFR-003 | Measurement | Full ingest per source | Time and disk recorded; TBDs replaced | not-run |
| TEST-020 | NFR-001 / ADR-004 | CI | Serve a response with one added page-level and one added item-level field to an SDK generated from the current spec (spike S2's `TestAdditiveField`) | The SDK decodes it without error | not-run |
| TEST-021 | ADR-001, NFR-005 | Unit | In each module that owns an upstream driver (`cve`, `cpe`, `oval`), call the linknamed upstream `db.newDB("postgres")` | The driver's `Name()` is `"postgres"`; a rename or signature change fails the bump PR | not-run |

## Security and operational readiness

- **Trust boundaries:**
  - Upstream content is untrusted input: parse defensively, never execute or template it, and pin windows-vuln-feed by commit.
  - No auth in the MVP, so the loopback default (TEST-018) is the control. The bind address is configurable (ADR-008); a user who changes it exposes an API with no auth.
- **Data handling:** no secrets or personal data; every feed is public.
- **Audit:** the status table records every ingest attempt, its outcome and its error.
- **Backup and restore:** not needed. Data is re-derivable by re-ingesting, and `pg_dump` is optional.
- **Observability:** JSON logs, `/v1/sources`, `/healthz`, `/readyz`.
- **CI/CD:** GitHub Actions on `master` (assumed). Spec diff, breaking-change diff, SDK compile, golden and integration tests.
- **Ownership:** Dylan, as the single maintainer.

## Claims that are **not** verified

- That SUSE (checked on a March 2026 mirror only), SLES 12, and Fedora 44 and 45 load (S3).
- Full-ingest time, disk and cache memory, including whether `batch-size` 25 is fast enough.
- `search_path` through a connection pooler such as PgBouncer in transaction mode, or with the keyword DSN form (S1 and S4 used the URL form, direct to Postgres 18.7).
- That the Java and Angular SDKs compile (S2 generated them but compiled only Go, TypeScript fetch and Python).
- Whether `golangci-lint` flags `//go:linkname` in the driver files.
- Why vulsio disabled scheduled fetch CI (go-cve #529, goval #547).
- delete-then-insert replacement for sources other than NVD.
