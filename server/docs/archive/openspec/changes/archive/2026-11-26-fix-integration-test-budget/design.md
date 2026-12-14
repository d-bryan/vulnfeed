# Design

## Context

See `proposal.md`, "Why". The relevant code as it stands at `d2caf74`:

- **The MSRC cap is a package constant.** `internal/source/msrc/fetch.go` holds `maxDecompressed = 1 << 30`, and `openGzip(path)` wraps the gzip reader in `cappedReader{left: maxDecompressed}`. Its error text prints `maxDecompressed>>20`, and the error wraps `errTooLarge` ("file passes its size limit").
- **How sources are built.** `Source` is built through `NewSource(cfg, httpProxy, opts ...Option)`; the only option today is `WithBaseURLs`. `Load` calls `s.newFetcher()`, downloads both files, then opens them with `openGzip`.
- **The test.** `TestLoadFailureKeepsRows` (`load_integration_test.go`, package `msrc`) builds one `Source` per case through `loadEnv.source(ref)`. Its "oversized file" case publishes `oversizedArray(t)`: `[` followed by whitespace up to `maxDecompressed + 1` bytes, gzipped (about 1 MB on the wire).
- **Unit coverage of the 1 GiB value.** `TestDownloadLimits` (`fetch_test.go`) streams `maxDecompressed + 1` zero bytes through the capped reader without a JSON decoder. It is unaffected by the `-race` cost and takes about 14 s of `make check`'s msrc time.
- **Root cause** (review CR-011, R6):
  - Go 1.27's `encoding/json` decodes through `jsontext`, which keeps a whole whitespace run in its buffer.
  - `gzip.Reader` yields at most 32 KiB per read, so the run is refilled about 32K times.
  - Each refill self-copies the retained buffer. That copy is free without `-race`, but instrumented under it (`runtime.slicecopy`).
  - Result: 1.88 s without `-race`, more than 10 minutes with it.
- **The commands.** `Makefile` `test-integration` runs `go test -race -tags integration ./...`, and the CI job `integration` runs the same command. Neither passes `-timeout`, so each test binary gets `go test`'s default of 10 minutes.
- **The harness.** `internal/db/dbtest.Start` calls `tcpostgres.Run(context.Background(), …)`, `t.Fatalf`s on error, and only then registers `t.Cleanup(ctr.Terminate)`.
  - At testcontainers v0.45.0, `postgres.Run` returns its `*PostgresContainer` together with a wait or inspect error (`modules/postgres/postgres.go:182,188`: `return c, fmt.Errorf(...)`).
  - `testcontainers.CleanupContainer(tb, ctr)` exists for exactly this. Its doc says "This should be the first call after … a module's Run(...) in a test before any error check. If container is nil, it's a no-op" (`testing.go:95-106`). `TerminateContainer` checks for a typed nil through `isNil` (`cleanup.go:99-123`).
  - `BasicWaitStrategies` adds a log wait and a port wait (`modules/postgres/wait_strategies.go:15-27`), each with the default startup timeout of 60 s (`wait/wait.go:59-61`).
  - Ryuk is disabled on Podman (`CLAUDE.md`, Local environment), so nothing else reaps a container that was never cleaned up.

## Goals / Non-Goals

**Goals:**
- `make test-integration` and the CI `integration` job pass on the reviewed code, with every package inside the timeout and headroom to spare.
- The "Oversized file" scenario of `msrc-source` keeps an integration test that drives the real path: download, the capped gzip reader, the decoder inside the transaction, rollback, and rows kept.
- A failed container start never leaks the container.

**Non-Goals:**
- Changing the production cap value or adding a per-record bound. CR-010 belongs to `harden-ingest-fetch`.
- CI job `timeout-minutes` (CR-042, `harden-deployment-config`).
- Making any other test faster, or touching other test-quality findings (`strengthen-test-suite`).

## Decisions

### D1: The decompressed cap becomes a per-`Source` field, set by an unexported option

- `Source` gains `maxDecompressed int64`, which `NewSource` sets to the constant.
- An unexported option, `withMaxDecompressed(n int64) Option`, sets it. It lives in `source.go` next to `WithBaseURLs`; package-internal tests can use it, and no caller outside the package can.
- `openGzip(path)` becomes `openGzip(path string, limit int64)`. `cappedReader` keeps its limit and prints it in the error.

Alternatives considered:
- **A package-level `var` that tests reassign and restore.** It is global mutable state read by `Load`. That is safe only while no test runs in parallel (none does today), and a forgotten restore leaks into later tests.
- **A `//go:build race` constant, or skipping the subtest under `-race`.** It changes or drops the tested path in exactly the configuration CI runs.
- **An exported option.** It would put a knob on the module's API that no production caller should turn. The cap is a design choice, not a setting (add-msrc-module D2).

