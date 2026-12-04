# Design

## Context

See `proposal.md` (Why; review CR-007, CR-017, CR-018, CR-024, CR-047, CR-048). The code is `master` `d215b2c`. The review's line numbers predate `lift-shared-module-code`, so the references below are re-read at that commit.

**Server and shutdown** (`cmd/vulnfeed/serve.go`)
- `:23-29`: the constants are `shutdownTimeout` 10 s (`add-service-foundation` D9) and `readHeaderTimeout` 10 s.
- `:143`: `&http.Server{Handler: h, ReadHeaderTimeout: readHeaderTimeout}`. There is no `IdleTimeout`, `WriteTimeout`, `ReadTimeout` or `MaxHeaderBytes`. `net/http` defaults `MaxHeaderBytes` to `DefaultMaxHeaderBytes` (1 MiB) and allows 4096 bytes over it (`initialReadLimitSize`, `net/http/server.go:956-958`, Go 1.27.4). Past that, it writes a plain-text `431` itself, before any handler runs (`server.go:2091-2099`).
- `:60-61`: `signal.NotifyContext(...)` with `defer stop()`. The handler stays installed until `RunE` returns, so a second SIGINT or SIGTERM during `Shutdown` is swallowed.
- `:154-158`: an overrun returns `shutdown: context deadline exceeded`. `exitCode` (`errors.go:61-74`) maps that to 1. The connections still open are not closed before `closeDB` runs.
- `TestServeGracefulShutdown` (`serve_test.go:109`) and `TestServeSIGTERMExitsZero` (`serve_gaps_test.go:40`) cover only the clean path.

**Request bodies** (Huma v2.41.0, module cache)
- An operation with a body gets `MaxBodyBytes` 1 MiB (`huma.go:1622-1627`) and `BodyReadTimeout` 5 s (`:1630-1634`) by default. The read deadline is set before the body read and cleared after it (`:1106-1111`, `:1228-1230`). That is why the server needs no `ReadTimeout`.
- The statuses Huma answers for a body:
  - `413` for an oversized body (`bodyTooLarge`, `:2323-2325`);
  - `400` for JSON that does not parse (`validateBody`, `:2236-2237`) and for an empty required body (`:2197-2200`);
  - `415` for a `Content-Type` that has no format (`:2238-2240`; `api.go:367-370`);
  - `408` for a body read that times out (`readBody`, `:2315-2317`).
- `getCvesBatch` (`internal/source/cve/api.go:89-97`) declares only `Errors: 422, 503`. The committed spec lists 200, 422, 500 and 503.

**CPE operations** (`internal/source/cpe`)
- `api.go:33-37`: `vendor` and `product` have no `maxLength` and no pattern. Huma reads them with `r.PathValue` (`adapters/humago/humago.go:76`), so `%00` and `%FF` arrive decoded.
- `rows.go` passes them to PostgreSQL, which rejects NUL and invalid UTF-8 (SQLSTATE 22021). `api.ReadError` (`internal/api/readerror.go:27-38`) does not treat that as "unreachable", so the client gets a 500 and the log gets an ERROR line. The columns are `varchar(255)` (go-cpe-dictionary v0.10.0, `models/models.go:63-64`).
- `lists.go:79-95`: `ListEntries` caches what every build returns, an empty list included. The shared `cache.Lists.Get` (`internal/cache/lists.go:76-89`) keeps every build that succeeds and drops every build that fails. The LRU is bounded at 128 entries (`lists.go:22`), not by bytes.
- `search.go:21-50, 70-101`: `rankTitles` scores all titles in `GOMAXPROCS` chunks with `edlib.StringsSimilarity(query, title, edlib.Jaro)` (go-edlib v1.7.0). It never checks `ctx`, and nothing bounds how many searches run at once.
- 06 "API surface" measured a maximal warm search at 0.84 s on 8 cores (about 6 CPU-seconds), and a cold one at 1.44 s, which includes building the title set.

**Host header**
- Nothing reads `r.Host`. `api.New` (`internal/api/api.go:40-65`) returns `problemFallback(mux)`, and `serve` passes that handler straight to `http.Server`.
- `warnIfExposed` (`serve.go:168-175`) decides "loopback" from the bound listener.
- Compose sets `VULNFEED_SERVER_LISTEN: 0.0.0.0:8080` inside the container (`deploy/compose.yaml:50`; ADR-008 requires it). There, the loopback safety comes from the host publish address (`:55-56`). A check that runs only when the listener is loopback would therefore never run under compose, the documented deployment. This finding shapes O1.

