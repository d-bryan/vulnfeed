---
title: Run the React client against the server
description: One compose file starts the React demo, the server and PostgreSQL together, then six loads light up every screen.
sidebar:
  order: 2
  label: Server and client
---

The client has its own compose file, and that file includes the server's, so one command starts the browser app, the API and the database together. The server has to be checked out next to it, because the compose stack builds the server from that directory.

This path is for anyone who wants to click through every API call in a browser. If you only want curl, [the server path](/vulnfeed-docs/getting-started/server/) is smaller. If you want it on Kubernetes, that is [the full stack](/vulnfeed-docs/getting-started/full-stack/).

## Prerequisites

- Podman or Docker with Compose 2.20 or later. The client's compose file uses `include`, which older Compose versions do not have. Docker users type `docker compose` where the commands below say `podman compose`.
- `openssl`, plus network access for the feed downloads.
- Sibling checkouts of the server and the SDK next to the client. The SDK is only needed to refresh the vendored copy in `vendor/`, so the stack runs without touching it.
- mise is not needed to run the stack. It only pins pnpm for [developing the client](https://github.com/d-bryan/vulnfeed-client/blob/bcea6eb076560b82a65c5947797c841b9c934113/README.md#develop).

```sh
git clone https://github.com/d-bryan/vulnfeed.git
git clone https://github.com/d-bryan/vulnfeed-sdk.git
git clone https://github.com/d-bryan/vulnfeed-client.git
git clone https://github.com/d-bryan/vulnfeed-charts.git
```

That leaves four directories side by side, the layout every path in this section assumes. Run the commands below from the `vulnfeed-client` directory.

## 1. Give the server's database its passwords

The client's compose stack reuses the server's `deploy/.env`, so the file goes in the server's checkout, not in this one. These are the same three passwords as in [the server path](/vulnfeed-docs/getting-started/server/#1-set-the-database-passwords).

```sh
cat > ../vulnfeed/deploy/.env <<EOF
POSTGRES_PASSWORD=$(openssl rand -hex 24)
VULNFEED_INGEST_PASSWORD=$(openssl rand -hex 24)
VULNFEED_SERVE_PASSWORD=$(openssl rand -hex 24)
EOF
```

## 2. Build and start the stack

```sh
podman compose up --build -d      # or: docker compose up --build -d
```

Sanity check: `podman compose ps` lists `vulnfeed-client-web`, `vulnfeed-client-serve` and `vulnfeed-client-db`. The first build takes a while, because the server image builds from `../vulnfeed`.

## 3. Load the data

The server serves only what has been ingested, so an empty database means empty screens. Start with the smallest load, which takes seconds:

```sh
podman compose run --rm ingest cve --feed paloalto
```

Then open `http://127.0.0.1:3000`. The **Sources** screen shows each feed's state as it loads, and Palo Alto's records carry CPE rows, so **CVEs by CPE** has something to match. Try `cpe:/o:paloaltonetworks:pan-os`.

To light up every screen and every link between them, run the other five loads as well. The client's README gives the times from one run on a laptop, and they are not promises.

```sh
podman compose run --rm ingest cve --feed mitre
podman compose run --rm ingest oval --family debian --release 12
podman compose run --rm ingest oval --family alpine --release 3.24
podman compose run --rm ingest msrc
podman compose run --rm ingest cpe --feed nvd
```

The MITRE load is about 210 MB and about 9 minutes, and the NVD CPE dictionary is about 7 minutes. The Debian load is about 15 seconds and the rest take seconds. I chose these feeds for reasons that show up on screen:

- MITRE has a record for nearly every CVE ID. Without it, a CVE reached from OVAL or MSRC returns 404 in the CVE lookup.
- Debian names its advisories and Alpine names none, so the Alpine Advisories tab is always empty.

Sanity check: **Sources** shows `ok` for each feed you loaded. Then use the **Start the tour** link, which opens `CVE-2023-38545` (curl's SOCKS5 overflow) and leads on to its Debian 12 OVAL fixes and its MSRC record.

## 4. Stop it

```sh
podman compose down
```

That stops the stack and keeps the data. `down -v` also deletes this stack's data volume, `vulnfeed-client_pgdata`, and never touches the server's own.

## What runs where

This stack is named so it can run beside the server's own compose stack. It does not clash with it.

| | This stack | The server's own `deploy/compose.yaml` |
| --- | --- | --- |
| App | `127.0.0.1:3000` | none |
| API | `127.0.0.1:18080` | `127.0.0.1:8080` |
| Data volume | `vulnfeed-client_pgdata` | `vulnfeed-local_pgdata` |

Both ports are on loopback only, because the server has no authentication. The client's container is an unprivileged nginx that serves the app and proxies `/v1` to the server, so the browser only ever talks to one origin. The server has no CORS, which is why the proxy exists. Port 3000 and port 18080 are also what [the full stack](/vulnfeed-docs/getting-started/full-stack/) forwards, so stop one before you start the other.

## When it breaks

- **Compose refuses to start.** `../vulnfeed/deploy/.env` is missing, or the server is not checked out as `../vulnfeed`. The client's compose file includes the server's from that path.
- **The page answers 421.** The client only answers to a `localhost`, `127.0.0.1` or `[::1]` `Host`, to keep the server's protection against DNS rebinding. Open it by one of those names.
- **A screen says nothing found.** That feed has not been loaded, or a 404 that means no result is showing as an empty state on purpose. Check **Sources**.

## Where to go next

The commands here come from [the client's README](https://github.com/d-bryan/vulnfeed-client/blob/bcea6eb076560b82a65c5947797c841b9c934113/README.md#run-it), which also lists every environment variable and the two ports. For how the app uses the SDK, read [the client page](/vulnfeed-docs/system/client/).
