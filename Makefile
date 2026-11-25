# Local entry points; CI (.github/workflows/ci.yml) runs the same commands.

GOLANGCI_LINT := go tool -modfile=tools/go.mod golangci-lint

# Integration tests need a container engine. With Podman and no DOCKER_HOST,
# point testcontainers at the Podman machine's socket and disable Ryuk, which
# fails on rootless Podman (CLAUDE.md). CI uses Docker and needs neither.
PODMAN_SOCKET = $(shell podman machine inspect "$$(podman machine list --format '{{.Name}}' | head -n1 | tr -d '*')" --format '{{.ConnectionInfo.PodmanSocket.Path}}' 2>/dev/null)
ifeq ($(DOCKER_HOST),)
ifneq ($(PODMAN_SOCKET),)
INTEGRATION_ENV := DOCKER_HOST=unix://$(PODMAN_SOCKET) TESTCONTAINERS_RYUK_DISABLED=true
endif
endif

.PHONY: build test test-integration lint spec check image e2e

## build: compile the single binary to bin/vulnfeed (NFR-004)
build:
	go build -o bin/vulnfeed ./cmd/vulnfeed

## test: run every unit test with the race detector
test:
	go test -race ./...

## test-integration: unit and integration tests against PostgreSQL (testcontainers)
test-integration:
	$(INTEGRATION_ENV) go test -race -tags integration ./...

## lint: golangci-lint at the version pinned in tools/go.mod
lint:
	$(GOLANGCI_LINT) run

## spec: regenerate api/openapi.yaml and api/openapi-3.0.yaml
spec:
	go run ./cmd/vulnfeed spec

## check: lint, test, and fail if the committed spec is stale (TEST-005)
check: lint test spec
	git diff --exit-code api/

## image: build the container image the compose file uses
image:
	podman build -t localhost/vulnfeed:local -f Dockerfile .

## e2e: bring the compose deployment up and check it (TEST-018)
e2e:
	deploy/e2e.sh
