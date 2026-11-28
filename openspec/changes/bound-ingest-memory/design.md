# Design

## Context

- **The kill.** 2026-11-27, `make sync` on `vulnfeed-local`, 8 vCPUs and 12 GiB, no swap. The VM's kernel log: `Out of memory: Killed process … (vulnfeed) total-vm:12215300kB, anon-rss:10858056kB`, `constraint=CONSTRAINT_NONE … global_oom`, task cgroup `libpod-…/container`, UID 65532. The run's last lines were goval's `Refreshing... Family=suse.linux.enterprise.server Version=15.1` and `Inserting new Definitions...`. So `cve`, `cpe` and the oval items before SLES had run. Root `15` committed (one transaction per root), `15.1` was rolled back, and `suse-enterprise-server/15` has no status record: there is no "running" state, and skip and flag never ran. After the owner resized the machine to 16 GiB, the full sync was run again on 2026-11-28 (figures in `measurements.md` at apply).
- **Where the memory goes.** `buildSUSE` (`internal/source/oval/glue_suse.go`) is goval's `commands/fetch-suse.go` body. For each fetched file it calls `xml.Unmarshal(r.Body, &ovalroot)`, then `suse.ConvertToModel(filename, &ovalroot)`, which returns one root per service pack. While `ConvertToModel` runs, three forms are live: the raw decompressed XML (`f.Files[i].Body`, reachable through `f`, which the loop reads), the parsed `suse.Root`, and the growing `map[string][]models.Definition`. Then `load` (`load.go`) runs its checks over all roots and calls `drv.InsertOval(&roots[i])` for each, with every root live until `load` returns. Spike S3 measured SLES 15 at a 6,979 MiB peak `HeapInuse` (7,168 MiB process RSS); TEST-019 measured a 6.72 GiB container peak for a standalone `ingest oval`.
- **Why 10.4 GiB.** Without `GOMEMLIMIT`, Go triggers the next collection when the heap reaches about `live × (1 + GOGC/100)`, so twice the live heap marked at the last collection. Inside `ingest all` the heap was already large from `cve` and `cpe`, and a collection that marked about 5 GiB, mid-build, allows 10 GiB before the next. A standalone run marks at different points. That the peak varies with when collections happen is the expected behaviour of the pacer, not a leak.
- **The serve precedent.** `harden-deployment-config` D4 (O2 a) set `GOMEMLIMIT: ${VULNFEED_SERVE_GOMEMLIMIT:-1GiB}` on `serve` in compose. Its D3 (O1 a) kept a hard `mem_limit` off `ingest`, and added "No `GOMEMLIMIT` for `ingest` under any option: its heap is live data, so a soft limit would only add GC work." The `local-deployment` spec carries that as "The `ingest` container gets no such limit."
- **Go's soft limit** (`runtime/debug.SetMemoryLimit`, `runtime/mgcpacer.go` `readGOMEMLIMIT`, `runtime/mgclimit.go`, via Context7 `/golang/go`). It counts `MemStats.Sys - HeapReleased`, so all memory the runtime maps and has not returned; `off` or empty means no limit; a malformed value stops the program at start. Near the limit the GC collects more often and returns memory to the OS sooner. If the live heap exceeds the limit, `gcCPULimiter` caps GC at about 50% CPU ("a very conservative limit of 50%") and the heap keeps growing, so the program slows but is not stopped.

## Goals / Non-Goals

**Goals:**
- `make sync` with the default releases completes on the documented 12 GiB machine, with margin.
- Lower SLES 15's live peak without changing what is stored or the order roots are stored in.
- Keep O1: no hard limit on `ingest`; the bound stays the machine.

**Non-Goals:**
- Streaming the SUSE XML or rewriting goval's converter (a port beyond command glue).
- Per-source processes in `make sync` (it keeps one `ingest all`, `add-make-up-sync` O1).
- Closing ADR-006's gap for a process killed from outside (out of memory, `SIGKILL`); it stays as documented.

## Decisions

### Owner decisions

| ID | Question | Options | Chosen |
|---|---|---|---|
| O1 | How to fix the OOM kill? | a. Soft limit plus code trims. b. Soft limit only. c. Documentation only (a 16 GiB machine). d. One process per source in `make sync` | **a** (owner, 2026-11-28, before planning) |
| O2 | Default of `VULNFEED_INGEST_GOMEMLIMIT` (D1) | a. `8GiB`. b. `10GiB`. c. No compose default; computed at `ingest` start from the machine's memory | **a**, `8GiB` (owner, 2026-11-28) |
| O3 | Which build steps drop the raw file after parsing (D2) | a. SUSE only. b. Every build step that unmarshals a whole file | **a**, SUSE only (owner, 2026-11-28) |

