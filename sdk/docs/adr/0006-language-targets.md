# ADR-0006: Five SDK targets

- Status: Accepted
- Date: 2026-11-20

## Context

The brief asks for two frontend SDKs, one Go, one Java and one Python. "Frontend" is read as two TypeScript clients with different idioms.

## Decision

| Target | Generator | Library or variant | Why |
|---|---|---|---|
| `typescript-fetch` | `typescript-fetch` | default | Framework agnostic, no runtime dependencies, works in browsers and Node. |
| `typescript-angular` | `typescript-angular` | default | Marked STABLE upstream, supports Angular 9.x to 22.x. Observables and dependency injection show a different idiom from fetch. `typescript-axios` was rejected as too close to fetch. |
| `go` | `go` | default | Matches the server's language. |
| `java` | `java` | `native`, Jackson | Uses the JDK's own HTTP client, so no third party HTTP library. The generator default is `okhttp-gson`. Requires Java 11 or later at runtime. |
| `python` | `python` | default | Default upstream generator. |

Per target settings are in SPEC-002 section 4.5.

## Rejected for now

- C# and PowerShell: a good fit for the `windows` feed audience, but each one adds a full set of configs, scenario implementations and CI jobs. Revisit after M6.
- Rust, Kotlin, Swift, PHP, Ruby, Dart: no new story for the cost.

## Consequences

- Five CI matrix entries for build, contract and integration jobs.
- Every scenario is implemented five times (ADR-0008). Adding a language later needs a new ADR.
