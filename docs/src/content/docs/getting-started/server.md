---
title: Run the server on its own
description: Start vulnfeed from its published images, load two small feeds and query the API, with no clone and no build.
sidebar:
  order: 1
  label: Server only
---

The server runs alone from its published images: one compose file, two small loads and a few curl calls. There is nothing to clone or build, no database server to set up and no `.env` file to write.

This is the smallest of the three paths. It is for anyone who wants to see the API answer real data. It is not for anyone who wants the browser app (that is [the client path](/vulnfeed/getting-started/client/)) or the Kubernetes setup ([the full stack](/vulnfeed/getting-started/full-stack/)).

## Prerequisites

- Podman or Docker with Compose. Docker users type `docker compose` where the commands below say `podman compose`.
- `curl`, plus network access for the image pulls and the feed downloads.
- mise is not needed here. Only [the full stack](/vulnfeed/getting-started/full-stack/) uses it.

The images are `ghcr.io/d-bryan/vulnfeed` and `ghcr.io/d-bryan/vulnfeed-ingest` at 0.1.3, pinned by digest in the compose file, for `linux/amd64` and `linux/arm64`. They are public, so the pull needs no login.

## 1. Start the API

Download the compose file into an empty directory and start the API. Every setting has a default, so nothing needs configuring first.

```sh
mkdir vulnfeed && cd vulnfeed
curl -fsSLO https://raw.githubusercontent.com/d-bryan/vulnfeed/master/deploy/compose.published.yaml
podman compose -f compose.published.yaml up -d
curl http://127.0.0.1:8080/healthz   # {"status":"ok"}
```

Sanity check: the curl prints `{"status":"ok"}`. If it refuses the connection, wait a moment for the API to start and run it again. The API listens on `127.0.0.1:8080` only and has no authentication, so leave it on loopback. `/readyz` answers `{"status":"ready"}` once the server can read its data directory.

## 2. Load two small items

One CVE feed (Palo Alto, about 2 MB) and one OVAL release (Alpine 3.24). `ingest` is a one-shot container, the only one that can write the data, so it runs on demand and does not stay up.

```sh
podman compose -f compose.published.yaml run --rm ingest cve --feed paloalto
podman compose -f compose.published.yaml run --rm ingest oval --family alpine --release 3.24
```

Sanity check: each run ends with an `item loaded` log line.

## 3. Query them

```sh
curl http://127.0.0.1:8080/v1/sources
curl http://127.0.0.1:8080/v1/cves/CVE-2024-3400
curl -H 'Content-Type: application/json' -d '{"cveIds":["CVE-2024-3400"]}' \
     http://127.0.0.1:8080/v1/cves/batch
curl http://127.0.0.1:8080/v1/oval/alpine/3.24/packages/openssl
```

Sanity check: `/v1/sources` reports `paloalto` as `ok` and every feed you did not load as `never-loaded`. That is the server saying what it holds, so an empty answer from another feed is expected.

## 4. Stop it

```sh
podman compose -f compose.published.yaml down
```

The data stays in a volume. Add `-v` to delete it.

The README measured this path on 2026-12-10 with Podman 6.2.1 on an Apple silicon Mac: 5 s from `up` to the first CVE record with the images already pulled, plus 2.7 s to pull both images into an empty store. The images are 24 MB (`vulnfeed`) and 239 MB (`vulnfeed-ingest`), so your network sets the first-run time ([README](https://github.com/d-bryan/vulnfeed/blob/600d8fb46bf5d2c0b70bd90b662d7f782fc09f45/server/README.md#from-the-published-images)).

## From source

The same steps with images built from a checkout, run from the repository root:

```sh
git clone https://github.com/d-bryan/vulnfeed.git && cd vulnfeed
podman compose -f deploy/compose.yaml up --build -d
curl http://127.0.0.1:8080/healthz   # {"status":"ok"}
podman compose -f deploy/compose.yaml run --rm ingest cve --feed paloalto
podman compose -f deploy/compose.yaml run --rm ingest oval --family alpine --release 3.24
podman compose -f deploy/compose.yaml down
```

`deploy/.env.example` lists the settings you can change. The client and full-stack paths expect all four repos in one directory, so clone `vulnfeed-sdk`, `vulnfeed-client` and `vulnfeed-charts` next to this one when you get to them.

## Keeping the data on the host

Each item is one SQLite file under a single data directory, and a load swaps in a whole new file, so the server never reads half a load. Compose keeps that directory in the `vfdata` volume. If you would rather have it in a folder you can see, `make export` in the checkout runs the same `ingest` through the same image but writes into a host directory (`./data` by default) and needs no running stack. Then `VULNFEED_DATA`, set to that directory as an absolute path, makes compose bind it in place of the volume, still read-only for the API. The client path uses exactly this.

```sh
make export                                  # ingest all into ./data
make export SYNC=msrc DEST=/srv/vulnfeed     # one source, another directory
```

`make export` refuses a `DEST` with spaces or a leading `~`. On macOS, `DEST` has to be under a path the Podman machine shares, such as your home directory (`/tmp` is not shared). On Linux, `make export` maps the container's writer to your user: the deploy README records it working with rootful and rootless Podman 6.2.1 on Fedora CoreOS 45 with SELinux enforcing, and Docker on Linux as not tested ([deploy README](https://github.com/d-bryan/vulnfeed/blob/600d8fb46bf5d2c0b70bd90b662d7f782fc09f45/server/deploy/README.md#export-to-a-host-directory)).

## When it breaks

- **The API answers but a feed shows `unavailable`.** Its download failed. The server logs it, keeps the feed's previous data and moves on, so run the same `ingest` command again.
- **A feed you want is `never-loaded`.** Nothing refreshes on a timer. Data changes only when `ingest` runs.
- **A bigger load stops with an out-of-memory kill.** The two loads above are small. For the large ones, give the Podman machine more memory and disk with `podman machine set --memory`.

## Where to go next

In a checkout, `make up` starts the same stack from source, `make sync` loads every enabled source and `make down` stops it. A full CVE ingest downloads about 3 GB and takes about 8 minutes. [The server's README](https://github.com/d-bryan/vulnfeed/blob/600d8fb46bf5d2c0b70bd90b662d7f782fc09f45/server/README.md#quick-start) has the quick start these steps come from, and [its deploy README](https://github.com/d-bryan/vulnfeed/blob/600d8fb46bf5d2c0b70bd90b662d7f782fc09f45/server/deploy/README.md) covers every source, the settings file, resource needs and the [demo data image](https://github.com/d-bryan/vulnfeed/blob/600d8fb46bf5d2c0b70bd90b662d7f782fc09f45/server/deploy/README.md#demo-data-image), a small prebuilt data set that the client and the charts can use without a sync. For how the binary is put together, read [the server page](/vulnfeed/system/server/).
