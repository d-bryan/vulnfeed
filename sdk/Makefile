# vulnfeed SDK (sdk/ of the monorepo). Every check CI runs is a target here; the
# jobs of the root ../.github/workflows/sdk.yml only call make, and `make check`
# runs CHECK_TARGETS in the same order as those jobs
# (tools/sdktool/repocheck/ci_parity_test.go holds the two together).

include tools/versions.env

ENGINE ?= podman
export ENGINE

SDKTOOL := build/sdktool
GOLANGCI := go tool -modfile=../golangci-lint/go.mod golangci-lint
SDKTOOL_SOURCES := $(shell find tools/sdktool -name '*.go' -o -name go.mod -o -name go.sum)

# The server's API files, beside the SDK in the monorepo (MR-SDK-020).
SERVER_API := ../server/api

# FROM_SOURCE=1: make fixtures and make test-integration run images built from
# the server's Dockerfile beside the SDK instead of the published images the lock
# records (MR-SDK-025; local only, ADR-0017).
SERVER_DIR := ../server
SERVER_IMAGE ?= localhost/vulnfeed:local
SERVER_INGEST_IMAGE ?= localhost/vulnfeed-ingest:local
FROM_SOURCE_IMAGES := $(if $(filter 1,$(FROM_SOURCE)),server-images)

# SDK targets (SPEC-002 section 4.1). LANG=<target> selects one, but only when given
# on the command line: LANG is also the locale variable every shell exports.
SDK_TARGETS := typescript-fetch typescript-angular go java python
ifeq ($(origin LANG),command line)
SELECTED := $(LANG)
else
SELECTED := $(SDK_TARGETS)
endif
unexport LANG
# make release-prep VERSION=x.y.z: only a command line VERSION names a release.
RELEASE := $(if $(filter command line,$(origin VERSION)),$(VERSION))
CHECK_LANG = @if [ -n "$(filter-out $(SDK_TARGETS),$(SELECTED))" ]; then \
	echo "unknown target \"$(SELECTED)\"; valid targets: $(SDK_TARGETS)" >&2; exit 2; fi

GENERATOR := $(OPENAPI_GENERATOR_IMAGE)@$(OPENAPI_GENERATOR_DIGEST)
ASCIIDOCTOR := $(ASCIIDOCTOR_IMAGE)@$(ASCIIDOCTOR_DIGEST)
# Locally, toolchains come from mise.toml; in CI the setup actions put them on PATH.
MISE := $(shell command -v mise >/dev/null 2>&1 && echo mise exec --)
# Maven for the handwritten Java tests. They resolve the SDK from the local Maven
# repository, which keeps every version ever built, so the version comes from VERSION
# and tests/java/pom.xml names none: a copy there would go stale at the next
# release-prep and test an old jar.
JAVA_TESTS = cd tests/java && $(MISE) mvn -B -q -Dvulnfeed-sdk.version=$(shell cat VERSION)
# pnpm from mise.toml (ADR-0020). The generated TypeScript SDKs install from the
# monorepo's root workspace lockfile (ADR-0026); every other JavaScript package
# under sdk/ from its own pnpm-lock.yaml.
PNPM := $(MISE) pnpm
# Docker writes as root unless told otherwise; rootless Podman maps to the caller.
USER_FLAG := $(if $(filter docker,$(ENGINE)),--user $(shell id -u):$(shell id -g))

# Append a target here and a matching CI job in ../.github/workflows/sdk.yml together.
# branch-check is not one: the root workflow branch-flow judges every pull request.
CHECK_TARGETS := images-check workflow-check sdktool-check spec-check generate-check build test-unit test-contract scenarios-check docs-check release-files

.PHONY: check $(CHECK_TARGETS) branch-check spec-intake pin server-images spec rules-check lock-source check-lang generate generate-check build test-unit $(addprefix build-,$(SDK_TARGETS)) $(addprefix test-unit-,$(SDK_TARGETS)) test-contract $(addprefix test-contract-,$(SDK_TARGETS)) fixtures test-integration $(addprefix test-integration-,$(SDK_TARGETS)) docs bump-check changelog compat release-prep release-notes

## check: everything CI runs, in CI order
check: $(CHECK_TARGETS)

## branch-check: a pull request into master must come from feature/<name> or dependabot/..., never from master (ADR-0023; the repository's check is the root workflow branch-flow)
# BASE_REF and HEAD_REF are a pull request's target and source branch, read by the
# shell so a branch name is never expanded by make. Unset (a push, or a local run),
# there is no pull request to judge and the check passes.
branch-check: $(SDKTOOL)
	$(SDKTOOL) branch-check --base "$$BASE_REF" --head "$$HEAD_REF"

