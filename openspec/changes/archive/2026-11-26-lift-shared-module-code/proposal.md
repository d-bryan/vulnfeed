# Proposal

## Why

`add-cpe-module` D16 chose to copy the store, error and cache code rather than lift it, noting "Better once a third user exists; OVAL is that user". `add-oval-module` copied it again. The copies have now started to diverge ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md), CR-022):
- The store lifecycle (lazy driver, lazy pool, `openCause`, `Close`) exists in three or four copies, about 70 to 90 lines per module.
- `unavailable`/`readError` exist in four copies, plus a nil guard in 13 handlers.
- The version lookup exists in four copies.
- Two stamp-scoped caches differ only by renames.
- CVE-ID ordering has two different algorithms.
- OVAL's `readError` already answers a status error differently from the other three modules.

The robustness fixes in `bound-serve-database-access` would each need four hand edits. Two small enforcement gaps sit in the same area:
- the upstream-import ban covers only three packages (CR-026);
- the forbidigo viper pattern misses some functions (CR-025).

`serve`'s wiring is also a hand-written close cascade with one misleading error message (CR-046).

## What Changes

- **CR-022:** lift the shared pieces into packages outside `internal/source`, since archtest treats every directory under it as a module:
  - the build-info version lookup;
  - `ReadError`/`Unavailable` in `internal/api`;
  - a generic stamp-scoped cache;
  - a CVE-ID pattern and comparator;
  - a generic lazy opener.

  Each of these imports no upstream package and no module, and is listed with the shared packages in archtest and depguard. Linkname drivers, feed masks, mappers and DTOs stay in their modules.
- **CR-026:** an archtest rule that only `internal/source/<x>/…` may import `github.com/vulsio/…` or `gorm.io/…`, with the shared-package set derived instead of hand-kept.
- **CR-025:** the forbidigo rule forbids every package-level `viper.*` call except `viper.New`.
- **CR-046:** a serve-side module interface, the counterpart of `ingest.Source`, covering what each module gives `serve`: register its operations, close its stores, and report readiness where it has any.
  - `cmd/vulnfeed` wires the modules in a loop over one list, closes what it built in reverse on error, and reports the real `SourceDSN` error with the module name.
  - The interface lives in a shared package and names no upstream type, so modules still never import each other.
  - DTOs stay per module (ADR-003).

Behaviour stays the same, except that OVAL's status-error pass-through becomes the common rule. That is listed as an owner decision.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

None. This is a refactor with unchanged specified behaviour; `.openspec.yaml` sets `skip_specs: true`. The owner adopted the pass-through rule (design O1) and the shared CVE comparator for OVAL (O2), and neither needs a delta:
- No `cve`, `cpe` or `msrc` store returns a status error today, so no response changes.
- The OVAL order changes only for malformed IDs, which no spec scenario covers.

## Impact

- **Design IDs:** ADR-003 (upstream types stay in their module; enforcement strengthened), TEST-010 (module boundaries); `add-cpe-module` D16 and `add-oval-module`'s "copied, not lifted" (reversed, an owner decision); `07-DESIGN-PATTERNS.md`.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"). It runs before `bound-serve-database-access` (owner decision, 2026-11-26), so those fixes land once, and ahead of the final pre-push step. Its `docs/architecture/` updates (06 "Components" and "Code layout", 07, `CLAUDE.md` repo map) go through `sync-docs-lift-shared-module-code`.
- **OpenAPI output:** none. `make check`'s spec diff proves it.
- **Code:**
  - new: `internal/buildinfo/`, `internal/cache/`, `internal/cveid/` (names are settled in design);
  - changed: `internal/api`, `internal/db`, every `internal/source/*/{store.go,api.go,version.go,lists.go,order.go}`, `cmd/vulnfeed/{serve.go,modules.go}`, `internal/archtest`, `.golangci.yml`.
- **Out of scope:**
  - Sharing linkname drivers, masks, mappers or DTOs, which must name their own upstream package.
  - Any module importing another.
- **Owner decisions:**
  - **Decided 2026-11-26:** D16's copy-over-lift is reversed for the pieces listed. This change runs before `bound-serve-database-access`, so those fixes land once.
  - **Decided 2026-11-26:** the serve-side module interface (CR-046) is in scope.
  - **Decided 2026-11-26:** OVAL's status-error pass-through becomes the shared rule (design O1), and OVAL adopts the shared CVE comparator (design O2).
- **Planning:** design and tasks are written when this change starts.
