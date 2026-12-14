# vulnfeed images (add-local-deployment design D9; add-cve-module design
# D15). One build stage feeds two images: `ingest`, which carries git, and
# `serve`, the last stage and so the default target. Every base image is
# pinned by index digest and every package by version; checked 2026-11-25.

# The build stage runs on the builder's own platform and cross-compiles for
# the target (simplify-ci-release D4), so a multi-platform build emulates only
# the ingest stage's package install. TARGETOS and TARGETARCH are BuildKit's
# automatic platform arguments; a single-platform build sets them to the host.
FROM --platform=$BUILDPLATFORM docker.io/library/golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
# The licence files of every module linked into the binary, generated from
# the module graph by the pinned go-licenses (untrack-spikes-generate-licences
# D2; `make licences`, the same target a release uses).
COPY Makefile ./
COPY tools/go-licenses ./tools/go-licenses
RUN make licences && mkdir -p /out && mv build/licences /out/licences
# storage.dir, empty and owned by the images' UID 65532. A new named volume
# mounted there takes this directory's ownership, so ingest can write it.
RUN mkdir -p /out/vfdata && chown 65532:65532 /out/vfdata
# The version `vulnfeed version` reports, linked in with -X: the build has no
# .git, so Go stamps nothing. A release passes X.Y.Z (release-server.yml,
# release-images.sh); the make targets pass a snapshot such as
# 0.1.4-snapshot+4c21f38aaaa0 (scripts/snapshot-version.sh). The default is
# for a build with no build argument (Tilt's --from-source): a valid SemVer,
# not the label default below. The ingest, data and serve stages declare their
# own ARG VERSION for the OCI label; one --build-arg VERSION feeds both. It is
# declared last in this stage, after the layers that do not depend on it: a
# build argument changes the cache key of every layer after it, and the version
# changes with every commit, so the licences (whose `make licences` downloads
# its tool modules) and the data directory must stay cached across commits.
ARG VERSION="0.0.0-snapshot"
# Static binary: modernc.org/sqlite is pure Go, so no cgo is needed.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w -X github.com/d-bryan/vulnfeed/server/internal/buildinfo.version=${VERSION}" -o /out/vulnfeed ./cmd/vulnfeed

# Ingest: the embedded upstreams unpack each GHCR feed by running
# `git -C <dir> restore .` (go-cve-dictionary v0.16.2 fetcher/fetcher.go),
# so ingest needs git, and CA certificates for its HTTPS fetches (CON-007).
# Non-root, UID 65532 as distroless nonroot. Compose's one-shot ingest
# service uses this image; serve never does.
FROM docker.io/library/debian:trixie-slim@sha256:8aa5a7bf5a1955bddbe7d74fcdd0b91ab30e74362a8b73af672b0481b35b44a0 AS ingest

# Labels
ARG CREATED="unknown"
ARG REVISION="unknown"
ARG URL="https://github.com/d-bryan/vulnfeed"
ARG LICENSE="Apache-2.0"
ARG TITLE="Vulnfeed Ingest Container"
ARG DESCRIPTION="Used to ingest vulnerability feed data from upstream sources"
ARG VERSION="0.1.0"

LABEL org.opencontainers.image.source="${URL}" \ 
    org.opencontainers.image.licenses="${LICENSE}" \
    org.opencontainers.image.title="${TITLE}" \
    org.opencontainers.image.description="${DESCRIPTION}" \
    org.opencontainers.image.version="${VERSION}" \
    org.opencontainers.image.url="${URL}" \
    org.opencontainers.image.documentation="${URL}/tree/master/server#readme" \
    org.opencontainers.image.created="${CREATED}" \
    org.opencontainers.image.revision="${REVISION}"

