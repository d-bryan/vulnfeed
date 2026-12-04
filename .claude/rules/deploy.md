---
paths:
  - "Dockerfile"
  - ".dockerignore"
  - "deploy/**"
  - "examples/**"
  - "Makefile"
---

# Images, compose, e2e and examples

Loaded when you touch `Dockerfile`, `deploy/`, `examples/` or the `Makefile`. The always-on rules (loopback default, Host check, compose hardening) are in CLAUDE.md.

## Images

There are two images from one `Dockerfile`:

- `serve`: distroless, no shell, no `git`.
- `ingest`: `debian:trixie-slim` with pinned `git`, which upstream's GHCR fetchers run, plus git hardening.

The image build stage runs `make licences`. Both images carry the result under `/usr/share/doc/vulnfeed/third_party/`, beside the project's `LICENSE` (`.dockerignore` admits it).

## `deploy/`

- `compose.yaml`: project `vulnfeed-local`.
  - Both vulnfeed services run with `no-new-privileges` and `cap_drop: [ALL]`.
  - `serve` also runs with `read_only: true` and `GOMEMLIMIT` from `VULNFEED_SERVE_GOMEMLIMIT` (default 1GiB).
  - `ingest` has no hard memory limit, but `GOMEMLIMIT` from `VULNFEED_INGEST_GOMEMLIMIT` (default 8GiB).
- Both services mount the named volume `vfdata` at `/var/lib/vulnfeed` and set `VULNFEED_STORAGE_DIR` to it: `ingest` read-write, `serve` read-only (`:ro`). The `Dockerfile` creates that directory owned by `65532:65532` in both images, so a new volume takes the ownership. `make clean` (`down -v`) deletes `vfdata` with `pgdata`.
- `config.yaml`: the settings file compose mounts read-only into `serve` and `ingest` with `--config`, all commented out. `VULNFEED_CONFIG_FILE` names another file (Q-009).
- `sql/roles.sql` (passwords from the environment through `\getenv`, safe to run again) and `initdb/` (first-run roles).
- `e2e.sh`: TEST-017 in part, TEST-018, `/v1/sources` 200 on a fresh deployment, `status/cve.json` and `status/msrc.json` in the `vfdata` volume after their ingests and `oval/alpine-3.24/CURRENT` after `ingest oval --family alpine --release 3.24` (read through a created container), `serve`'s `/var/lib/vulnfeed` mount reading `RW` false in `inspect`, the settings file, the Host refusal, and the licence files in both images, read from a created container. It compares the four upstreams with the module cache and requires a licence for every module in the image binary. MSRC data is a file in `vfdata`, so the IDs for its reads and for `kb-coverage.sh` come from the two published files at the commit `/v1/sources` reports (downloaded, streamed with `jq --stream`), not from PostgreSQL. OVAL data is a file too, so its package and CVE come from Alpine's `v3.24/main.yaml` (goval's `fetcher/alpine` URL), taken with `awk`: the first package that lists a CVE, and the first CVE in the API's form.
- `tests/`: the `vulnfeed-test` project for full real ingests.
  - `compose.yaml` is an override of `deploy/compose.yaml`, with its own `:test` image tags and `127.0.0.1:18080`.
  - `full-ingest.sh` is also `make full-ingest`. Its schema sizes cover `cve`, `cpe` and `meta`; `oval` and `msrc` are sized with `du` of the `vfdata` volume (a `--rm` container of the ingest image, read-only, so `down -v` still removes the volume), per OVAL item too.
  - `compare.sh <old-git-ref> msrc|oval` builds an older ref (`git archive` into `build/`) and the working tree as `:cmp-old` and `:cmp-new`, and compares sampled responses byte for byte. It writes its own override files, so it needs neither `tests/compose.yaml` nor anything of the old ref's `tests/`.
    - `msrc` ingests the same pinned MSRC commit in each and samples 2,000 CVE + 2,000 KB IDs.
    - `oval` pins `sources.oval` to one release per family (`COMPARE_OVAL_RELEASES`); OVAL feeds cannot be pinned, so the two ingests run back to back. The request list is made once from the old side: every `listOvalAdvisories` page per release (`limit=25`, the maximum; the plan's 100 is a 422), 2,000 sampled (release, CVE) pairs from those pages and Alpine's secdb files, and 2,000 (release, package) pairs from the old side's `listOvalByCve` answers. A dotless SLES release's requests are repeated for `.1` to `.7`. Paged requests follow `nextCursor`. A differing package or CVE body is compared again after a `jq` canonicalization that sorts the unspecified-order arrays, as `parityEqual` does. Any difference is checked against the feed before it counts (`tests/README.md`).
  - `README.md` has a full run's time, memory and disk.

## Memory and capabilities

- Without `GOMEMLIMIT`, a full `ingest all` was killed at 10.4 GiB on 12 GiB; with it, the run peaks at 7.65 GiB.
- Two drops keep it there: the SUSE build drops each parsed file's raw XML, and every OVAL load drops each root once stored. Keep both (`bound-ingest-memory` D1 to D3).
- Check the capabilities on the running container: `EffectiveCaps` and `BoundingCaps` empty, or `CapEff` and `CapBnd` zero in `ingest`. Never check `HostConfig.CapDrop`, which Podman fills with its default list.
- The role passwords reach `deploy/sql/roles.sql` through the environment (`\getenv`), never as a `psql -v` argument, and the script stays safe to run again (`harden-deployment-config` D1, D2, D5).

## `examples/`

There are five client examples in bash 3.2, curl and jq (`add-examples` D1): `check-sources.sh`, `cve-card.sh`, `cpe-exposure.sh`, `oval-package-fix.sh` and `kb-coverage.sh`.

- They share `lib.sh`: `VULNFEED_URL`, `VULNFEED_PAGE_LIMIT`, cursor paging and `best_score`.
- Exit codes: 0 clean, 1 finding, 2 could not answer, 3 not found.
- They are lookups only, never a host scan (D3, OOS-001).
- `deploy/e2e.sh` runs each against its loaded data, between its `>>> examples` markers (D2, D6). An API change that breaks one fails `make e2e`.
