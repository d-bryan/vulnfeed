# vulnfeed

[![ci](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml?query=branch%3Amaster)
[![release](https://img.shields.io/github/v/release/d-bryan/vulnfeed?filter=v*&sort=semver)](https://github.com/d-bryan/vulnfeed/releases)
[![license](https://img.shields.io/github/license/d-bryan/vulnfeed)](LICENSE)

vulnfeed serves CVE, CPE, OVAL and MSRC data from one self-hosted binary, through one versioned API. I built it because that data is spread across NVD, vendor advisories, distribution OVAL feeds and Microsoft's update guide, each in its own format, and every tool that needs it ends up writing its own fetchers. Here the fetching and parsing happen once, and clients get one contract (OpenAPI 3.1 and 3.0.3) with [SDKs generated from it in five languages](../sdk).

Under the hood it collects the data into SQLite files under one data directory (`storage.dir`). It embeds the [vulsio](https://github.com/vulsio) dictionaries as libraries, so the data is fetched and parsed by the same code the vuls scanner relies on, while the API, the storage layout and the contract are its own.

- **CVE**: NVD, VulnCheck, EUVD, Cisco, Palo Alto, MITRE, Fortinet and JVN, through [go-cve-dictionary](https://github.com/vulsio/go-cve-dictionary).
- **CPE**: the NVD, vuls and JVN CPE dictionaries, with vendor/product listing and title search, through [go-cpe-dictionary](https://github.com/vulsio/go-cpe-dictionary).
- **OVAL**: distribution advisories for Debian, Ubuntu, Alpine, RHEL, Oracle Linux, Amazon Linux, Fedora, SUSE Linux Enterprise and openSUSE Leap (18 releases by default), looked up by package, CVE or advisory, through [goval-dictionary](https://github.com/vulsio/goval-dictionary).
- **MSRC**: Microsoft's security updates and KB supersedence, from [windows-vuln-feed](https://github.com/vulsio/windows-vuln-feed).

This server is one component of the vulnfeed monorepo, alongside the [generated SDKs](../sdk), a [React demo client](../web), the [deployment files and Helm chart](../deploy) and the [docs site source](../docs); how they fit together is in [`../docs`](../docs).

## How it works

```mermaid
flowchart LR
    up["Upstream feeds<br/>(GHCR, vendor sites, GitHub)"] --> ingest["vulnfeed ingest<br/>one-shot, the only writer"]
    ingest --> files[("storage.dir<br/>SQLite files: cve, cpe, oval, msrc")]
    files --> serve["vulnfeed serve<br/>read-only"]
    serve --> clients["HTTP clients"]
    spec["vulnfeed spec"] --> oas["api/openapi.yaml<br/>api/openapi-3.0.yaml"]
    oas --> sdks["Generated SDKs<br/>(separate repository)"]
```

The binary has four commands:

- `ingest` downloads and loads one source, or all of them. Each feed (`cve`, `cpe`), configured release (`oval`) or source (`msrc`) is its own SQLite file under `storage.dir`, replaced whole by each load, so a reader never sees half a load. A feed that fails is logged, marked `unavailable` and skipped, and its previous data is kept. Data changes only when `ingest` runs; nothing refreshes on a timer.
- `serve` answers the API. It opens `storage.dir` read-only, needs no database server, and never writes.
- `spec` writes the OpenAPI documents (3.1 and 3.0.3) that the API is generated from. The committed files in [`api/`](api/) are the contract; client SDKs are generated from the 3.0.3 file.
- `version` prints, as one JSON line, the build's version and commit (stamped by Go from git) and the versions of the four embedded dictionaries.

The long lists (CVE IDs, CPEs, advisories, OVAL package matches) are cursor-paginated, the responses are vulnfeed's own versioned types (not the upstream database models), errors are RFC 9457 problem details, and `GET /v1/sources` reports each feed's state (`ok`, `stale`, `unavailable`, `never-loaded` or `disabled`) and the upstream version it was loaded with.

## Quick start

You need Podman or Docker with Compose, and network access for the downloads. Docker users type `docker compose` where these say `podman compose`. Every setting has a default, and the API is published on `127.0.0.1:8080` only: it has no authentication ([Security](#security)).

### From the published images

No clone and no build: one compose file runs the released images, `ghcr.io/d-bryan/vulnfeed` and `ghcr.io/d-bryan/vulnfeed-ingest` (the tag is the repository's version, for `linux/amd64` and `linux/arm64`).

1. Download the compose file into an empty directory and start the API:

   ```sh
   mkdir vulnfeed && cd vulnfeed
   curl -fsSLO https://raw.githubusercontent.com/d-bryan/vulnfeed/master/server/deploy/compose.published.yaml
   podman compose -f compose.published.yaml up -d
   curl http://127.0.0.1:8080/healthz   # {"status":"ok"}
   ```

2. Load two small items, one CVE feed (Palo Alto, about 2 MB) and one OVAL release (Alpine 3.24):

   ```sh
   podman compose -f compose.published.yaml run --rm ingest cve --feed paloalto
   podman compose -f compose.published.yaml run --rm ingest oval --family alpine --release 3.24
   ```

3. Query them:

   ```sh
   curl http://127.0.0.1:8080/v1/sources
   curl http://127.0.0.1:8080/v1/cves/CVE-2024-3400
   curl -H 'Content-Type: application/json' -d '{"cveIds":["CVE-2024-3400"]}' \
        http://127.0.0.1:8080/v1/cves/batch
   curl http://127.0.0.1:8080/v1/oval/alpine/3.24/packages/openssl
   ```

4. Stop it. The data stays in a volume; add `-v` to delete it.

   ```sh
   podman compose -f compose.published.yaml down
   ```

Measured 2026-12-10 with Podman 6.2.1 (Compose 5.6.1) on an Apple silicon Mac: 5 s from `up` to the first CVE record with the images already pulled (2 s to a healthy API, 3 s for the Palo Alto ingest), plus 2.7 s to pull both images into an empty store (rootless Podman on a Fedora CoreOS 45 VM on the same machine). Both depend on your network; the images are 24 MB (`vulnfeed`) and 239 MB (`vulnfeed-ingest`).

### From source

The same steps with images built from a checkout, run from the `server/` directory:

```sh
git clone https://github.com/d-bryan/vulnfeed.git && cd vulnfeed/server
podman compose -f deploy/compose.yaml up --build -d
curl http://127.0.0.1:8080/healthz   # {"status":"ok"}
podman compose -f deploy/compose.yaml run --rm ingest cve --feed paloalto
podman compose -f deploy/compose.yaml run --rm ingest oval --family alpine --release 3.24
podman compose -f deploy/compose.yaml down
```

`deploy/compose.yaml` mounts `deploy/config.yaml` as the settings file, and `deploy/.env.example` lists the variables you can change. `make up` builds the images and starts the API, `make sync` loads every enabled source from its feeds (`ingest all`), and `make down` stops the stack. A full CVE ingest downloads about 3 GB and takes about 8 minutes (476 s, measured 2026-12-05); [`deploy/README.md`](deploy/README.md) covers every source, the settings file, feed switches, exit codes, resource needs and running the binary without compose. Upgrading from a release that kept data in PostgreSQL: read [Upgrading from PostgreSQL](deploy/README.md#upgrading-from-postgresql) first.

## API

| Method | Path | Operation |
| --- | --- | --- |
| GET | `/healthz`, `/readyz` | `health`, `ready` |
| GET | `/v1/sources` | `listSources` |
| GET | `/v1/cves/{cveId}` | `getCve` |
| POST | `/v1/cves/batch` | `getCvesBatch` |
| GET | `/v1/cves/ids` | `listCveIds` |
| GET | `/v1/cves/by-cpe` | `listCvesByCpe` |
| GET | `/v1/cves/advisories/{feed}` | `listCveAdvisories` |
| GET | `/v1/cpes/vendor-products` | `listCpeVendorProducts` |
| GET | `/v1/cpes/{vendor}/{product}` | `listCpes` |
| GET | `/v1/cpes/search` | `searchCpes` |
| GET | `/v1/oval/{family}/{release}/packages/{name}` | `listOvalByPackage` |
| GET | `/v1/oval/{family}/{release}/cves/{cveId}` | `listOvalByCve` |
| GET | `/v1/oval/{family}/{release}/advisories` | `listOvalAdvisories` |
| GET | `/v1/msrc/vulnerabilities/{cveId}` | `getMsrcVulnerability` |
| GET | `/v1/msrc/kbs/{kbId}/supersedence` | `getKbSupersedence` |

The full contract, with parameters, page sizes and response types, is [`api/openapi.yaml`](api/openapi.yaml) (OpenAPI 3.1) and [`api/openapi-3.0.yaml`](api/openapi-3.0.yaml) (3.0.3).

[`examples/`](examples/README.md) has five small bash, curl and jq scripts that use the API for a task: whether the data is fit to use, everything about one CVE, the CVEs matching an inventory of CPEs, a package's fixed versions on a distribution release, and whether given Windows KBs include a CVE's fix.

## Security

- **The API has no authentication.** It is meant for one machine or a trusted network. `serve` listens on `127.0.0.1` by default and compose publishes it on `127.0.0.1` only; both are settings, changed only on purpose ([ADR-008](docs/architecture/adr/ADR-008-no-auth-mvp-loopback-default.md)).
- `serve` answers 421 to any `Host` header that is not `localhost`, an IP address or a name listed in `server.allowed_hosts`, so a web page cannot reach it through a DNS name it controls.
- `serve` mounts `storage.dir` read-only and opens every data file read-only and immutable; only `ingest` writes.
- Both containers run as a non-root user with every Linux capability dropped and `no-new-privileges`. The API image is distroless, with no shell, and its root filesystem is read-only.
- Upstream data is treated as untrusted input: a download that stalls fails its feed instead of hanging, archive entries must stay inside their target directory, the MSRC files are size-capped and checked record by record, and the `git` that the upstream fetchers run ignores system and global configuration, with hooks and fsmonitor turned off.

## Development

Go 1.27 or later (the toolchain is pinned in `go.mod`). Every tool is pinned in its own module file under [`tools/`](tools/README.md) and run through `go tool`; images are pinned by digest, except this repository's own, named by the release's tag.

Run `mise trust && mise install` once in the checkout before any `make` target: `mise.toml` pins Go 1.27.5, the version in `go.mod`'s toolchain line, and with mise activated in your shell (or through `mise exec -- make check`) that Go is the one the build uses, whatever the host's package manager has installed.

```sh
make build              # bin/vulnfeed, reporting the snapshot version (scripts/snapshot-version.sh)
make test               # unit tests with the race detector
make test-integration   # the unit tests with the integration build tag
make lint               # golangci-lint
make spec               # regenerate api/
make check              # lint, tests, a stale api/, go mod tidy, the history secret scan
make e2e                # bring up the compose deployment and check it end to end
make licences           # the licence of every linked module, into build/licences
```

### Releases

The server is released with the rest of the repository: one version, one tag `vX.Y.Z` (the root `CONTRIBUTING.md` has the steps). The release publishes the `serve` and `ingest` images, for `linux/amd64` and `linux/arm64`, to `ghcr.io/<owner>/vulnfeed` and `ghcr.io/<owner>/vulnfeed-ingest` (tag `X.Y.Z`, never `latest`), and attaches the archives below to the GitHub release. The server's last release before this form is `v0.1.3`, which has the same tag form; the SDK, web client and charts had their own tags before 0.4.0, and the server had none of the `server/vX.Y.Z` form. The server is installed from the archives or the images: `go install` of a release by version does not work, because Go would need a `server/vX.Y.Z` tag. CI runs lint, the unit tests, the contract diff, the breaking-change check and the secret scan, and never starts a database; see [`CONTRIBUTING.md`](CONTRIBUTING.md). To build the archives locally:

```sh
make package            # at the repository root: every archive, chart and checksums.txt of a release into dist/; nothing is published
cd dist && shasum -a 256 -c checksums.txt
```

GoReleaser builds `vulnfeed` with CGO off for Linux, Windows and macOS on amd64 and arm64 (`.goreleaser.yaml` at the root): a `tar.gz` per target (`zip` for Windows) holding the binary, `LICENSE`, `README.md` and the third-party licences, and a SHA-256 `checksums.txt`. Linux is the supported and tested runtime, the one the images and the compose deployment use; the Windows and macOS builds compile but are not tested beyond `version`. `vulnfeed version` always reports a SemVer in its `version` field, set at link time (`-ldflags -X`) because Go stamps a module version only when `go.mod` is at the repository root, which it no longer is: exactly `X.Y.Z` in a release archive and a release image, and `<next patch>-snapshot+<12-character revision>` (with `.dirty` after the revision for a modified tree, from `scripts/snapshot-version.sh`) in anything built here: `make build`, `make image`, `make package`. A plain `go build` or `go run` reports `0.0.0-snapshot+<revision>`. The `revision` field is the full commit.

## Design

The design is written down before the code:

- [`docs/architecture/`](docs/architecture/README.md): problem statement, requirements, quality attributes, domain model, architecture, roadmap, validation plan and open questions.
- [`docs/architecture/adr/`](docs/architecture/adr/): the architecture decisions, from embedding the upstreams as libraries (ADR-001) to the loopback default (ADR-008) and the service's own SQLite storage (ADR-009).
- [`docs/superpowers/`](docs/superpowers/): the design spec (`specs/`) and implementation plan (`plans/`) of each change.
- [`docs/archive/openspec/`](docs/archive/openspec/): the earlier record, kept read-only: the specification of each capability in [`specs/`](docs/archive/openspec/specs/), and every change made under it, archived with its proposal, design and tasks in [`changes/archive/`](docs/archive/openspec/changes/archive/).

## How this was built

I wrote the requirements, the architecture decisions, the constraints and the CI gates in [`docs/architecture/`](docs/architecture/README.md) before any code, and coding agents (Claude Code) wrote the implementation, one change at a time, each planned as a design spec and then a plan (OpenSpec until 2026-12-04, Superpowers since). Every change had to pass the same gates: lint, the unit tests, the contract diff, the breaking-change check, the sqlc check and the secret scan. The commit history is the agents' task-level record, which is why it holds about 1,200 commits over 17 days. [`docs/README.md`](docs/README.md) maps the design and that record, and [`.claude/`](.claude/README.md) holds the hooks that guard paths, ports, pins and formatting while the agents work.

## License

Copyright 2026 Dylan Bryan. Licensed under the [Apache License, Version 2.0](LICENSE).

vulnfeed embeds go-cve-dictionary, go-cpe-dictionary and goval-dictionary (Apache License 2.0) and windows-vuln-feed (MIT License). `make licences` collects the licence of every module linked into the binary, from the module graph, into `build/licences/`; both container images carry that set under `/usr/share/doc/vulnfeed/third_party/`, with this project's licence at `/usr/share/doc/vulnfeed/LICENSE`.
