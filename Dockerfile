# vulnfeed image (add-local-deployment design D9). Both base images are
# pinned by index digest; versions checked on 2026-11-25.

FROM docker.io/library/golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
# Static binary: the PostgreSQL path needs no cgo.
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/vulnfeed ./cmd/vulnfeed

# Distroless static: CA certificates and tzdata for ingest's HTTPS fetches
# (CON-007), a non-root user, no shell.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/vulnfeed /usr/local/bin/vulnfeed
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/vulnfeed"]
CMD ["serve"]
