# Tasks

Every task is one commit, and each message starts with `lift-shared-module-code:`. Within each task:
- move or write the shared package's tests first and see them fail, then lift the code and switch the modules over;
- run lint before committing (`go tool -modfile=tools/go.mod golangci-lint run`).

Each lift keeps `make check` green, including the spec diff, which proves the OpenAPI output is unchanged. Integration tests run on Podman with the `CLAUDE.md` settings. No task touches the network.

## 1. Baseline

- [x] 1.1 On branch `lift-shared-module-code`, which is off `master` and already carries the planning commits, record the baseline before any code. Verify:
  - `make check` passes;
  - `make test-integration` passes.

  Record the per-package times in the commit message, for comparison in 10.1.

## 2. `internal/buildinfo` (design D1)

- [x] 2.1 Lift the version lookup.
  - **Test first:** `internal/buildinfo` `TestModuleVersion` takes over the `versionFrom` cases from the modules' `version_test.go`: no build info, module absent, replacement preferred, plain version.
  - **Code:** add `ModuleVersion(path string) string`. Each module's `upstreamVersion()` becomes `buildinfo.ModuleVersion(upstreamModule)`; delete `versionFrom` and `unknownVersion` × 4. `setUpstreamRevision` and `upstreamModule` stay in the modules.
  - **Verify:**
    - every module's `TestUpstreamVersion` (the `go.mod` check) still passes;
    - `grep -rn 'func versionFrom' internal/source` finds nothing;
    - `make check` passes.

## 3. `internal/cveid` (design D5, O2)

- [x] 3.1 Lift the CVE-ID rule.
  - **Test first:** `internal/cveid` tests take over `cve`'s comparator cases and add OVAL's malformed cases under the shared rule (O2): `CVE-24-1`, a sign, a number past int64, and a leading-zero tie. Cover `Valid` and `Sort`.
  - **Code:**
    - add `Pattern`, `Valid`, `Compare` and `Sort`;
    - `cve`'s `cveOrder` and `sortCveIDs` callers use them;
    - OVAL's `sortAdvisories` uses `cveid.Compare`, and `cveParts`/`compareCveID` go;
    - `cve/order.go` keeps only `cveOrder`.
  - **Verify:**
    - OVAL's existing order tests pass for well-formed IDs, and any malformed-ID expectation is updated to the shared rule (O2) and named in the commit;
    - `make check` passes.
- [x] 3.2 Add `TestCveIDTagMatchesPattern` in `cve`, `oval` and `msrc`. It reads each `pattern:` struct tag on a CVE-ID field through `reflect` and compares it with `cveid.Pattern` (four tags: `cve/api.go` ×2, `oval/api.go`, `msrc/api.go`). Verify:
  - the tests pass;
  - a deliberate one-character change to one tag, not committed, makes its module's test fail.

## 4. `api.ReadError` and `api.Unavailable` (design D2, O1)

- [x] 4.1 Lift the error helpers.
  - **Test first:** `internal/api` `TestReadError`. A `huma.StatusError` (a 422) is returned as is (O1); an error wrapping the given sentinel answers 503 with the sentinel's text; any other error is logged at ERROR with the label, and answers `500 "reading <label> data failed"`. `TestUnavailable` checks the 503 body.
  - **Code:**
    - switch `cve`, `cpe` and `msrc` to `api.ReadError`/`api.Unavailable` with their own `ErrUnavailable` and label;
    - OVAL's `readError` keeps the `NotConfiguredError` → 404 mapping, then calls `api.ReadError`;
    - delete the four `unavailable` copies;
    - the 13 `r == nil` guards call `api.Unavailable(ErrUnavailable)`, still after the validation that runs first.
  - **Verify:**
    - every module's API unit and integration tests pass unchanged, including the spec-mode 422 and 404 answers;
    - `make check`'s spec diff is empty.

## 5. Lazy handles and the 503 classification in `internal/db` (design D3)

