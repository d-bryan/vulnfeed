# Proposal

## Why

The HTTP layer of `serve` has few limits ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md)):
- The server sets only `ReadHeaderTimeout`, so idle keep-alive connections and slow readers are never cut off (CR-007).
- The fuzzy CPE search costs about 6 CPU-seconds per maximal request, has no concurrency cap, and keeps running after the client leaves (CR-018).
- `listCpes` path parameters have no length limit and accept NUL bytes, which gives a 500 and an ERROR line. They also fill the cache with keys that are never bounded by size (CR-017).
- Nothing checks the `Host` header, so a DNS-rebinding page can read the API through the loopback default (CR-024).

The loopback default (ADR-008) keeps the exposure local, but it is the only mitigation in place.

## What Changes

- **CR-007:** set `IdleTimeout`, `WriteTimeout` and `MaxHeaderBytes` on the server. The reason `WriteTimeout` was left unset, a 114 s CPE build, is gone (0.42 s since `speed-up-cpe-matching`).
- **CR-018:**
  - Bound concurrent `searchCpes` requests. A request that cannot get a slot in time answers 503 (or 429).
  - Check the request context inside the ranking loop.
  - Optionally, a buffer-reusing Jaro held equal to go-edlib by a test.
- **CR-017:**
  - Give `listCpes` `vendor` and `product` a `maxLength` of 255, the column width.
  - Answer NUL or invalid UTF-8 with a 422, or with an empty page and no query.
  - Never cache an empty pair list.
- **CR-024:** on every listener, accept `localhost`, any IP literal and the names listed in a new `server.allowed_hosts` key as `Host` (with any port), and refuse others with 421 (owner decision O1, 2026-11-26; compose's in-container listener is `0.0.0.0`, so a loopback-only check would never run there).
- **CR-048:** declare 400 (malformed JSON), 413 (body too large), and also 408 (body read timeout) and 415 (unsupported `Content-Type`) on `getCvesBatch`, all of which Huma already answers (408 and 415 added by owner decision O5, 2026-11-26).
- **CR-047:** a second SIGINT or SIGTERM during shutdown ends `serve` at once, and the outcome of a shutdown that overruns its budget is settled.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `service-cli`: server timeouts; the second signal during shutdown; the shutdown-overrun outcome.
- `api-contract`: the Host check on every listener (owner decision O1); `getCvesBatch` declares 400, 408, 413 and 415.
- `cpe-source`: path parameter limits on `listCpes`; a concurrency bound and cancellation on `searchCpes`.
- `service-config`: the new `server.allowed_hosts` key (owner decision O1).

## Impact

- **Design IDs:** NFR-001, NFR-005, ADR-008, FR-002, FR-006; `add-cpe-module` O6 (512 MB cache budget) and O7 (128-character title); TEST-005, TEST-006, TEST-018.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), ahead of the final pre-push step. Its `docs/architecture/` updates (06 "API surface" and "Configuration", ADR-008's mitigation list) go through `sync-docs-harden-serve-http`.
- **OpenAPI output:** yes.
  - `maxLength: 255` on two path parameters of `listCpes` adds a request constraint.
  - `getCvesBatch` gains declared 400, 408, 413 and 415 responses.
  - Both are regenerated into `api/`. Neither removes or renames anything; a breaking-change differ may classify the new `maxLength` as breaking, but no value longer than 255 can ever match a stored CPE.
  - **Decided 2026-11-26:** the change is minor-class. Under `add-service-foundation` D6, `info.version` stays `0.1.0` until the v0.1.0 tag (owner decision O4, design.md).
- **Code:** `cmd/vulnfeed/serve.go`, `internal/api` (Host middleware), `internal/config/config.go` (`server.allowed_hosts`), `internal/source/cpe/{api.go,search.go,lists.go}`, `internal/source/cve/api.go`, `deploy/config.yaml` (one commented line), `api/`, tests.
- **Out of scope:**
  - Authentication (OOS-002).
  - TLS and hosted deployment (OOS-006).
  - Database-side limits (`bound-serve-database-access`).
  - Response security headers such as `nosniff` (the review noted them, not as findings).
- **Owner decisions (raised here, settled in design; answered 2026-11-26, see design.md O1 to O5):**
  - The Host allow-list as fixed behaviour under loopback (recommended) or as a new `server.allowed_hosts` key.
  - The shutdown overrun: today exit 1; a WARN with exit 0 would match the `service-cli` wording "exits 0 after SIGTERM" (recommended).
  - The timeout values (recommended: idle 120 s, write 60 s, 64 KiB headers) and the search concurrency (recommended 2).
- **Planning:** specs, design and tasks are written when this change starts.
