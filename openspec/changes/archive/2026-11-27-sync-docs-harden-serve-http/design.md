# Design

## Context

`harden-serve-http` is archived at `openspec/changes/archive/2026-11-27-harden-serve-http/`. Its design ends with the doc-update list and the "Apply notes". What it built, from its commits (`git log --oneline --grep '^harden-serve-http:'`, tasks 1.1 to 9.1, archived in `3f18518`), checked against the code on `master`:

| Finding | What the code does now |
|---|---|
| CR-007: server limits | `cmd/vulnfeed/serve.go:23-42` holds the constants `shutdownTimeout` 10 s, `readHeaderTimeout` 10 s, `idleTimeout` 120 s, `writeTimeout` 60 s and `maxHeaderBytes` 64 KiB. `httpLimits` and the variable `limits` are the test hook, and `newHTTPServer(h)` sets `ReadHeaderTimeout`, `IdleTimeout`, `WriteTimeout` and `MaxHeaderBytes`; `ReadTimeout` stays unset because Huma's `BodyReadTimeout` (5 s) bounds the one body read. `WriteTimeout` does not cancel a handler. Go answers an oversized header block with its own plain-text 431 before routing. Tests: `TestServeLimits`, `TestServeOversizedHeaders`, `TestServeIdleConnectionClosed`, `TestServeWriteTimeout` (`cmd/vulnfeed/serve_test.go`) |
| CR-047: shutdown | `newServeCmd` uses `signal.Notify` on a channel of 2 (`serve.go:105-107`), and `serve(ctx, signals, ln, h, logger)` (`:208`) starts `srv.Shutdown` on the first value. An overrun logs WARN `shutdown ran out of time; closing the remaining connections`, a second value logs WARN `shutdown forced by a second signal; closing the remaining connections`; both call `srv.Close()`, which cancels the request contexts, and `serve` returns nil, so the exit code is 0. `closeDB` runs after. Tests: `TestServeShutdownOverrun`, `TestServeSecondSignal`; `TestServeSIGTERMExitsZero` (`serve_gaps_test.go`) keeps the real-signal path |
| CR-024: Host check | `api.CheckHost(next, allowed, logger)` (`internal/api/host.go`) is wrapped around the API handler by `newServeHandler`, so it runs before routing on every path, `/healthz`, `/readyz` and the OpenAPI documents included. `hostAllowed` strips the port and IPv6 brackets and accepts `localhost` (ASCII case-insensitive), any `netip.ParseAddr` literal (zoned IPv6 too) and a `server.allowed_hosts` entry (case-insensitive); an empty `Host` is refused. A refusal is 421 problem+json whose detail names the host (cut to 100 characters) and `server.allowed_hosts`, and logs one INFO line. No 421 is declared on any operation. Tests: `TestCheckHost`, `TestCheckHostTruncatesLongHost` (`internal/api/host_test.go`), `TestServeHandlerChecksHost`, `TestServeHandlerUnlistedHost` (`cmd/vulnfeed/serve_test.go`) |
| CR-024: `server.allowed_hosts` | `Server.AllowedHosts` (`mapstructure:"allowed_hosts"`, `internal/config/config.go:178`), key `allowedHostsKey`, default an empty list, read by `hostList` (YAML list, or a comma-separated string from `VULNFEED_SERVER_ALLOWED_HOSTS`; `rawList` is shared with `releaseList`) and checked by `validateHostName`: a DNS name of at most 253 characters, so an empty entry, an IP address, a port, a scheme or a wildcard is a usage error naming the key. Tests: `TestAllowedHostsDefault`, `TestAllowedHostsSources`, `TestAllowedHostsValidation`, `TestAllowedHostsYAMLNotText`; `TestSpecIgnoresConfig` (`cmd/vulnfeed/spec_test.go`) holds the spec independent of the key. `deploy/config.yaml` has a commented `#server:` / `#  allowed_hosts: []` block, `deploy/README.md` a paragraph, and `deploy/e2e.sh:123` the check `a request with an unlisted Host is refused with 421` against the published port, which reaches compose's `0.0.0.0` listener |
| CR-017: `listCpes` input | `vendor` and `product` carry `maxLength:"255"` (`internal/source/cpe/api.go:42-43`), so Huma answers 422 above 255 characters and both spec files list the limit. `impossibleValue` (`api.go:65`) makes the handler answer an empty page, with no read and no log line, for a value holding NUL or invalid UTF-8. `listEntries` (`lists.go:138`) returns `errNoEntries` for an empty build, which the cache does not keep (it drops failed builds), and maps it to `nil, nil`, so an unknown pair leaves nothing in the LRU of 128. Tests: `TestCpeListsBadInput`, `TestCpeOperations`, `TestListCpesImpossibleValues` (`api_test.go`), `TestEmptyPairListNotCached` (`lists_test.go`) |
| CR-018: `searchCpes` | `searchGate` is a channel of `searchSlots` = 2 built in `Register` (`api.go:80-120`); `acquire` waits up to `slotWait` (`searchWait` 2 s) and returns `errBusy`, or the request's context error. `errBusy` answers `huma.ErrorWithHeaders(huma.Error503ServiceUnavailable("CPE search is busy; retry shortly"), Retry-After: 1)` and is not logged; a context that ends while waiting goes through `api.ReadError` (499 at DEBUG). `rankTitles` takes `ctx` and checks it every `rankCheckEvery` = 4096 titles per chunk, so `Search` returns the context error and the abandoned scan stops. 503 was already declared, so the contract is unchanged. Tests: `TestSearchBusy`, `TestSearchSlotFrees`, `TestSearchWaitCancelled` (`api_test.go`), `TestRankTitlesCancelled`, `TestSearchParallelMatchesSerial` (`search_test.go`) |
| CR-048: `getCvesBatch` | `Errors` is 400, 408, 413, 415, 422 and 503 (`internal/source/cve/api.go:102-105`); Huma answers each for a body it cannot read (400 for JSON that does not parse or a missing body, 408 past its 5 s body read limit, 413 above 1 MiB, 415 for a `Content-Type` it cannot decode). Tests: `TestGetCvesBatchDeclaresBodyErrors`, `TestGetCvesBatchBodyErrors`, `TestGetCvesBatchBodyTimeout` (`api_test.go`) |
| OpenAPI | `api/openapi.yaml` and `api/openapi-3.0.yaml`: `maxLength: 255` on the two `listCpes` path parameters and the 400, 408, 413 and 415 responses of `getCvesBatch`. `info.version` stays `0.1.0` (O4 b; `internal/api/api.go:24`) |

