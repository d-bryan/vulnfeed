# Ingest export Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** `make export` runs `ingest` through the existing ingest image into a host directory, and compose can mount that directory in place of the `vfdata` volume.

**Architecture:** One compose variable, `VULNFEED_DATA`, names the source of both data mounts. Unset, it is the named volume `vfdata`, as today; set to an absolute path, it is a bind mount. `make export` sets that variable to `$(abspath $(DEST))` and runs `compose run --rm ingest $(SYNC)`, with the same exit-code handling as `make sync`. No Go code changes.

**Tech Stack:** Compose file syntax (docker-compose v5.6.1 as Podman's compose provider, checked 2026-12-04), GNU Make 3.81 (macOS) and newer, bash (`deploy/e2e.sh`).

**Spec:** `docs/superpowers/specs/2026-12-04-ingest-export-design.md`

**Precondition:** phase 4 of `docs/superpowers/plans/2026-12-04-owned-sqlite-storage.md` is merged into `staging`: every source lives in `storage.dir`, and `deploy/compose.yaml` has no `postgres` service, so `ingest` depends on no other service. Do not start this plan before then (owner decision E1). Branch from `staging` as it stands then. If phase 4 changed the lines this plan names, follow the intent and note the difference in the commit.

## Global Constraints

- The default stack does not change: with `VULNFEED_DATA` unset, both services mount the named volume `vfdata` at `/var/lib/vulnfeed`, exactly as before.
- `serve` keeps `read_only: true`, `no-new-privileges:true`, `cap_drop: [ALL]`, and a read-only data mount (`:ro`).
- `DEST ?= ./data`, the host binary's default `storage.dir`. `/data/` is already in `.gitignore`.
- `VULNFEED_DATA` must be an absolute path. A relative path resolves against `deploy/`.
- Exit codes match `make sync`'s: 0 passes, 3 warns that the run was partial and passes, anything else fails with that code.
- No new Containerfile, image, dependency or tool (E2).
- Commands and compose changes work with rootless Podman and with Docker. Anything not verified on an engine is marked `UNVERIFIED` in `deploy/README.md`.
- Never touch the compose project `vulnfeed` or its volumes. Before running anything against `vulnfeed-local`, check that the owner's stack is not running (`podman ps --filter label=com.docker.compose.project=vulnfeed-local`). If it is, stop and ask.

## Review Focus

1. **A relative `VULNFEED_DATA` in `deploy/.env`** (`./data`) silently binds `deploy/data`, not the repository's `data/`. Expect the README and `.env.example` to say "absolute path". `make export` always passes an absolute path (Task 2 check).
2. **Exported files owned by a UID the host user can't delete** (rootless Podman on Linux maps 65532 to a subordinate UID). Expect the host user to be able to `rm -rf` the export without root. Task 2 checks this on macOS Podman; other engines are recorded as `UNVERIFIED`.
3. **`DEST` with a space or a trailing slash.** Expect `make export DEST=/tmp/x/` to work. A space in `DEST` is unsupported (make word-splits it). The README says so, and the target refuses one (Task 2 check).
4. **A partial export (exit 3).** Expect a warning, exit 0, and the failed items keeping any earlier generation in `DEST`. This is covered by sharing `make sync`'s handling (Task 2 check of the shared recipe).
5. **`make up` with `VULNFEED_DATA` pointing at an empty or missing directory.** Expect `serve` to start, and every source to read as `never-loaded`, the same as a fresh volume. Docker would create a missing bind directory as root, so the README says to run `make export` first (Task 1 e2e check with an empty directory).

---

### Task 1: Compose mounts follow `VULNFEED_DATA`

**Files:**
- Modify: `deploy/compose.yaml`, the `volumes:` entries `vfdata:/var/lib/vulnfeed:ro` (service `vulnfeed`) and `vfdata:/var/lib/vulnfeed` (service `ingest`)
- Modify: `deploy/.env.example`, a commented-out `VULNFEED_DATA` entry
- Test: `deploy/e2e.sh`, new `check` lines beside the existing mount and port checks

**Interfaces:**
- Produces: the compose variable `VULNFEED_DATA` (unset means named volume `vfdata`; an absolute path means a bind mount). Task 2 sets it.

- [ ] **Step 1: Add the failing checks to `deploy/e2e.sh`**

These use the script's existing `compose()` and `check "<description>" <command...>` helpers. Put them after the existing config checks and before `compose up`, since they need no running stack.

```bash
# ingest-export: with VULNFEED_DATA unset, both data mounts stay the named volume.
mounts=$(compose --profile ingest config --format json | jq -c '[.services.vulnfeed.volumes[], .services.ingest.volumes[]] | map(select(.target == "/var/lib/vulnfeed")) | map({type, source, read_only})')
check "default data mounts are the vfdata volume (${mounts})" \
	test "$mounts" = '[{"type":"volume","source":"vfdata","read_only":true},{"type":"volume","source":"vfdata","read_only":null}]'

# ingest-export: an absolute VULNFEED_DATA binds that directory in both services.
exportdir=$(mktemp -d)
mounts=$(VULNFEED_DATA="$exportdir" compose --profile ingest config --format json | jq -c '[.services.vulnfeed.volumes[], .services.ingest.volumes[]] | map(select(.target == "/var/lib/vulnfeed")) | map({type, source, read_only})')
check "VULNFEED_DATA binds ${exportdir} (${mounts})" \
	test "$mounts" = "[{\"type\":\"bind\",\"source\":\"${exportdir}\",\"read_only\":true},{\"type\":\"bind\",\"source\":\"${exportdir}\",\"read_only\":null}]"
```

`read_only` for a writable mount may print as `null` or `false`, depending on the compose version. Run the command once and pin whichever the pinned provider prints. Add `rm -rf "$exportdir"` to the script's existing cleanup trap.

- [ ] **Step 2: Run the two `compose config` commands by hand and watch the second fail**

Run, from the repo root, with the e2e env file the script writes (or `deploy/.env`):
`VULNFEED_DATA=/tmp/x podman compose -f deploy/compose.yaml --profile ingest config --format json | jq -c '[.services.vulnfeed.volumes[], .services.ingest.volumes[]] | map(select(.target == "/var/lib/vulnfeed"))'`
Expected: still `"type":"volume","source":"vfdata"`, so the second check would fail.

- [ ] **Step 3: Change both mounts in `deploy/compose.yaml`**

- `vulnfeed`: `- ${VULNFEED_DATA:-vfdata}:/var/lib/vulnfeed:ro`
- `ingest`: `- ${VULNFEED_DATA:-vfdata}:/var/lib/vulnfeed`

Update each mount's comment to say that `VULNFEED_DATA`, when set to an absolute path, binds that host directory instead (see `make export`). Keep the top-level `volumes: vfdata:` declaration.

In `deploy/.env.example`, add a commented entry: what it does, that it must be an absolute path, that `make export` fills it, and `#VULNFEED_DATA=`.

- [ ] **Step 4: Run the same commands and check both outputs**

Expected: unset gives `volume`/`vfdata` for both services; `/tmp/x` gives `bind`/`/tmp/x` for both, with `serve`'s mount read-only.

- [ ] **Step 5: Add the empty-directory e2e check (Review Focus 5)**

After the stack checks, bring `serve` up once more with `VULNFEED_DATA="$exportdir"`, which is still empty, then check that `GET /v1/sources` answers 200. Every item must read `never-loaded`. Then bring the stack back to how the following checks expect it. Use the script's existing curl-with-IP-literal helper; a `Host` other than localhost or an IP literal gets a 421.

- [ ] **Step 6: Run `make e2e`**

Expected: every check passes, with the new ones included, and the final tally reports 0 failed.

- [ ] **Step 7: Commit**

```bash
git add deploy/compose.yaml deploy/.env.example deploy/e2e.sh
git commit -m "feat(deploy): let VULNFEED_DATA bind a host directory for the data mounts"
```

---

### Task 2: `make export`, shared exit handling, README

**Files:**
- Modify: `Makefile`: `DEST ?= ./data` beside `SYNC ?= all`; `export` in `.PHONY`; a shared exit-code recipe; the `sync` recipe; a new `export` target
- Modify: `deploy/README.md`: a new "Export to a host directory" section after the `make sync` section

**Interfaces:**
- Consumes: `VULNFEED_DATA` from Task 1.
- Produces: `make export [DEST=<dir>] [SYNC=<source args>]`.

- [ ] **Step 1: Factor `sync`'s exit handling into one make variable**

Define a single-line variable, for example `INGEST_EXIT`, holding today's `case $$code in 0) ;; 3) echo "warning: ..." >&2 ;; *) exit $$code ;; esac`, with the same warning text. `sync`'s recipe becomes `@$(COMPOSE) run --rm ingest $(SYNC); code=$$?; $(INGEST_EXIT)`.

- [ ] **Step 2: Check that `sync` still behaves**

Run: `make -n sync`
Expected: the same shell command that `make -n sync` printed before the change (run it on the parent commit first, or read `git show HEAD:Makefile`). Then run `make sync SYNC=bogus` against a project with no stack up.
Expected: `ingest` exits 2 (usage error), and make fails with code 2.

- [ ] **Step 3: Add the `export` target**

```make
export: ## export: ingest $(SYNC) into the host directory DEST (default ./data) through the ingest image; a partial run warns
```

The recipe, in order:
1. Refuse a `DEST` that contains a space: print `DEST must not contain spaces` and exit 2.
2. `mkdir -p '$(DEST)'`.
3. `VULNFEED_DATA='$(abspath $(DEST))' $(COMPOSE) run --rm ingest $(SYNC); code=$$?; $(INGEST_EXIT)`

`abspath` drops a trailing slash (Review Focus 3). Add `export` to `.PHONY`. GNU Make 3.81 accepts a target named `export` (checked 2026-12-04).

- [ ] **Step 4: Export msrc on this machine and check the tree**

Confirm first that the owner's `vulnfeed-local` stack is not running (Global Constraints). Then run:
```sh
make image
make export SYNC=msrc DEST="$CLAUDE_JOB_DIR/tmp/export/"     # trailing slash on purpose
ls "$CLAUDE_JOB_DIR/tmp/export/msrc/msrc" "$CLAUDE_JOB_DIR/tmp/export/status"
```
Expected:
- exit 0;
- `msrc/msrc/` holds `CURRENT` and the generation it names (`<yyyymmddThhmmssZ>-<8 hex>.sqlite`);
- `status/` holds msrc's status file;
- `ls -ln` shows the host user can read every file.

- [ ] **Step 5: Run it again and check skip-unchanged**

Run the same `make export` a second time.
Expected: exit 0; the ingest log reports msrc unchanged and skipped; `CURRENT` names the same generation as before.

- [ ] **Step 6: Serve the export through compose**

Run:
```sh
VULNFEED_DATA="$CLAUDE_JOB_DIR/tmp/export" make up
curl -s http://127.0.0.1:8080/v1/sources
curl -s -o /dev/null -w '%{http_code}' http://127.0.0.1:8080/v1/msrc/vulnerabilities/<a CVE from msrc's fixtures>
```
Expected: `/v1/sources` shows msrc loaded (not `never-loaded`), and the msrc read answers 200. Then run `make down`.

- [ ] **Step 7: Serve the export from a host binary**

Run: `go run ./cmd/vulnfeed --config=<a temp file setting storage.dir to the export> serve`, then the same two curls. Use the `server.listen` default.
Expected: the same answers as Step 6.

- [ ] **Step 8: Delete the export as the host user, and refuse a space**

Run: `rm -rf "$CLAUDE_JOB_DIR/tmp/export"`
Expected: it succeeds without root (Review Focus 2).

Run: `make export DEST='/tmp/a b'`
Expected: it exits 2 and prints `DEST must not contain spaces`.

- [ ] **Step 9: Write the README section**

The "Export to a host directory" section in `deploy/README.md` covers:
- `make export [DEST=…] [SYNC=…]`, and that it needs no running stack;
- using the export from a host `serve` (reads `./data` by default) and from compose (`VULNFEED_DATA=<absolute path> make up`, or in `deploy/.env`);
- that the path must be absolute, contain no spaces, and exist before `make up`: run `make export` first;
- the storage spec's "local disk only" rule;
- not to run a host `ingest` and `make export` into the same directory at once, since flock may not cross the macOS VM share (UNVERIFIED);
- one line per engine for ownership: macOS Podman as verified in Step 8; rootless Podman on Linux and Docker as `UNVERIFIED` unless verified on such a host, naming the likely fixes (`--userns=keep-id:uid=65532,gid=65532`, `:U`, `--user`) and `:z` for SELinux hosts.

- [ ] **Step 10: Full gate**

Run: `make check`, `make test-integration` and `make e2e`.
Expected: all pass. Report the exact results.

- [ ] **Step 11: Commit**

```bash
git add Makefile deploy/README.md
git commit -m "feat(make): add make export to ingest into a host directory"
```

---

## Not in this plan (owner)

- `docs/architecture/06-ARCHITECTURE.md`, deployment section: add `make export` and `VULNFEED_DATA`. The spec lists it; the owner applies it.
- Verifying ownership on rootless Linux Podman and on Docker, if no such host is at hand.
- `deploy/.env.example`: the commented `VULNFEED_DATA` entry (Task 1 Step 3). The owner's permission settings deny reading that file, so it was not changed during execution.

## Execution record (2026-12-05)

Executed inline on `feat/ingest-export`, cut from `spec/ingest-export` after the owner rebased it onto `staging` 6b60467. Where execution departed from the steps above:

- **Task 1, the e2e export directory** is `deploy/.e2e-export` (git-ignored), not `mktemp -d`. `deploy/e2e.sh` keeps compose inputs under `deploy/` because the Podman machine does not share every host temp path. Measured on Podman 6.2.1 (`applehv`): `/tmp` is not shared, `/var/folders` is.
- **Task 1 Step 5** runs as the last e2e check, not mid-script with a restore. It replaces the serve container, and nothing after it depends on the bind.
- **Task 1 Step 3, `deploy/.env.example`:** not changed (above).
- **Task 2 Step 2:** `make -n sync` prints the shared `INGEST_EXIT` case on one line. The command and its cases are unchanged.
- **Task 2 Step 4:** `make image` was skipped, because `make e2e` had just built both images from the same tree. Step 6's `make up` rebuilt them anyway.
- **Ownership on macOS Podman** (Steps 4 and 8): UID 65532 writes into the bind directory, the files show as the host user's (0644, dirs 0755), and the host user removes them without root. Rootless Linux Podman, Docker and SELinux stay `UNVERIFIED` in `deploy/README.md`.
- **Measured:** `make export SYNC=msrc` took 5.5 s into an empty directory. The rerun skipped the unchanged load in 169 ms, and `CURRENT` kept the same generation.
- **Final review fixes:**
  - each test harness (`e2e.sh`, `tests/full-ingest.sh`, `tests/compare.sh`) unsets `VULNFEED_DATA`, so a value exported in the shell can no longer redirect its data;
  - `make export` refuses a `DEST` starting with `~`, which zsh leaves unexpanded.
- **Linux is not supported yet (owner decision pending).** On rootful Podman 6.2.1 (Fedora CoreOS, SELinux enforcing), UID 65532 cannot write a `DEST` the host user owns (`Permission denied`). The same run as the host UID works with `:z` and leaves files the host user owns. `deploy/README.md` says so.
