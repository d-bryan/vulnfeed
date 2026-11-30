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

# SDK targets (SPEC-002 section 4.1). LANG=<target> selects one, but only when given
# on the command line: LANG is also the locale variable every shell exports.
SDK_TARGETS := typescript-fetch typescript-angular go java python
ifeq ($(origin LANG),command line)
SELECTED := $(LANG)
else
SELECTED := $(SDK_TARGETS)
endif
unexport LANG
CHECK_LANG = @if [ -n "$(filter-out $(SDK_TARGETS),$(SELECTED))" ]; then \
	echo "unknown target \"$(SELECTED)\"; valid targets: $(SDK_TARGETS)" >&2; exit 2; fi

GENERATOR := $(OPENAPI_GENERATOR_IMAGE)@$(OPENAPI_GENERATOR_DIGEST)
# Docker writes as root unless told otherwise; rootless Podman maps to the caller.
USER_FLAG := $(if $(filter docker,$(ENGINE)),--user $(shell id -u):$(shell id -g))

# Append a target here and a matching CI job in .github/workflows/ci.yml together.
CHECK_TARGETS := openspec-check sdktool-check spec-check

.PHONY: check $(CHECK_TARGETS) pin spec rules-check lock-source generate generate-check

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

## generate: generate the SDKs from spec/derived/openapi-3.0.yaml (LANG=<target> for one)
generate: $(SDKTOOL)
	$(CHECK_LANG)
	@mkdir -p build
	@set -e; for t in $(SELECTED); do \
		$(SDKTOOL) render-config $$t; \
		mkdir -p sdks/$$t; \
		find sdks/$$t -mindepth 1 -maxdepth 1 ! -name .openapi-generator-ignore -exec rm -rf {} +; \
		$(ENGINE) run --rm $(USER_FLAG) -v $(CURDIR):/local -w /local $(GENERATOR) generate \
			-i /local/spec/derived/openapi-3.0.yaml -o /local/sdks/$$t \
			-c /local/build/config/$$t.yaml $$(cat build/config/$$t.args) > build/generate-$$t.log 2>&1 \
			|| { tail -20 build/generate-$$t.log; echo "generate: $$t failed" >&2; exit 1; }; \
		echo "generate: $$t"; \
	done

## generate-check: regenerate every SDK and fail on drift (job generate)
generate-check: generate
	$(SDKTOOL) drift sdks

$(SDKTOOL): $(SDKTOOL_SOURCES)
	cd tools/sdktool && go build -o ../../$(SDKTOOL) .

## print-VAR: print a make variable, for example make print-ENGINE
print-%:
	@echo '$($*)'
