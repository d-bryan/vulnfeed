# Design

## Context

Built (`git log --oneline --grep '^bound-ingest-memory:'`, after the rebase onto `fix-config-sample`):
- `af30746`, `c1f2fc6`: planning; the owner's O2 a (`8GiB`) and O3 a (SUSE only);
- `82c6f02`, `9fe7ffb`: `insertRoots`, which drops each root once stored (D3);
- `3f94db6`, `789d31e`: `buildSUSE` clears each parsed body; `glue.go`'s header names it (D2);
- `b72243a`, `6071315`, `076cdaa`: the e2e check, `GOMEMLIMIT` in compose, `.env.example` and `deploy/README.md` (D1);
- `53341e0`, `e397266`, `e03eda1`: the measurements and the `deploy/tests/README.md` costs table (D5);
- `9b0c87d`: the integration helper `filesStep` returns a fresh slice per call (a correction at apply);
- `f3056da`: final checks; `f7700dd`: archive.

`fix-config-sample` (`ad62b31`) restored the commented `deploy/config.yaml` on the same day. It changed no behaviour and has no OpenSpec change, so it implies no `docs/` update.

Corrections at apply, recorded in the archived design's apply notes:
- `filesStep` reused one slice, so `TestStalledFetchFailsItem` failed once the SUSE build cleared it.
- The e2e command gained `-T`.
- The measurements ran on a 16 GiB machine; the 12 GiB scenario is shown by its bound (peak `anon` at most 9 GiB).

Measured (TEST-019; `bound-ingest-memory` `measurements.md`; 8 vCPUs, 16 GiB; `vulnfeed-test`):
- standalone `ingest oval`: 402 s → 380 s; peak `anon` 6.84 → 4.90 GiB; SLES 15 1 min 52.5 s → 1 min 50.1 s; `oval` 3,788 MB;
- full `ingest all`: exit 0, 28 items `ok`, 2,065 s; peak `anon` 7.65 GiB during SLES 15; `memory.peak` 9.53 GiB; `/tmp` 10.21 GiB; schemas `cve` 7,289 MB, `cpe` 914 MB, `oval` 3,788 MB, `msrc` 80 MB.

`make e2e` passed 68 checks on 2026-11-28 with no failure or skip, among them the new GOMEMLIMIT check and the host-address check. The earlier recorded count was also 68 with the host-address check, and the literal `check` lines went from 62 to 63, so one other check did not print this time; which one, and why, is UNVERIFIED (the earlier run's log is not kept). The `09` text records the count as run, without claiming one more.

## Decisions

### D1. Items

| # | Place | Change | ID |
| --- | --- | --- | --- |
| 1 | `06` services table, `ingest` row | "no memory limit" becomes "no hard memory limit, and `GOMEMLIMIT` 8GiB" (see below) | NFR-003, NFR-004 |
| 2 | `06` "Local deployment", `ingest` bullet | keeps O1 (no hard limit) and the out-of-memory note; adds the 2026-11-27 kill (10.4 GiB `anon`, global out-of-memory, SLES 15), the soft limit as the answer, and the 2026-11-28 figures | NFR-003, ADR-006 |
| 3 | `06` "Local deployment", `GOMEMLIMIT` bullet | adds `ingest`'s `${VULNFEED_INGEST_GOMEMLIMIT:-8GiB}` (`bound-ingest-memory` O2 a): soft, above it ingest slows and goes on; `off`, empty and malformed as for serve; set only by compose | NFR-003 |
| 4 | `06` module table, `internal/source/oval` row | the SUSE build drops each raw file once parsed; a load drops each root once stored (D2, D3) | NFR-003 |
| 5 | `02` NFR-003 | the 2026-11-28 oval and `ingest all` figures, on 16 GiB, and the soft limit | NFR-003 |
| 6 | `03` NFR-003/NFR-004 row | the same figures, short | NFR-003, NFR-004 |
| 7 | `08` phase 4 row and a dated note | "`ingest` memory bounded (done, `bound-ingest-memory`, 2026-11-28)": the kill, O2 a and O3 a, the figures; no OpenAPI change; no gate moves | phase 4 |
| 8 | `09` TEST-019 row | the 2026-11-28 figures | TEST-019 |
| 9 | `09` TEST-017 row | the ingest GOMEMLIMIT check; 68 checks passed on 2026-11-28 | TEST-017 |
| 10 | `09` run log | one sentence | — |
| 11 | `CLAUDE.md` repo map (`Dockerfile`, `deploy/` cell) and the compose invariant | "`ingest` with no memory limit" becomes "no hard memory limit, and Go's soft `GOMEMLIMIT` (`VULNFEED_INGEST_GOMEMLIMIT`, default 8GiB)"; the invariant keeps the out-of-memory reason for no hard limit | NFR-003, ADR-006 |
| 12 | `openspec/config.yaml`, ADRs, `04`, `05`, `07`, `10`, dated notes | no change (proposal) | — |

Item 2 keeps the sentence that an out-of-memory kill skips skip and flag, because a kill from outside the process can still happen (the soft limit makes it less likely, it does not rule it out). ADR-006 needs no note: `06` already holds that gap.

## Owner decisions

None new. The change's own (O1 kept from `harden-deployment-config`, O2 a, O3 a) were taken in `bound-ingest-memory`.

## Open Questions

- None.
