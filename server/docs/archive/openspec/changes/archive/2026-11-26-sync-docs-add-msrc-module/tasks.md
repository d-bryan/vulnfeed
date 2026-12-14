# Tasks

Documentation only, in this worktree. Each task is one commit, `sync-docs-add-msrc-module: <step> (<task>)`. Every figure comes from `openspec/changes/archive/2026-11-26-add-msrc-module/measurements.md` (design D3). Every rule comes from that change's design (O1 to O8, D1 to D16) and its synced specs. These are doc edits, so there are no failing tests to write. Each task's check is a `grep` that shows the old text gone and the new text present. Nothing under `docs/` other than `docs/architecture/` is touched, and `machine-readable/*.json` is not edited. Paths below are relative to `docs/architecture/` unless they say otherwise.

## 1. ADRs (design D1, D2)

- [x] 1.1 `adr/ADR-007-pinned-upstream-and-config-release-scope.md`:
  - **Pins:** after "windows-vuln-feed at a specific commit", add a dated note. The pin is the code pin in `go.mod` (`v0.0.0-20261125090156-eaf98924d2a7`). The data comes from `sources.msrc.ref`, default `main`, resolved once per run to a commit that `/v1/sources` records as `upstreamVersion`. Setting the ref to a SHA pins the data, and is the rollback (owner, `add-msrc-module` O1, 2026-11-25).
  - **Consequences:** the "pins go stale" risk notes that the MSRC code pin can stay old while its data stays fresh. The `model` types have not changed since 2023-01-12, and `TestMsrcFieldCoverage` catches a change at the next bump.
  - **Status:** unchanged, Proposed.

  Check: `grep -n "sources.msrc.ref\|TestMsrcFieldCoverage\|Status: Proposed" adr/ADR-007*`.
- [x] 1.2 `adr/ADR-005-cursor-pagination.md`: the MSRC bullet becomes "**MSRC:** no paged endpoint. Both MSRC operations are single-key lookups (`add-msrc-module` O2)." The Status line is unchanged.

  Check: `grep -n "paginates in SQL" adr/ADR-005*` finds nothing; `grep -n "add-msrc-module" adr/ADR-005*` finds the bullet.
- [x] 1.3 `adr/ADR-001-embed-upstream-libraries.md`, Consequences: one bullet. The `msrc` module imports only windows-vuln-feed's `pkg/vulnerability/model` and `pkg/supercedence/model`, so it has no upstream driver, no linkname and no upstream globals (`ApplyUpstreamSettings` is a no-op). It owns its tables and migrations, which only `ingest` applies (`add-msrc-module` D1, D5).

  Check: `grep -n "msrc" adr/ADR-001*`.

## 2. Architecture and domain model (design D5, D7)

- [x] 2.1 `06-ARCHITECTURE.md`, status, components, wiring and trust:
  - **Status line:** "ADR-005 and ADR-007 remain Proposed" becomes "ADR-007 remains Proposed" (D5).
  - **`internal/source/msrc` row:**
    - holds: own tables and migrations, run by `ingest` only; a streaming JSON loader with record checks and a one-transaction replace; a lazy read-only store; mapper; Huma ops (D1, D3 to D8);
    - depends on: windows-vuln-feed's two `model` packages;
    - failure: whole-feed skip and flag; a failed load keeps the rows.
  - **`internal/ingest` row:** add the optional `LoadedVersioner` hook (D7).
  - **`internal/db` row:** add `IsUndefinedTable` and `IsUnreachable`, shared by every module (D9).
  - **Wiring paragraph** (D5):
    - `newSources` returns `cve`, `cpe`, `msrc`; `oval` will go before `msrc`, matching `db.SourceSchemas`;
    - `moduleDeps{Ready, Sources, CVE, CPE, MSRC, Logger}`;
    - `newServeHandler` closes the three stores with the pool.
  - **Trust boundary 1:** "windows-vuln-feed is pinned by commit" becomes "windows-vuln-feed's code is pinned by commit; its data commit is resolved from `sources.msrc.ref` and recorded with each load (O1)".

  Check: `grep -n "ADR-007 remains Proposed\|LoadedVersioner\|IsUnreachable\|cve\`, \`cpe\`, \`msrc\|data commit" 06-ARCHITECTURE.md`; `grep -n "Today that is" 06-ARCHITECTURE.md` finds nothing.

  Also corrected in apply: the `ingest` row of the command table said every source runs `NewDB()` (migrates). It now notes that `msrc` applies its own migrations instead.
