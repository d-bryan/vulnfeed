# Proposal

## Why

On 2026-11-27 the owner's first `make sync` (`ingest all`, the settings in `deploy/config.yaml`) ended with exit 137 while goval inserted the SLES 15 service packs. The Podman VM's kernel log shows a global out-of-memory kill of the ingest process at 10.4 GiB of anonymous memory on the 8-vCPU, 12 GiB machine that NFR-003's figures were measured on. The SLES 15 build holds about 7 GiB of live heap (spike S3: 6,979 MiB; TEST-019: a 6.72 GiB container peak for a standalone `ingest oval`). `ingest` sets no `GOMEMLIMIT`, so Go's default pacing (GOGC 100) lets the heap grow toward twice its live size between collections. The earlier standalone run fit only because of when the collections happened.

An out-of-memory kill is the one way an item fails without ADR-006's skip and flag: no status is recorded, the releases after it never run, and part of SLES 15 is replaced. `harden-deployment-config` D3 (owner decision O1) kept `mem_limit` off `ingest` to avoid exactly that, and its line "no `GOMEMLIMIT` for `ingest` under any option: its heap is live data" is what this run disproves: the margin above the live heap was garbage.

## What Changes

- **Soft memory limit for `ingest`** (new): compose sets `GOMEMLIMIT` in the `ingest` container to `VULNFEED_INGEST_GOMEMLIMIT`, with a default (the value is an owner decision in `design.md`), mirroring `serve`'s `VULNFEED_SERVE_GOMEMLIMIT`. It is Go's soft limit, not a compose `mem_limit`, so O1 stands: no hard limit, and no out-of-memory kill caused by the setting itself. This replaces the `local-deployment` sentence "The `ingest` container gets no such limit".
- **Smaller SLES peak** (new): the SUSE build step drops each fetched file's raw XML once it is parsed, so the bytes are not live while goval's converter builds the roots. The shared OVAL load drops each root once `InsertOval` has stored it, so an inserted service pack can be collected while the next one inserts. Neither changes what is stored.
- **Tests:** a unit test for each trim, and an e2e check of the `ingest` container's `GOMEMLIMIT`.
- **Measurement (TEST-019):** a standalone `ingest oval` and a full `ingest all` on the `vulnfeed-test` project, before and after, recorded in `measurements.md`.
- `deploy/.env.example`, `deploy/README.md` and `deploy/tests/README.md` describe the new variable and the new figures.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `local-deployment`: the soft memory limit requirement drops its "no limit for ingest" sentence; a new requirement gives `ingest` its own soft limit.
- `oval-source`: a new requirement that a load does not hold a parsed file's raw body or an inserted root.

## Impact

- **Design IDs:** NFR-003 (local footprint, TEST-019), NFR-004 (`make sync`), ADR-006 (accepted; an out-of-memory kill bypasses skip and flag, and this change makes one less likely without a hard limit), BR-004; `harden-deployment-config` D3 and O1 (O1 stands, D3's GOMEMLIMIT line is superseded), D4 (the serve limit this mirrors); spike S3 (the SLES heap figure).
- **Roadmap:** phase 4 ("Hardening and v0.1.0"), next to `add-make-up-sync`'s `make sync`. It moves toward the phase 4 gate by making the documented local sync complete on the documented machine.
- **Code:** `deploy/compose.yaml`, `deploy/.env.example`, `deploy/README.md`, `deploy/tests/README.md`, `deploy/e2e.sh`; `internal/source/oval/glue_suse.go`, `glue.go` (the list of changes from upstream), `load.go`, with tests beside them.
- **OpenAPI output:** none. No SDK impact, no `info.version` bump.
- **Out of scope:** streaming the SUSE XML instead of unmarshalling it whole (a rewrite of goval's converter, beyond command glue); a hard `mem_limit` (O1); running each source in its own process from `make sync`; the other families' build steps (SLES 15 set TEST-019's oval peak; S3 measured SLES 12 at 3.0 GiB and the rest under 1.3 GiB, and the soft limit covers every family); the out-of-memory gap in ADR-006 itself.
