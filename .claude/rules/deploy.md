---
paths:
  - "server/Dockerfile"
  - "server/.dockerignore"
  - "server/deploy/**"
  - "server/examples/**"
  - "server/Makefile"
---

# Images, compose, e2e and examples

Loaded when you touch `Dockerfile`, `deploy/`, `examples/` or the `Makefile`. The always-on rules (loopback default, Host check, compose hardening) are in CLAUDE.md.

## Images

There are two images from one `Dockerfile`:

- `serve`: distroless, no shell, no `git`.
- `ingest`: `debian:trixie-slim` with pinned `git`, which upstream's GHCR fetchers run, plus git hardening.

The image build stage runs `make licences`. Both images carry the result under `/usr/share/doc/vulnfeed/third_party/`, beside the project's `LICENSE` (`.dockerignore` admits it).

A third stage, `data`, copies a full export (`make export`, then `scripts/verify-export-data.sh`) into a busybox image; its build context is the export directory, never the repository.

A fourth, `data-demo` (SRV-05), copies `make data-demo-export`'s `DEMO_DIR` (`data/` and `DATA-SOURCES.md`) into a busybox image, `localhost/vulnfeed-data:$(IMAGE_TAG)-demo` (`make data-demo`). Its feeds are `DEMO_SYNC`; never add one without reading its terms and adding its notice to `DATA-SOURCES.md` (Palo Alto is out: its terms forbid redistribution). It is published only by the manual `.github/workflows/data-demo.yml`. `serve` must stay the last stage, the default target.

Make targets (SRV-06): `make image` builds `serve` and `ingest` as `localhost/vulnfeed{,-ingest}:$(IMAGE_TAG)` (default `local`, what compose runs) after `clean-image`, which removes only those two refs. `make image-data` builds `localhost/vulnfeed-data:$(IMAGE_TAG)` from `DEST` and fails early when `DEST` is missing or empty. `make image-version` sets `IMAGE_TAG` from `git describe --tags --abbrev=0` without the `v`. `make image-targets-test` (part of `make check`) checks all four with a stub engine. Never go back to a name-matching `clean-image`: the charts stack and GHCR pulls share the image names.

## `deploy/`

- `compose.yaml`: project `vulnfeed-local`, two services, `vulnfeed` (serve) and `ingest` (profile `ingest`), and no database. It needs no `deploy/.env`: every setting has a default, and `.env.example` lists the optional ones (publish address and port, `stale_after`, both `GOMEMLIMIT`s, the proxy, the settings file).
  - Both vulnfeed services run with `no-new-privileges` and `cap_drop: [ALL]`.
  - `serve` also runs with `read_only: true` and `GOMEMLIMIT` from `VULNFEED_SERVE_GOMEMLIMIT` (default 1GiB).
  - `ingest` has no hard memory limit, but `GOMEMLIMIT` from `VULNFEED_INGEST_GOMEMLIMIT` (default 8GiB).