- [x] 2.2 `06-ARCHITECTURE.md`, operations, pagination and configuration:
  - **An "MSRC operations" section** after "CPE operations" (D8, O2 to O5; spec `msrc-source`):
    - both operations are unpaged single-key lookups;
    - `cveId` must match `^CVE-\d{4}-\d{4,}$`, and `kbId` must be 5 to 8 digits; anything else is 422 before a read;
    - 404 for an unknown ID, a disabled source (even with rows left), or a schema `ingest` never migrated; the KB detail says no supersedence is recorded (O4);
    - 503 while PostgreSQL is unreachable, naming no host, role or password, with recovery without a restart; any other error is a 500 that hides its cause;
    - values are as published: scores and dates are strings, and text may hold HTML;
    - `kbIds` is the full, transitive set of successors.
  - **"Pagination (ADR-005)":** delete "MSRC paginates in SQL" (O2).
  - **Configuration block:**

    ```yaml
    msrc:
      enabled: true
      ref: main            # a branch, tag or commit SHA of windows-vuln-feed; a SHA pins the data
      stale_after: ""      # optional; unset uses the global stale_after (Q-001)
    ```

    It replaces `ref: <pinned windows-vuln-feed commit>`.

  Check: `grep -n "MSRC operations\|5 to 8 digits\|ref: main" 06-ARCHITECTURE.md`; `grep -n "paginates in SQL\|pinned windows-vuln-feed commit" 06-ARCHITECTURE.md` finds nothing.
- [x] 2.3 `06-ARCHITECTURE.md`, database, deployment, consistency and observability:
  - **"Database setup":**
    - one paragraph: the `msrc` module's own migrations (`schema_migrations`, then version 1: `vulnerabilities`, `kb_supersedence`, `load_meta`) run in `Load`, as the ingest role, on the `search_path=msrc` DSN, after `Prepare`, so the default privileges give `serve` `SELECT`; a newer database version fails the load (D5);
    - the status table's version column: "the upstream version" becomes "the upstream version: the data commit for `msrc`, kept when a load fails; the library version for the others" (D7, O6).
  - **"Local deployment":** `deploy/e2e.sh` runs 30 checks, not 22. Add a bullet: `ingest msrc` against live GitHub data; `/v1/sources` shows a 40-character commit; both operations return 200 for IDs taken from the loaded rows and 404 for well-formed unknown IDs (D14).
  - **"Consistency":** "per-feed replacement inside upstream transactions" gains: "MSRC replaces both of its tables in one transaction of its own, `DELETE` then `COPY`, with each record checked as it streams. A reader sees the old rows until the commit. A load whose commit is already loaded changes nothing (D6, O8)."
  - **"Observability":** a source's single unnamed item, such as `msrc`'s, is logged under the source's name.

  Check: `grep -n "schema_migrations\|30 checks\|DELETE\` then \`COPY\|unnamed item" 06-ARCHITECTURE.md`.
- [x] 2.4 `04-DOMAIN-MODEL.md`:
  - **MSRC source row:** the data is windows-vuln-feed's `dist/*.json.gz` at the commit `sources.msrc.ref` resolves to (O1); decoding uses `pkg/vulnerability/model` and `pkg/supercedence/model`.
  - **`MsrcVulnerability` row:**
    - its fields: `cveId`, `title`, `description`, `faqs[]`, `tag`, `cna`, `exploitStatus`, `mitigation`, `workaround`, `products[]`, `url`, `acknowledgments[]`, `revisions[]`;
    - values as published, with scores and dates as strings;
    - new rows for `MsrcProduct`, `MsrcScoreSet`, `MsrcKb`, `MsrcAcknowledgment` and `MsrcRevision`, with their fields (D10).
  - **`KbSupersedence` row:** `kbId`, `supersededBy.kbIds[]` (`KbSupersededBy`), every successor, direct or transitive (O3). Remove `updateId`, `product` and `updateIds`, which upstream's build never writes.
  - **`SourceStatus` row:** `upstreamVersion` is the data commit for `msrc`, and the library version for the other sources (O6).
  - **`ingest msrc` row:** its input becomes "`sources.msrc.ref` resolved to a commit; an unchanged commit is skipped" (O8). The transaction column stays "One transaction".

  Check: `grep -n "MsrcProduct\|kbIds\|sources.msrc.ref" 04-DOMAIN-MODEL.md`; `grep -n "updateId" 04-DOMAIN-MODEL.md` finds nothing.

