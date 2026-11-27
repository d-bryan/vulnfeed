# Design

## Context

See proposal.md, "Why". Current state, on this branch after the owner's targets were committed unchanged (`82e70d5`):

- The `Makefile` defines:
  - `ENGINE ?= podman` and `COMPOSE = $(ENGINE) compose -f deploy/compose.yaml`; the file's `name: vulnfeed-local` sets the project;
  - `up: image`, which runs `$(COMPOSE) up --build -d`;
  - `down` (`$(COMPOSE) down`) and `clean-all` (`$(COMPOSE) down -v`, `rm -rf bin`);
  - `clean-image`, which force-removes every image whose name holds `vulnfeed` through `xargs podman rmi --force`;
  - `image: clean-image`, which builds both targets with a hard-coded `podman`.
- `ingest all` exits 0 when every selected item loaded, 1 when nothing loaded (or the source was busy, or another failure), 2 on a bad argument, flag or configuration, and 3 on partial success (`cmd/vulnfeed/errors.go`, `exitPartial = 3`; `deploy/README.md`, "Exit codes").
- `compose run --rm ingest` waits for PostgreSQL's healthcheck (`depends_on` with `service_healthy`), and only PostgreSQL has a healthcheck (`deploy/compose.yaml:28`). `serve` is distroless, with no shell to run one, so `up --wait` waits for PostgreSQL to be healthy and `serve` to be running.
- Tools on the owner's machine (checked 2026-11-27): GNU Make 3.81 (macOS), the Docker Compose v5.6.1 provider behind `podman compose`, whose `up` has `--wait` (`podman compose up --help`). macOS `xargs` accepts `-r` and runs nothing on empty input (checked by hand); GNU findutils documents `-r` (`--no-run-if-empty`) for the same.
- The image build stage copies the `Makefile` and runs `make licences` (`06-ARCHITECTURE.md`, "Licences"). The file must still parse there, in the build image's `make`, with no engine present. Recipes only run when their target is asked for, so new targets are safe as long as no variable assignment runs a command at parse time. `PODMAN_SOCKET` is already a lazy `=`.
- A full sync with every default source took about 35 minutes on an 8-vCPU, 12 GiB Podman machine: CVE about 22 minutes, CPE and OVAL about 6.5 each, MSRC seconds. It downloads several GB and peaks near 7 GiB in the `ingest` container during the SLES 15 load (`02-REQUIREMENTS.md` NFR-003).

## Goals / Non-Goals

**Goals:**
- `make up` ends with a stack serving every enabled source, or says clearly why not.
- The exit rule (O1) is the same for `make up` and `make sync`, and can be tested without a sync.

**Non-Goals:**
- A different set of sources from what `ingest all` selects. That is configuration's job (`deploy/config.yaml`, `deploy/.env`).
- Health-checking `serve` from the Makefile. The sync does not need `serve`, and the publish address and port are configuration (ADR-008).

## Decisions

### O1. A partial sync warns; make up succeeds (owner decision, 2026-11-27)

| Option | For | Against |
| --- | --- | --- |
| **A. Exit 3 warns, exit 0; 1 and 2 fail (chosen)** | Matches skip-and-flag (BR-004, ADR-006): the stack is up and serves what loaded; one vendor outage does not turn every `make up` red | A partial sync can go unnoticed if the warning is not read; the warning names `/v1/sources` and `check-sources.sh` for that reason |
| B. Any non-zero fails | Strict | Fails on every upstream outage, although the stack works |
| C. Never fail on the sync | Simple | Hides a bad configuration (exit 2) and a sync that loaded nothing (exit 1) |

### O2. An OpenSpec change that covers the owner's targets; config.yaml stays out (owner decision, 2026-11-27)

The owner's uncommitted `Makefile` targets are committed unchanged as this branch's first commit, then adjusted by D3. The owner's uncommitted `deploy/config.yaml` spells out every source with its default value. It stays in the owner's working tree, because the committed file is all commented out by design (Q-009, `add-cpe-module` D14).

### D1. Makefile shape

```make
# SYNC: what `make up` and `make sync` load: `all` (default), one source
# such as `msrc`, or empty to skip the sync.
SYNC ?= all

up: image ## up: build the images, start the stack, then sync every source (SYNC=)
	$(COMPOSE) up -d --wait
	@$(MAKE) --no-print-directory sync

sync: ## sync: load SYNC (default all) into the running stack; a partial sync warns
	@if [ -z "$(SYNC)" ]; then echo "sync skipped (SYNC is empty)"; exit 0; fi; \
	$(COMPOSE) run --rm ingest $(SYNC); code=$$?; \
	case $$code in \
	0) ;; \
	3) echo "warning: ingest $(SYNC) was partial (exit 3): some items failed and keep their old data; see GET /v1/sources or examples/check-sources.sh" >&2 ;; \
	*) exit $$code ;; \
	esac
```