- Both services mount the named volume `vfdata` at `/var/lib/vulnfeed` and set `VULNFEED_STORAGE_DIR` to it: `ingest` read-write, `serve` read-only (`:ro`). The `Dockerfile` creates that directory owned by `65532:65532` in both images, so a new volume takes the ownership. `make clean` (`down -v`) deletes `vfdata`. An older deployment's `vulnfeed-local_pgdata` volume is no longer in the file, so `down -v` leaves it. `make down` and `make clean` pass `--remove-orphans`, so they remove an older deployment's `postgres` container (`vulnfeed-db`), which a plain `down` leaves running, with the project network behind it (`deploy/README.md` "Upgrading from PostgreSQL" step 1).
- `ingest`'s user is `${VULNFEED_UID:-65532}:${VULNFEED_GID:-65532}` and its data mount ends in `${VULNFEED_DATA_MOUNT_OPTS:-}` (SRV-10); unset, both render as before, which vulnfeed-client's include relies on. `make export` sets them on Linux: your UID and GID under a rootful engine, `-f deploy/compose.rootless.yaml` (`userns_mode: keep-id:uid=65532,gid=65532`) under rootless Podman, and `:z` when SELinux is enforcing. `make export-test` (in `make check`) checks that logic with a stub engine. Never change `serve`'s user.
- `config.yaml`: the settings file compose mounts read-only into `serve` and `ingest` with `--config`, all commented out. `VULNFEED_CONFIG_FILE` names another file (Q-009).
- `compose.yaml`'s images are `${VULNFEED_IMAGE:-localhost/vulnfeed:local}` and `${VULNFEED_INGEST_IMAGE:-localhost/vulnfeed-ingest:local}` (SRV-04). Keep both defaults: vulnfeed-client's `compose.yaml` includes this file and builds `:local` from source.
- `compose.published.yaml`: a standalone file for the README's first quick start (`curl -O`, no checkout). The same two services, hardening, variables and project name as `compose.yaml`, with the two GHCR images named by the tag of the root `VERSION` and no digest (the pin exception for this repository's own images, which have no digest until the release builds them), no `build:` and no settings file (`config.yaml` is all comments, so the defaults match). `make version` at the root writes both tags and `scripts/version-check.sh` fails when they differ, so never edit them by hand; keep its services in step with `compose.yaml`.
- `e2e.sh`: TEST-017 in part, TEST-018, `/v1/sources` 200 on a fresh deployment, `status/cve.json` and `status/msrc.json` in the `vfdata` volume after their ingests, `cve/paloalto/CURRENT` after `ingest cve --feed paloalto`, `cpe/vuls/CURRENT` after `ingest cpe --feed vuls` and `oval/alpine-3.24/CURRENT` after `ingest oval --family alpine --release 3.24` (read through a created container), `serve`'s `/var/lib/vulnfeed` mount reading `RW` false in `inspect`, the settings file, the Host refusal, and the licence files in both images, read from a created container. It compares the four upstreams with the module cache and requires a licence for every module in the image binary. MSRC data is a file in `vfdata`, so the IDs for its reads and for `kb-coverage.sh` come from the two published files at the commit `/v1/sources` reports (downloaded, streamed with `jq --stream`), not from PostgreSQL. OVAL data is a file too, so its package and CVE come from Alpine's `v3.24/main.yaml` (goval's `fetcher/alpine` URL), taken with `awk`: the first package that lists a CVE, and the first CVE in the API's form. CPE data is a file too, so the vendor, product and title for the three CPE checks come from go-cpe's `annotation/vuls.json` on `master` (the URL `fetcher/vuls` fetches), taken with `jq`: the first entry with a title whose first CPE's vendor and product (formatted string fields 4 and 5) match `^[a-z0-9_]+$`, for which the field equals the stored WFN value. CVE data is a file too: the CVE ID is the first `cveIds` entry of `GET /v1/cves/advisories/paloalto`, which a `listCveIds` walk (`limit=50`, following `nextCursor`) must also list, and the examples' `ex_cpe` is the first `cpe:/` URI among that CVE's `paloalto` `affected` entries in `getCve`. No check reads a database.
- `tests/`: the `vulnfeed-test` project for full real ingests.
  - `compose.yaml` is an override of `deploy/compose.yaml`, with its own `:test` image tags and `127.0.0.1:18080`.
  - `full-ingest.sh` is also `make full-ingest`. It starts `vulnfeed` only, and sizes every source (`cve`, `cpe`, `oval`, `msrc`) with `du` of the `vfdata` volume, in all and per item (a `--rm` container of the ingest image, read-only, so `down -v` still removes the volume). Its "project exists" guard checks `vulnfeed-test_vfdata`.
  - `compare.sh <old-git-ref> msrc|oval|cpe|cve` builds an older ref (`git archive` into `build/`) and the working tree as `:cmp-old` and `:cmp-new`, and compares sampled responses byte for byte. It writes its own override files, so it needs neither `tests/compose.yaml` nor anything of the old ref's `tests/`. Each side starts the services its own `deploy/compose.yaml` lists (`config --no-interpolate --services`), so an old ref from before phase 4 gets its `postgres` service and throwaway passwords, the working tree none; a file compose cannot read, or one with no `vulnfeed` service, is refused. The guard also refuses an existing `vulnfeed-test_pgdata`, which an old side creates.
    - `msrc` ingests the same pinned MSRC commit in each and samples 2,000 CVE + 2,000 KB IDs.
    - `oval` pins `sources.oval` to one release per family (`COMPARE_OVAL_RELEASES`); OVAL feeds cannot be pinned, so the two ingests run back to back. The request list is made once from the old side: every `listOvalAdvisories` page per release (`limit=25`, the API's maximum; 100 answers 422), 2,000 sampled (release, CVE) pairs from those pages and Alpine's secdb files, and 2,000 (release, package) pairs from the old side's `listOvalByCve` answers. A dotless SLES release's requests are repeated for `.1` to `.7`. Paged requests follow `nextCursor`. A differing package or CVE body is compared again after a `jq` canonicalization that sorts the unspecified-order arrays, as `parityEqual` does. Any difference is checked against the feed before it counts (`tests/README.md`).
    - `cve` writes `sources.cve` with the default feeds (`jvn` off). The feeds cannot be pinned, so the two ingests run back to back, and each side records the five GHCR manifest digests (`nvd`, `vulncheck`, `euvd`, `cisco`, `paloalto`) and the `cvelistV5` and `vuls-data-raw-fortinet` head commits before its ingest (`<side>-feeds.txt`). The request list is made once from the old side: the full `listCveIds` walk (`limit=50`) as one request, `COMPARE_SAMPLE` (2,000) sampled IDs each as `getCve` and in `getCvesBatch` chunks of 50, `COMPARE_CPE` (200) `cpe:/` URIs from those answers, each as given and without its version, as `listCveIds?cpe=` (`limit=50`) and `listCvesByCpe` (`limit=25`, its maximum), every `listCveAdvisories` walk for `euvd`, `fortinet`, `paloalto` and `cisco` (`limit=25`), and two bad requests. A differing body is compared again after `canon_cve`, the jq form of `parityEqual`. An `ingest cve` exit 3 is handled as in `cpe` mode. `mitre` follows `cvelistV5`, which moves every few minutes, so a `mitre` difference counts only for a CVE that no `cvelistV5` commit between the two sides' recorded heads touched.
    - `cpe` runs `ingest cpe` with the default feeds (`nvd`, `vuls`; `jvn` off). go-cpe's feeds cannot be pinned (`nvd` fetches GHCR tags by name, `vuls` the `master` branch), so the two ingests run back to back, and each side records and prints the two GHCR manifest digests and `vuls.json`'s SHA-256 before and after its ingest (`<side>-feeds-before.txt`, `<side>-feeds-after.txt`) for triage. The request list is made once from the old side: the `listCpeVendorProducts` walk (`limit=50`, the maximum), 2,000 sampled (vendor, product) pairs from it, each a `listCpes` walk at `limit=50`, `COMPARE_SEARCH` (200) `searchCpes` requests of `"<vendor> <product>"` without WFN backslashes from the first sampled pairs, and two bad requests (`/v1/cpes/nosuch/pair`, `vendor-products?cursor=!!`). Requests run one at a time, so the two-slot search gate never answers busy. Bodies compare byte for byte with no canonicalization, since no CPE array has unspecified order. An `ingest cpe` exit 3 (a feed failed, others loaded) does not end the run: what loaded is compared, and the outcome (exit code and each cpe feed's status) is one more compared request, so a feed failing on one side only, or a `/v1/sources` unreadable on either side, is a difference. The last line names the feeds compared and those that failed on both sides; an old side with no vendor/product pair exits 1 (nothing compared).
  - `README.md` has a full run's time, memory and disk.

## Memory and capabilities

- Without `GOMEMLIMIT`, a full `ingest all` was killed at 10.4 GiB on 12 GiB; with it, the run peaks at 7.65 GiB.
- Two drops keep it there: the SUSE build drops each parsed file's raw XML, and every OVAL load drops each root once stored. Keep both (`bound-ingest-memory` D1 to D3).
- `ingest cve` is bounded the same way: `nvd` and `mitre` convert and write one year at a time, each record is zeroed once emitted, and the writer holds at most `insertBatch` records. A full `ingest cve` peaks at 1.16 GiB `anon` (12.11 GiB `memory.peak`, page cache included) against the 8 GiB `GOMEMLIMIT`, and `ingest all` at 5.70 GiB `anon` during SLES 15 (2026-12-05, `tests/README.md`).
- Check the capabilities on the running container: `EffectiveCaps` and `BoundingCaps` empty, or `CapEff` and `CapBnd` zero in `ingest`. Never check `HostConfig.CapDrop`, which Podman fills with its default list.

## `examples/`

There are five client examples in bash 3.2, curl and jq (`add-examples` D1): `check-sources.sh`, `cve-card.sh`, `cpe-exposure.sh`, `oval-package-fix.sh` and `kb-coverage.sh`.

- They share `lib.sh`: `VULNFEED_URL`, `VULNFEED_PAGE_LIMIT`, cursor paging and `best_score`.
- Exit codes: 0 clean, 1 finding, 2 could not answer, 3 not found.
- They are lookups only, never a host scan (D3, OOS-001).
- `deploy/e2e.sh` runs each against its loaded data, between its `>>> examples` markers (D2, D6). An API change that breaks one fails `make e2e`.