## images-check: every pinned image is a multi-platform index with linux/amd64 and linux/arm64 (job images; needs the registries)
images-check: $(SDKTOOL)
	$(SDKTOOL) image-check

## workflow-check: the lint of every root workflow (pinned actions, fixed runner images, no tag pushes), and the SDK's rules for sdk.yml (job workflows)
workflow-check: $(SDKTOOL)
	$(SDKTOOL) workflow-lint -dir ../.github/workflows -sdk sdk.yml

## sdktool-check: go vet, golangci-lint and go test for sdktool (job sdktool)
sdktool-check:
	cd tools/sdktool && go vet ./... && $(GOLANGCI) run ./... && go test ./...

## spec-check: subset rule fixtures, lock source guard, spec pipeline, drift (job spec)
spec-check: rules-check lock-source spec
	$(SDKTOOL) drift spec CHANGELOG.md

## rules-check: the subset rules against their fixtures, with the pinned Spectral (needs Node)
rules-check:
	cd tools/sdktool && go test -count=1 -tags spectral ./internal/subset

## lock-source: print the lock's source; with CI=true, refuse every lock but a clean workspace intake (ADR-0025)
lock-source: $(SDKTOOL)
	$(SDKTOOL) lock source

## spec: hashes, OpenAPI 3.0 validation, 3.1 leftovers, parity, then write spec/derived/ (SPEC-001 4.7)
spec: $(SDKTOOL)
	$(SDKTOOL) lock verify
	$(SDKTOOL) validate30 --spectral-version $(SPECTRAL_VERSION)
	$(SDKTOOL) check30
	$(SDKTOOL) parity
	$(SDKTOOL) derive

## spec-intake: take the server's spec from ../server/api in this checkout (FROM_HEAD=1: as committed at HEAD), check it, write spec/spec.lock, then run make spec (MR-SDK-020)
spec-intake: $(SDKTOOL)
	$(SDKTOOL) pin --workspace $(SERVER_API)$(if $(filter 1,$(FROM_HEAD)), --from-head) \
		--engine $(ENGINE) --spectral-version $(SPECTRAL_VERSION) \
		--oasdiff $(OASDIFF_IMAGE)@$(OASDIFF_DIGEST)
	$(MAKE) spec

## pin: historical rebuilds only: pin an old d-bryan/vulnfeed release, make pin TAG=vX.Y.Z; CI and release-prep refuse its lock (ADR-0025; the intake is make spec-intake)
pin: $(SDKTOOL)
	@test -n "$(TAG)" || { echo "usage: make pin TAG=vX.Y.Z (historical rebuilds only; the intake is make spec-intake)" >&2; exit 2; }
	$(SDKTOOL) pin --tag $(TAG) \
		--engine $(ENGINE) --spectral-version $(SPECTRAL_VERSION) \
		--oasdiff $(OASDIFF_IMAGE)@$(OASDIFF_DIGEST)
	$(MAKE) spec

## check-lang: fail on a LANG that is not an SDK target
check-lang:
	$(CHECK_LANG)

## generate: generate the SDKs from spec/derived/openapi-3.0.yaml (LANG=<target> for one)
generate: $(SDKTOOL) check-lang
	@mkdir -p build
	@set -e; for t in $(SELECTED); do \
		$(SDKTOOL) render-config $$t; \
		mkdir -p $$t; \
		find $$t -mindepth 1 -maxdepth 1 ! -name .openapi-generator-ignore -exec rm -rf {} +; \
		$(ENGINE) run --rm $(USER_FLAG) -v $(CURDIR):/local -w /local $(GENERATOR) generate \
			-i /local/spec/derived/openapi-3.0.yaml -o /local/$$t \
			-c /local/build/config/$$t.yaml $$(cat build/config/$$t.args) > build/generate-$$t.log 2>&1 \
			|| { tail -20 build/generate-$$t.log; echo "generate: $$t failed" >&2; exit 1; }; \
		echo "generate: $$t"; \
	done

## build: the build gate of each SDK (SPEC-003 section 4.1; LANG=<target> for one)
build: check-lang
	@set -e; for t in $(SELECTED); do \
		$(MAKE) --no-print-directory build-$$t || { echo "build: $$t failed" >&2; exit 1; }; \
		echo "build: $$t"; \
	done

# The TypeScript gates install from the monorepo's root pnpm-lock.yaml (frozen: a generated
# package.json the lockfile does not match fails here); --ignore-scripts skips the
# SDK's own prepare script, and the root workspace sets verifyDepsBeforeRun: false,
# so nothing is written under the generated SDK directories (switch-to-pnpm design D1).
build-typescript-fetch:
	$(PNPM) install --frozen-lockfile --ignore-scripts --silent --filter ./typescript-fetch
	$(PNPM) -C typescript-fetch exec tsc --noEmit
	$(PNPM) -C typescript-fetch run --silent build