- **Owner decisions in the archived change** (2026-11-26, each as recommended): O1 the Host check rule c (fixed rule on every listener plus `server.allowed_hosts`), O2 an overrun and a second signal both close the connections and exit 0, O3 the fixed values (idle 120 s, write 60 s, header block 64 KiB, 2 searches, 2 s wait, `Retry-After: 1`), O4 `info.version` stays `0.1.0`, O5 `getCvesBatch` declares 400, 408, 413 and 415.
- **Checks run there** (task 9.1, `9b53fb0`): lint, `make check`, `make test-integration`, `make e2e` (38 checks reported, including the new Host check) and `openspec validate harden-serve-http --strict`.
- **The e2e count.** `deploy/e2e.sh` holds 39 `check` calls on `master`, one of them (`API refused on host address …`, line 134) only when the host has a non-loopback address; without one the script prints `SKIP` and a run reports 38. Before the Host check it held 38, so the paragraph's "38 checks in all" was right for the script as it stood. The archived run reported 38, which means that machine skipped the address check; that inference is from the script and the commit message, not from a run, and no container was started for this follow-up.
- **`CLAUDE.md`:** the repo map and the design invariants do not mention the limits, the Host check or the gate.
- **Merged with it, not documented here:** `guard-empty-loads` and `fix-api-data-edge-cases` (their docs are in), `bound-serve-database-access` (its docs are in), `harden-deployment-config` and `fix-oval-read-consistency`.
- **A finding outside this change's scope.** `deploy/README.md:186-187` offers `VULNFEED_SERVER_ALLOWED_HOSTS` as a second way to list a name under compose. Compose passes `serve` only the variables `deploy/compose.yaml` names (Q-009; it has no `env_file`, and its `environment:` block does not name this one), so the variable never reaches the container; the settings file does. The docs written here name the settings file for compose. The README is not a `docs/architecture/` file and is not edited here; it is reported to the owner.

