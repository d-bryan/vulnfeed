# The full stack with Compose

The vulnfeed client ([`web/`](../../web)) and the vulnfeed server ([`server/`](../../server)) as one Compose stack, either from the published images or built from this repository. Run the commands below from the repository root.

| File                                                       | What it is                                                                                    |
| ---------------------------------------------------------- | --------------------------------------------------------------------------------------------- |
| [`compose.published.yaml`](compose.published.yaml)         | The published images of the client, `vulnfeed` and `vulnfeed-ingest` (by the release's tag), and the demo data image (by digest) |
| [`compose.yaml`](compose.yaml)                             | The client and the server built from `web/` and `server/`; includes the server's own compose |
| [`compose.vulnfeed.yaml`](compose.vulnfeed.yaml)           | Merged over the server's compose file by `compose.yaml`: this stack's names, port and data    |
| [`.env.example`](.env.example)                             | The settings you can change; copy it to `.env` here                                           |

`make -C deploy compose-drift` checks that `compose.published.yaml` keeps the hardening of the server's compose files and of `compose.yaml`. For the Kubernetes install, see the charts in [`deploy/`](..).

## From published images

No clone and no build: [`compose.published.yaml`](compose.published.yaml) runs the published images of the client (`ghcr.io/d-bryan/vulnfeed-client`) and the server (`vulnfeed` and `vulnfeed-ingest`), all at the repository's version, for `linux/amd64` and `linux/arm64`. You need Podman or Docker with Compose 2.20 or later, and network access. Docker users type `docker compose` where these say `podman compose`.

1. Download the compose file into an empty directory and start the app and the API:

   ```sh
   mkdir vulnfeed-client && cd vulnfeed-client
   curl -fsSLO https://raw.githubusercontent.com/d-bryan/vulnfeed/master/deploy/compose/compose.published.yaml
   podman compose -f compose.published.yaml up -d
   ```

2. Load one CVE feed (Palo Alto, about 2 MB) and one OVAL release (Alpine 3.24):

   ```sh
   podman compose -f compose.published.yaml run --rm ingest cve --feed paloalto
   podman compose -f compose.published.yaml run --rm ingest oval --family alpine --release 3.24
   ```

3. Open <http://127.0.0.1:3000>. **Sources** lists both feeds as `ok`.

With only those two loaded, the CVE screens show Palo Alto's records, **CVEs by CPE** matches `cpe:/o:paloaltonetworks:pan-os`, and OVAL shows Alpine 3.24. CPE **Browse** and **Search** are empty (no CPE dictionary), and so are MSRC and Debian's OVAL, so the tour from `CVE-2023-38545` stops after its Palo Alto record. [Load the data](#load-the-data) lists the six loads that fill every screen; each one runs here as `run --rm ingest <source>`, for example `run --rm ingest cve --feed mitre`.

Or skip step 2 and start on a new volume with vulnfeed's demo data image, about 1 GB to pull and 2.7 GB on disk:

```sh
podman compose -f compose.published.yaml --profile demo up -d
```

It holds those six loads except Palo Alto, whose terms don't allow redistributing its data ([`DATA-SOURCES.md`](../../server/DATA-SOURCES.md) lists each feed's terms), so every screen fills except **CVE → Advisories** and the PAN-OS example of **CVEs by CPE**. Its files are root-owned, so `ingest` can't add feeds to that volume.

`podman compose -f compose.published.yaml down` stops the stack; the data stays in the `vfdata` volume, and `-v` deletes it. This stack uses the same container names and loopback ports (3000 and 18080) as the one built from source below, so run one at a time.

Checked 2026-12-11 with Podman 6.2.1 (Compose 5.6.1) on an Apple silicon Mac, with the published images (the server's already pulled, the client's pulled on `up`): about 2 s from `up` to an answering app, under 2 s for each load in step 2, and 3 s for the demo profile to fill its volume and start.

## From source

You need Podman or Docker with Compose 2.20 or later. The server is the repository's [`server/`](../../server) directory and the client is [`web/`](../../web); the stack builds both from the checkout you are in. The client image builds with the repository root as its context and [`web/Dockerfile`](../../web/Dockerfile) (`web/Dockerfile.dockerignore` keeps the rest of the repository out of it).

1. Export vulnfeed's data to a host directory ([Load the data](#load-the-data)). vulnfeed stores it as SQLite files; `make -C server export` fills `server/data`.

2. Point `VULNFEED_DATA` at that directory, as an absolute path. Set it in the shell, in `deploy/compose/.env`, or in `server/deploy/.env`; that order wins.

   ```sh
   echo "VULNFEED_DATA=$(cd server/data && pwd)" >> deploy/compose/.env
   ```

3. Build and start the client and the server, then open <http://127.0.0.1:3000>:

   ```sh
   podman compose -f deploy/compose/compose.yaml up --build -d      # or: docker compose ...
   ```

`VULNFEED_DATA` is required. Without it, compose stops with a message naming it, rather than starting on an empty volume. A relative path resolves against `server/deploy`, not this directory, so use an absolute one. The directory must exist before `up`. On macOS it must be somewhere the Podman machine shares, such as under your home directory.

On Linux, `make -C server export` maps the writer to your user and adds `:z` when SELinux is enforcing; the server's [export notes](../../server/deploy/README.md#export-to-a-host-directory) explain how. `:z` labels the directory for shared container use, so this stack's read-only bind reads it with no option of its own. Results (`make export SYNC="cve --feed paloalto"` into a new directory, then `up --build -d`: the app answered on port 3000, and `/v1/sources` and `/v1/cves/CVE-2024-3400`, through the client's nginx, returned the Palo Alto data):

- **Podman 6.2.1 on macOS 27 (Apple silicon), `applehv` machine:** works (2026-12-11, and again 2026-12-13 from this layout: `podman compose -f deploy/compose/compose.yaml up --build -d` built both images, and `/` and `/v1/sources` answered on port 3000. The bound data was a scratch export (Palo Alto and Alpine 3.23 OVAL) copied out of `localhost/vulnfeed-data:0.1.3` with `podman cp`, not a `make -C server export` directory).
- **Rootful Podman 6.2.1, Fedora CoreOS 45 (aarch64), SELinux enforcing:** works (2026-12-11).
- **Rootless Podman 6.2.1, Fedora CoreOS 45 (aarch64), SELinux enforcing:** works (2026-12-11). `make export` adds the server's `deploy/compose.rootless.yaml`; this stack needs nothing extra.
- **Docker on Linux:** not tested.

The Linux runs used the commands `make export` composes, not `make` itself, sent from macOS to the Podman sockets of a Fedora CoreOS VM through Docker Compose 5.6.1: the VM has no `make` and no compose provider. A directory filled some other way, such as by a host `vulnfeed ingest`, has no container label, and reading it under SELinux is unverified.

[`compose.yaml`](compose.yaml) includes the server's own `server/deploy/compose.yaml`, so the hardening and ingest service are exactly the server's. [`compose.vulnfeed.yaml`](compose.vulnfeed.yaml) is merged over it so that this stack can run next to the server's own:

|                 | This stack                                     | The server's own `server/deploy/compose.yaml` |
| --------------- | ---------------------------------------------- | --------------------------------------------- |
| Compose project | `vulnfeed-client`                              | `vulnfeed-local`                              |
| Containers      | `vulnfeed-client-web`, `-serve`, `-ingest`     | `vulnfeed-serve`, `vulnfeed-ingest`           |
| App             | `127.0.0.1:3000` (`VULNFEED_CLIENT_PORT`)      | —                                             |
| API             | `127.0.0.1:18080` (`VULNFEED_CLIENT_API_PORT`) | `127.0.0.1:8080`                              |
| Data            | `VULNFEED_DATA`, read-only                     | the `vfdata` volume, or `VULNFEED_DATA`       |

Set the two ports in `deploy/compose/.env` (see [`.env.example`](.env.example)) or in the shell. Both ports are bound to loopback only; vulnfeed has no authentication. The stack has no data volume of its own: `podman compose -f deploy/compose/compose.yaml down` stops it and never touches the export.

The client container is an unprivileged nginx; its settings are in [`web/README.md`](../../web/README.md#container).

## Load the data

vulnfeed serves only what has been ingested, and this stack serves the export in `VULNFEED_DATA`. Load it with the server's Makefile, which needs no running stack:

```sh
make -C server export     # every source into server/data
```

That downloads more than 3 GB and takes about 20 minutes; the server's [deploy README](../../server/deploy/README.md#export-to-a-host-directory) has the figures and every source. These six loads are the minimum that lights up every screen and every link between them. Each run adds to the same directory:

```sh
make -C server export SYNC="cve --feed paloalto"                  # Palo Alto advisories
make -C server export SYNC="cve --feed mitre"                     # the CVE Program's records
make -C server export SYNC="oval --family debian --release 12"    # Debian 12 advisories
make -C server export SYNC="oval --family alpine --release 3.24"  # Alpine 3.24
make -C server export SYNC=msrc                                   # Microsoft
make -C server export SYNC="cpe --feed nvd"                       # NVD CPE dictionary
```

Rerun them to refresh the data; **Sources** shows each feed's state. Don't load data through this stack's `ingest` service: it binds the same directory and would write into your export.

Why these feeds:

- MITRE has a record for nearly every CVE ID. Without it, CVEs reached from OVAL or MSRC would return 404 in CVE lookup.
- Debian names advisories (DSA-…). Alpine names none, so its Advisories tab is always empty.
- Palo Alto's records carry CPE rows, which is what **CVEs by CPE** matches against. Try `cpe:/o:paloaltonetworks:pan-os`.
