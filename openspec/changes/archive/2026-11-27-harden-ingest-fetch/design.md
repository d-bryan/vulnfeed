# Design

## Context

See `proposal.md` (Why; review CR-008, CR-009, CR-010, CR-038, CR-043, CR-053). This describes the code at `master` `d215b2c`. Upstream was read at the pinned versions in the module cache: go-cve-dictionary v0.16.2, go-cpe-dictionary v0.10.0, goval-dictionary v0.15.3, oras-go v2.7.0 (indirect), and windows-vuln-feed `v0.0.0-20261125090156-eaf98924d2a7`. The Go toolchain is go1.27.4.

**How each upstream fetcher builds its HTTP client.** These are all the `http.Client`, `http.Transport` and `http-proxy` uses outside the upstreams' `commands/`:

| Path | `http-proxy` empty | `http-proxy` set | Bound today |
|---|---|---|---|
| goval `fetcher/util/fetcher.go:165-196` `fetchFileWithUA` (every goval fetcher, our Fedora port too) | `&http.Client{}`: `http.DefaultTransport` | `&http.Transport{Proxy: http.ProxyURL(u)}`: a bare transport with no dial or read limits | none. The "Timeout Fetching" timer starts after `wg.Wait()` (`:145` vs `:148`), so it never fires |
| go-cve `fetcher/fetcher.go:61-75` `fetchFile` (mitre, fortinet, jvn feed files) | `Timeout: 180s` on `DefaultTransport` | bare transport, `Timeout: 180s` | 180 s per attempt; `FetchFeedFile` retries up to 20 times with backoff (`:33-50`) |
| go-cve `fetcher/fetcher.go:110-140` `FetchFromGHCR` (nvd, vulncheck, euvd, cisco, paloalto) | oras' `auth.DefaultClient` | `http.DefaultTransport.(*http.Transport).Clone()` with `Proxy` replaced (`:128`) | none (`context.TODO()`) |
| go-cve `fetcher/jvn/jvn.go:290-297` `collectCertLinks` | `&http.Client{}` | bare transport | none |
| go-cpe `fetcher/util/util.go:48-62` `fetchFile` (vuls, jvn) | `Timeout: 180s` | bare transport, `Timeout: 180s` | 180 s per attempt |
| go-cpe `fetcher/nvd/nvd.go:200-207` `fetch` (nvd) | oras' `auth.DefaultClient` | **no proxy branch** (CR-009) | none |

- **oras uses the current default transport.** oras v2.7.0 `retry.Transport` resolves a nil `Base` to `http.DefaultTransport` on every round trip (`registry/remote/retry/client.go:36,104`). `auth.DefaultClient` wraps `retry.DefaultClient` (`registry/remote/auth/client.go:42-48`), and `Repository.client()` returns it when `Client` is nil (`registry/remote/repository.go:265-269`). Its retry policy retries a round trip that ends in a `net.Error` timeout up to 5 times (`policy.go:39-51`), but not a read error after the headers arrived.
- **go-cve's JVN cert fetch runs inside its insert transaction.** `InsertJvn` begins the transaction and deletes the JVN rows, then fetches (`db/rdb.go:754-814`). JVN is off by default (`sources.cve.jvn: false`).
- **Archives:** go-cve `FetchFromGHCR` and go-cpe `fetch` join `hdr.Name` onto a temporary directory (`fetcher/fetcher.go:186`, `fetcher/nvd/nvd.go:252`), then run `git -C <dir> restore .` (`:216`, `:282`). go-cve's MITRE fetcher uses only `filepath.Base(hdr.Name)` (`fetcher/mitre/mitre.go:60-77`). Fortinet's zip (`fetcher/fortinet/fortinet.go:28`) and goval's Red Hat OVAL v1 tar (`fetcher/redhat/redhat.go:105`) are read in memory only.
- **Amazon Linux:** goval's mirror table gives release `1` a plain-HTTP mirror list (`fetcher/amazon/amazon.go:30`), and the mirrors it names are fetched with whatever scheme they carry (`:142-188`). Release `2`'s `extras-catalog.json` is plain HTTP (`:33`) and is read through `FetchFeedFiles` with an uncapped `io.Copy` (`fetcher/util/fetcher.go:194-197`).
- **Our code:**
  - `internal/ingest/upstream.go:31-40` (`SetUpstreamSettings`) sets the viper keys, `http-proxy` included.
  - `cmd/vulnfeed/ingest.go:46-50` calls it once, before `db.Prepare` and before any item.
  - `cmd/vulnfeed/main.go` has no `//go:debug`, and `go list -f '{{.DefaultGODEBUG}}' ./cmd/vulnfeed` prints nothing today.
  - The git variables are set only by `Dockerfile:38-46`.
  - The MSRC fetcher clones `http.DefaultTransport` (`internal/source/msrc/fetch.go:64-69`), sets its own `Proxy`, and has a 5-minute `Timeout`. It has no `CheckRedirect`.
  - Its decoder reads records with `json.Decoder.Decode` (`decode.go:42-55`), bounded only by the 1 GiB decompressed cap (`fetch.go:31-33`).
  - Configuration accepts any release that matches `^[0-9]+(\.[0-9]+)?$` (`internal/config/config.go:214,335-375`).

