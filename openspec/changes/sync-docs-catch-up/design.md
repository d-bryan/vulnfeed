# Design

## Context

See `proposal.md`, Why. This is a documentation-only change: no Go code, no upstream call, no database role and no OpenAPI output changes. The design rule on naming upstream functions and roles therefore has nothing to apply to. Every fact the docs will state comes from the code on `master` at `9ab3e4e`, cited below by file. Nothing is taken from the archived designs alone.

**Evidence collected for this design (code on `master`):**

| Fact | Source |
|---|---|
| Config keys `database.ingest_dsn`, `database.serve_dsn`, `database.serve_role`, `stale_after` (default `168h`), `ingest.http_proxy` | `internal/config/config.go` 67, 82 to 87 |
| Exit codes 0, 1, 2, 3 | `cmd/vulnfeed/errors.go` 13 to 18 |
| A busy source counts against the run: exit 3 when something else loaded, 1 when nothing did; message "N source(s) busy" | `cmd/vulnfeed/errors.go` 41 to 56, `internal/ingest/run.go` 73 to 79 |
| `ingest` selectors: `<source>` or `all`, `--feed`, `--family`, `--release` | `internal/ingest/source.go` 22, `cmd/vulnfeed/ingest.go` 68 to 70 |
| `meta.source_status` columns and primary key | `internal/db/prepare.go` 14 to 24 |
| Upstream viper keys as set, including `log-json` **true** | `internal/ingest/upstream.go` 32 to 39 |
| No code sets any upstream's `config.Revision` yet | `grep -rn Revision internal cmd`: no match |
| `/readyz` pings the database only, in `internal/api/ready.go`, not `internal/status`; schema-version check deferred to phase 4 | `internal/api/ready.go` 15 to 33 |
| `SourceStatus` fields match `04-DOMAIN-MODEL.md`; an OVAL family is reported in `feed` | `internal/status/endpoint.go` 14 to 29 |
| Compose: services `postgres` (`postgres:18.7-trixie` by digest, unpublished), `vulnfeed` (serve), `ingest` (profile `ingest`); `VULNFEED_PUBLISH_ADDR` default `127.0.0.1`, `VULNFEED_PUBLISH_PORT` default `8080` | `deploy/compose.yaml` 15 to 75 |
| Image: build `golang:1.27.4-trixie`, runtime `distroless/static-debian13:nonroot`, both by digest | `Dockerfile` 4, 15 |
| `deploy/` holds `compose.yaml`, `initdb/10-roles.sh`, `sql/roles.sql`, `e2e.sh`, `README.md` | `ls deploy` |
| Tests by ID: TEST-004 role half (`internal/db/prepare_integration_test.go` 116), TEST-011 framework half (`internal/ingest/run_integration_test.go` 147), TEST-016 (`internal/ingest/lock_integration_test.go` 44, `cmd/vulnfeed/ingest_integration_test.go` 51), TEST-017 part and TEST-018 (`deploy/e2e.sh`, CI job `e2e`) | files as named |
| Every go-cve `Insert<Feed>` is begin, delete, insert, commit in one transaction | `add-ingest-framework` design, Context table, upstream `db/rdb.go` at v0.16.2 |

**Drift beyond the proposal's list, found while collecting the evidence:**
- `06-ARCHITECTURE.md` 175 shows `log-json` as "upstream default, `false`". It was built as `true` (`add-ingest-framework` D7).
- `06-ARCHITECTURE.md` 184 says the values "are confirmed when the skeleton sets them". They are set now, and `internal/ingest/upstream_test.go` asserts them (`cmd/vulnfeed/upstream_settings_test.go` asserts that `serve` and `spec` leave them unset).
- `06-ARCHITECTURE.md` 182 and `CLAUDE.md` 80 describe `config.Revision` as set at ingest startup. It is not set yet: it needs each upstream's `config` package, which arrives with that upstream's module.
- `06-ARCHITECTURE.md` 25 puts the `/readyz` checks in `internal/status`. They live in `internal/api/ready.go`.
- `06-ARCHITECTURE.md` 146 says the Postgres variant and digest "are chosen in the phase 0 skeleton". They were chosen: `18.7-trixie`, pinned by digest.
- `06-ARCHITECTURE.md` 15 and `04-DOMAIN-MODEL.md` 43 to 46 lack `ingest all` and show `--feed` and `--release` without `--family`.
- `02-REQUIREMENTS.md` 20 (FR-010) shows the same partial selector list.
- `09-VALIDATION-PLAN.md`, intro: "Nothing else here has been run yet". Under "not verified": "delete-then-insert replacement for sources other than NVD". It is now confirmed for all of go-cve; go-cpe, goval and MSRC remain.
- `08-IMPLEMENTATION-ROADMAP.md` phase 4 and `diagrams/roadmap.mmd`: "stale detection", which is now built.
- `ADR-008` 32 says the variable names "are set in the phase 0 changes". They are set.
- `ADR-006` 34 has "a distinct partial-success value"; the value is 3.
- `ADR-002` 28 and `04-DOMAIN-MODEL.md` 13 use the "working name `meta`"; it is now the name.
- `openspec/config.yaml` context says "The verified key list is in `spikes/s4/RESULT.md`". That list has `log-json` false, so it no longer matches what was built.

