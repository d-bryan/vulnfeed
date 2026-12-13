# Tasks

Integration tests run through testcontainers on Podman (`make test-integration`, which sets `DOCKER_HOST` and `TESTCONTAINERS_RYUK_DISABLED`; see CLAUDE.md). Before any `compose up`, check that ports 5432 and 8080 (18080 for `vulnfeed-test`) are free (`lsof -nP -iTCP:<port> -sTCP:LISTEN`). Use only the compose projects `vulnfeed-e2e` and `vulnfeed-test`; leave the owner's `vulnfeed-local` alone. Commit each task as `bound-ingest-memory: <step>`.

## 1. Baseline (D5; spec "SLES 15 peak memory")

- [x] 1.1 Before any code change, from this branch's base (`22e5e0f`, no code changes yet), run `make full-ingest SOURCES="oval"` with the default releases and record the SLES 15 item's time, the peak cgroup `anon` and `memory.peak`, the whole run's time and the machine's size in `measurements.md` (new, in this change's directory). Note that the owner's machine is now 16 GiB, where the reference figures were taken on 12 GiB.

## 2. Load drops each stored root (D3; spec "Stored roots released during the load", "A failed insert keeps the earlier service packs' outcome")

- [x] 2.1 Add `TestInsertRootsDropsStored` to `internal/source/oval/load_test.go` (design D4): a fake `rootInserter` checks at each call that every earlier root is `models.Root{}` and the current one is whole (its `OSVersion` and definition count as given); a second case fails on the third of five roots and checks two successful calls, an error naming release and `OSVersion`, and roots three to five unchanged. Verify that it does not compile (no `insertRoots` yet).
- [x] 2.2 In `load.go`, add `rootInserter` and `insertRoots`, and replace the insert loop in `load` with a call to it (design D3), keeping the error wording. Verify `TestInsertRootsDropsStored` passes, and with `make test-integration` that `TestLoad*`, `TestReload*` and `TestLoadStampsEachReload` in `internal/source/oval` still pass.

## 3. SUSE build drops each raw file (D2, O3 a; spec "Raw SUSE file released after parsing")

- [x] 3.1 Add `TestBuildSUSEDropsBodies` to `internal/source/oval/glue_suse_test.go` (design D4): build `slesSamples(t)`, then assert every `Files[i].Body` is nil and the roots deep-equal those of a build from a second `slesSamples(t)` taken before (compare against the existing golden). Verify that it fails on the nil check.
- [x] 3.2 In `glue_suse.go` `buildSUSE`, loop by index and clear `f.Files[i].Body` and the loop copy's `Body` right after a successful `xml.Unmarshal` (design D2), with a comment naming D2. Amend `glue.go`'s header: a build step may clear the bodies it has parsed, and the list of changes from upstream names the SUSE body clearing. Verify `TestBuildSUSEDropsBodies` and the SUSE goldens pass, and that `TestCopiedFilesCarryNotice` still passes (`go test ./internal/source/oval/...`).

## 4. Soft limit for ingest (D1, O2 a; specs "Ingest has a soft memory limit", "Serve has a soft memory limit")

- [x] 4.1 Add an e2e check to `deploy/e2e.sh`, next to the other ingest-image checks: `compose run --rm --no-deps --entrypoint printenv ingest GOMEMLIMIT` prints `8GiB` (design D4, TEST-017). Verify with `make e2e` that it fails (nothing printed, exit 1).
- [x] 4.2 In `deploy/compose.yaml`, set `GOMEMLIMIT: ${VULNFEED_INGEST_GOMEMLIMIT:-8GiB}` in `ingest.environment` with the design D1 comment, and rewrite the "No mem_limit on purpose" comment to say the soft limit is set and the hard one is not. Add a commented `#VULNFEED_INGEST_GOMEMLIMIT=8GiB` block to `deploy/.env.example` in the form of the serve one. Verify: `make e2e` passes with the new check; with a temporary env file that sets `VULNFEED_INGEST_GOMEMLIMIT=12GiB`, then `off`, `podman compose -p vulnfeed-e2e -f deploy/compose.yaml --env-file <it> --profile ingest config` shows `GOMEMLIMIT: 12GiB` and `GOMEMLIMIT: "off"`, and still no `mem_limit` on `ingest` (spec scenarios "changed on purpose", "turned off", "No hard limit on ingest").
- [x] 4.3 Update `deploy/README.md`: the paragraph on `ingest`'s memory says it has Go's soft limit, `8GiB` by default, set by `VULNFEED_INGEST_GOMEMLIMIT` (format, `off`, a malformed value stops ingest at start), still no hard limit (O1), and a binary run outside compose has no limit unless `GOMEMLIMIT` is set. Verify the README's quick start still reads true (`make up` and `make sync` unchanged).

## 5. Measurement (D5, TEST-019; specs "SLES 15 peak memory", "Full sync fits the measured machine")

- [x] 5.1 With the change, rebuild the `:test` images and run `make full-ingest SOURCES="oval"`, then `make full-ingest SOURCES=all` (one `ingest all` container on `vulnfeed-test`, with the settings file compose mounts, `deploy/config.yaml` unless `VULNFEED_CONFIG_FILE` names another; record which). Record in `measurements.md` the same figures as 1.1, plus the full run's per-source peaks. Check: the SLES 15 peak `anon` is not above 1.1's, and the full run's peak `anon` is at most 9 GiB with exit 0 or 3. If either fails, stop and report to the owner before going on.
- [x] 5.2 Update `deploy/tests/README.md`'s "What a full run costs" with the new oval and `ingest all` rows and the soft limit's effect, citing `measurements.md`.

## 6. Final checks

- [x] 6.1 Run `go tool -modfile=tools/golangci-lint/go.mod golangci-lint run`, `go test ./...`, `make test-integration`, `make e2e`, `make check` and `openspec validate --all --strict`; `go run ./cmd/vulnfeed spec` leaves `api/` with no diff (no API change). Record the results and list, in the change's apply notes, the `docs/architecture/` updates from design "Doc updates this change implies" for `sync-docs-bound-ingest-memory`.
