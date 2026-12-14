# Proposal

## Why

`ingest` reads untrusted network input through upstream fetchers that do not bound it ([full code review](../../../docs/reviews/2026-11-26-full-code-review.md)):
- goval's HTTP client, the oras GHCR client (go-cve, go-cpe) and go-cve's JVN client have no timeout. goval's own "Timeout Fetching" never fires. A stalled connection therefore hangs `ingest` while it holds the source's advisory lock, and every later cron run reports the source busy (CR-008).
- go-cpe's NVD GHCR fetch ignores `ingest.http_proxy`, so on a proxy-only network the default `nvd` CPE feed fails, although `06-ARCHITECTURE.md` says the proxy covers all three fetchers (CR-009).
- MSRC's decoder has no per-record bound: a download under 1 MB can drive ingest to several GB (CR-010, measured).
- Upstream's GHCR untar does not refuse `../` names, and the git hardening that the D15 exception relies on exists only in the container image (CR-038).

All of this can be fixed on our side, at `ingest` startup or in our own fetch code, without any upstream change.

## What Changes

- **CR-008:**
  - At `ingest` startup, next to the other upstream globals, install an HTTP transport with an idle read deadline and a response-header timeout. goval, oras and go-cve's proxy path inherit it.
  - The proxy branches that build their own bare transport (goval, go-cve JVN) are not taken: upstream's `http-proxy` key is set to empty and `ingest.http_proxy` goes on the bounded default transport instead, so every upstream path uses it (owner decision O1 b, 2026-11-26; design D2). No watchdog.
- **CR-009:** the bounded default transport carries `ingest.http_proxy`, so the oras-based fetch uses it too. Nothing is exported to the environment (O1 b; design D3).
- **CR-010:** MSRC enforces a per-record byte budget (whitespace included) beside the 1 GiB file cap, and fails the load with "record too large".
- **CR-038:**
  - The binary sets `tarinsecurepath=0` and `zipinsecurepath=0`, after one real ingest confirms that the GHCR artifacts use only local names.
  - `ingest` sets the D15 git variables (`GIT_CONFIG_NOSYSTEM`, `GIT_CONFIG_GLOBAL`, `GIT_ATTR_NOSYSTEM`, the fsmonitor and hooks overrides) in its own environment, so the host-binary route has them too.
- **CR-043:** configuration rejects `sources.oval.amazon: ["1"]`, whose mirror list and mirrors are plain HTTP, or records it as a further D5 exception. AL2's uncapped plain-HTTP catalog is added to the D5 record.
- **CR-053:** MSRC's client refuses redirects to anything other than https on GitHub's hosts.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `ingest-runs`: a fetch that stalls fails its item within a bounded time, and the source lock is released.
- `service-config`: `ingest.http_proxy` applies to every fetcher; amazon `1` is refused, if the owner so decides.
- `msrc-source`: a record over the per-record budget fails the load and keeps the rows; redirects are restricted.

## Impact

- **Design IDs:**
  - NFR-005, NFR-006, CON-007, ADR-006;
  - `add-cve-module` D15 (the GHCR filter-driver exception; mitigations extended, not changed);
  - `add-oval-module` D3 (goval timeouts, "Known limits") and D5/O6 (the Amazon plain-HTTP exception);
  - `add-msrc-module` D3 ("bounded by one record plus a COPY batch", made true);
  - TEST-011, TEST-017.
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), ahead of the final pre-push step. `review-security-pass` then re-checks the accepted exceptions with these mitigations in place. The `docs/architecture/` updates (06's `http-proxy` row, the trust boundaries) go through `sync-docs-harden-ingest-fetch`.
- **OpenAPI output:** none.
- **Code:** `internal/ingest/upstream.go` (transport and proxy, git environment), `cmd/vulnfeed/main.go` (`//go:debug`), `internal/source/msrc/{decode.go,fetch.go}`, `internal/config` (amazon releases), tests.
- **Out of scope:**
  - Any upstream change.
  - Body-size caps on the HTTPS vendor feeds (goval and go-cve read whole files into memory; recorded as a residual risk for `review-security-pass`).
  - A container `mem_limit` (`harden-deployment-config`).
- **Owner decisions (settled in design, 2026-11-26):**
  - **Decided 2026-11-26 (O1 b):** one bounded default transport for every fetch, with `http-proxy` empty; no watchdog, no environment export; a bump guard on the upstream HTTP paths.
  - **Decided 2026-11-26 (O2 a):** a 2-minute idle timeout and a 60 s response-header timeout, as constants.
  - **Decided 2026-11-26 (O4 a):** CR-043: amazon `1` is refused at configuration load (exit 2); AL2's uncapped plain-HTTP catalog is added to the D5 record.
  - **Decided 2026-11-26 (O3 a):** a 16 MiB MSRC per-record budget, after measuring the largest raw record.
- **Planning:** specs, design and tasks are written when this change starts.
