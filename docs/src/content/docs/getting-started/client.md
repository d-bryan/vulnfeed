---
title: Run the React client against the server
description: Start the React demo and the server from their published images with one compose file, then load data or use the demo data image. Building from source is the second option.
sidebar:
  order: 2
  label: Server and client
---

The client publishes a compose file that runs its own image and the server's, so one command starts the browser app and the API together, with nothing to clone or build. There is no database container: the server reads a data directory, filled by `ingest` or by vulnfeed's demo data image.

This path is for anyone who wants to click through every API call in a browser. If you only want curl, [the server path](/vulnfeed-docs/getting-started/server/) is smaller. If you want it on Kubernetes, that is [the full stack](/vulnfeed-docs/getting-started/full-stack/).

## Prerequisites

- Podman or Docker with Compose 2.20 or later. Docker users type `docker compose` where the commands below say `podman compose`.
- `curl`, plus network access for the image pulls and the feed downloads.
- mise is not needed to run the stack. It only pins pnpm for [developing the client](https://github.com/d-bryan/vulnfeed-client/blob/516002f505f2b0c0223d134d905def56b2a65d0e/README.md#develop).

The images are the client's `ghcr.io/d-bryan/vulnfeed-client` 0.1.0 and the server's `vulnfeed` and `vulnfeed-ingest` 0.1.3, pinned by digest, for `linux/amd64` and `linux/arm64`. All of them are public.

## 1. Start the app and the API

```sh
mkdir vulnfeed-client && cd vulnfeed-client
curl -fsSLO https://raw.githubusercontent.com/d-bryan/vulnfeed-client/master/compose.published.yaml
podman compose -f compose.published.yaml up -d
```

Sanity check: `podman compose -f compose.published.yaml ps` lists `vulnfeed-client-web` and `vulnfeed-client-serve`.

## 2. Load two small items

One CVE feed (Palo Alto, about 2 MB) and one OVAL release (Alpine 3.24):

```sh
podman compose -f compose.published.yaml run --rm ingest cve --feed paloalto
podman compose -f compose.published.yaml run --rm ingest oval --family alpine --release 3.24
```

Then open `http://127.0.0.1:3000`.

Sanity check: **Sources** lists both feeds as `ok`, and everything else reads `never-loaded`. With only those two loaded, the CVE screens show Palo Alto's records, **CVEs by CPE** matches `cpe:/o:paloaltonetworks:pan-os`, and OVAL shows Alpine 3.24. CPE **Browse** and **Search**, MSRC and Debian's OVAL stay empty, so the tour from `CVE-2023-38545` stops after its Palo Alto record.

To fill every screen, run the six loads in step 1 of [building from source](#from-source) the same way, as `run --rm ingest <source>`, for example `run --rm ingest cve --feed mitre`.

### Or start on the demo data image

Skip step 2 and start on a new volume filled from vulnfeed's demo data image, about 1 GB to pull and 2.7 GB on disk:

```sh
podman compose -f compose.published.yaml --profile demo up -d
```

It holds those six loads except Palo Alto, whose terms don't allow redistributing its data, so every screen fills except **CVE → Advisories** and the PAN-OS example of **CVEs by CPE**. Its files are root-owned, so `ingest` can't add feeds to that volume ([client README](https://github.com/d-bryan/vulnfeed-client/blob/516002f505f2b0c0223d134d905def56b2a65d0e/README.md#quick-start)). Use the **Start the tour** link on **Sources**, which opens `CVE-2023-38545` (curl's SOCKS5 overflow) and leads on to its Debian 12 OVAL fixes, its MSRC record, the KBs that fix it and the updates that supersede those KBs.

## 3. Stop it

```sh
podman compose -f compose.published.yaml down
```

The data stays in the `vfdata` volume, and `-v` deletes it.

The README checked this path on 2026-12-11 with Podman 6.2.1 (Compose 5.6.1) on an Apple silicon Mac: about 2 s from `up` to an answering app, under 2 s for each load in step 2, and 3 s for the demo profile to fill its volume and start.

## From source

The second option builds the client and the server from sibling checkouts and serves a data directory you export to the host. It needs `make` as well, and the four repos side by side:

```sh
git clone https://github.com/d-bryan/vulnfeed.git
git clone https://github.com/d-bryan/vulnfeed-sdk.git
git clone https://github.com/d-bryan/vulnfeed-client.git
git clone https://github.com/d-bryan/vulnfeed-charts.git
```

The server has to be v0.1.1 or later, because the client's compose file includes the server's and builds it from `../vulnfeed`. The SDK checkout is only needed to refresh the vendored copy in `vendor/`. Run the commands below from the `vulnfeed-client` directory.

### 1. Load the data into a host directory

The server serves only what has been ingested, so an empty directory means empty screens. vulnfeed's Makefile fills the directory without a running stack, and `make -C` runs it in `../vulnfeed` and leaves you here for the next steps. These six loads are the minimum that lights up every screen and every link between them, and each run adds to the same directory:

```sh
make -C ../vulnfeed export SYNC="cve --feed paloalto"                  # Palo Alto advisories
make -C ../vulnfeed export SYNC="cve --feed mitre"                     # the CVE Program's records
make -C ../vulnfeed export SYNC="oval --family debian --release 12"    # Debian 12 advisories
make -C ../vulnfeed export SYNC="oval --family alpine --release 3.24"  # Alpine 3.24
make -C ../vulnfeed export SYNC=msrc                                   # Microsoft
make -C ../vulnfeed export SYNC="cpe --feed nvd"                       # NVD CPE dictionary
```

The NVD CPE dictionary is the heavy part: it unpacks about 8.7 GiB into the ingest container's `/tmp`, so give the Podman machine room for it ([deploy README](https://github.com/d-bryan/vulnfeed/blob/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/deploy/README.md)). Or load every source in one go:

```sh
make -C ../vulnfeed export     # every source into ../vulnfeed/data
```

That downloads more than 3 GB and takes about 20 minutes. I chose the six for reasons that show up on screen:

- MITRE has a record for nearly every CVE ID. Without it, a CVE reached from OVAL or MSRC returns 404 in the CVE lookup.
- Debian names its advisories and Alpine names none, so the Alpine Advisories tab is always empty.
- Palo Alto's records carry CPE rows, which is what **CVEs by CPE** matches against. Try `cpe:/o:paloaltonetworks:pan-os`.

Sanity check: `../vulnfeed/data` now holds a `status/` directory and, for each item you loaded, a `CURRENT` file naming its live generation.

On Linux, `make export` maps the writer to your user and adds `:z` when SELinux is enforcing, and the stack's read-only bind reads that directory with no option of its own. The client README records the whole path working with Podman 6.2.1 on macOS 27 and with rootful and rootless Podman 6.2.1 on Fedora CoreOS 45 with SELinux enforcing, all on 2026-12-11, and Docker on Linux as not tested ([client README](https://github.com/d-bryan/vulnfeed-client/blob/516002f505f2b0c0223d134d905def56b2a65d0e/README.md#run-it)).

### 2. Point `VULNFEED_DATA` at it

Set `VULNFEED_DATA` to that directory as an absolute path. Set it in the shell, in a `.env` here, or in `../vulnfeed/deploy/.env`; that order wins.

```sh
echo "VULNFEED_DATA=$(cd ../vulnfeed/data && pwd)" >> .env
```

The variable is required. Without it, compose stops with a message naming it, rather than starting on an empty volume. A relative path resolves against `../vulnfeed/deploy`, not this repo, so use an absolute one. The directory must exist before `up`, and on macOS it must be somewhere the Podman machine shares, such as under your home directory.

Sanity check: the last line of `.env` is `VULNFEED_DATA=` followed by a path that starts with `/`.

### 3. Build and start the stack

```sh
podman compose up --build -d      # or: docker compose up --build -d
```

Then open `http://127.0.0.1:3000`.

Sanity check: `podman compose ps` lists `vulnfeed-client-web` and `vulnfeed-client-serve`. The first build takes a while, because the server image builds from `../vulnfeed`. The **Sources** screen shows `ok` for each feed you loaded, and everything else reads `never-loaded`.

Don't load data through this stack's own `ingest` service. It binds the same directory as the server and would write into your export. Rerun the `make -C ../vulnfeed export` commands from step 1 to refresh the data instead.

### 4. Stop it

```sh
podman compose down
```

That stops the stack and never touches the export, because the stack has no data volume of its own.

## What runs where

Both ways of running the client use the same project name, container names and loopback ports, so run one at a time. They are named so they can run beside the server's own compose stack without a clash.

| | The client's stacks | The server's own `deploy/compose.yaml` |
| --- | --- | --- |
| App | `127.0.0.1:3000` | none |
| API | `127.0.0.1:18080` | `127.0.0.1:8080` |
| Data | the `vfdata` volume (published images), or `VULNFEED_DATA`, read-only (from source) | the `vfdata` volume, or `VULNFEED_DATA` |

Both ports are on loopback only, because the server has no authentication. The client's container is an unprivileged nginx that serves the app and proxies `/v1` to the server, so the browser only ever talks to one origin. The server has no CORS, which is why the proxy exists. Port 3000 and port 18080 are also what [the full stack](/vulnfeed-docs/getting-started/full-stack/) forwards, so stop one before you start the other.

## When it breaks

- **Compose refuses to start the source build.** `VULNFEED_DATA` is not set, or the server is not checked out as `../vulnfeed`. The client's compose file includes the server's from that path.
- **Podman refuses a missing directory.** The data directory has to exist before `up`. Run step 1 first, and on macOS keep it under a path the Podman machine shares.
- **Every feed reads `never-loaded`.** Nothing is loaded yet, or `VULNFEED_DATA` was a relative path and compose bound `deploy/data` instead. Set an absolute one.
- **The page answers 421.** The client only answers to a `localhost`, `127.0.0.1` or `[::1]` `Host`, to keep the server's protection against DNS rebinding. Open it by one of those names.
- **A screen says nothing found.** That feed has not been loaded, or a 404 that means no result is showing as an empty state on purpose. Check **Sources**.

## Where to go next

The commands here come from [the client's README](https://github.com/d-bryan/vulnfeed-client/blob/516002f505f2b0c0223d134d905def56b2a65d0e/README.md#quick-start), which also lists every environment variable and the two ports. [The server's deploy README](https://github.com/d-bryan/vulnfeed/blob/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/deploy/README.md#export-to-a-host-directory) has the export notes, and its [demo data image section](https://github.com/d-bryan/vulnfeed/blob/4e8bc7d7e7e620e12bebbae5dc438c5bca67b50a/deploy/README.md#demo-data-image) says what the demo image holds. For how the app uses the SDK, read [the client page](/vulnfeed-docs/system/client/).
