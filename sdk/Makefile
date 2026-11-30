# vulnfeed-sdk. Every check CI runs is a target here; CI jobs only call make,
# and `make check` runs CHECK_TARGETS in the same order as the CI jobs
# (tools/sdktool/repocheck/ci_parity_test.go holds the two together).

include tools/versions.env

ENGINE ?= podman
export ENGINE

OPENSPEC := npx --yes @fission-ai/openspec@$(OPENSPEC_VERSION)
SDKTOOL := build/sdktool
GOLANGCI := go tool -modfile=../golangci-lint/go.mod golangci-lint
SDKTOOL_SOURCES := $(shell find tools/sdktool -name '*.go' -o -name go.mod -o -name go.sum)

# Append a target here and a matching CI job in .github/workflows/ci.yml together.
CHECK_TARGETS := openspec-check sdktool-check

.PHONY: check $(CHECK_TARGETS)

## check: everything CI runs, in CI order
check: $(CHECK_TARGETS)

## openspec-check: OpenSpec structure, archived changes, workflow lint (job openspec)
openspec-check: $(SDKTOOL)
	$(OPENSPEC) validate --all --strict
	$(OPENSPEC) validate --archived
	$(SDKTOOL) workflow-lint

## sdktool-check: go vet, golangci-lint and go test for sdktool (job sdktool)
sdktool-check:
	cd tools/sdktool && go vet ./... && $(GOLANGCI) run ./... && go test ./...

$(SDKTOOL): $(SDKTOOL_SOURCES)
	cd tools/sdktool && go build -o ../../$(SDKTOOL) .

## print-VAR: print a make variable, for example make print-ENGINE
print-%:
	@echo '$($*)'
