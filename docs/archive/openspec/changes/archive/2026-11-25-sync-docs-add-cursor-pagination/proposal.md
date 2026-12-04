# Proposal

## Why

`add-cursor-pagination` was archived on 2026-11-25 (`faba4b1`). It built three things the docs still describe as planned or open:
- the three CVE list operations;
- the pagination mechanism;
- the in-memory list cache.

It also settled ADR-005 (Accepted), Q-003 (answered No) and the phase 1 gate's cursor-walk item. This change brings `docs/architecture/`, `CLAUDE.md` and `openspec/config.yaml` in line with what was built. It starts from the archived design's D9, including the items added after apply, and checks each against the code at `faba4b1`.

## What Changes

**Requirements and questions:**
- `02-REQUIREMENTS.md`:
  - FR-003: numeric order; the operation and spec reference.
  - FR-004: CPE 2.2 URI input, 422 otherwise; `listCvesByCpe`'s details keep only the matching records.
  - FR-005: the feeds are `euvd`, `fortinet`, `paloalto` and `cisco`; `jvn` and unknown feeds are 404, whatever the configuration.
  - Q-003: answered No.
  - NFR-003: `serve`'s memory with the CVE caches (about 148 MB).
- `10-OPEN-QUESTIONS.md`:
  - Q-003 answered No (owner, 2026-11-25).
  - New Q-010, the 114 s first request for the largest CPE lists. The owner chose a direction, `speed-up-cpe-matching`, and the question stays open until that change measures it.
- `03-QUALITY-ATTRIBUTES.md`: the cache-size estimate (line 19) is replaced by the measured figures.

**Design:**
- `adr/ADR-005-cursor-pagination.md`:
  - Status Accepted (owner sign-off, `add-cursor-pagination` O1).
  - The masking reads.
  - The cache's build-on-first-use, singleflight and LRU of 128 CPE lists.
  - The validation figures, and the size "TBD" answered.
  - The example `PageCve` becomes `PageCveDetail`.
- `adr/ADR-001-embed-upstream-libraries.md`:
  - two more linknamed upstream helpers, `candidates` (a method) and `filterByCpe`, each pinned by a test;
  - the narrow per-feed reads under the read-only role.
- `06-ARCHITECTURE.md`:
  - the `internal/api` row: `Paginate`, `Order`, the page queries;
  - "CVE operations": the three list operations;
  - "Pagination (ADR-005)": cursor, order, `limit`, cache and invalidation, CPE matching, JVN;
  - "`serve` drivers": the linknamed helpers, and the narrow reads with their `CVE-` rule and names taken from upstream's models.
- `04-DOMAIN-MODEL.md`: the `Page[T]` example; `AdvisoryCves` ordering and deduplication.

**Status:**
- `09-VALIDATION-PLAN.md`:
  - the intro line for `add-cursor-pagination`;
  - TEST-012 passes;
  - TEST-014's list cases pass;
  - TEST-019's CVE cache figures;
  - the "cache memory" unverified claim settled.
- `08-IMPLEMENTATION-ROADMAP.md`: a dated update. Phase 1's gate is met, with the cursor walk passing and the ingest measured. The phase 1 memory risk is measured. `speed-up-cpe-matching` is next in phase 1, and moves no gate.
- `docs/architecture/README.md`: the status line, and ADR-005's row.

**Repository guidance:**
- `CLAUDE.md`: the repo-map rows for `internal/api` and `internal/source/cve`; the design invariants on linknamed helpers and the narrow reads.
- `openspec/config.yaml`: the same invariant, in one line.

**No change needed:**
- `05-ARCHITECTURE-EVALUATION.md` and `07-DESIGN-PATTERNS.md`;
- ADR-002, 003, 004, 006, 007 and 008;
- `diagrams/` (the phase 1 box already lists the pagination cache);
- `machine-readable/*.json` (a dated snapshot, `sync-docs-catch-up` D7);
- the frozen package snapshot.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. Documentation only; `.openspec.yaml` sets `skip_specs: true`.

## Impact

- **Design IDs:**
  - Requirements: FR-003, FR-004, FR-005, NFR-003.
  - Questions: Q-003 (answered), Q-010 (new).
  - ADRs: ADR-005 (Accepted), ADR-001.
  - Tests: TEST-012, TEST-014, TEST-019.
  - Roadmap: phase 1.
  - No accepted ADR changes meaning. ADR-005 moves from Proposed to Accepted on the owner's recorded sign-off.
- **Roadmap:** phase 1. It records the met gate; it moves nothing.
- **OpenAPI output:** none.
- **Out of scope:**
  - `speed-up-cpe-matching`'s ADR-005 amendment, which its own `sync-docs-*` follow-up applies.
  - Any edit to `../vulnerability-feed-sdk`.