## Goals / Non-Goals

**Goals:**
- Every HTTP-layer limit named in the proposal, at fixed values, each with a unit test that fails before the code.
- The OpenAPI changes stay additive: `maxLength` on two path parameters, and two declared responses on one operation.

**Non-Goals:**
- Making the timeouts or the search bound configuration. The proposal names only the allow-list as a possible key.
- Database-side limits and the classification of `context.Canceled` in `api.ReadError`. Both belong to `bound-serve-database-access` (CR-003, CR-033).
- The same NUL hazard on other string parameters. OVAL's `{name}` (`oval/api.go:35`) and `arch`, and CVE's `cpe` query, reach SQL too. They are not in CR-017 and are listed under Open Questions.
- A buffer-reusing Jaro (the proposal's optional item; see D6).
- Response security headers (proposal, out of scope).

## Decisions

### Owner decisions

Raised here and decided by the owner on 2026-11-26, all as recommended. The proposal's earlier "minor bump" note conflicted with `add-service-foundation` D6, so it was raised again as O4; `proposal.md` now records the answers.

- **O1. Shape of the Host check.** Decided: **c**.
  - a. A fixed list (`localhost`, `127.0.0.1`, `[::1]`, any port), applied only when the bound listener is loopback. This was the proposal's default. Under compose the listener is `0.0.0.0`, so the documented deployment stays open to DNS rebinding (Context, Host header).
  - b. One fixed rule on every listener: accept `localhost` and any IP literal, refuse every other name. DNS rebinding always needs an attacker-controlled name. A browser only sends an IP-literal `Host` when the page's own origin is that IP, so accepting literals is safe and keeps LAN access by IP working. A deliberately exposed `serve` reached by name (mDNS `box.local`, or a reverse proxy that does not rewrite `Host`) is refused with no override.
  - c. Rule b plus a new key, `server.allowed_hosts`: extra DNS names, default empty, comma-separated from the environment. It covers compose with no compose change, and gives a named deployment a way in. Cost: one key (the `service-config` delta, the 06 "Configuration" doc update), its validation, and a commented line in `deploy/config.yaml`.
  - d. Only `server.allowed_hosts`, with a derived default: the loopback names when the listener is loopback, and no check otherwise. Compose would then set the list itself (`deploy/compose.yaml`, a file `harden-deployment-config` also edits), and an operator who changes `VULNFEED_PUBLISH_ADDR` has two settings to keep in step.
  - Why c: it is the only option that protects the compose default without coupling two settings. Pre-v0.1.0, nobody depends on reaching `serve` by an unlisted name.
- **O2. Outcome of a shutdown that does not finish cleanly.** Decided: **a**.
  - a. An overrun and a second signal both log WARN, close the remaining connections (`srv.Close()`) and exit 0. This matches the `service-cli` scenario "Graceful shutdown" ("receives SIGTERM … exits with code 0"), and an orchestrator's stop reads as a stop.
  - b. Both exit 1, as a runtime failure (`Exit codes`: "1 on a runtime failure"), on the grounds that in-flight requests were cut. This keeps today's overrun code.
  - c. Overrun as in a. On the second signal, `serve` restores Go's default signal action (`stop()` right after the first signal, as CR-047 suggested). The process then dies by the signal: no further log, a shell status of 130 or 143, and neither 0 nor 1. That is outside the `Exit codes` requirement's codes.
  - The `service-cli` requirement says "finish in-flight requests and exit with code 0", which does not cover a shutdown where they don't finish. Hence this decision.
- **O3. The fixed values.** Decided, as listed: idle 120 s, write 60 s, header block 64 KiB; 2 searches at once, a 2 s wait for a slot, `Retry-After: 1`.
  - **`IdleTimeout` 120 s:**
    - Go's `http.DefaultTransport` keeps idle connections for 90 s (`net/http/transport.go:55`). A server limit above the client's avoids the race where the server closes a connection the client is about to reuse.
    - Alternatives: 60 s, which is below Go clients' 90 s and draws occasional reset-on-reuse errors; 300 s, which holds idle descriptors longer.
  - **`WriteTimeout` 60 s:**
    - The slowest measured first requests are 1.44 s (a cold search) and about 2 s (the full CVE lists). The largest response is a 1.88 MB OVAL page, so 60 s still serves a client reading at 32 KB/s or more.
    - The 114 s CPE build that kept this unset is gone (Q-010, answered).
    - Alternatives: 30 s, still about 15× the slowest request; 120 s.
  - **`MaxHeaderBytes` 64 KiB:**
    - The API uses no cookies or auth headers, so real requests carry well under 8 KiB.
    - Alternatives: 16 KiB; keeping Go's 1 MiB default.
  - **Search bound 2:**
    - `rankTitles` already spreads one search over every core, so 2 at once saturates the CPUs, while the 6 CPU-second worst case stays at most 2 deep.
    - Alternatives: 1, which serialises and leaves an idle core while one request fetches its CPEs; `GOMAXPROCS/4`, which grows with the host.
  - **Slot wait 2 s:** about two maximal searches' time. Alternatives: no wait (fail fast, which turns small bursts into 503s); 5 s.
  - **`Retry-After` 1 s:** shorter than one maximal search.
- **O4. `info.version`.** Decided: **b**. The change is recorded as minor-class and `info.version` stays `0.1.0` until the v0.1.0 tag.
  - a. Bump to `0.2.0` now, as the proposal records ("Decided 2026-11-26: … a minor bump").
  - b. Record the change as minor-class and leave `0.1.0`, under `add-service-foundation` D6, an owner decision of 2026-11-24: "`0.1.0`, unchanged until the v0.1.0 tag … Bump rules (minor for additive, major for breaking) apply from the tag on". 06 "Huma settings" repeats it ("It is `0.1.0` until the v0.1.0 tag"), and so do `internal/api/api.go:21-24`.
  - Option a would ship the v0.1.0 tag with `info.version: 0.2.0`, unless D6 is revised too. `fix-api-data-edge-cases` meets the same question (it recommends a patch bump).
  - The proposal's answer most likely settled "minor, not major" (whether `maxLength` is breaking), not whether D6 still holds. If a is chosen, the tasks add the bump with the regenerated `api/` and its doc updates.
- **O5. Which body errors `getCvesBatch` declares.** Decided: **b** (400, 408, 413 and 415).
  - a. 400 and 413, as the proposal and CR-048 say.
  - b. Also 415 and 408, which Huma answers for the same operation by the same mechanism (Context, Request bodies). CR-048's reasoning ("declare what Huma already answers") applies to them unchanged. Adding them later would mean a second regeneration and a second contract change.
  - b widens the proposal's scope, which is why it was raised. The `api-contract` delta and `proposal.md` now list all four.

### D1. Server limits are `http.Server` fields, fixed constants in `serve.go`

`IdleTimeout`, `WriteTimeout` and `MaxHeaderBytes` are set next to `ReadHeaderTimeout` as named constants with their reason (values: O3). `ReadTimeout` stays unset, because Huma's per-operation `BodyReadTimeout` already bounds the one body read. A server-wide `ReadTimeout` would also cut off the response of a slow `getCvesBatch` client.

- `WriteTimeout` does not cancel the handler: the handler runs to its end, and its writes then fail and the connection closes. Every handler finishes in about 2 s or less, so this is acceptable, and the spec scenario is worded to match.
- `http.TimeoutHandler` was the alternative. It would answer 503, but it buffers every response whole (up to 1.88 MB), and it is not needed for this bound.
- The 431 answer for an oversized header block is Go's own plain text, not problem+json. It is written before routing, like Go's 400 for a malformed request line today. The `service-cli` requirement states the refusal, not its media type. Because of Go's 4096-byte slop, tests send 80 KiB.

### D2. Shutdown: own signal channel, then `srv.Close()` on a second signal or an overrun

`newServeCmd` replaces `signal.NotifyContext` with `signal.Notify` on a buffered channel, and passes that channel to `serve`.

- `serve` waits for the first signal, calls `srv.Shutdown(ctx)` with the 10 s budget in a goroutine, and selects on its result, a second signal and the deadline.
- A second signal or the deadline calls `srv.Close()`, which closes the listeners and every connection (`net/http/server.go:3226-3245`). Request contexts are then cancelled, so the ranking loop (D5) and database reads stop. `serve` logs a WARN and returns the O2 outcome. `closeDB` runs after the connections are closed, never under a running handler.
- To keep `serve` testable, it takes the channel (or a `<-chan struct{}` the command feeds), and tests send to it instead of signalling the test process. `TestServeSIGTERMExitsZero` keeps the real-signal path.
- Alternative: `stop()` right after the first signal (O2 c). It is simpler, but the exit status is a signal's and nothing is logged.

### D3. The Host check is middleware in `internal/api`, wired in `newServeHandler`

`api.CheckHost(next http.Handler, allowed []string) http.Handler` (new file `internal/api/host.go`) runs before `problemFallback` (O1 c):

- It splits the port off `r.Host` (`net.SplitHostPort`, or the value as-is when there is no port) and strips IPv6 brackets.
- It accepts the value when it is `localhost` (ASCII case-insensitive), when it parses as an IP literal (`netip.ParseAddr`, which also takes zoned IPv6), or when it equals an `allowed` entry case-insensitively.
- Anything else is refused with `writeProblem(w, huma.Error421MisdirectedRequest(...))`. The detail names the refused host and the key `server.allowed_hosts`. An empty `Host` (HTTP/1.0) is refused too.
- Each refusal logs one INFO line with the host. Nothing at WARN, so a scan cannot flood the log.

Choices settled by the design or by convention:

- **421, not 403:** RFC 9110 §15.5.20 defines 421 for a request the server "is unable or unwilling to produce an authoritative response for the target URI", which is exactly a `Host` the server does not serve. 403 says the resource exists and access is denied.
- **Not declared per operation:** the check runs before routing, like `problemFallback`'s 404 and 405, which are not declared either. A client with a valid host never sees it. Declaring 421 on all 16 operations would change the contract for a transport-level refusal. `spec` does not wrap the handler, so the spec files never depend on the setting (`service-config` "Spec ignores configuration").
- **Wired in `newServeHandler`:** wrapping there, around `a.Handler()`, means the serve integration tests exercise the check.
- **Where it applies:** to every path, including `/healthz`, `/readyz` and the OpenAPI documents. Compose has no healthcheck on `vulnfeed`, and `deploy/e2e.sh` calls `http://127.0.0.1:<port>`, which passes.
- **ADR-008:** this adds a mitigation and changes no bind default. Its "one route registration function" for future auth is untouched.

`server.allowed_hosts` (O1 c) is read like the OVAL release lists: a YAML list, or a comma-separated environment string, split as viper's decode hook would split it (`internal/config/config.go:330-345`). Each entry must be a DNS host name: labels of letters, digits and hyphens, separated by dots, at most 253 characters. An IP, a port, a scheme, a wildcard or an empty entry is a usage error naming the key (exit 2).

### D4. `listCpes` input: `maxLength:"255"`, a NUL/UTF-8 short-circuit in the handler, no caching of empty lists

- **The limit:** the `vendor` and `product` tags gain `maxLength:"255"`. Huma counts runes (`validate.go:591-593`), and PostgreSQL's `varchar(255)` counts characters, so the two limits agree on valid UTF-8. Huma answers 422 before the handler, and the limit appears in both spec files.
- **NUL and invalid UTF-8:** the handler, before calling the reader, answers an empty page when either value holds a NUL byte or is not valid UTF-8 (`strings.IndexByte`, `utf8.ValidString`).
  - This follows the existing requirement "A pair with no such CPE SHALL answer 200 with an empty page". No stored CPE can hold such a value: PostgreSQL text cannot hold NUL, and ingest stores decoded JSON strings. The empty page therefore is the true answer, so this is not raised as a decision.
  - A 422 would need a `pattern` in the contract, or an undocumented handler rule.
  - In the handler, the fake `Reader` in `api_test.go` can prove that no read happens.
- **No cache entry for an unknown pair:** the `ListEntries` build returns a module-local sentinel (`errNoEntries`) when the list is empty. `cache.Lists` already drops failed builds, and `ListEntries` maps the sentinel to `nil, nil`.
  - This needs no change to the shared `internal/cache`, which `fix-api-data-edge-cases` (CR-034) may edit, and none to `cve`.
  - Concurrent requests for the same unknown pair still share one read through singleflight.
  - Alternative: answer unknown pairs from the cached pair set, with no read at all. It avoids even the single indexed lookup, but the first `listCpes` call would then build the 204,421-pair set (0.42 s), and a second source of truth would be needed for "pair exists". Rejected as more change than the finding needs.

### D5. Search: a 2-slot gate in the handler, `ctx` checks in `rankTitles`

- **The gate:** `Register` builds a buffered channel of size 2 (O3). The `searchCpes` handler acquires a slot with `select` on the channel, `ctx.Done()` and a 2 s timer, before calling `r.Search`.
  - A timeout answers `huma.ErrorWithHeaders(huma.Error503ServiceUnavailable("CPE search is busy; retry shortly"), http.Header{"Retry-After": {"1"}})` (`error.go:194, 453`). 503 is already declared, so the contract is unchanged.
  - A context that ends while waiting returns at once.
  - The slot is released when `r.Search` returns.
- **Why in the handler, not the store:**
  - The fake `Reader` can block, so a unit test can fill the gate.
  - `store.go`, which `bound-serve-database-access` changes, stays untouched.
  - spec's nil-reader path is unaffected (it returns 503 before the gate).
  - Holding a slot through a cold title-set build (1.44 s) is acceptable, because singleflight shares that build anyway.
- **503, not 429:** RFC 9110 §15.6.4 gives 503 for a server "currently unable to handle the request due to a temporary overload", with `Retry-After` as the hint. RFC 6585 §4 gives 429 for one user sending too many requests, and this bound is global, not per client. This settles the proposal's "503 (or 429)".
- **Alternative:** `golang.org/x/sync/semaphore` (`Weighted.Acquire`, `semaphore.go:41`, x/sync v0.25.0, already required). A channel does the same job without a new import.
- **Cancellation:** `rankTitles` takes `ctx` and each chunk checks `ctx.Err()` every 4,096 titles. With 2.09M titles over 8 chunks, that is about 64 checks per chunk, a negligible cost. On cancellation it returns `ctx.Err()`, and `Search` returns it before `titleCPEs`.
  - The error then reaches `api.ReadError`, which logs it at ERROR until `bound-serve-database-access` (CR-033) classifies `context.Canceled`. The client has gone, so only the log line is affected (see Risks).
  - `TestSearchParallelMatchesSerial` keeps holding the parallel scan equal to the serial one.

### D6. No local Jaro in this change

The proposal makes it optional. With the gate (D5), a burst costs at most two searches' CPU, and cancellation stops abandoned scans, so the remaining gain is GC pressure. That has not been measured.

A local Jaro must return exactly go-edlib's `float32` for every pair, or tie order and the `score` values change (spec "Search CPEs by title"), and it adds code to keep equal to go-edlib on every bump. Left for a measured follow-up. This is a scope choice the proposal already allows, so it is not raised.

### D7. `getCvesBatch` declares the body errors

`Errors` becomes `400, 408, 413, 415, 422, 503` (O5 b). Huma renders each with the shared `ErrorModel`, and `api/` is regenerated with `go run ./cmd/vulnfeed spec`. No other operation takes a body.

### ADR and invariant check

- **ADR-008:** the bind defaults are unchanged. The Host check adds a mitigation to the loopback default and covers compose's in-container `0.0.0.0` (O1 c). It does not supersede the ADR. Its "one route registration function" stays.
- **ADR-004:** both spec files are regenerated by `spec`, never edited. The changes are additive: `maxLength` on two parameters, and four declared responses (O5). TEST-006's breaking-change differ may flag the request-side `maxLength`. No stored value is longer than 255, so no valid request changes its answer.
- **ADR-005:** an unknown or impossible pair still answers an empty page with no `nextCursor`.
- **ADR-001, ADR-003, the read-only role:** no upstream function or GORM type is added or moved. go-edlib is not a vulsio upstream. `serve` reads less: the D4 short-circuit skips a read. Upstream functions called are unchanged (`edlib.StringsSimilarity` at go-edlib v1.7.0).
- **Module boundaries:** `internal/api/host.go` imports no module. The gate and the input checks stay in the `cpe` and `cve` modules.

### Sources

- Go 1.27.4 standard library (`go env GOROOT`): `net/http/server.go:956-958, 2091-2099, 3226-3245`; `net/http/transport.go:55`; `go doc net/http.Server`; `go doc net/http.Request.Context`; `http.StatusMisdirectedRequest`.
- Huma v2.41.0 (module cache): `huma.go:1106-1111, 1228-1230, 1622-1634, 2197-2240, 2315-2325`; `error.go:194, 388, 453`; `validate.go:591-593`; `api.go:355-373`; `adapters/humago/humago.go:76`.
- go-cpe-dictionary v0.10.0 `models/models.go:56-64`; go-edlib v1.7.0 (`go.mod:9`); golang.org/x/sync v0.25.0 `semaphore/semaphore.go`.
- RFC 9110 §15.5.20 (421) and §15.6.4 (503); RFC 6585 §4 (429).
- 06 "API surface" measurements; `add-service-foundation` design D6 and D9; `add-cursor-pagination` design (Risks, the unset write timeout).

## Risks / Trade-offs

- **[Shared files with sibling changes]:**
  - `cmd/vulnfeed/serve.go` with `bound-serve-database-access` (its serve-half panic recovery);
  - `internal/source/cpe/lists.go` with `fix-api-data-edge-cases` (CR-034);
  - `deploy/config.yaml` with `harden-deployment-config`, for one commented line (O1 c).

  → This change stays out of `store.go` and `internal/cache`, and each edit is small and local. Whichever change lands second rebases.
- **[A cancelled search logs at ERROR until CR-033 lands]** → Acceptable for the interval. `bound-serve-database-access` fixes `ReadError` once for every module.
- **[A deliberately exposed `serve` reached by a DNS name starts answering 421]** (O1 c) → The 421 detail names `server.allowed_hosts`, the deploy README and 06 say so, and nothing has been released yet.
- **[`WriteTimeout` cuts a very slow reader of a large OVAL page]** → 60 s at 1.88 MB needs 32 KB/s. Paging already bounds every response.
- **[The search gate makes a third concurrent search wait up to 2 s, or answer 503]** → `Retry-After` tells SDK clients when to retry, and the 503 is already in the contract.
- **[TEST-006 may report `maxLength` as breaking]** → Recorded here and in the archive summary as intended. No valid value is refused.

## Migration Plan

None beyond deploying the binary. Rollback is reverting the change's commits and regenerating `api/`. Under O1 c, an operator who reaches `serve` by a DNS name adds it to `server.allowed_hosts`.

## Open Questions

- **Owner decisions:** O1 to O5 were answered on 2026-11-26.
- **Q IDs touched:** Q-010 (answered) is the evidence that `WriteTimeout` is safe now. No open Q is touched.
- **New, deferrable:** OVAL `{name}`/`arch` and CVE `cpe` may also turn NUL or invalid UTF-8 into a 500. They are outside CR-017's scope, unchecked here, and a candidate for `fix-api-data-edge-cases` or a follow-up. Owner's call; this change does not touch them.

Doc updates this change implies, for `sync-docs-harden-serve-http` (never edited here):
- **`06-ARCHITECTURE.md`:**
  - **Trust boundaries, item 2:** the Host check and its rule (O1).
  - **"API surface", CPE operations:** `listCpes` values are at most 255 characters, and NUL or invalid UTF-8 gives an empty page; `searchCpes` runs at most 2 at a time, and a busy search is 503 with `Retry-After`.
  - **"API surface", CVE operations:** `getCvesBatch` declares 400, 408, 413 and 415.
  - **"Huma settings":** none; `info.version` stays `0.1.0` (O4 b).
  - **"Configuration":** `server.allowed_hosts` (O1 c).
  - **"Consistency, recovery, security and observability", Security:** the server limits, the Host check and the shutdown behaviour.
- **ADR-008:** the mitigation recorded in Consequences.
- **`02-REQUIREMENTS.md`:** FR-006's acceptance text (the 255 limit, the busy 503) and FR-002's (400, 408, 413 and 415).
- **`09-VALIDATION-PLAN.md`:** TEST-005 and TEST-006 rows, noting the intended additive contract change.

## Apply notes

Recorded while applying on `master` `0a68020`, which already held `bound-serve-database-access` and `harden-ingest-runs`. No owner decision came up, and no ADR was touched.

**Names chosen**
- `serve.go`: `httpLimits` and the package variable `limits` (idle, write, header read, shutdown, header bytes) are the test hook for shortened timeouts. The constants `idleTimeout`, `writeTimeout` and `maxHeaderBytes` set its defaults, and `newHTTPServer(h)` reads it. `serve` is now `serve(ctx, signals <-chan os.Signal, ln, h, logger)`. A value on `signals` or the end of `ctx` starts the shutdown; a second value on `signals` forces it. `startServe` in the tests keeps its old shape (its cancel func sends one SIGTERM value) and `startServeSignals` exposes the channel.
- `internal/config`: `allowedHostsKey`, `hostList`, `validateHostName`, and `rawList`, the string/list split that `releaseList` and `hostList` now share. A host entry is validated by a label regexp plus the 253-character cap, and an IP literal is rejected with its own message.
- `internal/api/host.go`: `CheckHost(next, allowed, logger)` and `hostAllowed`. A refused `Host` is cut to 100 characters in the detail and the log line, because the client controls its length (up to the 64 KiB header limit).
- `cpe` module: `searchSlots`, `searchWait`, `retryAfter`, the variable `slotWait` (test hook), `searchGate`, `errBusy`; `errNoEntries` and the free function `listEntries` (the cached read `ListEntries` calls, so a test can inject rows); `impossibleValue`; `rankCheckEvery` and the variable `similarity` (a seam so a test counts the titles a scan scores).

**Tests changed beyond the plan**
- Eight `httptest.NewRequest` sites in the `cmd/vulnfeed` integration tests used httptest's default `Host` (`example.com`), which the check now refuses with 421. The plan assumed those tests "call `127.0.0.1`". Each now targets `http://127.0.0.1/...`. Nothing was narrowed: the unit tests assert the 421 on both listen addresses.
- `rankTitles` takes a context and returns an error, so the existing search tests go through a `rank(t, ...)` helper.

**Interaction with `bound-serve-database-access` and `harden-ingest-runs`**
- The search gate sits above the cpe module's narrow reads. Those go through `LazyDriver.Do` and the serve pgx pool, which is capped at 4 connections (`db.PoolConns`) and shared by every operation. A search holds its slot through all its reads, so searches hold at most 2 of the 4 connections, and the other 2 stay for every other operation. The two bounds do not need to be equal: the pool bounds connections, the gate bounds CPU (a search spends most of its time ranking, with no connection held).
- A request context that ends while waiting for a slot returns through `api.ReadError`, which answers 499 at DEBUG. The same holds when `rankTitles` stops on a cancelled context: `Search` returns `ctx.Err()` and `ReadError` classifies it. The design's risk "a cancelled search logs at ERROR until CR-033 lands" is therefore gone: master already has CR-033. A gate wait that runs out is a 503 with `Retry-After: 1` and is not logged. No server-side deadline was added (`WriteTimeout` does not cancel handlers), so a deadline is never mistaken for a client leaving.
- `srv.Close()` on an overrun or a second signal cancels request contexts, so the reads in flight stop and `ReadError` logs them as 499 at DEBUG. `closeDB` still runs after the connections are closed.
- `newServePool` and `newServeHandler` are unchanged except that the returned handler is wrapped by `api.CheckHost`. The `listStamp` read through `Do` is untouched.

**Not foreseen by the plan**
- `TestServeShutdownOverrun` and `TestServeSecondSignal` both hold a request until its context ends, which shows that `srv.Close()` cancels the handler's context.
- The `listCpes` NUL check also removes a cache-key collision: `pairKey` joins vendor and product with a NUL byte, so a vendor holding one could have shared a key with another pair.
- `deploy/config.yaml` gets the `#server:` block before `#sources:`, so `TestComposeConfigFileOVALBlock` (which uncomments from `#sources:` on) is unaffected.

**Contract and doc follow-ups**
- Regenerated `api/`: `maxLength: 255` on the two `listCpes` parameters and the 400, 408, 413 and 415 responses of `getCvesBatch`, in both files. `info.version` stays `0.1.0` (O4 b). A second `spec` run leaves no diff. No 421 is declared.
- The doc updates listed above are unchanged by what was built. One addition for `sync-docs-harden-serve-http`: the Host check applies to `/healthz` and `/readyz` too, so any probe must send an IP-literal or listed `Host` (compose has no such probe).
- OVAL `{name}`/`arch` and CVE `cpe` NUL handling stay as the Open Questions say; not touched.
