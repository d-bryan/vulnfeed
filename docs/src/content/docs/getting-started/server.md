---
title: Run the server on its own
description: Start vulnfeed's compose stack, load two small feeds and query the API, with only the server checked out.
sidebar:
  order: 1
  label: Server only
---

The server runs alone with one compose file, two small loads and a few curl calls. There is no database server to set up and no `.env` file to write.

This is the smallest of the three paths. It is for anyone who wants to see the API answer real data. It is not for anyone who wants the browser app (that is [the client path](/vulnfeed-docs/getting-started/client/)) or the Kubernetes setup ([the full stack](/vulnfeed-docs/getting-started/full-stack/)).

## Prerequisites

- Podman or Docker with Compose. Docker users type `docker compose` where the commands below say `podman compose`.
- `curl`, plus network access for the feed downloads.
- mise is not needed here. Only [the full stack](/vulnfeed-docs/getting-started/full-stack/) uses it.

Clone the server. It is the only repo this path needs:

```sh
git clone https://github.com/d-bryan/vulnfeed.git
```

The other three are optional here. The client and full-stack paths expect all four in one directory, so clone `vulnfeed-sdk`, `vulnfeed-client` and `vulnfeed-charts` next to this one when you get to them.

Every command below runs from the `vulnfeed` directory.

## 1. Build and start the API

Every setting has a default, so nothing needs configuring first. `deploy/.env.example` lists the ones you can change.

```sh
podman compose -f deploy/compose.yaml up --build -d
curl http://127.0.0.1:8080/healthz   # {"status":"ok"}
```

Sanity check: the curl prints `{"status":"ok"}`. If it refuses the connection, wait a moment for the API to start and run it again. The API listens on `127.0.0.1:8080` only and has no authentication, so leave it on loopback. `/readyz` answers `{"status":"ready"}` once the server can read its data directory.

## 2. Load two small items

One CVE feed (Palo Alto, about 2 MB) and one OVAL release (Alpine 3.24). `ingest` is a one-shot container, the only one that can write the data, so it runs on demand and does not stay up.

```sh
podman compose -f deploy/compose.yaml run --rm ingest cve --feed paloalto
podman compose -f deploy/compose.yaml run --rm ingest oval --family alpine --release 3.24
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
podman compose -f deploy/compose.yaml down
```

The data stays in a volume. Add `-v` to delete it.

## Keeping the data on the host

Each item is one SQLite file under a single data directory, and a load swaps in a whole new file, so the server never reads half a load. Compose keeps that directory in the `vfdata` volume. If you would rather have it in a folder you can see, `make export` runs the same `ingest` through the same image but writes into a host directory (`./data` by default) and needs no running stack. Then `VULNFEED_DATA`, set to that directory as an absolute path, makes compose bind it in place of the volume, still read-only for the API. The client path uses exactly this.

```sh
make export                                  # ingest all into ./data
make export SYNC=msrc DEST=$HOME/vulnfeed-data     # one source, another directory
```

Use a `DEST` under your home directory: it has to be a path the Podman machine shares on macOS, and `make export` refuses one with spaces or a leading `~`. It works with Podman on macOS and does not yet on Linux, which the [deploy README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/deploy/README.md) explains in its export notes.

## When it breaks

- **The API answers but a feed shows `unavailable`.** Its download failed. The server logs it, keeps the feed's previous data and moves on, so run the same `ingest` command again.
- **A feed you want is `never-loaded`.** Nothing refreshes on a timer. Data changes only when `ingest` runs.
- **A bigger load stops with an out-of-memory kill.** The two loads above are small. For the large ones, give the Podman machine more memory and disk with `podman machine set --memory`.

## Where to go next

`make up` starts the same stack, `make sync` loads every enabled source and `make down` stops it. A full CVE ingest downloads about 3 GB and takes about 8 minutes. [The server's README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/README.md#quick-start) has the quick start these steps come from, and [its deploy README](https://github.com/d-bryan/vulnfeed/blob/bb5683e4eb6188c646920223042456a925c2616e/deploy/README.md) covers every source, the settings file and resource needs. For how the binary is put together, read [the server page](/vulnfeed-docs/system/server/).