- [x] 5.1 Add the lazy handles and the classification, test first, in `internal/db`.
  - **`LazyDriver[D]`:**
    - one open for concurrent callers;
    - a failed open logs the `OpenCause` without the DSN and returns the sentinel;
    - the next call retries;
    - `Close` calls `CloseDB` once and logs a failure at WARN.
  - **`LazyPool`:** created on first use; `Close` is idempotent.
  - **`ReadFailure`:** an unreachable error logs and returns the sentinel; an error that is already the sentinel passes as is (today's `cve` `classify`); anything else is wrapped as "read the <what>: …".
  - **`OpenCause`:** the unwrapped text, or the type name.

  Verify:
  - the tests pass with `-race`;
  - `internal/db` still imports no `vulsio` or `gorm.io` package;
  - lint passes.
- [x] 5.2 Switch `cve` and `cpe` to `LazyDriver` and `LazyPool`.
  - Each `newStore` keeps its `open` parameter, so the `fakeOpener` tests stay.
  - Delete `driver`, `readPool`, `openCause`, `readFailure` and `cve`'s `classify`, plus the inline copies at `cve/store.go:123-129` and `cve/lists.go:139-141`.

  Verify:
  - the unit tests pass;
  - `go test -race -tags integration ./internal/source/cve/... ./internal/source/cpe/... ./cmd/vulnfeed/...` passes, including the outage and recovery tests;
  - `make check` passes.
- [x] 5.3 Switch `oval` (`LazyDriver` plus `LazyPool`) and `msrc` (`LazyPool`, and `ReadFailure` replacing its inline classification).
  - OVAL's `sqlDB`/`gorm` move under their own mutex. `Close` keeps the order driver, gorm, pool.

  Verify:
  - `go test -race -tags integration ./internal/source/oval/... ./internal/source/msrc/... ./cmd/vulnfeed/...` passes, including `TestStoreMsrcRecoversAfterOutage` and OVAL's page and outage tests;
  - `make check` passes.

## 6. `internal/cache.Lists` (design D4)

- [x] 6.1 Lift the stamp-scoped cache.
  - **Test first:** move the generic `lists` tests from `cve/lists_test.go` and `cpe/lists_test.go` into `internal/cache`:
    - one build per key and stamp;
    - a newer stamp drops every entry;
    - a build under an older stamp is not kept;
    - a failed build is not kept;
    - an unmigrated schema gives `nil, nil`;
    - the LRU evicts past `LRUMax` and only for keys with `LRUPrefix`.
  - **Code:**
    - add `cache.Config` and `cache.Lists`;
    - `cve` (`cpe:`, 128, "CVE") and `cpe` (`pair:`, 128, "CPE") use them;
    - the key helpers and `listStamp` stay in the modules, with their own tests;
    - OVAL's `advisoryCache` is untouched.
  - **Verify:**
    - the unit tests pass with `-race`;
    - the `cve` and `cpe` list integration tests pass;
    - `make check` passes.

## 7. The serve mount list (design D6)

- [x] 7.1 Add the serve mount list.
  - **Test first:** in `cmd/vulnfeed`, a mount list of fakes where the third fails.
    - `newServeHandler` returns a usage error naming that module and its error text.
    - It closes the two built mounts in reverse.
    - The DSN does not appear in the message.
    - A test also asserts that a successful handler's close runs every mount in reverse, then the pool.
  - **Code:**
    - add `api.Mount{Module, Close}`;
    - each module gains `Mount(serveDSN, cfg, logger) (api.Mount, error)`;
    - `modules.go` holds the ordered `{name, mount}` list;
    - `newServeHandler` loops over it and `closeAll` closes in reverse;
    - `Register` stays for `spec`.
  - **Verify:**
    - every `cmd/vulnfeed` unit and integration test passes;
    - `go run ./cmd/vulnfeed spec` leaves `api/` unchanged;
    - `make check` passes.

## 8. Enforcement (design D7)

- [x] 8.1 archtest:
  - add the rule that a non-test file outside `internal/source/<x>/` imports no `github.com/vulsio/` or `gorm.io/` package;
  - derive the shared set from the `internal/` directories, not the hand-kept list;
  - add a fixture under `testdata/violation/` that breaks the new rule, and extend the expected-violations list.

  Verify:
  - `TestBoundaries` passes on the repository;
  - the fixture test reports exactly the expected strings, the new one included;
  - `internal/buildinfo`, `internal/cache` and `internal/cveid` appear in the derived set.
- [x] 8.2 depguard: one rule for non-test files under `internal/` outside `internal/source/`, denying `internal/source/`, `github.com/vulsio/` and `gorm.io/`; one rule for non-test files under `cmd/`, denying `github.com/vulsio/` and `gorm.io/`. The `source-*` rules stay. Verify:
  - lint passes on the repository;
  - a deliberate `gorm.io` import in an `internal/cache` file, and one in a `cmd/vulnfeed` non-test file, each fail lint (not committed);
  - the same import in a `cmd/vulnfeed` `_test.go` file passes;
  - the depguard version and the glob and negation syntax are recorded in the commit message, which turns design D7's UNVERIFIED into verified.
- [x] 8.3 forbidigo: the pattern becomes `^viper\.\w+$` (with `pkg: ^github\.com/spf13/viper$`), plus an exclusion for the `viper.New` issue text. The `upstream.go` exclusion stays. Verify:
  - lint passes on the repository;
  - a deliberate `viper.MustBindEnv(...)` in `internal/config`, not committed, fails lint;
  - `viper.New()` passes.

  If the text exclusion cannot match reliably, use design D7's fallback, the explicit list, and record that in the commit.

## 9. Repository guide

- [ ] 9.1 Update `CLAUDE.md`:
  - the repo map gains `internal/buildinfo`, `internal/cache` and `internal/cveid`;
  - the `internal/api` and `internal/db` rows gain `ReadError`/`Unavailable`/`Mount` and `LazyDriver`/`LazyPool`/`ReadFailure`;
  - the module-boundary invariant names archtest's upstream-import rule and the new depguard rules;
  - the viper invariant names the `^viper\.\w+$` ban with the `viper.New` exception.

  Verify: `make hooks-test` passes, and every name added exists in the code (`grep`).

## 10. Final checks

- [ ] 10.1 Final checks, each verified by the command exiting 0:
  - `make check`;
  - `make test-integration`, with per-package times compared with 1.1;
  - `make e2e`, because the serve wiring changed;
  - `go tool -modfile=tools/go.mod golangci-lint run`;
  - `openspec validate lift-shared-module-code --strict`.

  Also confirm that the spec diff is empty, and that `grep -rn 'func readError\|func unavailable\|func openCause\|func readFailure' internal/source` finds only OVAL's thin `readError`.

## Workflow follow-up

- `/openspec-verify-change lift-shared-module-code`, then archive once the owner has reviewed it.
- The archive hook scaffolds `sync-docs-lift-shared-module-code` for the `06` and `07` updates the design lists.
