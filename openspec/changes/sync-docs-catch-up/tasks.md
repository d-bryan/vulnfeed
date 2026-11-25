# Tasks

Documentation only: there is no spec delta, and so no failing test to write first. Each task's check is a command whose output proves the edit: a grep of the doc against the code it describes, or a re-run of the test whose status it records.

Each task is one commit, with a message starting `sync-docs-catch-up:`. Facts come from the evidence table in `design.md` (Context). An edit that would change what an accepted ADR, requirement or open question means stops for the owner.

## 1. Re-run the evidence (D6)

- [x] 1.1 Check that ports 5432 and 8080 are free (`lsof -nP -iTCP:<port> -sTCP:LISTEN`), then run `make test-integration` and `make e2e` (project `vulnfeed-e2e`) on this branch's commit.
  - Verify: both exit 0, and the run names TEST-004 (role half), TEST-011 (framework half), TEST-016, and TEST-017 (part) and TEST-018 (`deploy/e2e.sh`) passing.
  - On any failure, stop: no test status in task 5.1 moves.
  - Record the commit and the date in the task 5.1 commit message.

## 2. `06-ARCHITECTURE.md` (D8, D5)

- [x] 2.1 Update the command table and the components table:
  - `ingest <source>|all [--feed] [--family] [--release]`;
  - exit codes 0, 1, 2, 3 (Q-002);
  - `internal/db` added (DSNs, `Prepare`);
  - the `/readyz` check in `internal/api`;
  - `deploy/` with its five files.

  Verify:
  - `grep -n 'TBD (Q-002)' docs/architecture/06-ARCHITECTURE.md` returns nothing;
  - the selectors match `cmd/vulnfeed/ingest.go` 68 to 70 and `internal/ingest/source.go` 22;
  - the exit codes match `cmd/vulnfeed/errors.go` 13 to 18.
- [x] 2.2 Update the Configuration block:
  - `database.ingest_dsn`, `database.serve_dsn` and `database.serve_role` replace `dsn`;
  - `stale_after: 168h`, with the per-source override arriving with each module (Q-001);
  - `ingest.http_proxy`;
  - the sentence "arrive with later changes" now covers only the keys still to come.

  Verify:
  - `grep -nE '^\s+dsn:|stale_after: TBD' docs/architecture/06-ARCHITECTURE.md` returns nothing;
  - every key and default matches `internal/config/config.go` 67 and 82 to 87.
- [x] 2.3 Update "Database setup":
  - `meta` is the status schema, not a working name;
  - `ingest` prepares schemas, grants and the status table through `internal/db.Prepare`, and the first-run script creates only the roles;
  - PostgreSQL `18.7-trixie` is pinned by digest;
  - in the upstream-globals table, `log-json` is `true` (`add-ingest-framework` D7);
  - the values are set and asserted by `internal/ingest/upstream_test.go` (`cmd/vulnfeed/upstream_settings_test.go` asserts that `serve` and `spec` leave them unset);
  - `config.Revision` is set when each upstream module lands (D5).

  Verify:
  - each `viper.Set` in `internal/ingest/upstream.go` 32 to 39 appears in the table with the same value;
  - `grep -n 'working name\|upstream default, .false.*log-json\|chosen in the phase 0 skeleton' docs/architecture/06-ARCHITECTURE.md` returns nothing.
- [x] 2.4 Add a short "Local deployment (compose)" subsection:
  - project `vulnfeed-local`;
  - the services `postgres` (unpublished), `vulnfeed` (serve credentials only) and `ingest` (profile `ingest`, ingest credentials only);
  - `VULNFEED_PUBLISH_ADDR` (default `127.0.0.1`) and `VULNFEED_PUBLISH_PORT` (default `8080`);
  - a pointer to `deploy/README.md`.

  Add upstream log routing to Observability.

  Verify:
  - the service names, the profile and both variables with their defaults match `deploy/compose.yaml` 15 to 75;
  - the log fields match `cmd/vulnfeed/upstreamlog.go`.

## 3. Requirements, open questions, domain model (D3, D4)

- [x] 3.1 In `10-OPEN-QUESTIONS.md` and the copy in `02-REQUIREMENTS.md`, mark Q-001 and Q-002 answered, with the answers from D3 and the source "`add-ingest-framework` D5" or "D2" and 2026-11-25. Add Q-008 (the stale timestamp trigger; working assumption: age only) to `10-OPEN-QUESTIONS.md`. Set the NFR-008 default to 7 days, citing Q-001.
  - Verify: `grep -n 'TBD: requires user input' docs/architecture/02-REQUIREMENTS.md` returns nothing, and both files show Q-001 and Q-002 with the same answers.
- [x] 3.2 In `02-REQUIREMENTS.md`:
  - FR-010 lists `all` and `--family`, and says a busy source counts against the run (exit 3, or 1 when nothing loaded);
  - the "Concurrent ingest and serve" note says every go-cve feed is replaced in one transaction, while go-cpe, goval and MSRC are unverified.

  Verify:
  - `grep -n 'confirmed for NVD only' docs/architecture/02-REQUIREMENTS.md` returns nothing;
  - the FR-010 wording matches `openspec/specs/ingest-runs` and `openspec/specs/service-cli`.