Everything here runs in `ingest`, as the migrating ingest role. `serve` makes no outbound HTTP request and is not changed.

## Goals / Non-Goals

**Goals:**
- Every network read `ingest` makes has an idle limit and a response-header limit, whichever upstream path it takes and whether or not a proxy is set. A stalled item fails, and the run, and with it the lock, moves on.
- `ingest.http_proxy` reaches every feed request.
- The MSRC decoder's memory is bounded by a per-record budget, as `add-msrc-module` D3 claimed.
- Archive extraction refuses non-local names, and git runs with the D15 environment on the host route too.
- Amazon Linux 1's all-plain-HTTP chain cannot be configured (O4).

**Non-Goals:**
- A total time limit per item, or a cap on slow-but-steady transfers. The limits catch stalls, not trickles; see Risks.
- Body-size caps on the HTTPS vendor feeds (proposal, out of scope; a residual for `review-security-pass`).
- Signal handling, panic recovery, run-level errors and exit codes (`harden-ingest-runs`), empty loads (`guard-empty-loads`), and container settings (`harden-deployment-config`).
- Removing the git `ENV` lines from the `Dockerfile`. They stay as a second layer, and `harden-deployment-config` owns that file.

## Decisions

### D1. One bounded default transport, installed at `ingest` startup

- **What:** `SetUpstreamSettings` replaces `http.DefaultTransport` with a clone of Go's own default transport, plus:
  - **an idle deadline:** its `DialContext` wraps each connection, and every `Read` and every `Write` first moves the connection's deadline (`SetDeadline`) to now plus the idle timeout. A write moves the read deadline too. Otherwise a pooled HTTP/1 connection whose idle `Read` began just under the timeout ago could fail a request sent on it a moment later.
  - **`ResponseHeaderTimeout`.**
  - **`Proxy`:** `http.ProxyURL(ingest.http_proxy)` when it is set; otherwise `http.ProxyFromEnvironment`, Go's default (D3).

  Everything else stays as Go sets it: the 30 s dial timeout, the 10 s TLS handshake timeout, the 90 s idle-connection timeout and HTTP/2.
- **The replacement stays an `*http.Transport`.** go-cve type-asserts `http.DefaultTransport.(*http.Transport)` in its proxy branch (`fetcher/fetcher.go:128`), and so does our MSRC fetcher (`fetch.go:64`). A wrapper type would panic there. The MSRC fetcher's clone therefore inherits both limits, on top of its own 5-minute request timeout.
- **What inherits it:** goval without a proxy, go-cve's `fetchFile` and JVN cert links without a proxy, go-cve's GHCR fetch with or without one (the proxy branch clones it), go-cpe's `fetchFile` without a proxy, go-cpe's GHCR fetch, and the MSRC fetcher. D2 deals with the bare transports.
- **Values (O2 a, owner, 2026-11-26):** a 2-minute idle timeout and a 60 s response-header timeout. They are constants in `upstream.go`, not settings: the proposal adds no configuration key. Tests lower them through unexported package variables.
- **Why here:** this sits with "upstream globals are set once at ingest startup, never in serve" (CLAUDE.md). `serve` and `spec` never call `SetUpstreamSettings`, and the serve settings test (TEST helper in `cmd/vulnfeed/upstream_settings_test.go`) gains an assertion that `http.DefaultTransport` is still Go's own.
- **Alternatives:**
  - A wrapper `RoundTripper` that sets per-request deadlines: it breaks the type assertions above.
  - `Client.Timeout`: the upstreams build their own clients, so we cannot set one.
  - Changing the fields of the existing default transport in place: it works for oras too, since oras resolves the transport per round trip, but it mutates a value Go owns and is harder to restore in tests. Rejected for the clone.

### D2. The bare-transport branches (O1: b, owner, 2026-11-26)

With `http-proxy` set, goval and go-cve's JVN cert fetch build `&http.Transport{Proxy: ...}` themselves, so D1 does not reach them. go-cve and go-cpe's `fetchFile` do the same, but have `Timeout: 180s`.