### D2: The oversized subtest runs with a 1 MiB cap and generates exactly cap + 1 bytes

- The "oversized file" case builds its `Source` with `withMaxDecompressed(1 << 20)`.
- `oversizedArray(t, limit)` writes `[` plus whitespace up to `limit + 1` bytes. The input is still valid JSON so far, so only the size limit can stop it, as before.
- The other cases and the initial load keep the default cap, so snapshot A still loads through the production limit.

The fixtures `vulnsA`/`vulnsB` are a few hundred bytes, far below 1 MiB, so no other case is affected.

1 MiB keeps the quadratic term negligible: about 32 refills of at most 1 MiB, against about 32K refills of up to 1 GiB today. It is also larger than any single gzip read, so the cap is reached through several reads, as in production.

Alternative: 64 KiB. It is also fast, but only about two gzip reads, which tests the multi-read path less.

### D3: An explicit `-timeout 15m` on both integration commands

- `make test-integration` and the CI `integration` step pass `-timeout 15m`. It is the same flag in both places, so local and CI budgets agree.
- After D1 and D2, the slowest package measured in the baseline is `cmd/vulnfeed` at 55.5 s under `-race` (review §3). 15 minutes gives CI runners, which are slower than the development machine, more than 10× headroom.
- The flag still catches a hang well before CI's 6-hour job default. Job-level `timeout-minutes` is CR-042's.

Alternative: leave the 10-minute default implicit. It works, but the budget stays invisible, and the one place that documents it is the failure message.

### D4: `dbtest.Start` registers cleanup before checking the error, and bounds startup

- `testcontainers.CleanupContainer(t, ctr)` is called immediately after `tcpostgres.Run`, before `if err != nil`, as the library documents. It replaces the current `t.Cleanup(… Terminate …)`.
- `Run`, `Host` and `MappedPort` use a context with a 3-minute timeout. That covers the two 60 s waits plus image pull and initdb on a cold Podman VM, and turns a stuck start into a failing test instead of a hang up to the package timeout.

Alternative: `if ctr != nil { t.Cleanup(...) }` by hand. It is equivalent, but repeats what the library already provides, including the typed-nil check.

### Owner decisions

None. Every choice above follows the proposal and the pinned library's documented use.

### ADR and invariant check

- No ADR is touched. No upstream (vulsio) function is called or changed.
- The DB roles are unchanged: the test path uses the ingest role through `loadEnv`, as before.
- The cap stays a non-configurable design constant in production (add-msrc-module D2). The option is unexported.

### Sources

- testcontainers-go v0.45.0, read from the module cache (`go list -m -f '{{.Dir}}'`):
  - `testing.go:95-106` (`CleanupContainer`);
  - `cleanup.go:99-123` (`TerminateContainer`, `isNil`);
  - `modules/postgres/postgres.go:146-188` (`Run` returns the container with the error);
  - `modules/postgres/wait_strategies.go:15-27`;
  - `wait/wait.go:59-61` (60 s default).
- `go test -timeout`: `go help testflag`, which says the default is 10m.
- Root cause and timings: the full code review (CR-011, §3 Baseline), R6's reproduction (1.88 s without `-race`; more than 5 minutes with it).

## Risks / Trade-offs

- **The 1 GiB value is no longer exercised against the decoder.** → `TestDownloadLimits` still pushes `maxDecompressed + 1` bytes through the same `cappedReader`. The integration test proves the cap-to-rollback path, which is independent of the limit's value. A test asserts that `NewSource` sets the field to the constant, so the production default cannot drift silently.
- **A future test could forget the option and reintroduce a 1 GiB input.** → `oversizedArray` takes the limit as a parameter, so a caller has to choose one.
- **A 3-minute startup bound may be tight on a first run that pulls the image over a slow link.** → The image is pinned by digest and cached after the first pull. If CI shows otherwise, raise the bound; it is test-only.
- **Teardown is stricter than before** (found during apply). `CleanupContainer` fails the test (`require.NoError`) when terminating returns a real error. "Not found" and "already terminating" are tolerated (`testing.go:124-176`, `isCleanupSafe`). The old `_ = ctr.Terminate(...)` ignored every error, which is how leaked containers went unnoticed. → A terminate error now surfaces as a failed test that names the container. If Podman turns out to produce spurious terminate errors, wrap the terminate in our own cleanup that logs instead of failing, keeping the registration before the error check.

## Migration Plan

None: tests and the harness only. Rollback is reverting the change's commits.

## Open Questions

None. No Q ID is touched.

Doc updates this change implies, for `sync-docs-fix-integration-test-budget`: the `09-VALIDATION-PLAN.md` header note that calls this subtest "a test-budget defect for its own change" (about 1,274 s under `-race`) becomes a pass, with the new timing.
