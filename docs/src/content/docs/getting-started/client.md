---
title: Run the React client against the server
description: Export the server's data to a host directory, point one variable at it, and one compose file starts the React demo and the server together.
sidebar:
  order: 2
  label: Server and client
---

The client has its own compose file, and that file includes the server's, so one command starts the browser app and the API together. There is no database container. The server reads a data directory that you fill first with the server's own `make export`, and the stack binds it read-only. The server has to be checked out next to the client, because the compose stack builds the server from that directory.

This path is for anyone who wants to click through every API call in a browser. If you only want curl, [the server path](/vulnfeed-docs/getting-started/server/) is smaller. If you want it on Kubernetes, that is [the full stack](/vulnfeed-docs/getting-started/full-stack/).

## Prerequisites

- Podman or Docker with Compose 2.20 or later. The client's compose file uses `include`, which older Compose versions do not have. Docker users type `docker compose` where the commands below say `podman compose`.
- `make`, plus network access for the feed downloads.
- A checkout of the server, v0.1.1 or later, next to the client. The SDK checkout is optional: it is only needed to refresh the vendored copy in `vendor/`, and the stack runs without it.
- mise is not needed to run the stack. It only pins pnpm for [developing the client](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#develop).

```sh
git clone https://github.com/d-bryan/vulnfeed.git
git clone https://github.com/d-bryan/vulnfeed-sdk.git
git clone https://github.com/d-bryan/vulnfeed-client.git
git clone https://github.com/d-bryan/vulnfeed-charts.git
```

That leaves four directories side by side, the layout this path and the full stack assume. Run the commands below from the `vulnfeed-client` directory.

## 1. Load the data into a host directory

The server serves only what has been ingested, so an empty directory means empty screens. vulnfeed's Makefile fills the directory without a running stack, and `make -C` runs it in `../vulnfeed` and leaves you here for the next steps. Start with the smallest load, Palo Alto's advisories:

```sh
make -C ../vulnfeed export SYNC="cve --feed paloalto"                  # Palo Alto advisories
```

To light up every screen and every link between them, run the other five scoped loads as well. Each run adds to the same directory. The NVD CPE dictionary is the heavy part of the six loads: it unpacks about 8.7 GiB into the ingest container's `/tmp`, so give the Podman machine room for it ([deploy README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/deploy/README.md)).

```sh
make -C ../vulnfeed export SYNC="cve --feed mitre"                     # the CVE Program's records
make -C ../vulnfeed export SYNC="oval --family debian --release 12"    # Debian 12 advisories
make -C ../vulnfeed export SYNC="oval --family alpine --release 3.24"  # Alpine 3.24
make -C ../vulnfeed export SYNC=msrc                                   # Microsoft
make -C ../vulnfeed export SYNC="cpe --feed nvd"                       # NVD CPE dictionary
```

Or load every source in one go:

```sh
make -C ../vulnfeed export     # every source into ../vulnfeed/data
```

That downloads more than 3 GB and takes about 20 minutes. I chose these six for reasons that show up on screen:

- MITRE has a record for nearly every CVE ID. Without it, a CVE reached from OVAL or MSRC returns 404 in the CVE lookup.
- Debian names its advisories and Alpine names none, so the Alpine Advisories tab is always empty.
- Palo Alto's records carry CPE rows, which is what **CVEs by CPE** matches against. Try `cpe:/o:paloaltonetworks:pan-os`.

Sanity check: `../vulnfeed/data` now holds a `status/` directory and, for each item you loaded, a `CURRENT` file naming its live generation.

### On Linux

This setup is verified with Podman on macOS. On Linux, `make export` cannot write its directory yet, because the ingest image writes as UID 65532 and your user owns the directory. Fill the directory with a host `bin/vulnfeed ingest` instead, from the `vulnfeed` directory, which writes `./data` by default. `make build` needs Go 1.27 or later ([README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/README.md)). Reading that directory from the client stack on Linux is unverified: I have not run it there.

```sh
cd ../vulnfeed
make build
bin/vulnfeed ingest cve --feed paloalto
```

## 2. Point `VULNFEED_DATA` at it

Set `VULNFEED_DATA` to that directory as an absolute path. Set it in the shell, in a `.env` here, or in `../vulnfeed/deploy/.env`; that order wins.

```sh
echo "VULNFEED_DATA=$(cd ../vulnfeed/data && pwd)" >> .env
```

The variable is required. Without it, compose stops with a message naming it, rather than starting on an empty volume. A relative path resolves against `../vulnfeed/deploy`, not this repo, so use an absolute one. The directory must exist before `up`, and on macOS it must be somewhere the Podman machine shares, such as under your home directory.

Sanity check: the last line of `.env` is `VULNFEED_DATA=` followed by a path that starts with `/`.

## 3. Build and start the stack

```sh
podman compose up --build -d      # or: docker compose up --build -d
```

Then open `http://127.0.0.1:3000`.

Sanity check: `podman compose ps` lists `vulnfeed-client-web` and `vulnfeed-client-serve`. The first build takes a while, because the server image builds from `../vulnfeed`. The **Sources** screen shows `ok` for each feed you loaded, and everything else reads `never-loaded`. Use the **Start the tour** link, which opens `CVE-2023-38545` (curl's SOCKS5 overflow) and leads on to its Debian 12 OVAL fixes and its MSRC record.

Don't load data through this stack's own `ingest` service. It binds the same directory as the server and would write into your export. Rerun the `make -C ../vulnfeed export` commands from step 1 to refresh the data instead.

## 4. Stop it

```sh
podman compose down
```

That stops the stack and never touches the export, because the stack has no data volume of its own.

## What runs where

This stack is named so it can run beside the server's own compose stack. It does not clash with it.

| | This stack | The server's own `deploy/compose.yaml` |
| --- | --- | --- |
| App | `127.0.0.1:3000` | none |
| API | `127.0.0.1:18080` | `127.0.0.1:8080` |
| Data | `VULNFEED_DATA`, read-only | the `vfdata` volume, or `VULNFEED_DATA` |

Both ports are on loopback only, because the server has no authentication. The client's container is an unprivileged nginx that serves the app and proxies `/v1` to the server, so the browser only ever talks to one origin. The server has no CORS, which is why the proxy exists. Port 3000 and port 18080 are also what [the full stack](/vulnfeed-docs/getting-started/full-stack/) forwards, so stop one before you start the other.

## When it breaks

- **Compose refuses to start.** `VULNFEED_DATA` is not set, or the server is not checked out as `../vulnfeed`. The client's compose file includes the server's from that path.
- **Podman refuses a missing directory.** The data directory has to exist before `up`. Run step 1 first, and on macOS keep it under a path the Podman machine shares.
- **Every feed reads `never-loaded`.** The directory is empty, or `VULNFEED_DATA` was a relative path and compose bound `deploy/data` instead. Set an absolute one.
- **The page answers 421.** The client only answers to a `localhost`, `127.0.0.1` or `[::1]` `Host`, to keep the server's protection against DNS rebinding. Open it by one of those names.
- **A screen says nothing found.** That feed has not been loaded, or a 404 that means no result is showing as an empty state on purpose. Check **Sources**.

## Where to go next

The commands here come from [the client's README](https://github.com/d-bryan/vulnfeed-client/blob/a4a29c131e6871932bbfe35ddf0f383ed820fc58/README.md#run-it), which also lists every environment variable and the two ports. [The server's deploy README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/deploy/README.md#export-to-a-host-directory) has the export notes. For how the app uses the SDK, read [the client page](/vulnfeed-docs/system/client/).