| Option | What | Evidence and tradeoff |
|---|---|---|
| **a. As proposed: per-item watchdog, proxy exported to the environment** | `http-proxy` keeps `ingest.http_proxy`. When a proxy is set, a watchdog runs each OVAL item's fetch step, and the CVE `jvn` step, in a goroutine with a time budget. On expiry it fails the item and abandons the goroutine. `HTTPS_PROXY`/`HTTP_PROXY` are exported for go-cpe's GHCR fetch (CR-009) | Upstream ignores `ctx`, so the abandoned goroutine keeps running until the process exits. For OVAL that is harmless, because the fetch step writes nothing (`fetch.go:13-16`). For JVN, the fetch runs inside `InsertJvn`'s transaction after its `DELETE` (`db/rdb.go:770-783`). The goroutine keeps that transaction open, and if the stalled connection resumes it can still commit after the item was recorded `unavailable`. The budget must exceed the longest real fetch, and none has been measured per item: **UNVERIFIED**. An exported proxy also puts its credentials in the environment of every `git` child process |
| **b. Route everything through D1's transport (recommended)** | `http-proxy` is set to empty. D1's transport carries the proxy (`Proxy: http.ProxyURL`). Every upstream path then takes its no-proxy branch, which uses `http.DefaultTransport` (table in Context). No watchdog, no environment export | No goroutine is abandoned and no transaction is left open: a stall becomes an I/O error inside upstream's own code, which rolls back as usual. One mechanism covers CR-008 and CR-009. The proxy semantics are the same as upstream's (`ProxyURL` applies to every scheme and host). **Cost:** it changes a documented value: the `ingest-runs` spec, the 06 key table ("`http-proxy` … `ingest.http_proxy` … all three fetchers") and CLAUDE.md. On an upstream bump, a new client path that ignores `http.DefaultTransport` would bypass the proxy and the limits; D8's bump guard flags it |
| c. Hybrid | `http-proxy` keeps `ingest.http_proxy`; D1's transport carries the proxy for go-cpe's GHCR fetch (no environment export); the watchdog of a covers the bare branches | Keeps the documented key value, avoids the environment export, but keeps a's abandoned goroutine and its unmeasured budget |

**Chosen: b** (owner, 2026-11-26). It is the only option where every stall ends inside upstream's own error path. The delta specs follow it: `ingest-runs` MODIFIED "Upstream library settings are set by ingest only" (`http-proxy` empty) and ADDED "The default HTTP transport is set by ingest only". `proposal.md` was updated to drop the watchdog and the environment export.

### D3. The proxy reaches every fetch (CR-009)

Under D2 b this needs no further code: D1's transport carries `ingest.http_proxy`, and go-cpe's GHCR fetch uses it through oras. **This is a narrower mechanism than the proposal's text** ("exports it as `HTTPS_PROXY`/`HTTP_PROXY`"); the behaviour is the same, and it is what the `service-config` ADDED requirement states.

Setting `Transport.Proxy` beats exporting the environment because:
- the environment would carry the proxy's credentials into every child process (`git`) and into `/proc/<pid>/environ`;
- `ProxyFromEnvironment` caches its first reading, so a late export is silently ignored;
- `NO_PROXY` and Go's loopback exception would make the proxy's coverage differ from upstream's `ProxyURL`.

`git restore` is local and needs no proxy. With no `ingest.http_proxy`, the environment's proxy settings still apply, as they do today. The owner accepted this with O1 b, and `proposal.md` now says so.

### D4. Archive names: `//go:debug tarinsecurepath=0` and `zipinsecurepath=0` (CR-038)

- **What:** two `//go:debug` lines above `package main` in `cmd/vulnfeed/main.go`. Go's defaults are still `1` for both (`$GOROOT/doc/godebug.md`, "Go 1.20"). With `0`, `tar.Reader.Next` returns `ErrInsecurePath` for a name that `filepath.IsLocal` rejects (`archive/tar/reader.go:48-64` at go1.27.4). With `0`, `zip.NewReader` returns the reader with `ErrInsecurePath`. Both upstream untar loops treat any error other than `io.EOF` as fatal, so the item fails before the entry is joined or created. Checked on 2026-11-26 in a scratch module: `go list -f '{{.DefaultGODEBUG}}'` prints `tarinsecurepath=0,zipinsecurepath=0`, a `../x` entry gives `archive/tar: insecure file path`, and `.`, `./`, `./.git/config` and `pax_global_header` are all local.
- **Scope:** the lines apply to the whole binary. `serve` reads no archives. The `cmd/vulnfeed` test binary does not get them: only `//go:debug` lines in `_test.go` files apply to a test (`godebug.md`, "When testing a package"). The test is therefore `go list -f '{{.DefaultGODEBUG}}' ./cmd/vulnfeed`, run from a unit test, as `TestFedoraPortMatchesUpstream` already shells out to `go list`.
- **Confirmation (proposal):** "after one real ingest confirms that the GHCR artifacts use only local names". With the setting on, any non-local name fails the item, so one full `ingest cve` and `ingest cpe` with the built binary is the confirmation. It is a task, recorded in `measurements.md`. An insecure-path failure there stops apply for the owner.
- **Alternative:** a `godebug` block in `go.mod` (Go 1.23+). It also applies to every test binary in the module. Not taken, because the proposal names `main.go`, and per-binary scope is all that is needed.