## 3. Requirements and quality attributes (design D3, D6)

- [x] 3.1 `02-REQUIREMENTS.md`:
  - **FR-009 acceptance:**
    - both operations return 200 for ingested data;
    - 404 for an unknown ID, a disabled source, or before the first load; the KB 404 says no supersedence is recorded (O4);
    - 422 for `cveId` outside `CVE-<year>-<4+ digits>` and `kbId` outside 5 to 8 digits (O5);
    - 503 while the database is down.
    - The status column stays Draft (D6).
  - **CON-003:** "windows-vuln-feed at a pinned commit (no tags)" becomes "windows-vuln-feed's code at a pinned commit (pseudo-version in `go.mod`; no tags), its data fetched at `sources.msrc.ref`, default `main`, and recorded per load (`add-msrc-module` O1)".
  - **"Concurrent ingest and serve":** "goval and MSRC are unverified" becomes "goval is unverified. MSRC replaces its tables with `DELETE` and `COPY` in one transaction of its own, which `TestLoadReadsDuringLoad` shows readers see as old or new, never a mix (`add-msrc-module` D6)."
  - **A-005:** "Held for MSRC too, 2026-11-26": `ingest msrc` read `api.github.com` (one call per run, 60 per hour per address) and `raw.githubusercontent.com` anonymously (`make e2e`, `measurements.md`).
  - **NFR-003:** "MSRC, measured 2026-11-26 (`add-msrc-module` `measurements.md`): 3.1 s, 80 MB in the `msrc` schema, 30.8 MB peak in the ingest container (cgroup `memory.peak`); an unchanged commit takes 0.2 s and downloads nothing." OVAL stays `TBD`.

  Check: `grep -n "5 to 8 digits\|sources.msrc.ref\|Held for MSRC\|30.8 MB" 02-REQUIREMENTS.md`; `grep -n "goval and MSRC are unverified" 02-REQUIREMENTS.md` finds nothing.
- [x] 3.2 `03-QUALITY-ATTRIBUTES.md`:
  - the NFR-003/NFR-004 row adds the MSRC figures;
  - the "measured" line reads "CVE, CPE and MSRC are measured", and adds `add-msrc-module` `measurements.md`;
  - the open item stays OVAL's.

  Check: `grep -n "MSRC" 03-QUALITY-ATTRIBUTES.md`.

  Also corrected in apply: the NFR-003/NFR-004 row still read "CPE and OVAL: TBD … partly measured (CVE)" after `sync-docs-add-cpe-module`. It now carries the CPE figures (392 s, 913 MB, 4.79 GiB peak, sampled) and the status "partly measured (CVE, CPE, MSRC)".

## 4. Roadmap, validation, open questions and status (design D3, D4)

- [x] 4.1 `08-IMPLEMENTATION-ROADMAP.md`:
  - **The phase 3 row:**
    - "at the pinned commit" becomes "at the commit `sources.msrc.ref` resolves to";
    - drop "SQL keyset pagination" (O2);
    - the rollback becomes "set `sources.msrc.ref` to the previous data commit" (O1).
  - **"Update 2026-11-26, `add-msrc-module`":**
    - phase 3's gate is met: both MSRC operations are in `api/`, and the golden tests pass (D4);
    - FR-009 is built; the data follows `main` by default, with the commit recorded in `/v1/sources`;
    - TEST-019 for MSRC is measured (3.1 s, 80 MB, 30.8 MB peak);
    - `ingest.LoadedVersioner` and the shared `internal/db` error checks came with it;
    - next: OVAL with spike S3 (phase 2), then phase 4.

  Check: `grep -n "keyset\|Re-pin the previous commit" 08-IMPLEMENTATION-ROADMAP.md` finds nothing; `grep -n "add-msrc-module" 08-IMPLEMENTATION-ROADMAP.md` finds the note.
