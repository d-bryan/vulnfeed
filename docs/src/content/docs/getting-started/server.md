---
title: Run the server on its own
description: Start vulnfeed's compose stack, load two small feeds and query the API in a few minutes, with nothing else checked out.
sidebar:
  order: 1
  label: Server only
---

The server runs alone with one compose file, two small loads and a few curl calls. On an 8-CPU Podman machine with the images already built, the stack was up in about 8 seconds and each load took about 3 seconds. A first build from scratch takes longer, and I did not time it.

This is the smallest of the three paths. It is for anyone who wants to see the API answer real data. It is not for anyone who wants the browser app (that is [the client path](/vulnfeed-docs/getting-started/client/)) or the Kubernetes setup ([the full stack](/vulnfeed-docs/getting-started/full-stack/)).

## Prerequisites

- Podman or Docker with Compose. Docker users type `docker compose` where the commands below say `podman compose`.
- `openssl` and `curl`, plus network access for the feed downloads.
- mise is not needed here. Only [the full stack](/vulnfeed-docs/getting-started/full-stack/) uses it.

Clone the server. The other repos can wait until a later path needs them, but if you plan to run all three paths, put the four in one directory now:

```sh
git clone git@github.com:d-bryan/vulnfeed.git
git clone git@github.com:d-bryan/vulnfeed-sdk.git
git clone git@github.com:d-bryan/vulnfeed-client.git
git clone git@github.com:d-bryan/vulnfeed-charts.git
```

Every command below runs from the `vulnfeed` directory.

## 1. Set the database passwords

Compose refuses to start while a password is missing. `deploy/.env.example` lists every other setting, and the rest have defaults, so three passwords are enough.

```sh
cat > deploy/.env <<EOF
POSTGRES_PASSWORD=$(openssl rand -hex 24)
VULNFEED_INGEST_PASSWORD=$(openssl rand -hex 24)
VULNFEED_SERVE_PASSWORD=$(openssl rand -hex 24)
EOF
```

Three passwords because the database has three users: a superuser that only the first-run init script uses, an ingest role that writes, and a read-only serve role.

## 2. Start PostgreSQL and the API

```sh
podman compose -f deploy/compose.yaml up --build -d
curl http://127.0.0.1:8080/healthz   # {"status":"ok"}
```

Sanity check: the curl prints `{"status":"ok"}` with status 200. The API listens on `127.0.0.1:8080` only and has no authentication, so leave it on loopback.

## 3. Load two small items

One CVE feed (Palo Alto, about 2 MB) and one OVAL release (Alpine 3.24). `ingest` is a one-shot container that holds the only write credentials, so it runs on demand and does not stay up.

```sh
podman compose -f deploy/compose.yaml run --rm ingest cve --feed paloalto
podman compose -f deploy/compose.yaml run --rm ingest oval --family alpine --release 3.24
```

Sanity check: each run ends with an `item loaded` log line. The Palo Alto load prints a few `Failed to interpret affected version` warnings first. They come from the upstream parser, and the load still succeeds.

## 4. Query them

```sh
curl http://127.0.0.1:8080/v1/sources
curl http://127.0.0.1:8080/v1/cves/CVE-2024-3400
curl -H 'Content-Type: application/json' -d '{"cveIds":["CVE-2024-3400"]}' \
     http://127.0.0.1:8080/v1/cves/batch
curl http://127.0.0.1:8080/v1/oval/alpine/3.24/packages/openssl
```

Sanity check: `/v1/sources` reports `paloalto` as `ok` and every feed you did not load as `never-loaded`. That is the server saying what it holds, so an empty answer from another feed is expected.

## 5. Stop it

```sh
podman compose -f deploy/compose.yaml down
```

The data stays in a volume. Add `-v` to delete it.

## When it breaks

- **Compose says a password is missing.** `deploy/.env` was written somewhere else. The commands run from the repository root.
- **A feed shows `unavailable`.** Its download failed. The server logs it, keeps the feed's previous data and moves on, so run the same `ingest` command again.
- **A feed you want is `never-loaded`.** Nothing refreshes on a timer. Data changes only when `ingest` runs.

## Where to go next

With `deploy/.env` in place, `make up` starts the same stack, `make sync` loads every enabled source and `make down` stops it. A full CVE ingest downloads about 3 GB and takes about 20 minutes. [The server's README](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/README.md#quick-start) has the quick start these steps come from, and [its deploy README](https://github.com/d-bryan/vulnfeed/blob/efc64b598de8c5bff0836d06195494d6bfb46018/deploy/README.md) covers every source, the settings file and resource needs. For how the binary is put together, read [the server page](/vulnfeed-docs/system/server/).