## Goals / Non-Goals

**Goals:**
- Every statement in `docs/architecture/` about built behaviour matches the code at the commit this change lands on.
- Every decision the owner made in `add-local-deployment` and `add-ingest-framework` that the docs left as TBD or open is recorded, with its source.
- Test statuses move only on evidence re-run in this change.

**Non-Goals:**
- Describing anything not yet built (modules, pagination, schema-version readiness) differently from the current design. The planned design text stays as it is, except where it is marked as planned.
- Changing the meaning of any requirement, ADR decision or open question other than recording Q-001 and Q-002 as answered.
- Editing the frozen package snapshot, the archived changes or `../vulnerability-feed-sdk`.

## Decisions

Answered by the owner on 2026-11-25:

| Decision | Answer |
|---|---|
| D1 | **b**, rename the change to fit the pattern: it is now `sync-docs-catch-up` (branch and worktree too) |
| D2 to D8 | the recommended option of each |
| Status lines of `01-PROBLEM-STATEMENT.md` and `06-ARCHITECTURE.md` (found by task 8.1's sweep) | Mark the design approved, since implementation builds on it. Approval does not rule out change: a needed change goes through a superseding ADR or the owner's review, and the goal is not to stray from the architecture and its decisions. ADR Status lines are unchanged |

### D1. How this change is allowed to edit `docs/`

`openspec/config.yaml` 80 and `CLAUDE.md` (Hard rules, Workflow) allow only "a `sync-docs-<name>` change" to edit `docs/architecture/`; the owner's `CLAUDE.local.md` says the same. The change was first named `sync-architecture-docs`, which does not match that name, although the archive hook already treated it as a docs change (`.claude/hooks/docs-sync-after-archive.sh` 42).

| Option | Effect | Cost |
|---|---|---|
| **a. Name this change in the exception** as the one-time catch-up for the archives before the hook | One clause in `openspec/config.yaml` 80 and in `CLAUDE.md`; the owner adds the same clause to `CLAUDE.local.md` | Keeps the change name the owner chose |
| b. Rename the change to fit the pattern (`sync-docs-catch-up`) | No rule edit | The pattern means "follow-up of the archived change `<name>`", and no change is named `catch-up`. It also means a directory and branch rename, and the hook's skip list names the old name |
| c. Split into `sync-docs-add-local-deployment` and `sync-docs-add-ingest-framework` | Fits the rule exactly | Two review rounds over the same sections of `06-ARCHITECTURE.md`; the owner already chose one catch-up change |

Recommended was a. **Chosen: b** (owner): the rule, the hook and `CLAUDE.md` already describe `sync-docs-*` changes, so a matching name needs no rule edit.

**Done before the tasks:**
- the change directory was renamed with `git mv` (`.openspec.yaml` kept);
- the branch and worktree were renamed to `sync-docs-catch-up`.

**Left for the tasks:** `CLAUDE.md` 48 and the hook (12, 42) still name `sync-architecture-docs`. Those mentions are dead now, so the consistency pass removes them; `sync-docs-*` keeps covering this change. The archived `add-ingest-framework/tasks.md` 165 also names it, and archived changes are never edited.

### D2. Writing style for the updates

The last sync (`363ab95`) wrote descriptive files in the present tense and kept dated status entries in the status files. **Recommended: the same.**
- `06`, `04`, `02` and the ADRs state what is true now, inline, with no history narrative. Each edit cites its source (change and decision, for example "`add-ingest-framework` D5") where the doc already cites sources that way.
- `08` and `09` get dated entries ("2026-11-25: …"), as they already do.
- The alternative, an "Updates" appendix per file, keeps a diff-like trail but leaves the main text wrong for anyone who reads only the main text. Not recommended.

### D3. Answered open questions (Q-001, Q-002)

| Option | Effect |
|---|---|
| **a. Keep the rows; mark them answered** with the answer, the date and the source decision (`add-ingest-framework` D5, D2), in both `10-OPEN-QUESTIONS.md` and the copy in `02-REQUIREMENTS.md` | IDs stay stable for anything that cites them, and the history stays readable |
| b. Delete the rows and fold the answers into the requirement text | Shorter tables, but any reference to Q-001 or Q-002 dangles |

**Recommended: a.** The answers themselves:
- **Q-001:** one global default, `stale_after: 168h` (7 days), with a per-source override that each module adds with its own config section. The key name (`sources.<source>.stale_after`) is fixed when the first module adds it.
- **Q-002:** exit 3 when some items loaded and some failed or were busy; 1 when none loaded.

NFR-008's default becomes 7 days, citing Q-001.

### D4. The stale trigger that is not built (`04-DOMAIN-MODEL.md` 61)

The lifecycle says `ok` becomes `stale` when "data age passes the threshold, or the upstream file timestamp stops moving". Only age is built; the ingest design listed the timestamp trigger as a new, deferrable question.

| Option | Effect |
|---|---|
| **a. Age only in the table; a new Q-008 for the timestamp trigger** (working assumption: age only; evidence needed: phase 1 and 2 cadence observations, goval's own 3-day warning) | The doc matches the code, and the idea is kept where open ideas live |
| b. Keep both triggers and mark the second "planned" | Keeps the design intent, but nothing schedules it, so "planned" is not true |
| c. Drop it entirely | Loses an idea the owner wrote down |

**Recommended: a.** `diagrams/source-status.mmd` already says age only and needs no edit. Q-008 is new; adding it changes no decision.

### D5. `config.Revision`

S1 D2 decided where the value comes from (build info). It never decided which code sets it, and no code sets it yet.

**Recommended:**
- Docs: say the value is set by the ingest code when each upstream module lands, `add-cve-module` first, and keep S1 D2 as the source of the value.
- `CLAUDE.md` 80: the same correction.
- Record "where `config.Revision` is set" as an open point for `add-cve-module` (in this design's Open Questions), not as a Q- ID, because it changes no architecture decision.

The alternative is to leave the text as the target design. It keeps reading as built, while no upstream row's `fetch_meta` revision would be filled. Not recommended.

### D6. Test statuses and the evidence behind them

**Recommended:** a status moves only after its check runs green in this change, on the commit the docs describe. The tasks run `make test-integration` and `make e2e` first.

| Test | New status (if the re-run is green) |
|---|---|
| TEST-004 | partial: role recipe passes (`internal/db` integration test); the driver half waits for TEST-021 in `add-cve-module` |
| TEST-011 | partial: framework half passes with the fake source (`internal/ingest`); the missing-URL half waits for a module with releases (phase 2) |
| TEST-016 | pass, with the fake source (`internal/ingest`, `cmd/vulnfeed`); re-run with `cve` when it exists |
| TEST-017 | partial: compose comes up and serves (`deploy/e2e.sh`); ingest per source waits for the modules |
| TEST-018 | pass (`deploy/e2e.sh`, CI job `e2e`). The note says the remote check uses the host's own non-loopback address, not a second machine |
| TEST-005, TEST-020, TEST-021 | unchanged: TEST-005 passes on the first CI run after the owner pushes; the other two have not run |

If a re-run fails, the status stays as it is and the task stops for the owner.

### D7. `machine-readable/*.json`

`CLAUDE.md` and `openspec/config.yaml` both say it lags and must never be cited. `docs/architecture/README.md` and `05-ARCHITECTURE-EVALUATION.md` list it with no warning. Nothing in the repository reads it (no script, Makefile target or CI job).

| Option | Effect | Cost |
|---|---|---|
| **a. Keep it as a dated snapshot** | `docs/architecture/README.md` marks it "snapshot of the 2026-11-24 package; the markdown is canonical"; the `CLAUDE.md` line stays | One line; no drift work ever again |
| b. Regenerate it from the markdown now | Current data | No generator exists in this repo (the original package came from a skill's scripts), so this is hand-editing three JSON files, and they lag again on the next change |
| c. Delete it | No stale copy | Loses the package's traceability data, and the README and `05` lose a reference |

**Recommended: a.**

### D8. Where the new deployment and ingest facts go in `06-ARCHITECTURE.md`

**Recommended:** extend the existing sections; add no new top-level structure.
- **Command table and components table:**
  - `ingest <source>|all [--feed] [--family] [--release]`;
  - exit codes 0, 1, 2, 3;
  - `/readyz` in `internal/api`;
  - `internal/db` added (DSNs, `Prepare`);
  - `deploy/` listing its files.
- **Configuration block:**
  - the three `database.*` keys replace `dsn`;
  - `stale_after: 168h`;
  - `ingest.http_proxy`;
  - remove "arrive with later changes" for the keys that have arrived.
- **"Database setup":**
  - `meta` as the status schema;
  - preparation done by `ingest` (`internal/db.Prepare`), with the first-run script creating only the roles;
  - the image chosen;
  - the upstream-globals table corrected (`log-json` true, set and tested, `config.Revision` per D5).
- **A short "Local deployment (compose)" subsection** under "Database setup":
  - project `vulnfeed-local`;
  - the three services and which credentials each holds;
  - PostgreSQL unpublished;
  - `VULNFEED_PUBLISH_ADDR` and `VULNFEED_PUBLISH_PORT`;
  - a pointer to `deploy/README.md` for usage rather than repeating it.
- **Observability:** upstream log15 lines are routed into the JSON log (`logger: upstream`, `err` as `error`) in every subcommand.

**Alternative:** a separate deployment document. More structure than one compose file needs. Not recommended.

### Smaller updates, no tradeoff

Each is listed in the proposal and gets one task, written per D2:
- FR-010 selectors and the busy exit;
- the race note in `02` (every go-cve feed);
- the `09` intro and the "not verified" list;
- `08`:
  - the phase 0 gate's compose item done;
  - skip-and-flag, status and `/v1/sources` moved to phase 1;
  - stale detection removed from phase 4;
  - the final pre-push step recorded in phase 4 (`harden-e2e-checks`, then `review-security-pass`, then the first push).
- `roadmap.mmd` to match `08`;
- ADR-006 exit value 3; ADR-008 variable names; ADR-002 `meta` as the name. These fill in detail each ADR deferred and change no decision; ADR Status lines are untouched.
- `docs/architecture/README.md` status line;
- `openspec/config.yaml` context: point the key list at `06-ARCHITECTURE.md` "Database setup" and `internal/ingest/upstream.go` instead of S4's list.
- `CLAUDE.md` 48 and `.claude/hooks/docs-sync-after-archive.sh` 12 and 42: drop the dead name `sync-architecture-docs` (D1). The hook's behaviour is unchanged, because `sync-docs-*` already matches this change.

**SDK repository list.** It is not edited here and is collected for the owner, in the archive summary of this change:
- module path and image name `github.com/d-bryan/vulnfeed`;
- error schema `ErrorModel`;
- the `meta` tag with `health`, `ready` and `listSources`;
- the `/readyz` and `/v1/sources` operations;
- the tag and operation-ID conventions.

## Risks / Trade-offs

- [An edit drifts into changing a decision] → Each task edits only the lines named in D1 to D8 and the smaller-updates list. If an edit would change what an accepted ADR, requirement or open question means, the task stops for the owner (proposal, Impact).
- [A test status claims more than the evidence shows] → D6: statuses move only after a green re-run, and the notes say what the check does not cover (fake source, same-host check).
- [The docs are right today and drift tomorrow] → From the next archive on, the hook scaffolds a `sync-docs-<name>` follow-up per change, so drift is caught one change at a time.
- [`sync-docs-catch-up` names no archived change, so a reader may look for an archive called `catch-up`] → The proposal's Why names the two archives it covers, and the archive summary repeats them.

## Migration Plan

Documentation only. The work is one commit per task on branch `sync-docs-catch-up`, then the archive and an ff-merge to `master` when the owner approves. The hook skips `sync-docs-*` archives, so archiving this change creates no follow-up. Rollback is reverting the commits.

## Open Questions

**Q IDs touched:**
- Q-001 and Q-002: answered (D3).
- Q-008: new (D4).
- Q-003 to Q-007: not touched.

**Deferrable, not Q- IDs:**
- Where `config.Revision` is set: decided in `add-cve-module` (D5).
- The per-source `stale_after` key name: fixed when the first module adds its config section.