- [x] 4.2 `09-VALIDATION-PLAN.md`:
  - **Intro:** add `add-msrc-module`'s runs (2026-11-26).
  - **TEST-004:** MSRC case passes: `TestServeMsrcReadsReadOnly`, `TestServeMsrcNeverLoaded`, `TestMigrateCreatesTables`.
  - **TEST-008:** MSRC passes: `TestGoldenMsrcVulnerability`, `TestGoldenKbSupersedence`, `TestMsrcFieldCoverage`.
  - **TEST-011:** MSRC passes: `TestIngestMsrcFailsExit1`, `TestLoadFailureKeepsRows`.
  - **TEST-014:** MSRC passes: `TestServeMsrcDisabledWithOldRows`, `TestSpecIgnoresMsrcConfig`.
  - **TEST-016:** re-run with `msrc`: `TestIngestMsrcBusyExit1`.
  - **TEST-017:** the MSRC part passes against live data. `make e2e` has 30 checks; OVAL's part is still to come.
  - **TEST-019:** MSRC measured (D3 figures).
  - **TEST-021:** no change, since `msrc` owns no driver.
  - **Trust boundaries:** "pin windows-vuln-feed by commit" becomes "pin windows-vuln-feed's code by commit, and record the data commit with each load (O1)".
  - **"Claims that are not verified":**
    - the delete-then-insert line keeps only goval, and its parenthesis adds "and for MSRC's own one-transaction load";
    - the OVAL measurement line reads "measured for CVE and CPE on 2026-11-25 and MSRC on 2026-11-26".

  Check: `grep -n "Msrc\|add-msrc-module" 09-VALIDATION-PLAN.md`; `grep -n "goval and MSRC" 09-VALIDATION-PLAN.md` finds nothing.
- [x] 4.3 `10-OPEN-QUESTIONS.md`:
  - **Q-001:** the answer adds that `msrc` has its own optional `sources.msrc.stale_after`, unset (`add-msrc-module` D12). Values still wait on observing each upstream's cadence.
  - **Q-008:** add the note from design Open Questions. `/v1/sources` records `msrc`'s loaded data commit, so a frozen upstream shows as an unchanged commit while the item stays `ok`. The question stays open.

  Check: `grep -n "sources.msrc.stale_after\|unchanged commit" 10-OPEN-QUESTIONS.md`.
- [x] 4.4 `README.md`: the status line says phase 3's gate is met. The MSRC module (`add-msrc-module`: `getMsrcVulnerability`, `getKbSupersedence`, `ingest msrc` at `sources.msrc.ref`) is built and archived, and OVAL with spike S3 (phase 2) is next. That replaces "and the MSRC module (phase 3) are next". The date stays 2026-11-26 or moves to the edit date.

  Check: `grep -n "phase 3" README.md`.

## 5. Outside `docs/architecture/` (design D7)

- [x] 5.1 `openspec/config.yaml`, `context`, the first invariant: add design D7's `msrc` sentence. Then run `openspec validate --all --strict`.

  Check: `grep -n "msrc module" openspec/config.yaml`.
- [x] 5.2 `CLAUDE.md`: check, without editing, that the repo-map rows (`internal/ingest` with `LoadedVersioner`, `internal/source/msrc` with `msrctest/`, `internal/db` with `pgerr.go`) and the MSRC invariant paragraph match the code at d358e87. Record "no change" in the commit message, or fix a mismatch found.

## 6. Final checks

- [x] 6.1 Stale-text sweep over `docs/architecture/` for `paginates in SQL`, `keyset` in the phase 3 row, `pinned windows-vuln-feed commit`, `updateId`, `goval and MSRC`, `Today that is`, `22 checks` and `remain Proposed`. Each must be gone or have a reason to stay. Then run, each on its own:
  - `go tool -modfile=tools/go.mod golangci-lint run` (unchanged code; it must still pass);
  - `go test ./...`;
  - `make hooks-test`, whose protected-paths hook must allow the `docs/architecture/` edits on this `sync-docs-*` branch;
  - `openspec validate --all --strict`.

  Record the results in the final commit message.

## Workflow follow-up

- After the owner reviews this planning, apply it (`/openspec-apply-change sync-docs-add-msrc-module`), then archive it. A `sync-docs-*` archive starts no further follow-up.
