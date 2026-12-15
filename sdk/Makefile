# vulnfeed SDK (sdk/ of the monorepo). Every check CI runs is a target here; the
# sdk-* jobs of the root ../.github/workflows/ci.yml only call make, and `make check`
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

# make test-integration runs the server image built from the server's Dockerfile
# beside the SDK, on a dataset the server's cmd/synthdata generates (ADR-0028).
SERVER_DIR := ../server
SERVER_IMAGE ?= localhost/vulnfeed:local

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
ASCIIDOCTOR := $(ASCIIDOCTOR_IMAGE)@$(ASCIIDOCTOR_DIGEST)
# Locally, toolchains come from mise.toml; in CI the setup actions put them on PATH.
MISE := $(shell command -v mise >/dev/null 2>&1 && echo mise exec --)
# Maven for the handwritten Java tests. They resolve the SDK from the local Maven
# repository, which keeps every version ever built, so the version comes from VERSION
# and tests/java/pom.xml names none: a copy there would go stale at the next
# release and test an old jar.
JAVA_TESTS = cd tests/java && $(MISE) mvn -B -q -Dvulnfeed-sdk.version=$(shell cat VERSION)
# pnpm from mise.toml (ADR-0020). The generated TypeScript SDKs install from the
# monorepo's root workspace lockfile (ADR-0026); every other JavaScript package
# under sdk/ from its own pnpm-lock.yaml.
PNPM := $(MISE) pnpm
# Docker writes as root unless told otherwise; rootless Podman maps to the caller.
USER_FLAG := $(if $(filter docker,$(ENGINE)),--user $(shell id -u):$(shell id -g))

# Append a target here and to the make call of the matching job in
# ../.github/workflows/ci.yml (sdk-checks, sdk-languages or sdk-docs) together,
# in this order. branch-check is not one: the root ci.yml's repo job judges every pull request.
CHECK_TARGETS := images-check workflow-check sdktool-check spec-intake spec-check generate-check build test-unit test-contract scenarios-check docs-check release-files

.PHONY: check $(CHECK_TARGETS) branch-check spec-intake pin spec rules-check lock-source check-lang generate generate-check build test-unit $(addprefix build-,$(SDK_TARGETS)) $(addprefix test-unit-,$(SDK_TARGETS)) test-contract $(addprefix test-contract-,$(SDK_TARGETS)) package-python server-image dataset test-integration $(addprefix test-integration-,$(SDK_TARGETS)) docs bump-check changelog compat release-pr

## check: everything CI runs, in CI order
check: $(CHECK_TARGETS)

## branch-check: a pull request into master must come from feature/<name> or dependabot/..., never from master (ADR-0023; the repository's check is the branch check in the root ci.yml's repo job)
# BASE_REF and HEAD_REF are a pull request's target and source branch, read by the
# shell so a branch name is never expanded by make. Unset (a push, or a local run),
# there is no pull request to judge and the check passes.
branch-check: $(SDKTOOL)
	$(SDKTOOL) branch-check --base "$$BASE_REF" --head "$$HEAD_REF"

## images-check: every pinned image is a multi-platform index with linux/amd64 and linux/arm64 (job sdk-checks; needs the registries)
images-check: $(SDKTOOL)
	$(SDKTOOL) image-check

## workflow-check: the lint of every root workflow (pinned actions, fixed runner images, no tag pushes), and the read-only rules for ci.yml: nothing published, no write permission but the docs site's deploy (job sdk-checks)
workflow-check: $(SDKTOOL)
	$(SDKTOOL) workflow-lint -dir ../.github/workflows -readonly ci.yml

## sdktool-check: go vet, golangci-lint and go test for sdktool (job sdk-checks)
sdktool-check:
	cd tools/sdktool && go vet ./... && $(GOLANGCI) run ./... && go test ./...

## spec-check: subset rule fixtures, lock source guard, spec pipeline, drift (job sdk-checks)
spec-check: rules-check lock-source spec
	$(SDKTOOL) drift spec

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

