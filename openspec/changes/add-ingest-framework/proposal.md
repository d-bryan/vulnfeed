# Proposal

## Why

Every source module needs the same ingest machinery: run one item at a time, keep going when one fails, record the outcome, keep two runs of a source from colliding, and set the upstream libraries' global settings once. Building it inside `add-cve-module` would bury it in the largest module and leave `cpe`, `oval` and `msrc` to copy it. Doing it first, against a fake source, gives every module a tested framework and settles Q-002 (partial-success exit code) and Q-001 (stale threshold) before any data exists.

## What Changes

- **`internal/ingest`** (new): the orchestration that `vulnfeed ingest` runs (06-ARCHITECTURE.md components; ADR-006, NFR-006, FR-010):
  - a source describes its items (a feed, or a family and release) and loads one item at a time; the framework never knows source internals;
  - a per-source PostgreSQL advisory lock: a second run of the same source exits at once with a message naming it (FR-010, TEST-016);
  - per-item skip and flag: a failed item is logged, recorded `unavailable` with its error, its old rows are kept, and the run continues (ADR-006, BR-004);
  - the upstream libraries' global viper keys, set once at `ingest` start and never in `serve` (S4 RESULT, decision D2: `batch-size` 25).
- **`internal/status`** (new): the status table `meta.source_status` and `GET /v1/sources` (`listSources`, tag `meta`) (FR-011, NFR-008):
  - the table stores ingest outcomes only. `never-loaded`, `stale` and `disabled` are computed when read, so nothing writes to the database except `ingest`;
  - `stale` comes from the last success time and `stale_after`.
- **`vulnfeed ingest`** gains (FR-010):
  - `ingest all`, which runs every known source in a fixed order;
  - the selection flags `--feed`, `--family` and `--release`, owned by the framework and validated by each source;
  - exit code 3 for partial success, and 1 when no item succeeds. This answers Q-002.
- **Configuration** gains:
  - `stale_after`: a duration, default 7 days, with a per-source override that each source module adds with its own config section. This answers Q-001 and the NFR-008 default;
  - `ingest.http_proxy`: optional, passed to the upstreams' `http-proxy` key.
- **Upstream output joins the JSON logs** in every subcommand (NFR-007):
  - log15, which all three vulsio upstreams use and which writes logfmt to standard output by default, is routed into our JSON logger;
  - upstream progress bars are silenced through `log-json`.
- **`Prepare`** also creates the status table, idempotently (ADR-002).
- No source module is added. `ingest cve` keeps failing as an unknown source until `add-cve-module`.

New behaviour not in `docs/architecture/`: the exit code values (3 and 1), `ingest all`, `ingest.http_proxy`, the routing of upstream logs, and computing `stale`, `never-loaded` and `disabled` at read time.

## Capabilities

### New Capabilities

- `ingest-runs`: how an ingest run behaves: items, per-item skip and flag, the per-source lock, the upstream global settings, and the rule that only ingest writes.
- `source-status`: the status of every configured source, feed and release: what is stored, how each state is derived, and `GET /v1/sources`.

### Modified Capabilities

- `service-cli`:
  - the exit codes gain partial success (3);
  - `ingest` accepts `all` and the selection flags;
  - the structured-log requirement covers upstream log lines.
- `service-config`: adds `stale_after` and `ingest.http_proxy`.
- `database-setup`: preparation also creates the status table.

## Impact

- **Design IDs:**
  - implemented: FR-010, FR-011, NFR-006, NFR-007 (upstream lines), NFR-008 (default answered), ADR-006, BR-004 (framework half), Q-001 and Q-002 (answered in design);
  - touched: ADR-001 (upstream globals set by `ingest` only), ADR-002 (status schema `meta`), NFR-005 (`serve` stays read-only), CON-003 (no new upstream pin);
  - tests: TEST-016 (implemented with a fake source); TEST-011 framework half (the real missing URL needs a module).
- **Roadmap:** phase 1 ("CVE module end to end"). It is the first phase 1 change and moves toward the phase 1 gate. The roadmap lists skip-and-flag (ADR-006) under phase 2; this change builds it earlier so the CVE module uses it from the start.
- **OpenAPI output:** yes, additive. It adds `GET /v1/sources` (`listSources`, tag `meta`) and the schemas `SourceList` and `SourceStatus`. Nothing breaks: SDKs regenerated from the new spec gain one method, and older SDKs are unaffected. `info.version` stays `0.1.0` until the v0.1.0 tag (`add-service-foundation` design D6).
- **Code:**
  - new `internal/ingest/` (including the one file allowed to set global viper) and `internal/status/`;
  - changes to `cmd/vulnfeed` (ingest command, module wiring, log routing, exit codes), `internal/config`, `internal/db` (status table DDL), `.golangci.yml` (the forbidigo exclusion for that one file, depguard rules for the two new packages), `internal/archtest`, and the regenerated `api/`.
- **Dependencies:** `github.com/inconshreveable/log15` at `v3.0.0-testing.5+incompatible`, the version all three pinned upstreams require (their `go.mod` at go-cve v0.16.2, go-cpe v0.10.0, goval v0.15.3). No vulsio module is imported.

### Out of scope

- Source modules, their config sections (feed switches, per-source `stale_after`), their `config.Revision`, and the upstream drivers: `add-cve-module` and later.
- Scheduled or automatic refresh. Freshness stays user-driven (NFR-008, owner decision 2026-11-25).
- Stale detection from upstream file timestamps (the second trigger in the source-status lifecycle): deferred.
- The `/readyz` schema-version check: phase 4.
- TEST-011 end to end against a real missing release URL: the OVAL module (phase 2).
- Hosted or multi-user deployment (OOS-006); authentication (OOS-002).