build-typescript-angular:
	$(PNPM) install --frozen-lockfile --ignore-scripts --silent --filter ./typescript-angular
	$(PNPM) -C typescript-angular run --silent build

build-go:
	cd go && $(MISE) go vet ./... && $(MISE) go build ./...

build-java:
	cd java && $(MISE) mvn -B -q install -DskipTests

build-python:
	$(MISE) python -m venv build/venv-python
	build/venv-python/bin/pip install --quiet --disable-pip-version-check ./python mypy==$(MYPY_VERSION) types-python-dateutil==$(TYPES_DATEUTIL_VERSION) pytest==$(PYTEST_VERSION) pyyaml==$(PYYAML_VERSION)
	build/venv-python/bin/mypy python/vulnfeed_sdk
	build/venv-python/bin/python -c "import vulnfeed_sdk"

## test-unit: the typed error helper tests in tests/<target>/ (LANG=<target> for one; after build)
test-unit: check-lang
	@set -e; for t in $(SELECTED); do \
		$(MAKE) --no-print-directory test-unit-$$t || { echo "test-unit: $$t failed" >&2; exit 1; }; \
		echo "test-unit: $$t"; \
	done

test-unit-typescript-fetch test-unit-typescript-angular: test-unit-%:
	$(PNPM) -C tests/$* install --frozen-lockfile --silent && $(PNPM) -C tests/$* exec vitest run --exclude 'contract/**' --exclude 'integration/**'

test-unit-go:
	cd tests/go && $(MISE) go test -count=1 ./...

test-unit-java:
	$(JAVA_TESTS) test

test-unit-python:
	build/venv-python/bin/pytest -q -m 'not contract and not integration' tests/python

## test-contract: contract tests against the Prism mock of the 3.1 spec (LANG=<target> for one; after build)
test-contract: check-lang $(SDKTOOL)
	$(SDKTOOL) contract-coverage --targets "$(SELECTED)"
	# The mock's own lifecycle first, while port 4010 is still free (fix-drift-review-medium-tests design D3).
	cd tools/sdktool && go test -count=1 -tags prism -run TestMock ./repocheck
	@test/prism/with-mock.sh sh -c 'set -e; for t in $(SELECTED); do \
		$(MAKE) --no-print-directory test-contract-$$t || { echo "test-contract: $$t failed" >&2; exit 1; }; \
		echo "test-contract: $$t"; \
	done'

test-contract-typescript-fetch test-contract-typescript-angular: test-contract-%:
	$(PNPM) -C tests/$* install --frozen-lockfile --silent && $(PNPM) -C tests/$* exec vitest run contract/

test-contract-go:
	cd tests/go && $(MISE) go test -count=1 -tags contract ./contract/...

test-contract-java:
	$(JAVA_TESTS) test -Pcontract

test-contract-python:
	build/venv-python/bin/pytest -q -m contract tests/python

## scenarios-check: every sdk-scenarios scenario has a marked test in all five targets (job scenarios)
scenarios-check: $(SDKTOOL)
	$(SDKTOOL) scenarios-check

## test-integration: every scenario and example against the local stack (local only, ADR-0017; LANG=<target> for one; after build and fixtures; FROM_SOURCE=1 runs the server built from ../server/Dockerfile)
test-integration: check-lang $(SDKTOOL) $(FROM_SOURCE_IMAGES)
	$(SDKTOOL) snapshot-check
	@ENGINE=$(ENGINE) FROM_SOURCE=$(FROM_SOURCE) SERVER_IMAGE=$(SERVER_IMAGE) test/stack.sh sh -c 'set -e; for t in $(SELECTED); do \
		$(MAKE) --no-print-directory test-integration-$$t || { echo "test-integration: $$t failed" >&2; exit 1; }; \
		echo "test-integration: $$t"; \
	done'

test-integration-typescript-fetch test-integration-typescript-angular: test-integration-%:
	$(PNPM) -C tests/$* install --frozen-lockfile --silent && $(PNPM) -C tests/$* exec vitest run integration/

test-integration-go:
	cd tests/go && $(MISE) go test -count=1 -tags integration ./integration/...

test-integration-java:
	$(JAVA_TESTS) test -Pintegration

test-integration-python:
	build/venv-python/bin/pytest -q -m integration tests/python

## fixtures: build the local integration snapshot (local only, ADR-0017, ADR-0022; FROM=<export dir> copies from a server export; REBUILD=1 replaces one; FROM_SOURCE=1 runs the server built from ../server/Dockerfile)
fixtures: $(SDKTOOL) $(FROM_SOURCE_IMAGES)
	$(SDKTOOL) fixtures --engine $(ENGINE)$(if $(FROM), --from "$(FROM)")$(if $(filter 1,$(REBUILD)), --rebuild)$(if $(FROM_SOURCE_IMAGES), --serve-image $(SERVER_IMAGE) --ingest-image $(SERVER_INGEST_IMAGE))

