# Design

## Context

`lift-shared-module-code` is archived at `openspec/changes/archive/2026-11-26-lift-shared-module-code/`. Its design ends with the doc-update list. What it built, from its commits (`git log --oneline --grep '^lift-shared-module-code:'`, 1.1 to 10.1 plus the verify notes, archived in `16132e2`):

| Package | What it holds now |
|---|---|
| `internal/buildinfo` | `ModuleVersion`, which every module's `upstreamVersion` calls; each module keeps `setUpstreamRevision` (D1) |
| `internal/cveid` | `Pattern`, `Valid`, `Compare`, `Sort` (D5). `cve`'s `cveOrder` and OVAL's advisory sort use it (O2). `TestCveIDTagMatchesPattern` holds the four struct tags to `Pattern` |
| `internal/api` | `ReadError` and `Unavailable` (D2; an API error passes through, O1), and `Mount{Module, Close}` (D6) |
| `internal/db` | `LazyDriver[D]`, `LazyPool` (with `Opened`), `ReadFailure`, `OpenCause` (D3). The driver and the pool lock separately; OVAL's GORM handle has its own mutex |
| `internal/cache` | `Lists`, the stamp-scoped cache of `cve` (`cpe:`/128/"CVE") and `cpe` (`pair:`/128/"CPE") (D4). OVAL's `advisoryCache` is unchanged |

- **`cmd/vulnfeed` (D6):**
  - `sourceModules` holds, per module, the `serve` mount and the `spec` registration.
  - `moduleDeps` is `{Ready, Sources, Mounted, Logger}`.
  - `newServeHandler` mounts in order. A failed mount is `usage("database.serve_dsn (<module>): <SourceDSN error>")` and closes what was built, in reverse. Shutdown closes every module in reverse, then the pool.
- **Enforcement (D7):**
  - **archtest:** bans `github.com/vulsio/` and `gorm.io/` imports in non-test files under `cmd/` and every shared package. The shared set is derived (every `internal/` directory except `internal/source`), and the fixture covers six violations.
  - **depguard:** one `shared` rule and one `cmd` rule (`!$test`), verified at depguard v2.2.1.
  - **forbidigo:** `^viper\.\w+$`, except `viper.New`, matched by the anchored issue text.
- **`CLAUDE.md`:** updated by the change (task 9.1).
- **Checks:** `make check`, `make test-integration`, `make e2e` (38/38), lint, strict validation. `api/` is unchanged.

**The docs as they stand at `16132e2`:**
- **`06-ARCHITECTURE.md`:**
  - the Components rows for `cmd/vulnfeed`, `internal/api` and `internal/db` (lines 22-27);
  - the boundary paragraph (line 36), which names only `internal/api`;
  - the wiring bullets (lines 38-41), with `moduleDeps{Ready, Sources, CVE, CPE, OVAL, MSRC, Logger}`, "each later module adds a field" and "closes the four stores with the pool";
  - the cache bullet (line 141): "copied rather than shared, `add-cpe-module` D16".
- **ADR-005:**
  - line 29: "Built as `internal/source/cve/lists.go`";
  - line 36: "the `cpe` module's own cache (`internal/source/cpe/lists.go`)".
- **ADR-003 Consequences:** says nothing about enforcement.
- **`07-DESIGN-PATTERNS.md`, the modular-monolith row:** "one module per source under `internal/source/`", and nothing on shared code.
- **`09-VALIDATION-PLAN.md`, TEST-010:** "Import graph of `internal/source/*` and `internal/api`", with "a fixture proves it catches both violations".
- **`08-IMPLEMENTATION-ROADMAP.md`:** its last note is the phase 4 start (`sync-docs-fix-integration-test-budget`).
- **`openspec/config.yaml`, context:** "internal/api imports no module … internal/archtest and depguard enforce both. Package-level viper calls are banned (forbidigo) outside the one file that sets the upstream globals."

## Goals / Non-Goals

**Goals:**
- Every doc statement about where shared code lives, how `serve` wires modules, and what the boundary checks enforce matches the code at `16132e2`.

**Non-Goals:**
- Restating each lifted function's behaviour. The components table names them, and the code and tests are the reference.
- Superseding or re-deciding any ADR: ADR-003's and ADR-005's decisions are unchanged.

## Decisions

### Owner decisions

None. Every item follows from what was built and the owner's 2026-11-26 decisions, which the archived change records (the D16 reversal, O1, O2, the order).

### D1. `06` is edited in place

- The Components table gains rows for `internal/buildinfo`, `internal/cache` and `internal/cveid`, in the existing column form, after `internal/db`. Each says "imports no upstream package and no module". Dependencies:
  - `buildinfo`: none;
  - `cache`: `golang.org/x/sync`;
  - `cveid`: none.
- The boundary paragraph and the wiring bullets are rewritten in place.
- The cache bullet keeps its behaviour text, and replaces the "copied rather than shared" clause with the shared type and the D16 reversal.

### D2. ADR-005 and ADR-003 gain implementation notes, not new decisions

- **ADR-005:** the two cache bullets name `internal/cache.Lists`, in the dated-amendment form the earlier syncs used ("amended 2026-11-26, `lift-shared-module-code` D4").
- **ADR-003:** one Consequences line on mechanical enforcement (D7).
- **Status lines:** neither changes, because the ADRs' decisions stand; only where and how they are carried out changed.

### D3. `07`: the modular-monolith row's placement cell

The "Scope / placement" cell gains a sentence on where shared code lives:
- in packages outside `internal/source`, which import no upstream and no module;
- each module keeps its linkname drivers, masks, mappers and DTOs.

The "Validation" cell names archtest's three rules. No new row: this is the same pattern, made explicit.

### D4. `09` TEST-010: the method and the status

- The method cell becomes the import graph of `internal/source/*`, the shared packages (derived) and `cmd/`.
- The pass criterion becomes: no module imports another, no shared package imports a module, and no non-test file outside a module imports upstream.
- The status gains "pass (2026-11-26, `lift-shared-module-code`; the fixture catches six violations and allows a test file's upstream import)". The 2026-11-25 entry is kept.

### D5. `08`: a dated note

"Update 2026-11-26, `lift-shared-module-code`": the shared code is lifted (D16 reversed); `bound-serve-database-access` follows, as the owner ordered; no gate moves.

### D6. `openspec/config.yaml`: the boundary invariant, kept short

The file says to keep context short and stable, so the invariant states only the rule, not the package list:
- shared packages import no module;
- only modules import upstream;
- the forbidigo ban covers every package-level viper call except `viper.New`, outside the one file that sets the upstream globals.

The protected-paths hook does not guard this file; it is edited on this `sync-docs-*` branch, as `sync-docs-add-oval-module` did (its task 7.1).

### D7. Items checked that need no change

- **`CLAUDE.md`:** updated by the change.
- **`02`, `04`, `10`:** nothing they state changed.
- **The `oval` component row, OVAL's pagination bullets, and `06`'s CVE ID order text:** still accurate.
- **The OpenAPI contract:** unchanged.

### ADR check

ADR-003 and ADR-005 gain notes only. No decision or Status changes, and no other ADR is touched.

### Sources

- The archived change's design and tasks.
- Its commits and archive commit message (`16132e2`).
- `.golangci.yml`, `internal/archtest/archtest.go`, `cmd/vulnfeed/modules.go` and `serve.go` at `16132e2`.

## Risks / Trade-offs

- **Naming the next change in `08` (`bound-serve-database-access`) can go stale if the order changes.** → The note is dated, as every roadmap note is.

## Migration Plan

None: documentation only.

## Open Questions

None. No Q ID is touched.