- [x] 3.3 In `04-DOMAIN-MODEL.md`:
  - the `ok` to `stale` trigger is age only, citing Q-008;
  - the status entity is in schema `meta`;
  - the commands table gains `ingest all`;
  - `SourceStatus` notes that an OVAL family is reported in `feed`.

  Verify:
  - `grep -n 'timestamp stops moving\|working name' docs/architecture/04-DOMAIN-MODEL.md` returns nothing;
  - `diagrams/source-status.mmd` still agrees, with no edit needed.

## 4. ADR detail (no decision changes)

- [x] 4.1 Fill in the details each ADR deferred:
  - ADR-002: `meta` is the status schema's name;
  - ADR-006: the partial-success exit code is 3 (Q-002);
  - ADR-008: `VULNFEED_SERVER_LISTEN`, `VULNFEED_PUBLISH_ADDR` and `VULNFEED_PUBLISH_PORT` replace "are set in the phase 0 changes".

  Verify: `git diff master -- docs/architecture/adr/ | grep -E '^[-+]- Status'` returns nothing (no Status line changed).

## 5. Status files and roadmap (D2, D6)

- [x] 5.1 In `09-VALIDATION-PLAN.md`:
  - set TEST-004, TEST-011, TEST-016, TEST-017 and TEST-018 to the statuses in D6, dated 2026-11-25, each with what the check does not cover;
  - update the intro line;
  - in "not verified", narrow delete-then-insert to go-cpe, goval and MSRC.

  Verify:
  - only rows whose check passed in task 1.1 changed (`git diff master -- docs/architecture/09-VALIDATION-PLAN.md`);
  - TEST-005, TEST-020 and TEST-021 are unchanged.
- [x] 5.2 In `08-IMPLEMENTATION-ROADMAP.md`:
  - add a dated entry: `add-local-deployment` done the compose gate item, and `add-ingest-framework` delivered skip-and-flag, status and `/v1/sources` in phase 1's place;
  - move skip-and-flag (ADR-006) from the phase 2 row to phase 1;
  - remove stale detection from phase 4;
  - record phase 4's final pre-push step: `harden-e2e-checks`, then `review-security-pass`, then the first push.

  Update `diagrams/roadmap.mmd` to match.

  Verify:
  - `grep -n 'stale detection' docs/architecture/08-IMPLEMENTATION-ROADMAP.md docs/architecture/diagrams/roadmap.mmd` returns nothing;
  - the phase 0 entry still lists TEST-005 as open.

## 6. Docs index (D7)

- [x] 6.1 In `docs/architecture/README.md`:
  - set the status line to the current state (phase 0 done but for TEST-005; phase 1 next; date 2026-11-25);
  - mark `machine-readable/` "snapshot of the 2026-11-24 package; the markdown is canonical";
  - leave the ADR table as it is (ADR-005 and ADR-007 still Proposed).

  Verify: `grep -n 'ready for design approval' docs/architecture/README.md` returns nothing, and no `machine-readable/*.json` file changed.

## 7. Repository guidance outside `docs/` (D1, D5)

- [x] 7.1 In `openspec/config.yaml` context, point the upstream key list at `06-ARCHITECTURE.md` "Database setup" and `internal/ingest/upstream.go` instead of `spikes/s4/RESULT.md`.
  - Verify: `openspec validate --all --strict` passes, and `grep -n 'spikes/s4/RESULT.md' openspec/config.yaml` no longer names it as the key list.
- [x] 7.2 In `CLAUDE.md`:
  - line 80: `config.Revision` is set as each upstream module lands (D5);
  - line 48: drop `sync-architecture-docs`;
  - the `machine-readable` line: call it a dated snapshot (D7).

  In `.claude/hooks/docs-sync-after-archive.sh` lines 12 and 42, drop `sync-architecture-docs`.

  Verify:
  - `bash -n .claude/hooks/docs-sync-after-archive.sh` exits 0;
  - the `case` still matches `sync-docs-*`;
  - `grep -rn sync-architecture-docs --exclude-dir=.git .` finds only `openspec/changes/archive/` and this change's own artifacts.

## 8. Final checks

- [x] 8.1 Check that nothing outside the intended files changed:
  - `git diff master --stat -- docs/vulnerability-feed-unified-vulnerability-api-design-package.md docs/architecture/machine-readable/` is empty.
  - A sweep of every phrase removed above returns nothing across `docs/architecture/`: `dsn:`, `stale_after: TBD`, `TBD (Q-002)`, `working name`, `confirmed for NVD only`, `timestamp stops moving`, `ready for design approval`.
- [x] 8.2 Run `go tool -modfile=tools/go.mod golangci-lint run`, `go test ./...` and `openspec validate --all --strict`.
  - Verify: all three pass (the code is unchanged, so this confirms the branch is clean before archive).

## Workflow follow-up

- Archive with `/openspec-archive-change sync-docs-catch-up`. The summary lists the IDs moved (Q-001 and Q-002 answered, Q-008 new, TEST-004, 011, 016, 017 and 018) and the SDK-repository list for the owner (design, "SDK repository list"). The hook skips `sync-docs-*` archives, so no follow-up is created.
- ff-merge `sync-docs-catch-up` into `master` after the owner approves, then remove the worktree and branch. No push.
