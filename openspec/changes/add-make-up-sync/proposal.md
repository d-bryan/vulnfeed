# Proposal

## Why

Bringing up a working local vulnfeed takes several steps today: build the images, `compose up`, then one `compose run --rm ingest` per source. The owner wants one command, `make up`, that ends with a stack serving every configured source. The owner has already added `up`, `down`, `clean-all` and `clean-image` targets to the `Makefile`; they are not yet in a change, and `up` stops before any data is loaded.

## What Changes

- **`make up` runs the full sync after the stack is up.** It builds both images, starts the `vulnfeed-local` compose project, waits until PostgreSQL is healthy and `serve` is running, then runs `compose run --rm ingest all`. The sync loads every enabled source, feed and release in `deploy/config.yaml` and `deploy/.env`. New behaviour.
- **A partial sync warns, and `make up` still succeeds** (owner decision O1).
  - `ingest` exit 3 (some items loaded, others failed or were busy) prints a warning naming `GET /v1/sources` and `examples/check-sources.sh`, and `make up` exits 0. The stack serves what loaded and flags the rest (BR-004, ADR-006).
  - Exit 1 (nothing loaded) and exit 2 (bad argument or configuration) fail `make up` with that code.
- **`make sync`** runs the same sync against a running stack, under the same exit rule, so the data can be refreshed without rebuilding. `SYNC` narrows or skips the sync: `SYNC=msrc` loads one source, and `SYNC=` (empty) skips it. The default is `all`.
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

- Implements NFR-004 (two ways to run it: compose gives the API plus PostgreSQL) further: one command now also loads the data.
- Uses FR-010 (`ingest <source>`, here `ingest all`) and FR-011 (`/v1/sources`, named in the warning). Follows BR-004 and ADR-006 (a failed feed is skipped and flagged, never deleted).
- Consistent with NFR-008: data refreshes only when the user runs `make up` or `make sync`, never on a timer.
- New behaviour: the `make` entry points for the local stack.

## Roadmap

Phase 4 of `08-IMPLEMENTATION-ROADMAP.md` (local deployment polish). It moves no gate.

## Out of scope

- A scheduled or background refresh (NFR-008 rules it out).
- Changing what `ingest all` loads, its exit codes, or the compose file.
- `deploy/config.yaml` and `deploy/.env` contents (O2).
- Recovering a data volume whose role passwords no longer match `deploy/.env`. That is an existing property of the first-run role setup; the README notes it next to `make clean-all`.
- CI. `make up` needs a container engine and the network, so it runs only locally.

## OpenAPI

No change to `api/openapi.yaml` or `api/openapi-3.0.yaml`; no `info.version` bump.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `local-deployment`: new requirements for the `make` entry points: `make up` syncs after the stack is up, the partial-sync rule, `make sync`, and `make down` and `make clean-all` with what each keeps or removes.

## Impact

- `Makefile`: `up`, `sync`, `down`, `clean-all`, `clean-image`, `image`, and a `SYNC` variable. The image build stage also reads the `Makefile` (`make licences`), so it must still parse there.
- `deploy/README.md` and `README.md`: the `make up` path, its run time and download size, and the partial-sync warning.
- `CLAUDE.md`: the `make` command list.
- `docs/architecture/` updates for the `sync-docs-add-make-up-sync` follow-up: `06-ARCHITECTURE.md`'s "Local deployment" gains the `make` entry points; `08-IMPLEMENTATION-ROADMAP.md` gets a phase 4 note.