### D5. Git environment set by `ingest` (CR-038)

`SetUpstreamSettings` sets, with `os.Setenv`, the same eight variables and values as `Dockerfile:38-46`:
- `GIT_CONFIG_NOSYSTEM=1`;
- `GIT_CONFIG_GLOBAL=/dev/null`;
- `GIT_ATTR_NOSYSTEM=1`;
- `GIT_CONFIG_COUNT=2`, with `GIT_CONFIG_KEY_0=core.fsmonitor`, `GIT_CONFIG_VALUE_0=false`, `GIT_CONFIG_KEY_1=core.hooksPath` and `GIT_CONFIG_VALUE_1=/dev/null`.

It sets them unconditionally, so a user's own `GIT_CONFIG_COUNT` entries are replaced on purpose. `os/exec` passes the process environment to `git` when `Cmd.Env` is nil, as both upstream calls leave it (`exec.Command(...)`, `cmd.Run()`).
- **Tests:** a unit test checks the values, and a behavioural test runs `git config --get` against a repository whose `.git/config` sets both keys (skipped when `git` is absent). The serve/spec helper asserts that vulnfeed set none of them.
- `XDG_CACHE_HOME` is not part of this; it is a container path fix.
- **Unchanged:** the e2e image check, and D15's residual (filter drivers).

### D6. MSRC per-record budget (CR-010; O3: a, owner, 2026-11-26)

- **What:** `newRecords` puts a budget reader between the capped gzip reader and the decoder. The reader counts the bytes it has passed and refuses to pass any beyond a limit, returning `errRecordTooLarge`. Before each `More`, `Decode` and the final `end`, `records` sets the limit to `dec.InputOffset()` plus the budget. The budget therefore covers one record, with the whitespace before it, plus the decoder's read-ahead.
- **Errors:** `Next` and `end` report `errors.Is(err, errRecordTooLarge)` as `<file>: record <n>: record too large (over 16 MiB)`. The load fails through its existing path, and the transaction rolls back.
- **Checked on 2026-11-26 in a scratch module (go1.27.4):** the reader's error surfaces from `Decode` with `errors.Is` true, both for a long value and for a whitespace run between records.
- **Value:** 16 MiB (O3 a). The largest MSRC response measured is 67,972 bytes (`add-msrc-module` `measurements.md`, CVE-2013-3129). That is a DTO, not the raw record; a task measures the largest raw record in the current file before the constant is fixed.
- **Tests:** a unit test drives the real 16 MiB budget with a 17 MiB string. The integration failure case uses an unexported `withRecordBudget` option, as `withMaxDecompressed` does, so it stays fast under `-race` (`fix-integration-test-budget` D1).
- **Alternative:** check the record size after decoding. Rejected: the memory is already spent by then.

### D7. MSRC redirect policy (CR-053)

The fetcher's client gets a `CheckRedirect`. A redirect is followed only when its target has the same scheme and host as the first request of the chain (`via[0]`), and at most 10 are followed, as Go's default. Otherwise it returns an error naming only the target's scheme and host, and the target is never requested.
- **In production:** the bases are the `https` constants `defaultAPIBase` and `defaultRawBase` (`source.go:20-23`), so this is `https` on `api.github.com` for the ref and on `raw.githubusercontent.com` for files: the spec's wording.
- **Tests:** they use `http` httptest bases. Tying the rule to the first request's scheme keeps a downgrade impossible in production without giving tests a different rule.
- **Alternative:** a fixed allow-list of GitHub hosts. Rejected: the fetcher never needs to change host, and a list has to be kept up to date.

### D8. Bump guard for the upstream HTTP paths

D1 and D2 b rely on every upstream fetch path using `http.DefaultTransport` when `http-proxy` is empty. Each module that owns an upstream gets a test that hashes the upstream functions in the Context table, with the same mechanism as `TestFedoraPortMatchesUpstream` (AST byte ranges from the module cache through `go list -m -json`):
- `cve`: go-cve's `fetchFile`, `FetchFromGHCR` and `collectCertLinks`;
- `cpe`: go-cpe's `fetchFile` and `fetch`;
- `oval`: goval's `fetchFileWithUA`.

