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

# Local pins (ADR-0014) record these locally built server images when present.
SERVER_IMAGE ?= localhost/vulnfeed:local
SERVER_INGEST_IMAGE ?= localhost/vulnfeed-ingest:local

# Append a target here and a matching CI job in .github/workflows/ci.yml together.
CHECK_TARGETS := openspec-check sdktool-check spec-check

.PHONY: check $(CHECK_TARGETS) pin spec rules-check lock-source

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

## spec-check: subset rule fixtures, local-pin guard, spec pipeline, drift (job spec)
spec-check: rules-check lock-source spec
	$(SDKTOOL) drift spec CHANGELOG.md

## rules-check: the subset rules against their fixtures, with the pinned Spectral (needs Node)
rules-check:
	cd tools/sdktool && go test -count=1 -tags spectral ./internal/subset

## lock-source: print the pin's source; with CI=true, refuse a local pin (ADR-0014)
lock-source: $(SDKTOOL)
	$(SDKTOOL) lock source

## spec: hashes, OpenAPI 3.0 validation, 3.1 leftovers, parity, then write spec/derived/ (SPEC-001 4.7)
spec: $(SDKTOOL)
	$(SDKTOOL) lock verify
	$(SDKTOOL) validate30 --spectral-version $(SPECTRAL_VERSION)
	$(SDKTOOL) check30
	$(SDKTOOL) parity
	$(SDKTOOL) derive

## pin: pin a d-bryan/vulnfeed release, make pin TAG=vX.Y.Z, or a local tag with SERVER_REPO=<path>
pin: $(SDKTOOL)
	@test -n "$(TAG)" || { echo "usage: make pin TAG=vX.Y.Z [SERVER_REPO=<path>]" >&2; exit 2; }
	$(SDKTOOL) pin --tag $(TAG) $(if $(SERVER_REPO),--server-repo $(SERVER_REPO)) \
		--engine $(ENGINE) --spectral-version $(SPECTRAL_VERSION) \
		--oasdiff $(OASDIFF_IMAGE)@$(OASDIFF_DIGEST) \
		--serve-image $(SERVER_IMAGE) --ingest-image $(SERVER_INGEST_IMAGE)
	$(MAKE) spec

$(SDKTOOL): $(SDKTOOL_SOURCES)
	cd tools/sdktool && go build -o ../../$(SDKTOOL) .

## print-VAR: print a make variable, for example make print-ENGINE
print-%:
	@echo '$($*)'