- `up -d --wait` replaces the owner's `up --build -d`. `image` has just built both images, so `--build` only rebuilt them from the cache. `--wait` returns once PostgreSQL is healthy and `serve` is running, so a failed start stops `make up` before the sync. Option considered: keep `--build`, which is harmless but redundant. No owner decision needed: what `up` does for the user is unchanged.
- One shell line per recipe step, which Make 3.81 supports. No `.ONESHELL`, which needs Make 3.82 or later.
- `SYNC` is a separate variable from `full-ingest`'s `SOURCES`. That one is a list for `deploy/tests/full-ingest.sh` on another compose project, with its own default (`cve cpe`). A shared name would change `make full-ingest`'s default.
- Testability: `COMPOSE` is an ordinary variable, so `make sync COMPOSE='sh -c "exit 3" --'` runs the exit rule against a stub. Tasks 2.x use this for 0, 1, 2 and 3 without the network.

### D2. Help text

The owner's new targets use free-text `##` comments ("Bring up the application stack"); every other target uses `## <target>: <what it does>`. The new and adjusted targets follow the file's convention. That is a formatting convention, not a decision.

### D3. Fixes to the owner's targets

- **`image` and `clean-image` use `$(ENGINE)`**, not a hard-coded `podman`, as `COMPOSE` already does. Otherwise `ENGINE=docker` builds with Podman and starts with Docker.
- **`clean-image` uses `xargs -r`.** On Linux, GNU `xargs` runs `podman rmi --force` once with no image when the list is empty, which fails `make image`, and so `make up`, on a machine that has never built them. macOS's `xargs` skips by default and accepts `-r`, so the flag is safe on both (Context).
- **Kept as is:** `--force`. It removes the containers that use the images, so `make up` on a running stack recreates `serve`, and an interrupted `make sync` loses its run. The data volume is untouched. This is the owner's intent for a fresh rebuild on every `up`; the README says so.

### D4. Documentation

- `deploy/README.md`: a "With make" subsection:
  - `make up`, its run time and size (Context), `SYNC=`, `make sync`, `make down` and `make clean-all`;
  - the exit rule;
  - that `make clean-all` deletes the loaded data and the roles, the way to recover a volume whose roles no longer match `deploy/.env`.
- `README.md` quick start: a one-line pointer to `make up` as the one-command path, next to the step-by-step commands, which stay because they are what `make up` runs.
- `CLAUDE.md`: the `make` command list gains `up`, `sync`, `down`, `clean-all`.

### Modules, upstream functions and roles

No Go code changes, and no upstream function is called. `ingest` runs as the ingest role in the `ingest` image and `serve` as the read-only role, exactly as with the compose commands today (spec `local-deployment`, "Ingest runs through compose in its own image").

### ADR check

- ADR-006 (skip-and-flag): O1 follows it.
- ADR-008 (loopback default): unchanged; nothing new is published.
- No other accepted ADR concerns local entry points. NFR-008 holds: the sync runs only when the user runs `make up` or `make sync`.

## Risks / Trade-offs

- [A data volume whose roles were created with other passwords makes the sync fail with exit 1 (password authentication failed)] → `make up` fails and shows the ingest error. The README says that `make clean-all` resets the volume, deleting its data, and that restoring the old `deploy/.env` keeps it.
- [`make up` takes about 35 minutes and several GB the first time] → `SYNC=` skips the sync and `SYNC=<source>` narrows it, both documented. A later `make sync` refreshes.
- [`make up` on a running stack recreates `serve` (D3, `--force`)] → documented. The data volume is kept.
- [The warning for exit 3 scrolls past in a long log] → it is the last line `make up` prints, on stderr.

## Migration Plan

None. The targets are new for everyone except the owner, whose working tree already holds them. After merging, the owner discards the uncommitted `Makefile` (now committed) and keeps `deploy/config.yaml` as a local edit.

## Owner decisions

- O1 partial sync: A, exit 3 warns and `make up` succeeds (2026-11-27).
- O2 an OpenSpec change covering the owner's targets; `deploy/config.yaml` stays out (2026-11-27).

## Open Questions

None. Q-009 (the settings file) is touched only in that its committed form stays as it is.