**The docs as they stand on `master` (`a652ee9`):**
- **`06-ARCHITECTURE.md`:**
  - **Components table:** `cmd/vulnfeed` (line 22), `internal/api` (23), `internal/config` (24) and `internal/source/cpe` (the row after `internal/source/cve`) say nothing of the limits, the Host check, `allowed_hosts`, the gate or the uncached empty list.
  - **Trust boundary 2** (line 60): "Exposure is limited by the default bind address, 127.0.0.1. The address is configurable; changing it exposes an API with no auth, a deliberate choice by the user."
  - **CVE operations:** `getCvesBatch` (line 93) says "0, 51 or a null list is 422" and lists no other status.
  - **CPE operations:** `listCpes` (line 104) ends "A pair with no such CPE answers an empty page, not 404."; `searchCpes` (106) has `title` 1 to 128 characters and 422 as its only refusal; "Every CPE operation" (112).
  - **Huma settings** (line 155): "`info.version` ... is `0.1.0` until the v0.1.0 tag".
  - **Configuration** (line 199): the YAML block (line 203 on) has `server: listen:` only.
  - **Serve's connection bounds** (line 356): bullets Open, Bound, Timeouts, Classification, Panics, Never loaded.
  - **Local deployment:** the `vulnfeed` row of the service table; "Settings file" (line 385), "Precedence" (387); the e2e paragraph (line 398), "38 checks in all, which passed on 2026-11-26 at `1fc6c36` and again on 2026-11-27 at `5be0e54`".
  - **Security and Observability** (lines 420 and 430): loopback bind and the read-only role; the `serve` log lines.
- **ADR-008:** Consequences ("Positive", "Negative", "New risks"); Status line "Accepted (no auth; loopback default as a configurable setting, owner sign-off 2026-11-24)".
- **ADR-005:** the `cpe` module "Entries" bullet (line 37), "per-pair CPE lists in an LRU of 128", carrying the 2026-11-27 stamp amendment.
- **`02-REQUIREMENTS.md`:** FR-002 (line 12), FR-006 (16), FR-013 (23), NFR-005 (35) and the "Concurrent serve load" bullet (66).
- **`04-DOMAIN-MODEL.md`:** the `CpeVendorProduct` row (line 42) and the `serve` request row (75).
- **`09-VALIDATION-PLAN.md`:** the header paragraph (line 3) ends its change list with `fix-api-data-edge-cases`; TEST-005 (line 11), TEST-006 (12), TEST-017 (23) and TEST-018 (24).
- **`08-IMPLEMENTATION-ROADMAP.md`:** the last note is `fix-api-data-edge-cases`.
- **`CLAUDE.md`:** repo map rows `cmd/vulnfeed/` (line 21), `internal/api/…` (22), `internal/source/cpe/` (26) and `Dockerfile, deploy/` (33); the loopback invariant (line 133).
- **`openspec/config.yaml`:** the invariant "serve binds 127.0.0.1 by default" (line 64).

## Goals / Non-Goals

**Goals:**
- Every doc statement about `serve`'s HTTP limits, its shutdown, the `Host` header, `server.allowed_hosts`, the `listCpes` values, the search gate and `getCvesBatch`'s statuses matches the code on `master`.
- The ADR-008 consequences name the Host check, and ADR-005's `cpe` bullet states that an empty pair list is not kept.

**Non-Goals:**
- Restating the requirements. The synced specs (`service-cli`, `api-contract`, `cpe-source`, `service-config`) hold them, and the docs point there.
- The sibling changes merged beside it.
- Re-deciding O1 to O5, or editing `deploy/` (see the finding above).
- NUL handling on OVAL `{name}`/`arch` and CVE `cpe`, an open question the archived design left to the owner.

## Decisions

### Owner decisions

None. Every item follows from what was built and from the owner's decisions O1 to O5, which the archived change records. Two choices are this follow-up's own and follow a convention, so they are not stops:
- ADR-008 and ADR-005 get dated notes in the body, as `sync-docs-lift-shared-module-code` D2 and `sync-docs-harden-ingest-runs` D5 did for ADR-002 and ADR-006.
- Neither Status line is edited (see "ADR check").

### D1. `06`, Components table: four rows appended in place

Each edit appends a clause to the row's existing cell; no row is rewritten.
- **`cmd/vulnfeed`:**
  - Responsibility, after "(`lift-shared-module-code` D6)": `serve` runs its HTTP server with fixed limits (`serve.go`): header read 10 s, idle 120 s, write 60 s and a 64 KiB header block, and no `ReadTimeout`, because Huma bounds each body read itself (5 s); and it wraps the API in `api.CheckHost` (`harden-serve-http` D1, D3, O3).
  - Failure handling, after the exit-code list: a shutdown that overruns its 10 s budget, or a second SIGINT or SIGTERM during it, logs WARN, closes the remaining connections, which cancels their requests, and still exits 0; the database closes after that (D2, O2).
