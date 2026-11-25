# Tasks

Documentation only, in this worktree. Each task is one commit, `sync-docs-speed-up-cpe-matching: <step> (<task>)`. The source for every figure is `openspec/changes/archive/2026-11-25-speed-up-cpe-matching/measurements.md`, section "After the fix (task 3.3)" (design D2). These are doc edits, so there are no failing tests to write. Each task's check is a `grep` that shows the old text gone and the new text present.

## 1. ADRs (design D1, D4)

- [x] 1.1 `adr/ADR-005-cursor-pagination.md`:
  - **Decision:** a "CPE lists" point. CPE lists are matched from the CPE rows of the six CPE-bearing tables, read as the read-only role, with upstream's `match` and `isSamePartVendorProduct`, and keep only `CVE-` IDs (`speed-up-cpe-matching` O1, D2, D3, D7). Option 3 is used for matching only; paging, the cache and the cursor are unchanged.
  - **Rationale:** after "Option 3 would couple us…", say where it is now used and why.
  - **Consequences:** the coupling covers the eight CVE-ID columns and the six CPE tables, each pinned by a test. The "New risks" figure becomes about 156 MB with every list cached. First-page latency is no longer open.
  - **Validation:**
    - the CPE line becomes 0.42 s for `linux_kernel` (114 s before), under 1 s for a versioned request, and tens of milliseconds for small products;
    - the trigger is met neither on memory nor on latency;
    - Q-010 is answered.

  Check: `grep -n "114 s\|5 ms per\|Q-010" adr/ADR-005*` shows only the comparison and the answer.
- [x] 1.2 `adr/ADR-001-embed-upstream-libraries.md`:
  - the linkname consequence: `filterByCpe`, `matchRow` and `samePVP`, each with its test; `candidates` was removed (`speed-up-cpe-matching`);
  - the direct-read consequence gains the CPE tables;
  - the risk line names `TestCpeTableQueries` and `TestCpeRowsMatchPerCVEPath`.

  Check: `grep -n candidates adr/ADR-001*` shows only the removal note.

## 2. Architecture and requirements (design D2, D4)

- [x] 2.1 `06-ARCHITECTURE.md`:
  - **List operations:** the `listCveIds` bullet adds that CPE lists hold CVE IDs only; an advisory's own ID, which upstream's Palo Alto and Cisco tables store in place of a CVE ID, is left out (D7).
  - **"Pagination (ADR-005)":**
    - the "CPE lists" bullet becomes the row path: the six joined reads, verified feeds first, the VulnCheck and JVN rule, upstream's row helpers, only `CVE-` IDs, and only flags held during the build. `listCvesByCpe` still reads a page with `Get` and `filterCveDetailByCpeURI`.
    - the "Measured" bullet gets the D2 figures.
  - **"`serve` drivers":** the linkname list.
  - **"Narrow reads":** a sentence on the CPE-row reads (`cpe_rows.go`).

  Check: `grep -n "candidate\|114 s" 06-ARCHITECTURE.md` shows only a comparison.
- [x] 2.2 `02-REQUIREMENTS.md`:
  - FR-004 acceptance adds "CVE IDs only: an advisory's own ID is never listed (`speed-up-cpe-matching` D7)";
  - NFR-003's `serve` figure becomes about 156 MB, citing `speed-up-cpe-matching` `measurements.md`.

  Check: `grep -n "FR-004\|NFR-003" 02-REQUIREMENTS.md`.
- [x] 2.3 `03-QUALITY-ATTRIBUTES.md`: the cache paragraph's CPE sentence becomes the D2 figures, with Q-010 answered. Check: `grep -n "per candidate" 03-QUALITY-ATTRIBUTES.md` is empty.

## 3. Roadmap, validation, questions, index (design D2, D3)

- [x] 3.1 `08-IMPLEMENTATION-ROADMAP.md`: an "Update 2026-11-25, `speed-up-cpe-matching`" note after the `add-cursor-pagination` one:
  - Q-010 is answered (0.42 s);
  - no gate moves;
  - phases 2 and 3 are next.

  The earlier note's Q-010 bullet stays as history. Check: the new note is present.
- [x] 3.2 `09-VALIDATION-PLAN.md`:
  - the intro adds `speed-up-cpe-matching`'s runs: `make test-integration`, `make e2e`, and the measurement;
  - TEST-012 adds `TestCpeListsKeepOnlyCveIDs` (a CPE list with advisory IDs in the tables walks to its end);
  - TEST-019's CPE figures become D2's.

  Check: `grep -n "5 ms per" 09-VALIDATION-PLAN.md` is empty.
- [x] 3.3 `10-OPEN-QUESTIONS.md`: Q-010 in the answered form (design D3), with `speed-up-cpe-matching` `measurements.md` as the evidence. Check: the row starts its decision cell with "**Answered 2026-11-25**".
- [x] 3.4 `README.md`: the status line says `speed-up-cpe-matching` is built and archived, Q-010 answered, phases 2 and 3 next. Check: `grep -n "follows in phase 1" README.md` is empty.

## 4. Agent instructions (design D4)

- [ ] 4.1 `CLAUDE.md`:
  - the `serve` invariant: the linknamed CPE helpers are `filterByCpe`, `matchRow` and `samePVP`, and the module reads the CVE-ID columns (`ids.go`) and the CPE tables (`cpe_rows.go`) itself, each pinned by a test;
  - the repo map row for `internal/source/cve/` adds `cpe_rows.go`.

  Check: `grep -n candidates CLAUDE.md` is empty.
- [ ] 4.2 `openspec/config.yaml`: the same invariant in `context`. Check: `grep -n candidates openspec/config.yaml` is empty, and `openspec validate --all --strict` passes.

## 5. Final checks

- [ ] 5.1 Grep the edited files for stale text: `candidates` (except ADR-001's removal note), `5 ms per`, and `114 s` (only where compared with 0.42 s). Then run lint (`go tool -modfile=tools/go.mod golangci-lint run`), `go test ./...`, `make hooks-test` and `openspec validate --all --strict`. Verify: all pass, and nothing outside the listed files changed (`git diff --stat master`).
