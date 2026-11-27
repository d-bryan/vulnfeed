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

.DEFAULT_GOAL := help
.PHONY: build test test-integration lint spec check image e2e full-ingest hooks-test

help: ## Display available targets in alphabetical order
	@printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_.-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST) | sort

build: ## build: compile the single binary to bin/vulnfeed (NFR-004)
	go build -o bin/vulnfeed ./cmd/vulnfeed

test: ## test: run every unit test with the race detector
	go test -race ./...

test-integration: ## test-integration: unit and integration tests against PostgreSQL (testcontainers)
	$(INTEGRATION_ENV) go test -race -tags integration -timeout 15m ./...

lint: ## lint: golangci-lint at the version pinned in tools/go.mod
	$(GOLANGCI_LINT) run

spec: ## spec: regenerate api/openapi.yaml and api/openapi-3.0.yaml
	go run ./cmd/vulnfeed spec

hooks-test: ## hooks-test: table tests for the Claude Code hooks in .claude/hooks
	.claude/hooks/test/run.sh

## check: lint, test, hook tests, and fail if the committed spec is stale (TEST-005)
check: lint test hooks-test spec
	git diff --exit-code api/

image: ## image: build the serve and ingest images the compose file uses
	podman build --target serve -t localhost/vulnfeed:local -f Dockerfile .
	podman build --target ingest -t localhost/vulnfeed-ingest:local -f Dockerfile .

e2e: ## e2e: bring the compose deployment up and check it (TEST-017 in part, TEST-018)
	deploy/e2e.sh

# SOURCES: the sources to ingest in order, default "cve cpe"; for flags, run
# deploy/tests/full-ingest.sh directly.
full-ingest: ## full-ingest: full real ingests on the vulnfeed-test project, then down -v (deploy/tests/README.md)
	deploy/tests/full-ingest.sh $(SOURCES)