- **`internal/api`:**
  - Responsibility, before "; imports no source module": `CheckHost` (`host.go`), the middleware that answers a `Host` that is not `localhost`, an IP literal or a `server.allowed_hosts` name with 421 problem+json before routing, logged at INFO (D3, O1 c).
  - Failure handling: "RFC 9457 problem+json, including unrouted 404 and 405" gains "and the Host check's 421".
- **`internal/config`:**
  - Responsibility: gains `server.allowed_hosts`, a list of DNS host names (O1 c).
  - Failure handling: "Fails fast on invalid config" gains: an entry that is empty, an IP address, longer than 253 characters, or not a DNS name (a port, a scheme, a wildcard) is a usage error naming the key.
- **`internal/source/cpe`:**
  - Responsibility: `searchCpes` runs behind a gate of 2 slots and ranks titles under the request's context; an unknown pair's empty list is not cached (D4, D5, O3).
  - Failure handling: a search that finds no slot within 2 s is a 503 with `Retry-After: 1`, not logged.

### D2. `06`, trust boundary 2 and Security

- **Trust boundary 2** (line 60): append: since `harden-serve-http`, `serve` also checks the `Host` header of every request, on every listen address, so compose's in-container `0.0.0.0` listener is covered as well (O1 c).
  - `localhost` in any case, any IP literal and any name in `server.allowed_hosts` pass, with or without a port; anything else, and an empty `Host`, is 421 problem+json before routing, logged at INFO.
  - It keeps a DNS-rebinding page from reading the API through the loopback default: such a page always reaches `serve` under a name the attacker controls, and a browser sends an IP-literal `Host` only when the page's own origin is that IP.
  - It covers every path, `/healthz`, `/readyz` and the OpenAPI documents included, so a probe must use an IP literal or a listed name; compose has none.
  - It is not declared per operation, like the 404 and 405 of unrouted paths, so the contract does not depend on the setting. The bind default is unchanged and the Host check does not replace it.
- **Security**, a new bullet after the first (loopback bind and the read-only role): the HTTP limits and the Host check as fixed protections of `serve` (CR-007, CR-024; NFR-005):
  - an idle keep-alive connection is closed after 120 s, a response stops 60 s after the request headers were read (the handler is not cancelled), and a header block over 64 KiB is refused with Go's plain-text 431 before routing;
  - `searchCpes`, the one request that costs several CPU-seconds, runs at most 2 at a time (D5, below), and a `listCpes` value over 255 characters is 422;
  - the shutdown ends within the budget or at the second signal (D1).
- **Observability:** the `serve` list gains: a refused `Host` is one INFO line, `refused a request for an unlisted host`, with the host cut to 100 characters (`harden-serve-http` D3); a shutdown cut short logs a WARN line, `shutdown ran out of time; closing the remaining connections` or `shutdown forced by a second signal; closing the remaining connections`; a search that waits out its slot is not logged.

### D3. `06`, the operation blocks

- **CVE operations**, `getCvesBatch`: gains "It also declares 400 (JSON that does not parse, or no body), 408 (the body not received within Huma's 5 s read limit), 413 (a body over 1 MiB) and 415 (a `Content-Type` Huma cannot decode), which Huma answers for any operation with a body, as problem+json (`harden-serve-http` D7, O5)."
- **CPE operations:**
  - `listCpes`: gains "`vendor` and `product` are at most 255 characters, the column width (Huma counts characters; longer is 422). A value holding a NUL byte or invalid UTF-8 can match no stored CPE, so it answers the empty page with no read and no log line. An unknown pair's empty list is not cached, so made-up pairs cannot fill the LRU of 128 (`harden-serve-http` D4)."
  - `searchCpes`: a new paragraph after the `title` paragraph: at most 2 searches run at once. A request waits up to 2 s for a slot, then answers 503 problem+json ("CPE search is busy; retry shortly") with `Retry-After: 1`, which the operation already declared, and the refusal is not logged. A request whose client leaves, while waiting or while its titles are ranked, is a 499 at DEBUG like any CPE read; ranking checks the request context every 4,096 titles, so an abandoned search stops (D5, O3; spec `cpe-source`).