It also scans each upstream module's non-test sources for `http.Client`, `http.Transport` and `"http-proxy"`, and fails on any site not in its list. CLAUDE.md's upstream-bump checklist gains these tests. The guard keeps a module's knowledge of its upstream inside that module (TEST-010).

### D9. Amazon Linux 1 refused at configuration load (CR-043; O4: a, owner, 2026-11-26)

`ovalReleaseLists` (`config.go:99-108`) gains a per-family refusal map. `amazon` refuses `"1"` with the reason "fetched over plain HTTP end to end (mirror list, mirrors, repomd and updateinfo)". `releaseList` checks it after the format check, so the error is `sources.oval.amazon: "1" is refused: …`, and the process exits 2.
- **Why refuse:** under AL2's accepted exception (D5 of `add-oval-module`), an on-path attacker could only drop topics or steer paths on a fixed HTTPS host. With AL1 the attacker picks the mirror hosts, so the advisory data itself.
- **ADR-007 is not contradicted:** releases stay configuration; one value is refused for a trust-boundary reason, as `releaseValue` already refuses path characters.
- **Not refused:** `2022`, whose mirror list is HTTPS (`amazon.go:35-37`).
- **The option not taken (O4 b):** accept `1` and record it as a further D5 exception for `review-security-pass`.
- **AL2's uncapped catalog** is added to the D5 record (a doc update, below), as the owner decided with O4.

### D10. Where the code lives

| Piece | File | Module | Role |
|---|---|---|---|
| Transport, proxy, git environment | `internal/ingest/upstream.go` | shared (`internal/ingest`); imports no upstream | ingest only |
| `//go:debug` lines | `cmd/vulnfeed/main.go` | `cmd` | whole binary; only ingest reads archives |
| Record budget, redirect policy | `internal/source/msrc/{decode.go,fetch.go,source.go}` | `msrc` | ingest only |
| Amazon refusal | `internal/config/config.go` | shared | startup, both commands |
| Bump guards | `internal/source/{cve,cpe,oval}/*_test.go` | each owner | tests |

- **Signature:** `SetUpstreamSettings(httpProxy string)` becomes `SetUpstreamSettings(httpProxy string) error`, for a proxy URL that does not parse. Configuration already validates it, so this is defensive, and the error never repeats the value. Callers: `cmd/vulnfeed/ingest.go:46` and the tests listed by grep.
- **`logUpstreamSettings`** (`ingest.go:79-87`) also logs the redacted proxy, since `http-proxy` is now empty under D2 b.
- **No new upstream function is called.** The upstream functions relied on are the ones in the Context table, and oras' `retry.Transport.RoundTrip`.

### Checked against the accepted ADRs

- **ADR-001** (embed as libraries): unchanged; only globals at ingest start.
- **ADR-002**: untouched.
- **ADR-006**: a stall becomes an ordinary item failure, so it is skipped and flagged.
- **ADR-007**: see D9.
- **ADR-008**: `serve` untouched.
- **ADR-003, ADR-004, ADR-005**: no API change.

No ADR conflicts.

### Sources for names and values

- **Go standard library, go1.27.4 sources in `$GOROOT/src`:**
  - `http.Transport` fields `DialContext`, `ResponseHeaderTimeout`, `Proxy` and `Clone`;
  - the `DefaultTransport` values (`net/http/transport.go:47-58`);
  - `http.Client.CheckRedirect`;
  - `json.Decoder.InputOffset`;
  - `tar.ErrInsecurePath` and `zip.ErrInsecurePath`;
  - the `//go:debug` rules (`$GOROOT/doc/godebug.md`).
- **The git variables:** copied from `Dockerfile:38-46`, which `add-cve-module` D15 verified and whose override e2e proves. The git version that introduced `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_COUNT` is **UNVERIFIED** here (Risks).

## Risks / Trade-offs

