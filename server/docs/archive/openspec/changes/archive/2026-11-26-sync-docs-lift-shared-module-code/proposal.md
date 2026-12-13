# Proposal

## Why

`lift-shared-module-code` was archived on 2026-11-26 (commit 16132e2). It reversed `add-cpe-module` D16 for the pieces the source modules shared, which moved:
- the version lookup, the CVE ID rule, the read-error mapping, the lazy store handles and the list cache into packages outside `internal/source`;
- `serve` onto a single mount table;
- archtest, depguard and forbidigo to enforce that only source modules import upstream.

`docs/architecture/` still describes:
- the copies ("copied rather than shared, `add-cpe-module` D16");
- the four reader fields of `moduleDeps`;
- a TEST-010 that covers only `internal/source/*` and `internal/api`.

This follow-up brings the documentation in line with what was built.

## What Changes

Documentation and `openspec/config.yaml` only. Each item names its design ID. The evidence:
- the archived change `openspec/changes/archive/2026-11-26-lift-shared-module-code/`: its design (D1 to D7, O1, O2, and the D3 and D6 notes added at verify), its `tasks.md`, and the archive commit;
- its commits (`git log --grep '^lift-shared-module-code:'`).

- **`06-ARCHITECTURE.md`:**
  - **Components table:**
    - the `internal/api` row gains `ReadError`/`Unavailable` (an API error passes through, O1) and `Mount`;
    - the `internal/db` row gains `LazyDriver`, `LazyPool`, `ReadFailure` and `OpenCause`;
    - new rows for `internal/buildinfo`, `internal/cache` and `internal/cveid` (D1, D4, D5);
    - the `cmd/vulnfeed` row names the `sourceModules` table (D6).
  - **The boundary paragraph** (ADR-003, TEST-010): shared packages are every `internal/` directory except `internal/source`, and import no module. Only modules import upstream packages. archtest and depguard enforce all three (D7).
  - **Wiring:**
    - `sourceModules`, with each module's `Mount` for `serve` and `Register` for `spec`;
    - `moduleDeps{Ready, Sources, Mounted, Logger}`;
    - `newServeHandler` mounts in order, reports a failed mount as a usage error naming the module, and closes the modules in reverse, then the pool.

    The four reader fields and "each later module adds a field" are gone.
  - **"Pagination", the cache bullet:** the `cve` and `cpe` caches are one shared `internal/cache.Lists`, each configured with its LRU prefix, size and label. "Copied rather than shared (`add-cpe-module` D16)" becomes "shared since `lift-shared-module-code`, which reversed D16". OVAL's advisory cache keeps its own design (D4).
- **ADR-005** (`adr/ADR-005-cursor-pagination.md`): the cache bullet and the CPE module bullet name `internal/cache.Lists` as where the cache is built, an implementation note like the earlier amendments. The decision and the Status are unchanged.
- **ADR-003** (`adr/ADR-003-own-versioned-dtos.md`): Consequences gains one line. The rule "upstream types never leave their module" is now enforced mechanically: archtest and depguard reject any upstream import outside `internal/source/<x>`. The decision and the Status are unchanged.
- **`07-DESIGN-PATTERNS.md`:** the modular-monolith row notes where shared code lives, in packages outside `internal/source` that import no upstream and no module, while each module keeps what must name its upstream (linkname drivers, masks, mappers, DTOs).
- **`09-VALIDATION-PLAN.md`, TEST-010:**
  - The row describes the three rules: modules, the derived shared set, and the upstream-import rule over `cmd/` and the shared packages.
  - Its status gains the 2026-11-26 run: the fixture catches six violations, and allows a test file's upstream import.
- **`08-IMPLEMENTATION-ROADMAP.md`:** a dated note. `lift-shared-module-code` is done, and `bound-serve-database-access` follows, as ordered. No gate moves.
- **`openspec/config.yaml`, context invariants:** the module-boundary line says shared packages import no module, only modules import upstream, and forbidigo bans every package-level viper call except `viper.New`, outside the one file that sets the upstream globals.
- **No change needed:**
  - **`CLAUDE.md`:** updated by the change itself (task 9.1).
  - **`02`, `04`, `10`:** no requirement, DTO or open question changed.
  - **The OpenAPI contract:** unchanged.
  - **The `oval` component row:** OVAL's advisory cache and its thin `readError` are as described.
  - **The review report:** dated, never updated.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None: documentation only. `.openspec.yaml` sets `skip_specs: true`.

## Impact

- **Design IDs:** ADR-003 (enforcement), ADR-005 (where the cache lives), TEST-010, `add-cpe-module` D16 (reversed); the phase 4 roadmap entry. No FR, NFR, BR, CON, A or Q status moves.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It documents its second finished change and moves no gate.
- **OpenAPI output:** none.
- **Files:** `docs/architecture/06-ARCHITECTURE.md`, `07-DESIGN-PATTERNS.md`, `08-IMPLEMENTATION-ROADMAP.md`, `09-VALIDATION-PLAN.md`, `adr/ADR-003-own-versioned-dtos.md`, `adr/ADR-005-cursor-pagination.md`; `openspec/config.yaml`. Nothing in the frozen package snapshot or `machine-readable/`.
- **Out of scope:** the robustness fixes that build on the lifted code (`bound-serve-database-access`), and any code.
