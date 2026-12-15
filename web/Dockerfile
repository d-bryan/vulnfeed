# vulnfeed-client: the built app, served by an unprivileged nginx that proxies
# /v1 to vulnfeed. Built by the stack compose file and by Tilt.
#
# Build context: the REPOSITORY ROOT, not web/. The SDK is a pnpm workspace
# package (sdk/typescript-fetch), so the build needs the root workspace files
# and that package's source. Build with:
#   docker build -f web/Dockerfile .        (podman build works the same)
# web/Dockerfile.dockerignore is an allow-list that keeps the rest of the
# repository out of the context.

# node:24-alpine: the node major of the mise pins (scripts/toolchain-check.sh
# compares them, so a major bump moves the pins and this image together).
# The build stage runs on the builder's own platform: its output is static
# files, so emulating arm64 here would only waste time.
FROM --platform=$BUILDPLATFORM docker.io/library/node:24-alpine@sha256:0b019592717d952c939500c73f855a8441f7b6d0b9ad4b4cdcaf086c7de477c4 AS build
WORKDIR /src
# pnpm at the version package.json's packageManager names, through corepack.
ENV COREPACK_ENABLE_DOWNLOAD_PROMPT=0
RUN corepack enable pnpm
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY web/package.json web/
# The whole SDK package, not just its manifest: its prepare script (tsc) runs
# during the install. Do not create empty docs/ or sdk/typescript-angular/
# directories here: pnpm fails on a workspace directory without a package.json,
# and tolerates one that is missing altogether.
COPY sdk/typescript-fetch/ sdk/typescript-fetch/
RUN pnpm install --frozen-lockfile --filter vulnfeed-client...
RUN pnpm --filter @d-bryan/vulnfeed-sdk-fetch run build
COPY web/ web/
# Only shown in the "could not be reached" message; nginx does the proxying.
ENV VULNFEED_URL=http://vulnfeed:8080
RUN pnpm --dir web exec vite build

# nginxinc/nginx-unprivileged:stable-alpine (nginx 1.30.6); runs as UID 101 on 8080
FROM docker.io/nginxinc/nginx-unprivileged:stable-alpine@sha256:f5116ed4606f3eb015dd4a8e28cb9b351476dc0ad4bc6e9f93b19cec130cdf03 AS web
# OCI labels. The release workflow passes the real values; the source label is
# what links the ghcr.io package to this repository.
ARG CREATED="unknown"
ARG REVISION="unknown"
ARG URL="https://github.com/d-bryan/vulnfeed"
ARG VERSION="unknown"
LABEL org.opencontainers.image.source="${URL}" \
    org.opencontainers.image.url="${URL}" \
    org.opencontainers.image.documentation="${URL}/tree/master/web#readme" \
    org.opencontainers.image.licenses="Apache-2.0" \
    org.opencontainers.image.title="vulnfeed-client" \
    org.opencontainers.image.description="React demo of the vulnfeed API through its generated TypeScript SDK, served by an unprivileged nginx" \
    org.opencontainers.image.version="${VERSION}" \
    org.opencontainers.image.revision="${REVISION}" \
    org.opencontainers.image.created="${CREATED}"
# Render the template into /tmp at start, with the container's DNS servers as
# the resolver, substituting only NGINX_* variables. NGINX_VULNFEED_UPSTREAM
# and NGINX_SERVER_NAMES default to what compose needs; a Kubernetes chart
# overrides them (see nginx/vulnfeed-client.conf.template).
ENV NGINX_ENTRYPOINT_LOCAL_RESOLVERS=1 \
    NGINX_ENVSUBST_OUTPUT_DIR=/tmp \
    NGINX_ENVSUBST_FILTER=^NGINX_ \
    NGINX_VULNFEED_UPSTREAM=http://vulnfeed:8080 \
    NGINX_SERVER_NAMES="localhost 127.0.0.1 [::1]"
COPY web/nginx/vulnfeed-client.conf.template /etc/nginx/templates/vulnfeed-client.conf.template
COPY web/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/web/dist /usr/share/nginx/html
EXPOSE 8080
