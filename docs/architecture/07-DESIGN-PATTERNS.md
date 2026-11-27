# Pattern Selection: vulnerability-feed

The design uses two named patterns and deliberately rejects four tempting ones. A no-pattern option was weighed for each.

| Requirement / risk | Selected pattern | Scope / placement | Why | Alternative / no-pattern option | New costs | Validation |
|---|---|---|---|---|---|---|
| NFR-004, CON-003 | `architectural.modular-monolith` | Whole binary; one module per source under `internal/source/`. Code the modules share lives outside `internal/source`, in packages that import no upstream and no module (`internal/buildinfo`, `internal/cache`, `internal/cveid`, the test helpers in `internal/linkcheck`, parts of `internal/api` and `internal/db`). Each module keeps what must name its upstream: linkname driver, masks, mappers, DTOs (`lift-shared-module-code`) | One maintainer, one deployable, four sources that must not leak into each other | A flat package mixing all sources | An import-boundary test to maintain | Import-boundary test in CI (`internal/archtest`, TEST-010, with depguard): modules never import each other, shared packages import no module, and only modules import upstream |
| NFR-001, ADR-003 | `structural.adapter` | Each module's store (wraps upstream `db.DB`) plus mapper (upstream struct to DTO) | Upstream models are PascalCase GORM structs with DB IDs and pre-1.0 churn | Return upstream structs directly | One mapper per source | Mapper golden tests; spec diff gate |

## Patterns explicitly rejected

| Pattern | Why it is premature/inapplicable | Reconsider when |
|---|---|---|
| Anti-Corruption Layer | The mismatch is naming and shape, not meaning; a plain adapter is enough | Upstream semantics diverge from the DTOs' meaning |
| Hexagonal ports per module | No second storage or transport implementation is planned; it would add interface sprawl | A second backend (such as SQLite) is actually built |
| Event-driven ingest or CQRS | No read/write complexity split and no consumers to notify; `ingest` and `serve` share one database | Multiple consumers need change notifications |
| Microservices | No independent deployment, ownership or scaling need | Hosted multi-tenant deployment |
| Retry with backoff (deferred, not rejected) | Skip-and-flag plus a manual rerun is enough so far; fetches are idempotent, so retries would be safe | Spike or phase 1 runs show transient upstream failures; then add bounded retries with jitter |

Component level: a constructor per module and dependency injection through `Register(api, store)`. The only process-wide singleton is the set of upstream viper keys, which upstream forces; `ingest` sets them once.

## Source links

- Modular Monolith: https://microservices.io/patterns/monolithic.html
- Adapter: https://refactoring.guru/design-patterns/adapter
