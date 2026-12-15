# vulnfeed

[![ci](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml/badge.svg?branch=master)](https://github.com/d-bryan/vulnfeed/actions/workflows/ci.yml?query=branch%3Amaster)
[![release](https://img.shields.io/github/v/release/d-bryan/vulnfeed?filter=v*&sort=semver)](https://github.com/d-bryan/vulnfeed/releases)
[![docs site](https://img.shields.io/badge/docs-d--bryan.github.io%2Fvulnfeed-blue)](https://d-bryan.github.io/vulnfeed/)
[![license](https://img.shields.io/github/license/d-bryan/vulnfeed)](LICENSE)

vulnfeed serves CVE, CPE, OVAL and MSRC data from one self-hosted binary, through one versioned API. That data is spread across NVD, vendor advisories, distribution OVAL feeds and Microsoft's update guide, each in its own format, and every tool that needs it ends up writing its own fetchers. Here the fetching and parsing happen once, and clients get one contract (OpenAPI 3.1 and 3.0.3) with SDKs generated from it in five languages. This repository holds the server and everything built from its contract: the SDKs, a demo web client, the Helm charts and the documentation site.

## Components

| Directory | What it is | Check |
|---|---|---|
| [`server/`](server/) | The API server and ingester (Go); owns the OpenAPI contract in `server/api/` | `mise run //server:check` |
| [`sdk/`](sdk/) | SDKs generated from the contract: Go, Java, Python, TypeScript (fetch and Angular) | `mise run //sdk:check` |
| [`web/`](web/) | React demo client and its nginx image | `mise run //web:check` |
| [`deploy/`](deploy/) | Helm charts (`vulnfeed`, `vulnfeed-client`), kind and Tilt for local clusters, full-stack compose files | `mise run //deploy:check` |
| [`docs/`](docs/) | The documentation site (Astro), deployed from `master` after every other check has passed | `mise run //docs:check` |

The whole repository has one version and one release, `vX.Y.Z`, with the server, the SDKs, the web client and the charts in it. The versions before 0.4.0 were per component: the server's `v0.1.0` to `v0.1.3`, and the tags `server/v*`, `sdk/v*`, `web/v*` and `charts/v*`. Published names are unchanged: images `ghcr.io/d-bryan/vulnfeed`, `vulnfeed-ingest`, `vulnfeed-data`, `vulnfeed-client`, and charts at `oci://ghcr.io/d-bryan/charts/vulnfeed` and `oci://ghcr.io/d-bryan/charts/vulnfeed-client`.

## Quick start

Tools come from [mise](https://mise.jdx.dev/); containers run on rootless Podman (Docker works too).

```sh
git clone https://github.com/d-bryan/vulnfeed.git
cd vulnfeed
mise trust && mise install      # shared pins here, component pins in each component's mise.toml
mise run check                  # every component's check (add --jobs 1 if Podman contends)
mise run //server:check         # one component; or `mise run :check` inside it
mise run git-hooks              # optional: the pre-commit rules in .githooks/
```

The root `Makefile` delegates to the component Makefiles without mise: `make <target>-<component>` runs `make -C <component> <target>` (`make check-server`, `make test-unit-sdk`; `charts` is an alias for `deploy`), `make check`, `build`, `test` and `lint` run that target in every component that has it, and `make package` builds a whole release locally into `dist/`, with nothing published. `make release` is the owner's, the one command that tags and pushes a release (see [`CONTRIBUTING.md`](CONTRIBUTING.md#releases)). `make help` lists them. It installs nothing: run `make install-web` and `make tools-deploy` first on a fresh clone.

Each component's own README covers running it: [`server/README.md`](server/README.md) for a self-hosted server, [`deploy/README.md`](deploy/README.md) for a local kind cluster with Tilt (`mise run stack:up` at the root, `mise run //:stack:up` from inside a component), [`web/README.md`](web/README.md) for the demo client. [`deploy/compose/README.md`](deploy/compose/README.md) runs the client and the server together with Compose, from the published images or built from source. The [documentation site](https://d-bryan.github.io/vulnfeed/) explains how the parts fit together.

## How the parts depend on each other

Read an arrow as "a change on the left can force a change on the right". The server depends on no other component, and nothing depends on the docs.

```mermaid
flowchart LR
  server["server/\n(API, spec, images)"]
  sdk["sdk/\n(5 generated SDKs)"]
  web["web/\n(React client, image)"]
  deploy["deploy/\n(charts, Tilt, stack compose)"]
  docs["docs/\n(Astro site)"]

  server -- "openapi-3.0.yaml, openapi.yaml" --> sdk
  server -- "Dockerfile (the serve image the integration stack builds)" --> sdk
  sdk -- "@d-bryan/vulnfeed-sdk-fetch + specVersion" --> web
  server -- "deploy/compose.yaml (stack compose include, compose-drift)" --> deploy
  server -- "images, Dockerfile, examples/check-sources.sh" --> deploy
  web -- "image, Dockerfile, nginx env contract" --> deploy
  sdk -- "examples/go/kb-superseded (smoke)" --> deploy
  server -- "spec, config.yaml, schemas, diagrams" --> docs
  sdk -- "derived spec, SDK metadata, Go module, TS packages" --> docs
  web -- "HEAD" --> docs
  deploy -- "HEAD" --> docs
```

A pull request that changes an interface updates every component it reaches; [`CLAUDE.md`](CLAUDE.md) lists the main propagation rules, and cross-component designs live in [`design/`](design/README.md).

## Contributing

See [`CONTRIBUTING.md`](CONTRIBUTING.md) for the branch flow, commit format, checks and pin rules, and each component's `CONTRIBUTING.md` for what is specific to it.

## License

[Apache-2.0](LICENSE).