### D1. `GOMEMLIMIT` for `ingest` in compose (O1 a; default `8GiB`, O2 a)

`deploy/compose.yaml`, `ingest.environment`:

```yaml
      # Go's soft memory limit (bound-ingest-memory D1): the GC collects
      # before the heap doubles past its live data. Not a mem_limit (O1 of
      # harden-deployment-config): above it ingest slows and goes on.
      GOMEMLIMIT: ${VULNFEED_INGEST_GOMEMLIMIT:-8GiB}
```

`${VAR:-default}` gives the default for an unset or empty variable, as for serve. `deploy/tests/compose.yaml` overrides only the image tag, so `vulnfeed-test` inherits it. The `ingest` image's Dockerfile stage is not changed: a binary run outside compose (`make build`) has no limit, and `deploy/README.md` says so.

This supersedes D3's GOMEMLIMIT line, which is a design remark of `harden-deployment-config`, not an ADR. The 10.4 GiB kill against a ~7 GiB live peak shows that the margin above the live heap is garbage the pacer allows, not live data. O1 itself (no `mem_limit`) stands, and the "No hard limit on ingest" scenario keeps it in the spec.

**O2 options.** The evidence: the SLES 15 live peak is about 6.8 GiB before D2 (S3 `HeapInuse`), and the CVE and CPE processes peak under 6.5 GiB and 4.8 GiB. PostgreSQL shares the machine: shared buffers plus backends on the measured runs. The page cache of `/tmp` is reclaimable and does not count.
- **a. `8GiB` (recommended; chosen by the owner).** About 1.2 GiB above today's largest live peak, more after D2. On 12 GiB it leaves about 4 GiB for PostgreSQL, the kernel and the other containers. Near the peak the GC runs more often; the cost is CPU during SLES 15 only, which the measurement records (`ingest oval` time before and after).
- **b. `10GiB`.** Less GC work near the peak, but on a 12 GiB machine 10 GiB of Go memory plus PostgreSQL leaves little room, which is how the 2026-11-27 run died.
- **c. Computed at start** (for example 75% of the cgroup or machine memory, applied with `debug.SetMemoryLimit` unless `GOMEMLIMIT` is set). It adapts to the machine, but it is new code in `cmd/vulnfeed` and a new setting to document, and `ingest` would read `/proc` or cgroup files to find its memory. Go 1.25+ sizes `GOMAXPROCS` from the cgroup but sets no memory limit (UNVERIFIED for go1.27.4: no such runtime default was found in `mgcpacer.go`'s `readGOMEMLIMIT`, which reads only the variable).

### D2. The SUSE build drops each raw file once parsed (O3)

In `buildSUSE`, right after a successful `xml.Unmarshal`:

```go
for i := range f.Files {
	r := f.Files[i]
	ovalroot := suse.Root{}
	if err := xml.Unmarshal(r.Body, &ovalroot); err != nil { … }
	// Drop the raw XML before the converter builds the roots
	// (bound-ingest-memory D2): f.Files shares its array with the caller's.
	f.Files[i].Body = nil
	r.Body = nil
	…
}
```

`f` is a copy of `Fetched`, but `Files` shares its backing array with `load`'s `fetched`, which is dead after `f.build` returns. Clearing the element and the loop copy makes the bytes unreachable. The error paths after it use only `r.URL`. glue.go's header says a build step "reads no network and writes nothing", and its list of changes from upstream says "and only these". Both are amended: a build step may clear the bodies it has parsed, and the SUSE change is listed. `TestCopiedFilesCarryNotice` is not affected (the notice header is unchanged). TEST-009's goldens build each sample once per test (`slesSamples(t)` returns a fresh `Fetched`), so clearing does not affect them.

**O3 options.**
- **a. SUSE only (recommended; chosen by the owner).** SLES sets the peak (S3: SLES 15 6,979 MiB, SLES 12 3,000 MiB, the rest under 1.3 GiB). Each ported glue file stays as close to upstream as it is now.
- **b. Every build step that unmarshals a whole body** (`glue_redhat.go`, `glue_oracle.go`, `glue_ubuntu.go`, `glue_alpine.go`; Debian decodes from a reader over the body). Uniform, a few lines each, but it touches four more ports for peaks that are not the problem, and Red Hat's and Ubuntu's bodies are an order of magnitude smaller than SLES 15's.

### D3. The load drops each root once stored

`load` keeps its order: fetch, build, the three checks over all roots, then the inserts. The insert loop moves into a helper that takes the one method it needs:

```go
// rootInserter is the part of goval's db.DB the insert loop uses.
type rootInserter interface{ InsertOval(*models.Root) error }

// insertRoots stores roots in order and drops each once stored
// (bound-ingest-memory D3). It stops at the first error.
func insertRoots(drv rootInserter, f *family, rel string, roots []models.Root) error {
	for i := range roots {
		if err := drv.InsertOval(&roots[i]); err != nil {
			return fmt.Errorf("insert oval %s %s (release %s): %w", f.name, rel, roots[i].OSVersion, err)
		}
		roots[i] = models.Root{}
	}
	return nil
}
```

goval v0.15.3's `db.DB` declares `InsertOval(*models.Root) error` (`db/db.go:27`), so the driver satisfies the interface. Nothing reads `roots` after the loop: `deleteOrphanComponents` and `UpsertFetchMeta` do not take them. goval's RDB `InsertOval` (`db/rdb.go:409-519` at v0.15.3) builds its batches with `slices.Chunk` over `root.Definitions`, ends with `tx.Commit()` and keeps no reference after it returns. On a reload it first reads the old root's `Definitions` rows (without associations) into memory to delete them; that is goval's and stays. `ConvertToModel` may share a definition's inner slices between service-pack roots; what a later root shares stays live until that root is stored, so the saving is per root, not the whole root's size. A failure leaves the earlier roots stored and the rest untouched, as today ("SUSE service pack fails part way"). Role: the ingest role, unchanged.

### D4. Tests

- `TestBuildSUSEDropsBodies` (unit, `glue_suse_test.go`): build the SLES 15 sample, then assert every `Files[i].Body` is nil, and the roots equal those of a build from a fresh copy (the TEST-009 golden comparison).
- `TestInsertRootsDropsStored` (unit, `load_test.go`): a fake `rootInserter` records, at each call, that every earlier element is the zero `models.Root` and the current one is whole. A second case fails on the third root: two calls succeed, the error names that root's release, and roots three onward are untouched.
- The existing integration tests (`TestLoad*`, `TestReload*`, `TestLoadStampsEachReload`) run unchanged against PostgreSQL.
- e2e (TEST-017): `compose run --rm --no-deps --entrypoint printenv ingest GOMEMLIMIT` prints `8GiB`. The e2e env file sets no `VULNFEED_INGEST_GOMEMLIMIT`, so this is the default path. `--rm`, `--no-deps` and `--entrypoint` are in `docker-compose run --help` (Docker Compose v5.6.1); Podman's external compose provider passes them through.

### D5. Measurement (TEST-019)

On `vulnfeed-test` (`make full-ingest`, which samples the cgroup's `memory.peak` and `anon`):
- `SOURCES=oval`, before the change (from `master`) and after;
- `ingest all` after the change, with the default releases. The spec's 12 GiB scenario is shown by a peak `anon` at or below 9 GiB (the `8GiB` default plus 1 GiB), which fits 12 GiB with PostgreSQL, on whatever machine the owner runs. The machine's size is recorded.

Recorded in `measurements.md`: peak `anon`, `memory.peak`, the SLES 15 item time (GC cost of the limit), and the whole-run time.

### ADR and invariant check

- **ADR-006** (accepted): unchanged. Skip and flag still covers every in-process failure; the out-of-memory gap is narrowed, not closed.
- **ADR-008:** no address changes. **ADR-002** and the read-only serve role: untouched (ingest only).
- The upstream-globals invariant: `GOMEMLIMIT` is a Go runtime variable set by compose, not an upstream setting; `serve` and `spec` are unaffected (`TestServeLeavesUpstreamSettingsUnset` unchanged).
- Module boundaries: every code change is inside `internal/source/oval`.

### Sources

- Go runtime: `runtime/debug.SetMemoryLimit` doc, `runtime/mgcpacer.go` `readGOMEMLIMIT`, `runtime/mgclimit.go` `gcCPULimiter`, via Context7 `/golang/go`.
- goval-dictionary v0.15.3: `db/db.go:27` (`InsertOval`), module cache `github.com/vulsio/goval-dictionary@v0.15.3`.
- Docker Compose v5.6.1 `run --help`.
- The kill: `podman machine ssh default-machine -- sudo journalctl -k`, 2026-11-27 20:56:52 VM time.

### Doc updates this change implies (for `sync-docs-bound-ingest-memory`)

- `06-ARCHITECTURE.md`, "Local deployment (compose)": `ingest` gets `GOMEMLIMIT` from `VULNFEED_INGEST_GOMEMLIMIT` (D1); still no hard limit (O1).
- `02-REQUIREMENTS.md` NFR-003: the new SLES and `ingest all` figures (D5).
- `09-VALIDATION-PLAN.md` TEST-019 row and run log; TEST-017 gains the GOMEMLIMIT check.
- `08-IMPLEMENTATION-ROADMAP.md`: a dated phase 4 note.
- `CLAUDE.md` repo map and invariants: the compose bullet (`ingest` with no memory limit but a soft `GOMEMLIMIT`).

## Risks / Trade-offs

- **[The default is below a future live peak]** The GC then runs at up to ~50% CPU during that item and ingest slows; it does not fail. → D5 records the SLES time; `VULNFEED_INGEST_GOMEMLIMIT` raises it or turns it `off` without a rebuild.
- **[A malformed value]** The Go runtime stops ingest at start → `make sync` fails at once with the runtime's message; `.env.example` shows the format.
- **[The soft limit does not bound memory outside the Go runtime]** git, run by the GHCR fetchers, is a separate process, and the page cache is not counted → both were present in the measured runs; the kill was the Go process.
- **[Clearing an input breaks a caller that reuses a `Fetched`]** Only `load` calls a build step, once, and each real fetch step returns newly fetched files. → the glue.go header states it. *At apply:* the integration helper `filesStep` returned the same slice on every call, so `TestStalledFetchFailsItem`'s second run found SLES's body cleared and failed; `filesStep` now returns `slices.Clone(files)` per call, as a real fetch does.
- **[D2's saving is smaller than hoped]** The raw XML's size is not measured yet → D5 measures before and after; D1 alone closes the overshoot.

## Migration Plan

None. A new compose variable with a default; existing `deploy/.env` files work unchanged. Rollback: revert the change, or set `VULNFEED_INGEST_GOMEMLIMIT=off`.

## Open Questions

- **Q IDs touched:** none.
- **New:** none; O2 and O3 were answered on 2026-11-28.

## Apply notes

Applied 2026-11-28 on branch `bound-ingest-memory` (from `master` at `22e5e0f`; no `staging` yet).

### Owner decisions at apply

- **Local stack (owner, 2026-11-28):** the owner stopped the running `make sync` and, for `make e2e` (port 8080), had `vulnfeed-local` removed with `make clean-all` and `make down`, run in the main checkout, which holds `deploy/.env`. Its `vulnfeed-local_pgdata` volume is gone, so the owner's next `make up` and `make sync` start from empty.
- **`deploy/config.yaml` (owner, 2026-11-28):** `TestLoadComposeConfigFile` and `TestComposeConfigFileOVALBlock` fail on `master` since `22e5e0f` ("configured deploy/config.yaml"), which made the shipped settings file active (spec `local-deployment`, Q-009: it ships all commented out). Out of this change's scope; a separate fix follows.

### Choices and deviations

- **`filesStep` (design D2 risk):** the integration helper returned one slice on every call, so `TestStalledFetchFailsItem`'s second run found SLES's body already cleared. It now returns `slices.Clone(files)`, as a real fetch step returns new files (`ceac8b9`). The design's risk note is corrected.
- **Task 4.1:** the failure before the compose change was shown by running the check's own `compose run --rm --no-deps -T --entrypoint printenv ingest GOMEMLIMIT` under `vulnfeed-e2e` (exit 1, nothing printed), because `vulnfeed-local` held port 8080 at the time. The check passes in the full `make e2e` below. `-T` was added to the design's command so no pseudo-TTY adds a carriage return.
- **Measurements on 16 GiB:** the owner's machine was 16 GiB during apply. The 12 GiB scenario is shown by the spec's measurable bound (peak `anon` at most 9 GiB), as design D5 planned.

### Final checks (task 6.1)

- `golangci-lint run`: 0 issues.
- `go test ./...`: every package passes except `internal/config` (the two tests above, from `22e5e0f`).
- `make test-integration`: every package passes except `internal/config` (the same two); `internal/source/oval` and `cmd/vulnfeed` pass under `-race`.
- `make e2e`: 68 checks passed, none failed or skipped, among them "the ingest container's GOMEMLIMIT defaults to 8GiB".
- `make -k check`: every step passes except `test` (the same two): lint, hooks-test (175), `spec` (no diff in `api/`), `api-breaking` (no breaking change), `go mod tidy -diff`, OpenSpec validation, secret-scan (no leaks).
- `openspec validate --all --strict`: 15 of 15 passed.
- Measurements (`measurements.md`): standalone `ingest oval` peak `anon` 6.84 → 4.90 GiB; a full `ingest all` exits 0 with all 28 enabled items `ok` and a peak `anon` of 7.65 GiB.

### For `sync-docs-bound-ingest-memory`

The `docs/architecture/` updates in "Doc updates this change implies" above, with these figures: NFR-003 and TEST-019 gain the 2026-11-28 oval (4.90 GiB, 380 s) and `ingest all` (7.65 GiB `anon`, 9.53 GiB `memory.peak`, 2,065 s, 16 GiB machine) figures; TEST-017's e2e count is 68 with the new GOMEMLIMIT check.