RUN apt-get update \
	&& apt-get install -y --no-install-recommends \
		git=1:2.47.3-0+deb13u1 \
		ca-certificates=20250419+deb13u1 \
	&& rm -rf /var/lib/apt/lists/* \
	&& useradd --uid 65532 --user-group --no-create-home --home-dir /nonexistent \
		--shell /usr/sbin/nologin nonroot
COPY --from=build /out/vulnfeed /usr/local/bin/vulnfeed
# The licences of every linked module (CON-004; generated in the build stage),
# where Debian keeps copyright files, and the project's own (local-deployment,
# "Images carry the upstream licences", "Images carry the project licence").
COPY --from=build /out/licences /usr/share/doc/vulnfeed/third_party
COPY LICENSE /usr/share/doc/vulnfeed/LICENSE
COPY --from=build --chown=65532:65532 /out/vfdata /var/lib/vulnfeed
# The unpacked .git comes from a GHCR artifact fetched by tag, so git must not
# take its behaviour from it: no system or global config, and configuration
# from the environment, which overrides the repository's own, turns off the
# fsmonitor command and hooks. Filter drivers named by the artifact are not
# covered (design D15, security note).
#
# XDG_CACHE_HOME: upstream's MITRE fetcher unpacks under os.UserCacheDir()
# (go-cve-dictionary v0.16.2 util.CacheDir), which is $HOME/.cache unless
# this is set, and the nonroot user's home does not exist.
ENV XDG_CACHE_HOME=/tmp/cache \
	GIT_CONFIG_NOSYSTEM=1 \
	GIT_CONFIG_GLOBAL=/dev/null \
	GIT_ATTR_NOSYSTEM=1 \
	GIT_CONFIG_COUNT=2 \
	GIT_CONFIG_KEY_0=core.fsmonitor \
	GIT_CONFIG_VALUE_0=false \
	GIT_CONFIG_KEY_1=core.hooksPath \
	GIT_CONFIG_VALUE_1=/dev/null
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/vulnfeed", "ingest"]

# Data: busybox for minimal utilities and mounting purposes only
FROM docker.io/library/busybox:1.38.0-glibc@sha256:99813cb178ace2cd9c6c53ee3bddef5d2f5708aa438335111d7a9e3c5e1aaebe AS data

# Labels
ARG CREATED="unknown"
ARG REVISION="unknown"
ARG URL="https://github.com/d-bryan/vulnfeed"
ARG LICENSE="Apache-2.0"
ARG TITLE="Vulnfeed Data Container"
ARG DESCRIPTION="Container image containing all vulnerability feed data"
ARG VERSION="0.1.0"

LABEL org.opencontainers.image.source="${URL}" \ 
    org.opencontainers.image.licenses="${LICENSE}" \
    org.opencontainers.image.title="${TITLE}" \
    org.opencontainers.image.description="${DESCRIPTION}" \
    org.opencontainers.image.version="${VERSION}" \
    org.opencontainers.image.url="${URL}" \
    org.opencontainers.image.documentation="${URL}/tree/master/server#readme" \
    org.opencontainers.image.created="${CREATED}" \
    org.opencontainers.image.revision="${REVISION}"

# Historical and slow-moving OS OVAL feeds
COPY oval/amazon-2/ /var/lib/vulnfeed/oval/amazon-2/
COPY oval/debian-12/ /var/lib/vulnfeed/oval/debian-12/
COPY oval/fedora-44/ /var/lib/vulnfeed/oval/fedora-44/
COPY oval/opensuse-leap-15.6/ /var/lib/vulnfeed/oval/opensuse-leap-15.6/
COPY oval/oracle-9/ /var/lib/vulnfeed/oval/oracle-9/
COPY oval/redhat-8/ /var/lib/vulnfeed/oval/redhat-8/
COPY oval/suse-enterprise-server-12/ /var/lib/vulnfeed/oval/suse-enterprise-server-12/
COPY oval/ubuntu-22.04/ /var/lib/vulnfeed/oval/ubuntu-22.04/

# Active OS OVAL feeds
COPY oval/alpine-3.23/ /var/lib/vulnfeed/oval/alpine-3.23/
COPY oval/alpine-3.24/ /var/lib/vulnfeed/oval/alpine-3.24/
COPY oval/amazon-2023/ /var/lib/vulnfeed/oval/amazon-2023/
COPY oval/debian-13/ /var/lib/vulnfeed/oval/debian-13/
COPY oval/fedora-45/ /var/lib/vulnfeed/oval/fedora-45/
COPY oval/opensuse-leap-16.0/ /var/lib/vulnfeed/oval/opensuse-leap-16.0/
COPY oval/oracle-10/ /var/lib/vulnfeed/oval/oracle-10/
COPY oval/redhat-9/ /var/lib/vulnfeed/oval/redhat-9/
COPY oval/suse-enterprise-server-15/ /var/lib/vulnfeed/oval/suse-enterprise-server-15/
COPY oval/ubuntu-24.04/ /var/lib/vulnfeed/oval/ubuntu-24.04/

# Vendor and regional advisories
COPY cve/cisco/ /var/lib/vulnfeed/cve/cisco/
COPY cve/euvd/ /var/lib/vulnfeed/cve/euvd/
COPY cve/fortinet/ /var/lib/vulnfeed/cve/fortinet/
COPY cve/mitre/ /var/lib/vulnfeed/cve/mitre/
COPY cve/paloalto/ /var/lib/vulnfeed/cve/paloalto/
COPY msrc/ /var/lib/vulnfeed/msrc/

# CPE dictionaries
COPY cpe/ /var/lib/vulnfeed/cpe/

# VulnCheck CVE corpus
COPY cve/vulncheck/ /var/lib/vulnfeed/cve/vulncheck/

# NVD CVE corpus
COPY cve/nvd/ /var/lib/vulnfeed/cve/nvd/

# Status manifests and checksums
COPY status/ /var/lib/vulnfeed/status/
COPY SHA256SUMS /var/lib/vulnfeed/SHA256SUMS


# Demo data (SRV-05): a small export for trying the API, published as
# ghcr.io/<owner>/vulnfeed-data:X.Y.Z-demo by the manual data-demo workflow.
# The build context is make data-demo-export's DEMO_DIR: the export in data/
# and DATA-SOURCES.md, the terms and notice of each feed it holds. The data is
# not Apache-2.0: each feed keeps its publisher's terms (DATA-SOURCES.md).
FROM docker.io/library/busybox:1.38.0-glibc@sha256:99813cb178ace2cd9c6c53ee3bddef5d2f5708aa438335111d7a9e3c5e1aaebe AS data-demo

ARG CREATED="unknown"
ARG REVISION="unknown"
ARG URL="https://github.com/d-bryan/vulnfeed"
ARG VERSION="0.1.0"

LABEL org.opencontainers.image.source="${URL}" \
    org.opencontainers.image.licenses="LicenseRef-vulnfeed-data-sources" \
    org.opencontainers.image.title="Vulnfeed Demo Data Container" \
    org.opencontainers.image.description="A small vulnfeed storage.dir for trying the API; each feed under its own terms, see /usr/share/doc/vulnfeed/DATA-SOURCES.md" \
    org.opencontainers.image.version="${VERSION}" \
    org.opencontainers.image.url="${URL}" \
    org.opencontainers.image.documentation="${URL}/blob/master/server/DATA-SOURCES.md" \
    org.opencontainers.image.created="${CREATED}" \
    org.opencontainers.image.revision="${REVISION}"

COPY DATA-SOURCES.md /usr/share/doc/vulnfeed/DATA-SOURCES.md
COPY data/ /var/lib/vulnfeed/

# Serve: distroless static with CA certificates and tzdata, a non-root user,
# no shell and no git.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5 AS serve

# Labels
ARG CREATED="unknown"
ARG REVISION="unknown"
ARG URL="https://github.com/d-bryan/vulnfeed"
ARG LICENSE="Apache-2.0"
ARG TITLE="Vulnfeed Serve Container"
ARG DESCRIPTION="Used to serve vulnerability feed data"
ARG VERSION="0.1.0"

LABEL org.opencontainers.image.source="${URL}" \ 
    org.opencontainers.image.licenses="${LICENSE}" \
    org.opencontainers.image.title="${TITLE}" \
    org.opencontainers.image.description="${DESCRIPTION}" \
    org.opencontainers.image.version="${VERSION}" \
    org.opencontainers.image.url="${URL}" \
    org.opencontainers.image.documentation="${URL}/tree/master/server#readme" \
    org.opencontainers.image.created="${CREATED}" \
    org.opencontainers.image.revision="${REVISION}"

COPY --from=build /out/vulnfeed /usr/local/bin/vulnfeed
# The licences of every linked module (CON-004; generated in the build stage),
# where distroless keeps them, and the project's own (local-deployment,
# "Images carry the upstream licences", "Images carry the project licence").
COPY --from=build /out/licences /usr/share/doc/vulnfeed/third_party
COPY LICENSE /usr/share/doc/vulnfeed/LICENSE
COPY --from=build --chown=65532:65532 /out/vfdata /var/lib/vulnfeed
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/vulnfeed"]
CMD ["serve"]