## server-images: build the server's serve and ingest images from ../server/Dockerfile as SERVER_IMAGE and SERVER_INGEST_IMAGE (FROM_SOURCE=1 runs it first; local only, ADR-0017)
server-images:
	$(ENGINE) build --target serve -t $(SERVER_IMAGE) -f $(SERVER_DIR)/Dockerfile $(SERVER_DIR)
	$(ENGINE) build --target ingest -t $(SERVER_INGEST_IMAGE) -f $(SERVER_DIR)/Dockerfile $(SERVER_DIR)

## docs: the HTML and AsciiDoc API references from spec/derived/openapi-3.0.yaml (SPEC-004)
docs: $(SDKTOOL)
	@mkdir -p build/docs
	@set -e; for f in html2:html asciidoc:asciidoc; do \
		gen=$${f%%:*}; dir=docs/api/$${f##*:}; \
		$(SDKTOOL) render-config docs-$$gen; \
		mkdir -p $$dir; \
		find $$dir -mindepth 1 -maxdepth 1 ! -name .openapi-generator-ignore -exec rm -rf {} +; \
		$(ENGINE) run --rm $(USER_FLAG) -v $(CURDIR):/local -w /local $(GENERATOR) generate \
			-i /local/spec/derived/openapi-3.0.yaml -o /local/$$dir \
			-c /local/build/config/docs-$$gen.yaml $$(cat build/config/docs-$$gen.args) > build/docs/generate-$$gen.log 2>&1 \
			|| { tail -20 build/docs/generate-$$gen.log; echo "docs: $$gen failed" >&2; exit 1; }; \
		echo "docs: $$gen"; \
	done
	@$(ENGINE) run --rm $(USER_FLAG) -v $(CURDIR):/documents -w /documents/docs/api/asciidoc $(ASCIIDOCTOR) \
		asciidoctor --failure-level WARN -a specDir=../../asciidoc/includes/ -a snippetDir=../../asciidoc/includes/ \
		-o /documents/build/docs/asciidoc.html index.adoc \
		|| { echo "docs: the AsciiDoc reference renders with warnings" >&2; exit 1; }
	@echo "docs: rendered build/docs/asciidoc.html"
	$(SDKTOOL) docs-check --html docs/api/html/index.html --rendered build/docs/asciidoc.html

## docs-check: regenerate the API references and fail on drift (job docs)
docs-check: docs
	$(SDKTOOL) drift docs/api

## bump-check: VERSION grew enough for the changes since the latest sdk/v* tag (ADR-0010)
bump-check: $(SDKTOOL)
	$(SDKTOOL) bump-check --engine $(ENGINE) --oasdiff $(OASDIFF_IMAGE)@$(OASDIFF_DIGEST)

## changelog: the Requirements and Tooling lines of CHANGELOG.md since the latest tag
changelog: $(SDKTOOL)
	$(SDKTOOL) changelog-tooling

## compat: the README compatibility table
compat: $(SDKTOOL)
	$(SDKTOOL) compat

## release-files: changelog, table and version rules, failing on drift (job release-files)
release-files: compat changelog bump-check
	$(SDKTOOL) drift README.md CHANGELOG.md

## release-prep: prepare the release commit of VERSION=x.y.z; it never tags (the owner tags)
release-prep: $(SDKTOOL)
	@test -n "$(RELEASE)" || { echo "usage: make release-prep VERSION=x.y.z" >&2; exit 2; }
	$(SDKTOOL) release-prep --version $(RELEASE)$(if $(RELEASE_DATE), --date $(RELEASE_DATE))
	$(MAKE) --no-print-directory generate docs compat
	@echo "release-prep: $(RELEASE) prepared, not tagged; run make test-integration before tagging sdk/v$(RELEASE)"

## release-notes: check tag TAG=sdk/vX.Y.Z against VERSION and master and write its changelog section to build/release-notes.md (workflow release)
release-notes: $(SDKTOOL)
	@test -n "$(TAG)" || { echo "usage: make release-notes TAG=sdk/vX.Y.Z" >&2; exit 2; }
	$(SDKTOOL) release-notes --tag "$(TAG)" --out build/release-notes.md

## generate-check: regenerate every SDK and fail on drift (job generate)
generate-check: generate
	$(SDKTOOL) drift $(SDK_TARGETS)

$(SDKTOOL): $(SDKTOOL_SOURCES)
	cd tools/sdktool && go build -o ../../$(SDKTOOL) .

## print-VAR: print a make variable, for example make print-ENGINE
print-%:
	@echo '$($*)'