- **[Trickle feeds]** A server that sends a byte a minute never trips the idle limit. → Out of scope, as proposed: the limits catch stalls. go-cve and go-cpe `fetchFile` keep their 180 s per attempt, and the MSRC fetcher its 5 minutes. Listed for `review-security-pass` with the body-size residual.
- **[HTTP/2 flow control]** Under HTTP/2, the transport's read loop reads the connection while the consumer pauses. If an upstream stopped reading a body for over 2 minutes, the connection would time out and the item fail. → No upstream does this: the GHCR, archive and feed reads stream straight to disk or memory. Shown by D4's full ingest.
- **[Retries multiply the bound]** oras retries a timed-out round trip 5 times, and go-cve's `FetchFeedFile` up to 20 attempts with backoff. A never-answering host can take several minutes before the item fails. → Still bounded, and the spec says "once the upstream library stops retrying".
- **[Upstream bump adds a client path]** → D8's guard.
- **[Host git too old]** Older git ignores `GIT_CONFIG_GLOBAL` or `GIT_CONFIG_COUNT` (version **UNVERIFIED**). → The container's pinned git honours both, as the e2e check proves. A host-route note goes to the sync-docs follow-up, and `review-security-pass` keeps the D15 residual.
- **[A tampered artifact's lazy fetch]** A `.git/config` with a promisor remote could make `git restore` fetch over the network. → Outside this change. Noted for `review-security-pass` beside the filter-driver residual. No mitigation was added, because the proposal does not list one.
- **[Real artifact names]** If a real GHCR layer used an absolute or `..` name, every GHCR feed would fail. → D4's confirmation run before merge, and a one-line revert (drop the `//go:debug` line).
- **[16 MiB too small]** A future record could exceed it. → It is 240 times today's largest DTO. The failure is loud and keeps the old rows, and the constant is one line.
- **[Shared files with sibling changes]**
  - `cmd/vulnfeed/ingest.go` (`harden-ingest-runs` reshapes the run loop for CR-005; this change touches only the `SetUpstreamSettings` call and `logUpstreamSettings`);
  - `internal/ingest` (`harden-ingest-runs` edits `run.go`, `source.go` and `redact.go`; this change only `upstream.go`);
  - `internal/source/msrc` (`fix-api-data-edge-cases` edits `load.go`, `migrate.go`, `map.go` and `dto.go`; this change edits `decode.go`, `fetch.go` and `source.go`);
  - `CLAUDE.md` (`guard-empty-loads` and `strengthen-test-suite` edit the bump checklist too);
  - `Dockerfile` (`harden-deployment-config`; not edited here).

  → Whichever merges second rebases. None of the edits overlap in a function.

## Doc updates for `sync-docs-harden-ingest-fetch`

This change leaves `docs/` alone. The follow-up applies:
- **`06-ARCHITECTURE.md`, "Database setup":**
  - The `http-proxy` row: the value becomes "empty; `ingest.http_proxy` is applied to `http.DefaultTransport`, which every upstream fetch path uses when the key is empty" (O1 b).
  - The owner-decisions sentence after the table.
  - A new row or note for the default transport's limits (2 min idle, 60 s headers) and the git environment.
- **`06-ARCHITECTURE.md`, "Configuration":**
  - The `ingest.http_proxy` comment ("passed to the upstreams' http-proxy key").
  - The amazon line: `1` is refused (O4 a).
- **`06-ARCHITECTURE.md`, trust boundary 1 and "Security":**
  - Amazon Linux 1 refused, with the reason.
  - AL2's catalog is also uncapped.
  - Archive names are refused when non-local.
  - `ingest` sets the git environment itself, so the host route has it too.
  - Fetches have idle and header limits.
- **`06-ARCHITECTURE.md`, release matrix, Amazon row:** `1` is refused.
- **`09-VALIDATION-PLAN.md`, trust boundaries:** MSRC records have a 16 MiB budget, and MSRC redirects stay on GitHub over https. TEST-011 and TEST-016 rows: the stall cases.
- **`08-IMPLEMENTATION-ROADMAP.md`:** a phase 4 note that `harden-ingest-fetch` landed.
- **Archive summary:**
  - `add-oval-module` D3's "Known limits" (no timeout) is resolved, and D5's record gains the AL2 uncapped catalog and the AL1 refusal.
  - `add-msrc-module` D3's memory claim is now true.
  - `add-cve-module` D15's mitigations now also apply on the host route.
- **CLAUDE.md** (edited in this change, since it is not under `docs/`):
  - the `http-proxy` value in "Design invariants" (under D2 b);
  - the bump checklist (D8);
  - the default transport as an ingest-only global.

## Owner decisions

- **O1 (D2): b**, decided by the owner on 2026-11-26. One bounded default transport for every fetch. Upstream's `http-proxy` key is empty and `ingest.http_proxy` goes on the transport. No watchdog, no environment export, and the D8 bump guard is included. `proposal.md` was updated to match.
- **O2 (D1): a**, decided by the owner on 2026-11-26. A 2-minute idle timeout and a 60 s response-header timeout, as constants.
- **O3 (D6): a**, decided by the owner on 2026-11-26. A 16 MiB per-record budget, after a task measures the largest raw record.
- **O4 (D9): a**, decided by the owner on 2026-11-26. Amazon `1` is refused at configuration load (exit 2), and AL2's uncapped plain-HTTP catalog is added to the D5 exception record as a doc update.

Settled without the owner, by the docs or the proposal:
- the transport is a clone that stays an `*http.Transport` (D1);
- the proxy goes on the transport rather than in the environment (D3; it follows from O1 b, and under a it is the proposal's text);
- `//go:debug` in `main.go` (D4, the proposal names it);
- the git variables, with the Dockerfile's values (D5);
- the redirect rule (D7);
- the bump guard (D8).

## Open Questions

No Q-ID is touched. Q-008 (stale on an unchanged upstream) is unaffected by the Amazon refusal. No new open questions.

## Apply notes

Applied on 2026-11-27 on branch `harden-ingest-fetch`, rebased onto `master` `0a68020` (with `harden-ingest-runs` and `bound-serve-database-access`). The `file:line` references above describe `d215b2c`; code was located by symbol.

**Upstream re-read at the pinned versions** (module cache): go-cve v0.16.2 `fetcher/fetcher.go` `fetchFile` and `FetchFromGHCR` (the GHCR proxy branch clones `http.DefaultTransport.(*http.Transport)`), `fetcher/jvn/jvn.go` `collectCertLinks`; go-cpe v0.10.0 `fetcher/util/util.go` `fetchFile`, `fetcher/nvd/nvd.go` `fetch` (no proxy branch; `FetchNVD` calls it first through `fetchCpeDictionary`); goval v0.15.3 `fetcher/util/fetcher.go` `fetchFileWithUA` and `FetchFeedFiles`, `fetcher/amazon/amazon.go:29-37` (release `1`'s plain-HTTP mirror list, `2`'s plain-HTTP extras catalog, `2022` and `2023` over HTTPS); oras-go v2.7.0 `registry/remote/retry/client.go` (`Transport.roundTrip` uses `http.DefaultTransport` when `Base` is nil), `auth/client.go` `DefaultClient`, `repository.go` `client()`. A scan of the three upstreams' non-test code outside `commands/` and `cmd/` finds no other `http.Client{`, `http.Transport{` or `"http-proxy"` site than the Context table's. Go 1.27.4: `archive/tar/reader.go:48-64`, `archive/zip/reader.go` `NewReader`, `doc/godebug.md` (both settings default to `1`), `encoding/json/stream.go` `peek` and `refill`.

**Choices and deviations, by task:**
- **2.1:** the transport tests are in a new `internal/ingest/transport_test.go`, not `upstream_test.go`. Every fetch transport is a clone of Go's default transport as read at package start (`goDefaultTransport`), so a second call does not wrap the first. The callers of the new signature were updated in 2.1, not 2.2, so that each commit builds and lints; `ingest` returns the error. The pooled-connection test fails (the transport dials a second connection) when `Write` does not move the deadline.
- **2.2:** `logUpstreamSettings(logger, httpProxy)` logs the redacted proxy as its own `http_proxy` attribute beside the settings map. Because the proxy now sits on the process-wide transport, `runCLI` in `cmd/vulnfeed` and the oval refusing proxy restore the transport they found when a test ends; otherwise a test's proxy would reach later tests' requests. The comment above oval's fetch steps (`fetch.go`) now says they use the bounded default transport.
- **2.3:** `TestIngestSetsUpstreamSettings` also checks that the transport is no longer Go's own, has the 60 s header limit, and proxies `ghcr.io` through the configured proxy.
- **2.4:** the refusing proxy is copied into `cpe` and `cve` (`proxy_test.go`), as `oval` has its own: modules do not share test code. Each test first checks that the default transport would send a `ghcr.io` request to the test proxy and stops otherwise, so a broken setup cannot reach the network; upstream's temporary directory goes under `t.TempDir()`. They were not run against `master`, where they would reach the network; there the check stops them before any fetch.
- **2.5:** the module test cannot reach the unexported limits, so `internal/ingest` exports `SetFetchLimitsForTest(idle, header) (restore func())` (the task's fallback); `restore` also puts Go's transport back. The test is a new `internal/source/oval/stall_integration_test.go`. The item after the stalled `fedora/45` is `suse-enterprise-server/15` from the committed sample, through `WithFetchSteps`.
- **3.1:** each module's guard is `httppaths_test.go` with its own copy of the scan (no new shared package). Sites are keyed by file and top-level declaration with a count per pattern, not by line. The six hashes were also computed with a separate script; go-cpe's `fetchFile` is byte-identical to go-cve's.
- **3.2:** CLAUDE.md listed the git environment one commit before 5.1 set it.
- **4.2, 4.3 (owner decision, 2026-11-27):** 4.2 could not run on `vulnfeed-local` as planned: its volume already existed with credentials this worktree does not have, and its `:local` images are shared with other worktrees' runs. The owner chose an isolated project kept in the repository for reuse, added as task 4.3 (an owner-approved scope addition): `deploy/tests/` with the `vulnfeed-test` compose project (an override of `deploy/compose.yaml` with its own `:test` images, `127.0.0.1:18080` and its own volume), `full-ingest.sh`, a README and `make full-ingest`. The hooks were updated so the project is neither blocked nor unguarded. `bash-guard.sh` accepts `vulnfeed-test` and now refuses look-alike `-p` names that it accepted before; `port-check.sh` checks 18080 for that project; `pin-check.sh` also covers compose files in `deploy/` subdirectories. CLAUDE.md names the third project. 4.2 then ran there: every default `cve` and `cpe` item loaded with `tarinsecurepath=0` and `zipinsecurepath=0`, and no log holds `insecure file path` (`measurements.md`). The script's per-item summary used a `sed` pattern that macOS rejects, so it was fixed after the full run and checked with a short run. It also now samples anonymous memory beside `memory.peak`, which counts page cache, and removes its images at the end.
- **5.1:** `ingest.GitEnv()` returns the eight variables, for the 5.2 check. Apple git 2.54.0 honours `GIT_CONFIG_GLOBAL` and `GIT_CONFIG_COUNT`; the oldest git that does stays **UNVERIFIED**.
- **6.1:** see `measurements.md`: the largest raw record is 245,372 bytes at windows-vuln-feed `40d90d6`, so 16 MiB stands.
- **6.2:** the limit moves before each record's `More` and before each `Token` of the closing check, not also before `Decode`. Moving it before `Decode` too would give the whitespace before a record's comma a budget of its own, so a record and its whitespace could reach twice the budget; once per record keeps the spec's "counted with the whitespace before it". `json.Decoder.peek` leaves `InputOffset` at the start of a whitespace run, so the closing check cannot grant a run a second budget. An extra case covers whitespace after the `]`. The error reads `<file>: record <n>: record too large (over 16 MiB)` (KiB for test budgets) and wraps `errRecordTooLarge`. **`load.go` is touched**, which D10 did not list: `copyVulnerabilities` and `copySupersedence` take the budget (two signatures, two call sites). `guard-empty-loads` also edits msrc's load, so whichever merges second rebases these lines. `TestNewSourceRecordBudget` mirrors `TestNewSourceDecompressedCap`.
- **7.1:** the tests are in a new `redirect_test.go`, not `fetch_test.go`. Hosts are compared without case, and a different port counts as another host. The ten-redirect limit's error also says the redirect was refused.
- **8.1:** the refusal is checked before the duplicate check; an unquoted YAML `[1]` is refused too. The CLI test covers `serve` and `ingest oval`.

**Rebase:** the coordinator rebased the branch onto `master` `d61c5d3` (with `guard-empty-loads`, `fix-api-data-edge-cases`, `harden-serve-http`, `harden-deployment-config` and `fix-oval-read-consistency`). There were four conflicts, each kept both sides: the CLAUDE.md bump-guard line, msrc `source.go` (`codeVersion` and `recordBudget`), and `config.go` `releaseList` (master's `rawList` body with the `refused` parameter).

**Checks before the rebase (2026-11-27):**
- Lint: 0 issues. `make check`: pass (hooks-test 81 passed, no `api/` diff).
- `make test-integration` (run with `GOFLAGS=-count=1`), against the 1.1 baseline: `cmd/vulnfeed` 71.4 s (69.6), `internal/db` 18.6 s (17.9), `internal/ingest` 29.5 s (26.2), `ingest/ingesttest` 4.1 s (4.6), `source/cpe` 26.4 s (25.6), `source/cve` 42.6 s (41.0), `source/msrc` 42.5 s (40.4), `source/oval` 40.5 s (37.5), `status` 9.5 s (8.8); the small packages are unchanged at 1.2 to 3.3 s.
- `make e2e`: all 38 checks pass. They include `ingest cve --feed paloalto`, a real GHCR artifact unpacked by the image's binary with `tarinsecurepath=0`, and `ingest cpe --feed vuls`.
- `openspec validate --all --strict` failed then only on the five proposal-only copies of other in-flight changes.

**Checks after the rebase and 4.2 (2026-11-27):**
- Lint: 0 issues. `make check`: pass (hooks-test 93 passed, no `api/` diff).
- `make test-integration` (`GOFLAGS=-count=1`): pass. Times: `cmd/vulnfeed` 76.6 s, `internal/db` 20.4 s, `internal/ingest` 27.9 s, `ingest/ingesttest` 3.7 s, `source/cpe` 34.8 s, `source/cve` 62.8 s, `source/msrc` 52.2 s, `source/oval` 57.7 s, `status` 8.3 s; the small packages 1.2 to 3.3 s. These are higher than the 1.1 baseline mostly because the rebased `master` brought the merged changes' tests.
- `openspec validate harden-ingest-fetch --strict` and `openspec validate --all --strict` pass (17 items, none failing), so task 9.4 is done.
- `make e2e`: all checks pass (39) on the rebased branch.