- **Huma settings:** no change. `info.version` stays `0.1.0` until the v0.1.0 tag (O4 b), and the line already says so; the change is recorded as minor-class in the roadmap entry.

### D4. `06`, "Configuration" and "Serve's connection bounds"

- **Configuration:**
  - the YAML block gains, under `listen`, `allowed_hosts: []` with a comment: extra DNS names `serve` accepts as `Host`, beyond `localhost` and IP addresses; `VULNFEED_SERVER_ALLOWED_HOSTS` takes them comma-separated (`harden-serve-http` O1 c);
  - the paragraph above the block gains a sentence: `server.allowed_hosts` is a list of DNS host names, labels of letters, digits and hyphens separated by dots, at most 253 characters, with no port, scheme, wildcard or IP address; anything else is a usage error naming the key.
- **Serve's connection bounds:** a new bullet after "Bound", **Search gate** (`harden-serve-http` D5, O3):
  - `searchCpes` is also bounded in CPU: at most 2 run at once;
  - a search holds its slot through all its reads, so searches hold at most 2 of the `cpe` pool's 4 connections (`db.PoolConns`), and the other 2 stay for the other CPE operations;
  - the two bounds differ on purpose: the pool bounds connections, the gate bounds CPU, and a search spends most of its time ranking with no connection held;
  - the gate adds no connection, so the ceiling of 44 is unchanged.

### D5. `06`, "Local deployment"

- **Settings file**, after "Precedence": a bullet **Host check**: the container's `0.0.0.0` listener is checked too. Reaching the published port by IP address, as the default does, needs nothing. A DNS name, such as `vulnfeed.lan`, goes into `server.allowed_hosts` in the settings file; compose names no `VULNFEED_SERVER_ALLOWED_HOSTS`, so that variable does not reach the container (Q-009). Unlisted names get 421.
- **e2e paragraph** (line 398):
  - "38 checks in all" becomes "39 checks in all (38 when the host has no non-loopback address, which skips the address check)";
  - "and again on 2026-11-27 at `5be0e54`" gains ", and a third time at `9b53fb0` with the Host check, which reported 38 checks";
  - the bullet on the settings file gains the Host check: "a request to the published port with `Host: attacker.example` is 421, which shows the check runs under the container's `0.0.0.0` listener (`harden-serve-http` O1 c)".

### D6. ADR-008 and ADR-005: dated notes, no decision change

- **ADR-008**, Consequences, a new bullet after "New risks": "*Implementation note 2026-11-27 (`harden-serve-http` D3, O1 c):* `serve` also checks the `Host` header of every request, on every listen address, and answers 421 to a name that is not `localhost`, an IP literal or listed in `server.allowed_hosts`. It is a mitigation for DNS rebinding against the loopback default, and it covers compose's in-container `0.0.0.0` listener, where the loopback safety comes from the host publish address alone. No bind default and no decision above changes, and the one route registration function for auth is untouched."
- **ADR-005:** the `cpe` module "Entries" bullet gains: "*Note 2026-11-27 (`harden-serve-http` D4):* an unknown pair's empty list is not kept, because the build answers with a module-local sentinel that the cache treats as a failed build; a client asking for made-up pairs cannot fill the LRU. The answer is still an empty page with no `nextCursor`." The decision stands.

### D7. `02`, `04`

- **`02`:** each addition goes at the end of the measure cell, before the risk and status columns.
  - FR-002: `POST /v1/cves/batch` also declares 400 (JSON that does not parse, or no body), 408 (the body not received within 5 s), 413 (a body over 1 MiB) and 415 (a `Content-Type` that cannot be decoded), problem+json, which Huma answers for any operation with a body (`harden-serve-http` D7, O5).
  - FR-006: `vendor` and `product` are at most 255 characters (422 above), a value with a NUL byte or invalid UTF-8 answers an empty page, an unknown pair is not cached, and `searchCpes` runs at most 2 at a time: a request that finds no slot within 2 s is 503 with `Retry-After: 1` (D4, D5, O3).
  - FR-013: the Host check covers `/healthz` and `/readyz`: a probe must send an IP-literal or listed `Host`, or it gets 421 (D3, O1 c).
  - NFR-005: the measure cell gains: `serve` also answers 421 to any `Host` that is not `localhost`, an IP literal or a `server.allowed_hosts` name, on every listen address (`harden-serve-http` O1 c; ADR-008).
  - "Concurrent serve load" bullet: gains "The CPU-bound `searchCpes` has its own gate: at most 2 run at once, and a third waits up to 2 s, then answers 503 with `Retry-After: 1` (`harden-serve-http` D5, O3)". This qualifies "rather than failing", which describes the connection bounds.
