# Provenance of the CLAUDE.md rules

This file is not loaded automatically. Read it only when you need the reason behind a rule in CLAUDE.md. The `.claude/rules/*.md` files carry their own citations inline.

## How to read a citation

- **`add-cve-module` D2** names an archived change and a decision (D) in its `design.md`: `docs/archive/openspec/changes/archive/<date>-add-cve-module/design.md`.
- **O1 c** names an owner decision (O) in the same file.
- **S1 to S4 decision Dn** is in `spikes/s<N>/RESULT.md`.
- **ADR-, FR-, NFR-, BR-, CON-, Q-, TEST- and OOS- IDs** are in `docs/architecture/`.
- Changes planned from 2026-12-04 on are specs in `docs/superpowers/specs/`.

## Citations by section

### Sources of truth

`docs/architecture/machine-readable/*.json` is kept but not updated (`sync-docs-catch-up` D7). It has no Q-005 to Q-008, and it flattens ADR-008 to accepted.

### Workflow

- The OpenSpec process was retired, and the Superpowers flow adopted, on 2026-12-04 (the `retire-openspec` commits).
- How `docs/architecture/` follows the code is to be redesigned (owner, 2026-12-04).

### Hard rules

- **ADR-005:** the page sizes were accepted 2026-11-24; the mechanism was signed off 2026-11-25 (`add-cursor-pagination` O1).
- **ADR-007:** accepted by the owner (`add-oval-module` O5, 2026-11-26).
- **ADR-008:** owner sign-off 2026-11-24.
- **Pinned tools:** `uniform-tool-modules`.
- **Branch flow:** `feature/<name>` into `master` by the owner, 2026-12-10, which retired the `staging` step of `add-staging-branch-flow` D1 to D6; the rest of D1 to D6 (merge commits, CI checks, pre-commit rules) still holds.

### Commands

- **`make sync` exit codes:** `add-make-up-sync` O1.
- **CI runs no database:** `simplify-ci-release`.
- **`make api-breaking`:** TEST-006.

### Design invariants

- **Linkname drivers.** `newDB` via linkname and the `Name() == "postgres"` test come from S4 decision D1. `TestLinknameSignatures` comes from `strengthen-test-suite` D1.
- **Upstream globals.**
  - `ingest` sets them once: `add-ingest-framework` design D7, D14, and `spikes/s4/RESULT.md`.
  - One global `batch-size`: S4 decision D2.
  - `config.Revision` from build info: S1 decision D2. Setting it through `ApplyUpstreamSettings`: `add-cve-module` design D2.
  - `http-proxy` empty with a bounded default transport: `harden-ingest-fetch` D1 to D3 and owner decision O1 b. The git environment: D5.
- **Upstream logs.** Routing log15 into our logger is output routing, not an upstream setting, so `serve` and `spec` do it too (`add-ingest-framework` design D6).
- **Bounded `serve`.** `bound-serve-database-access`. The 499 status for a client that left is D6 and O4.
- **Status.** Derived states and no timer refresh: NFR-008.
- **Module boundaries.** TEST-010; `lift-shared-module-code` D2, D6, O1.
- **Host check.** `harden-serve-http` O1 c (421 on every path). The server limits and shutdown are `harden-serve-http` D1 to D3, O2 and O3.
- **Loopback default.** ADR-008.
- **Containers.** Hardening and the roles script: `harden-deployment-config` D1, D2, D5. No hard memory limit, so skip-and-flag still runs: ADR-006. `GOMEMLIMIT`: `bound-ingest-memory` D1 to D3.

### Repo map

- **`version` subcommand:** `add-goreleaser` D3.
- **Spike code untracked:** `untrack-spikes-generate-licences` D1.
- **README scope:** `add-readme-and-license` D6.
- **Examples:** `add-examples` D1 to D3, D6, and OOS-001.

### Local environment

**Bash guard limits:** `strengthen-test-suite` task 7.2, three review rounds approved by the owner on 2026-11-27, plus a fourth security review after the merge.
