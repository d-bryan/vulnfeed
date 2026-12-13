# vulnfeed-client: the built app, served by an unprivileged nginx that proxies
# /v1 to vulnfeed. Built by compose.yaml. The SDK comes from the vendored
# tarball in vendor/ (pnpm sdk:pack), so the build context is this repo only
# and any builder works, including Podman's classic one.

# node:24-alpine
FROM docker.io/library/node:24-alpine@sha256:199238858e367555d672fd76710f86c08a9209bca9d12913053979aa16eb8d3f AS build
WORKDIR /src
# pnpm at the version package.json's packageManager names, through corepack.
ENV COREPACK_ENABLE_DOWNLOAD_PROMPT=0
RUN corepack enable pnpm
COPY package.json pnpm-lock.yaml ./
COPY vendor ./vendor
RUN pnpm install --frozen-lockfile
COPY . .
# Only shown in the "could not be reached" message; nginx does the proxying.
ENV VULNFEED_URL=http://vulnfeed:8080
RUN pnpm exec vite build

# nginxinc/nginx-unprivileged:stable-alpine (nginx 1.30.6); runs as UID 101 on 8080
FROM docker.io/nginxinc/nginx-unprivileged:stable-alpine@sha256:4d831b13e3a78d153ba888f43a784a519944cb8f65a0fad07219a42e5db59456 AS web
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
COPY nginx/vulnfeed-client.conf.template /etc/nginx/templates/vulnfeed-client.conf.template
COPY nginx/default.conf /etc/nginx/conf.d/default.conf
COPY --from=build /src/dist /usr/share/nginx/html
EXPOSE 8080