- **`04`:**
  - `CpeVendorProduct` row: the values are at most 255 characters, and a value with NUL or invalid UTF-8 matches nothing (D4).
  - `serve` request row: gains 421 for a `Host` that is not accepted, before routing, and 503 with `Retry-After: 1` from `searchCpes` when both search slots stay busy for 2 s (D3, D5).

### D8. `09` and `08`

- **`09` header:** after the `fix-api-data-edge-cases` sentence add: `harden-serve-http` (2026-11-27; review findings CR-007, CR-017, CR-018, CR-024, CR-047 and CR-048) added the server limits and shutdown tests (`TestServeLimits`, `TestServeShutdownOverrun`, `TestServeSecondSignal`), the Host check (`TestCheckHost`, `TestServeHandlerChecksHost`), the `listCpes` input and `searchCpes` gate tests (`TestListCpesImpossibleValues`, `TestEmptyPairListNotCached`, `TestSearchBusy`) and `getCvesBatch`'s declared statuses (`TestGetCvesBatchDeclaresBodyErrors`). Lint, `make check`, `make test-integration`, `make e2e` (38 checks reported) and strict validation passed.
- **TEST-005:** append: `harden-serve-http` regenerated `api/` (`maxLength: 255` on two parameters, four responses on one operation), and a second `spec` run left no diff.
- **TEST-006:** append, status stays `not-run`: the first run may flag the request-side `maxLength: 255` on `listCpes` as breaking. It is intended and additive in effect: no stored value is longer than 255 characters, so no valid request changes its answer (`harden-serve-http` ADR check, O4).
- **TEST-017:** append: `deploy/e2e.sh` also holds the Host check (task 4.4), a request to the published port with `Host: attacker.example` is 421, and `make e2e` passed with it on 2026-11-27 at `9b53fb0`. The "38 checks in all" there describes the earlier run and stays; the script now holds 39.
- **TEST-018:** append: the same 421 check shows the Host check runs under compose's `0.0.0.0` listener (NFR-005, ADR-008).
- **`08`:** a new "Update 2026-11-27, `harden-serve-http`" follows `fix-api-data-edge-cases`'s:
  - the six findings are fixed (CR-007, CR-017, CR-018, CR-024, CR-047, CR-048; NFR-005, FR-002, FR-006, ADR-008), each in one bullet;
  - the owner's decisions O1 to O5, with `info.version` staying `0.1.0`;
  - an operator who reaches `serve` by a DNS name adds it to `server.allowed_hosts`, and a probe uses an IP or a listed name;
  - the OpenAPI changes are additive (`maxLength: 255`, four declared responses) and TEST-006 may flag the first; `make e2e` passed (38 checks reported); no gate moves.

### D9. `CLAUDE.md` and `openspec/config.yaml`

- **`CLAUDE.md`, repo map:**
  - **`cmd/vulnfeed/`:** gains "`serve` sets fixed idle, write and header limits and, on a shutdown overrun or a second signal, closes the connections and exits 0 (`serve.go`)".
  - **`internal/api/…`:** gains "`CheckHost` (`host.go`), the Host check", and "configuration" becomes "configuration (including `server.allowed_hosts`)".
  - **`internal/source/cpe/`:** "title search (`search.go`)" gains "behind a two-slot gate (`api.go`)"; the `listCpes` clause gains "(an unknown pair's empty list is not cached, `lists.go`)".
  - **`Dockerfile`, `deploy/`:** `e2e.sh`'s "(TEST-017 in part, TEST-018, the settings file)" gains "the Host refusal".
- **`CLAUDE.md`, design invariants:** the loopback bullet gains: `serve` also answers 421 to a `Host` that is not `localhost`, an IP literal or a `server.allowed_hosts` name, on every listener and every path (`/healthz` included), so a probe must use an IP literal or a listed name (`harden-serve-http` O1 c).
- **`openspec/config.yaml`:** the invariant "serve binds 127.0.0.1 by default; the address is configuration (server.listen, ADR-008), and compose's host publish address is configurable with a 127.0.0.1 default" gains a clause: serve also refuses (421) a Host that is not localhost, an IP literal or in server.allowed_hosts. The comment's rule ("short and stable") holds: it states a rule, no status or count.

