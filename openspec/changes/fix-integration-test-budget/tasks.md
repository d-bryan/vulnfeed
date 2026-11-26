# Tasks

Every task is one commit, and each message starts with `fix-integration-test-budget:`. Within each task:
- write or adjust the named tests first and see them fail where that is possible, then change the code;
- run lint before committing (`go tool -modfile=tools/go.mod golangci-lint run`).

Integration tests carry `//go:build integration` and use `internal/db/dbtest`. Locally they run on Podman with the `CLAUDE.md` `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED=true` settings, which the SessionStart hook exports. No task touches the network or real MSRC data.

## 1. Branch

- [x] 1.1 Start a branch `fix-integration-test-budget` off `master`, and bring this change's planning commits onto it from `hardening-proposals` with `git cherry-pick`, so the rest of the hardening branch stays where it is. The owner may choose another base when starting apply. Verify:
  - `openspec status --change fix-integration-test-budget` shows proposal, design and tasks;
  - `make check` passes before any code of this change.

## 2. Injectable MSRC cap (design D1, D2)

- [x] 2.1 Test first, then code (design D1).
  - **Tests:**
    - `TestNewSourceDecompressedCap` (unit, `internal/source/msrc`): `NewSource(cfg, "")` sets the source's cap to `maxDecompressed`, and `withMaxDecompressed(n)` sets it to `n`.
    - Adjust `TestDownloadLimits` to call `openGzip(path, maxDecompressed)`, so the bomb case still pushes `maxDecompressed + 1` bytes through the production limit.
  - **Code:**
    - add the `maxDecompressed int64` field and the unexported `withMaxDecompressed` option in `source.go`;
    - change `openGzip(path)` to `openGzip(path string, limit int64)`;
    - `cappedReader` keeps its limit and prints it in the error;
    - `Load` passes `s.maxDecompressed`.
  - **Verify:**
    - `go test -race ./internal/source/msrc/` passes;
    - the "file passes its size limit" error still wraps `errTooLarge`;
    - lint passes.
- [x] 2.2 The "oversized file" case of `TestLoadFailureKeepsRows` builds its source with `withMaxDecompressed(1 << 20)`. `oversizedArray(t, limit)` writes `[` plus whitespace up to `limit + 1` bytes. Every other case and the initial load keep the default cap (design D2). Verify:
  - `go test -race -tags integration -run TestLoadFailureKeepsRows -v ./internal/source/msrc/` passes, with the `oversized_file` subtest under 5 s;
  - the subtest still asserts that the error names "size limit", that snapshot A is unchanged, and that `LoadedVersion` is empty;
  - the timing is recorded in the commit message.

## 3. Harness cleanup (design D4)

- [x] 3.1 In `internal/db/dbtest.Start`:
  - call `testcontainers.CleanupContainer(t, ctr)` right after `tcpostgres.Run` and before the error check, replacing the current `t.Cleanup(… Terminate …)`;
  - run `Run`, `Host` and `MappedPort` under a context with a 3-minute timeout.

  Verify:
  - `go test -race -tags integration ./internal/db/...` passes;
  - forcing a start failure locally (for example, a 1 ms startup context, not committed) fails the test and leaves no container behind: the `podman ps` IDs are the same before and after the run;
  - lint passes.

## 4. Explicit timeout (design D3)

- [x] 4.1 Add `-timeout 15m` to `make test-integration` and to the CI `integration` job's `go test` step. Verify:
  - `make -n test-integration` prints the flag;
  - `.github/workflows/ci.yml` carries the same flag;
  - `make hooks-test` passes (the pin-check hook sees no unpinned action).

## 5. Final checks

- [x] 5.1 Run the full suite: `make test-integration`. Verify:
  - every package passes inside the timeout;
  - `podman ps` shows no PostgreSQL test container left from the run.

  Record the per-package times in the archive summary, for the `09-VALIDATION-PLAN.md` note.
- [x] 5.2 Final checks, verified by each command exiting 0:
  - `make check` (lint, unit tests, hooks-test, no `api/` diff);
  - `go tool -modfile=tools/go.mod golangci-lint run`;
  - `openspec validate fix-integration-test-budget --strict`.

  `--all` also reports the other hardening proposals whose specs are not written yet. Those failures are expected, are not this change's to fix, and are noted rather than worked around.

## Workflow follow-up

- `/openspec-verify-change fix-integration-test-budget`, then archive it once the owner has reviewed it.
- The archive hook scaffolds `sync-docs-fix-integration-test-budget`. Its doc update: `09-VALIDATION-PLAN.md`'s header note on `TestLoadFailureKeepsRows/oversized_file` (about 1,274 s, "a test-budget defect for its own change") becomes a pass with the new timing.
