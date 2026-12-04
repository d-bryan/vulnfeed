# Proposal

## Why

Bringing up a working local vulnfeed takes several steps today: build the images, `compose up`, then one `compose run --rm ingest` per source. The owner wants two `make` commands for it: `make up` brings up the stack, and `make sync` runs the full synchronization from the feeds. The owner has already added `up`, `down`, `clean-all` and `clean-image` targets to the `Makefile`; they are not yet in a change, and there is no target that loads data.

## What Changes

- **`make up` brings up the stack and nothing more** (owner decision O3). It builds both images, starts the `vulnfeed-local` compose project, and waits until PostgreSQL is healthy and `serve` is running. It runs no `ingest`.
- **`make sync` runs the full synchronization from the feeds.** It runs `compose run --rm ingest all` against the running stack, which loads every enabled source, feed and release in `deploy/config.yaml` and `deploy/.env`. `SYNC` narrows it: `SYNC=msrc` loads one source; the default is `all`. New behaviour.
- **A partial sync warns, and `make sync` still succeeds** (owner decision O1).
  - `ingest` exit 3 (some items loaded, others failed or were busy) prints a warning naming `GET /v1/sources` and `examples/check-sources.sh`, and `make sync` exits 0. The stack serves what loaded and flags the rest (BR-004, ADR-006).
  - Exit 1 (nothing loaded) and exit 2 (bad argument or configuration) fail `make sync`, and make reports the `ingest` code (`Error 1`, `Error 2`).
- **The owner's targets come into the change, as committed in this branch:**
  - `up`, as above;
  - `down`, which stops the stack and keeps the data volume;
  - `clean-all`, which also removes the data volume and `bin/`;
  - `clean-image`, which removes the built images;
  - `image`, which now removes the old images before building.
- **Two fixes to those targets** (design D3), keeping what they do:
  - `image` builds with `$(ENGINE)` instead of a hard-coded `podman`;
  - `clean-image` no longer fails on Linux when there is no image to remove.
- The owner's uncommitted `deploy/config.yaml`, which spells out every source explicitly, stays out (owner decision O2). The committed file stays all commented out (Q-009).

## Design IDs

- Implements NFR-004 (two ways to run it: compose gives the API plus PostgreSQL) further, with `make` entry points for the stack and for loading its data.
- Uses FR-010 (`ingest <source>`, here `ingest all`) and FR-011 (`/v1/sources`, named in the warning). Follows BR-004 and ADR-006 (a failed feed is skipped and flagged, never deleted).
- Consistent with NFR-008: data refreshes only when the user runs `make sync`, never on a timer.
- New behaviour: the `make` entry points for the local stack.

## Roadmap

Phase 4 of `08-IMPLEMENTATION-ROADMAP.md` (local deployment polish). It moves no gate.

## Out of scope

- A scheduled or background refresh (NFR-008 rules it out).
- Running the sync as part of `make up` (O3).
- Changing what `ingest all` loads, its exit codes, or the compose file.
- `deploy/config.yaml` and `deploy/.env` contents (O2).
- Recovering a data volume whose role passwords no longer match `deploy/.env`. That is an existing property of the first-run role setup; the README notes it next to `make clean-all`.
- CI. `make up` and `make sync` need a container engine, and the sync needs the network, so both run only locally.

## OpenAPI

No change to `api/openapi.yaml` or `api/openapi-3.0.yaml`; no `info.version` bump.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `local-deployment`: new requirements for the `make` entry points:
  - `make up` starts the stack;
  - `make sync` runs the full synchronization, with the partial-sync rule;
  - `make down` and `make clean-all`, with what each keeps or removes;
  - the image targets.

## Impact

- `Makefile`: `up`, `sync`, `down`, `clean-all`, `clean-image`, `image`, and a `SYNC` variable. The image build stage also reads the `Makefile` (`make licences`), so it must still parse there.
- `deploy/README.md` and `README.md`:
  - the `make up` then `make sync` path;
  - the sync's run time and download size;
  - the partial-sync warning.
- `CLAUDE.md`: the `make` command list.
- `docs/architecture/` updates for the `sync-docs-add-make-up-sync` follow-up: `06-ARCHITECTURE.md`'s "Local deployment" gains the `make` entry points; `08-IMPLEMENTATION-ROADMAP.md` gets a phase 4 note.
