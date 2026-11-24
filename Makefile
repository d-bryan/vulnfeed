# Local entry points; CI (.github/workflows/ci.yml) runs the same commands.

GOLANGCI_LINT := go tool -modfile=tools/go.mod golangci-lint

.PHONY: build test lint spec check

## build: compile the single binary to bin/vulnfeed (NFR-004)
build:
	go build -o bin/vulnfeed ./cmd/vulnfeed

## test: run every test with the race detector
test:
	go test -race ./...

## lint: golangci-lint at the version pinned in tools/go.mod
lint:
	$(GOLANGCI_LINT) run

## spec: regenerate api/openapi.yaml and api/openapi-3.0.yaml
spec:
	go run ./cmd/vulnfeed spec

## check: lint, test, and fail if the committed spec is stale (TEST-005)
check: lint test spec
	git diff --exit-code api/