### Items checked that need no change

- **`01`, `03`, `05`, `07`, `10`, `README.md` and the diagrams:** nothing they state changed. `03`'s NFR-005 scenario (connection from another host refused) holds as written; the Host check is an additional control. `10` touches Q-010 (the 114 s build) only as evidence that `WriteTimeout` is safe, and it stays answered.
- **`02`, NFR-001 and ADR-004:** the spec still changes only by deliberate edit, and both files were regenerated by `spec`. The additions are additive (a request-side `maxLength`, four declared responses); NFR-001's text holds, and the TEST-006 note above records the one risk.
- **`06`, "Huma settings", the API table and the Pagination section:** `info.version` stays `0.1.0` (O4 b); operation IDs, tags and paths are unchanged; the cursor and page rules are unchanged.
- **`06`, the `serve` row of the commands table:** it names the listen address and the driver construction, and states no limit; trust boundary 2 and Security carry the new rules.
- **`02`, FR-001, FR-007, BR-001, BR-002, BR-004, CON-003:** their text holds. The empty-page answer for a NUL value is the existing "unknown pair answers an empty page" rule.
- **ADR-001, ADR-002, ADR-003, ADR-006, ADR-007:** no upstream function, GORM type, schema or load behaviour changed. go-edlib is not a vulsio upstream.
- **The OpenAPI contract:** unchanged here.
- **The review report, the frozen package snapshot and `machine-readable/`:** never edited.

### ADR check

- **ADR-008:** the Host check adds a mitigation and changes no bind default, so the ADR stands (the archived design's ADR check, "does not supersede"). The ADR's own "New risks" note concerns users who change the bind address without realising there is no auth, which the startup WARN covers; it does not name DNS rebinding, so the Host check implements no residual-risk note of the ADR. It is a new mitigation recorded as a dated note in Consequences. **Status line:** the archived design asks for a note in Consequences ("the mitigation recorded in Consequences"), not on the Status line, so the Status line is left as it is. The owner can add `; Host check added 2026-11-27, harden-serve-http O1` to it in one edit if the trail should also sit there. This is a convention question, not a decision on the ADR. "One route registration function" for auth stays.
- **ADR-005:** a dated note only. Page sizes, cursors and stamp-scoped caches are unchanged. **Status line:** left as it is, since no owner decision amends the ADR here (the empty-list rule is the design's own choice, D4 of the archived design).
- **ADR-004:** both spec files are generated; the changes are additive. TEST-006 may flag `maxLength`. The ADR stands.
- **ADR-001, 002, 003, 006, 007:** unchanged.

No decision or Status changes.

### Sources

- The archived change's design (D1 to D7, O1 to O5, Risks, Apply notes), specs and tasks.
- Its commits and the archive commit `3f18518`.
- The code on `master` (`a652ee9`):
  - `cmd/vulnfeed/{serve.go,serve_test.go,serve_gaps_test.go,spec_test.go}`;
  - `internal/api/host.go`, `internal/config/config.go`;
  - `internal/source/cpe/{api.go,lists.go,search.go}` and `internal/source/cve/api.go`;
  - `deploy/{e2e.sh,compose.yaml,config.yaml,README.md}`, `api/openapi.yaml`, `api/openapi-3.0.yaml`.

## Risks / Trade-offs

- **[Siblings edit the same text.]** The earlier follow-ups edited the Components table, the "Serve's connection bounds" list, the Security list and the 09 header. → Each edit here appends a clause to a cell or adds a bullet or sentence, and the later follow-up rebases.
- **[The e2e count depends on the machine.]** One check is skipped when the host has no non-loopback address, so a run reports 38 or 39. → The docs state both numbers and why; no run is claimed that was not reported.
- **[The Host check contradicts `deploy/README.md` on one point.]** The README offers an environment variable that compose does not pass. → The docs name the settings file for compose, and the finding is reported to the owner.
- **[The search-gate paragraph is new text, not an append.]** → It follows the form of the bullets around it, and its facts are the synced `cpe-source` spec's.

## Migration Plan

None: documentation only.

## Open Questions

None. No Q ID is touched, and no new question arises. The archived design's deferred question (NUL handling on OVAL `{name}`/`arch` and CVE `cpe`) stays with the owner and is not documented as a rule here.