## pin: historical rebuilds only: pin an old d-bryan/vulnfeed release, make pin TAG=vX.Y.Z; CI and make release-pr refuse its lock (ADR-0025; the intake is make spec-intake)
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

## package-python: the wheel and sdist of the Python SDK into build/python-dist, with PyPA build in the build-python venv (after build; make package at the root runs both). No build isolation: the generated pyproject.toml asks for setuptools unpinned, so the pinned one in the venv builds
package-python:
	rm -rf build/python-dist
	build/venv-python/bin/pip install --quiet --disable-pip-version-check build==$(PYBUILD_VERSION) packaging==$(PACKAGING_VERSION) pyproject_hooks==$(PYPROJECT_HOOKS_VERSION) setuptools==$(SETUPTOOLS_VERSION)
	build/venv-python/bin/python -m build --no-isolation --outdir build/python-dist python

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

## scenarios-check: every sdk-scenarios scenario has a marked test in all five targets (job sdk-docs)
scenarios-check: $(SDKTOOL)
	$(SDKTOOL) scenarios-check

## test-integration: every scenario and example against the local stack (LANG=<target> for one; builds the server image and the dataset first; runs in CI as its own job, never in check, ADR-0028)
test-integration: check-lang server-image dataset
	@ENGINE=$(ENGINE) SERVER_IMAGE=$(SERVER_IMAGE) test/stack.sh sh -c 'set -e; for t in $(SELECTED); do \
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

## server-image: build the server's serve image from ../server/Dockerfile as SERVER_IMAGE (ADR-0028)
server-image:
	$(ENGINE) build --target serve -t $(SERVER_IMAGE) -f $(SERVER_DIR)/Dockerfile $(SERVER_DIR)

## dataset: write the invented integration data to build/dataset/{full,partial} with the server's cmd/synthdata (ADR-0028)
dataset:
	rm -rf build/dataset
	$(MISE) go -C $(SERVER_DIR) run ./cmd/synthdata --config $(CURDIR)/test/fixtures/vulnfeed-config.yaml --out $(CURDIR)/build/dataset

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

## docs-check: regenerate the API references and fail on drift (job sdk-docs)
docs-check: docs
	$(SDKTOOL) drift docs/api

## bump-check: VERSION, which release-please sets, grew enough for the changes since the latest sdk/v* tag (ADR-0027)
bump-check: $(SDKTOOL)
	$(SDKTOOL) bump-check --engine $(ENGINE) --oasdiff $(OASDIFF_IMAGE)@$(OASDIFF_DIGEST)

## changelog: print the SDK's lines for the release pull request: API, requirement and tooling changes since the latest sdk/v* tag; writes no file (release-please writes CHANGELOG.md, ADR-0027). Use make -s
changelog: $(SDKTOOL)
	@$(SDKTOOL) changelog --engine $(ENGINE) --oasdiff $(OASDIFF_IMAGE)@$(OASDIFF_DIGEST)

## compat: the README compatibility table
compat: $(SDKTOOL)
	$(SDKTOOL) compat

## release-files: compatibility table and version rules, failing on drift (job sdk-docs)
release-files: compat bump-check
	$(SDKTOOL) drift README.md

## release-pr: on the SDK's release pull request, regenerate every SDK, the docs and the compatibility table from the VERSION release-please set; refuses every lock but a clean workspace intake; never tags (ADR-0027)
release-pr: $(SDKTOOL)
	CI=true $(SDKTOOL) lock source
	$(MAKE) --no-print-directory generate docs compat

## generate-check: regenerate every SDK and fail on drift (job sdk-checks)
generate-check: generate
	$(SDKTOOL) drift $(SDK_TARGETS)

$(SDKTOOL): $(SDKTOOL_SOURCES)
	cd tools/sdktool && go build -o ../../$(SDKTOOL) .

## print-VAR: print a make variable, for example make print-ENGINE
print-%:
	@echo '$($*)'
