# Local entry points. `make check` is the local gate: lint, unit tests, hook
# tests, the committed spec (TEST-005), breaking changes against master
# (TEST-006), the committed sqlc output, go mod tidy -diff, and the secret
# scan of the whole git history.
# CI (.github/workflows/ci.yml) runs lint, the unit tests, the spec diff, the
# sqlc, tidy and release-script checks and the breaking-change check in its
# server-* jobs, builds the images in integration-sdk, and runs the secret
# scan in repo. Neither the tests behind the integration tag nor the compose
# deployment run there: run `make test-integration` and `make e2e` by hand
# (simplify-ci-release). Releases are release-server.yml, from the tag.
ENGINE ?= podman
GOLANGCI_LINT := go tool -modfile=tools/golangci-lint/go.mod golangci-lint
# gitleaks has its own module file so its dependencies never move
# golangci-lint's (add-secret-scan D2).
GITLEAKS := go tool -modfile=tools/gitleaks/go.mod gitleaks
# oasdiff too has its own module file (add-staging-branch-flow D3).
OASDIFF := go tool -modfile=tools/oasdiff/go.mod oasdiff
GO_LICENSES := go tool -modfile=tools/go-licenses/go.mod go-licenses
# sqlc generates each SQLite module's internal/source/<name>/sqlitedb from its
# sqlc.yaml (owned-sqlite-storage).
SQLC := go tool -modfile=tools/sqlc/go.mod sqlc
# api-breaking compares REVISION with BASE's committed api/openapi-3.0.yaml.
BASE ?= master
REVISION ?= api/openapi-3.0.yaml
COMPOSE = $(ENGINE) compose -f deploy/compose.yaml
SYNC ?= all
# DEST: the host directory `make export` fills (the host binary's default
# storage.dir, git-ignored).
DEST ?= ./data
# SCHEMA_OUT: the host directory where the database schemas are dumped by `make schemas` (default ./schemas)
SCHEMA_OUT ?= ./schemas
# IMAGE_TAG: the tag `make image` and `make image-data` build and `make
# clean-image` removes. The default, local, is what deploy/compose.yaml runs;
# the charts stack loads version tags such as 0.1.2 (make image-version).
IMAGE_TAG ?= local
SERVE_IMAGE = localhost/vulnfeed:$(IMAGE_TAG)
INGEST_IMAGE = localhost/vulnfeed-ingest:$(IMAGE_TAG)
DATA_IMAGE = localhost/vulnfeed-data:$(IMAGE_TAG)
# BUILD_VERSION: what `vulnfeed version` reports in a build made here, a
# SemVer snapshot such as 0.1.4-snapshot+4c21f38aaaa0 (.dirty after the
# revision when the tree is modified), set with -ldflags -X. Only a release
# (release-server.yml, scripts/release-images.sh) reports a bare X.Y.Z. Lazy
# (?=), so git runs only when a build uses it.
BUILD_VERSION ?= $(shell scripts/snapshot-version.sh)
VERSION_VAR = github.com/d-bryan/vulnfeed/server/internal/buildinfo.version
# Image labels. Recursive (=), so date and git run only when a build uses them:
# the Dockerfile's build stage runs `make licences` with no .git. IMAGE_BUILD_ARGS
# labels the data images with the tag; the serve and ingest images carry the
# binary, so their VERSION is BUILD_VERSION (the Dockerfile's build stage links
# it in and the label says the same).
IMAGE_LABEL_ARGS = --build-arg CREATED="$(shell date -u +%Y-%m-%dT%H:%M:%SZ)" \
	--build-arg REVISION="$(shell git rev-parse --short HEAD)"
IMAGE_BUILD_ARGS = $(IMAGE_LABEL_ARGS) --build-arg VERSION="$(IMAGE_TAG)"
BINARY_BUILD_ARGS = $(IMAGE_LABEL_ARGS) --build-arg VERSION="$(BUILD_VERSION)"

# A failed snapshot-version.sh leaves BUILD_VERSION empty; linking or labelling
# "" would put no version in the binary, so the targets that use it stop here.
.PHONY: check-build-version
check-build-version:
	@[ -n '$(BUILD_VERSION)' ] || { echo "BUILD_VERSION is empty (scripts/snapshot-version.sh failed): pass BUILD_VERSION=X.Y.Z-snapshot+<revision>" >&2; exit 2; }
# DEFAULTS
.DEFAULT_GOAL := help
.PHONY: build test test-integration lint spec tidy check image image-data image-version image-targets-test e2e full-ingest hooks-test secret-scan api-breaking sqlc sqlc-check git-hooks licences release-snapshot release-test up sync export down clean clean-image schemas

help: ## Display available targets in alphabetical order
	@printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_.-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST) | sort

build: check-build-version ## build: compile the single binary to bin/vulnfeed (NFR-004), reporting the snapshot version (BUILD_VERSION)
	go build -ldflags "-X $(VERSION_VAR)=$(BUILD_VERSION)" -o bin/vulnfeed ./cmd/vulnfeed

test: ## test: run every unit test with the race detector
	go test -race ./...

test-integration: ## test-integration: unit tests plus those behind the integration build tag
	go test -race -tags integration -timeout 15m ./...

lint: ## lint: golangci-lint at the version pinned in tools/golangci-lint/go.mod
	$(GOLANGCI_LINT) run

spec: ## spec: regenerate api/openapi.yaml and api/openapi-3.0.yaml
	go run ./cmd/vulnfeed spec

# Every commit of every ref, secret values redacted, the report outside the
# repository (add-secret-scan D3). Any finding not in .gitleaksignore fails it.
# Triage rule (D4, D6): a false positive gets a "#" line with its reason and
# then its fingerprint in .gitleaksignore; a real credential is rotated first,
# and any history rewrite is the owner's decision. `make check` runs it (D5):
# about 0.3 s over the ~950 commits of 2026-11-27, once the tool is built.
# A CI job that runs it needs the full history (actions/checkout fetch-depth: 0).
# In the monorepo it scans the repository root with the root .gitleaksignore
# (MR-ROOT-014). go tool -modfile needs a go.mod in its working directory, so
# the tool still runs from server/ and gets the root as its source.
secret-scan: ## secret-scan: gitleaks over the whole monorepo git history (pinned in tools/gitleaks/go.mod)
	root="$$(git rev-parse --show-toplevel)" && \
	$(GITLEAKS) git --log-opts=--all --redact --no-banner --verbose \
		--gitleaks-ignore-path "$$root/.gitleaksignore" \
		--report-format json --report-path "$${TMPDIR:-/tmp}/vulnfeed-gitleaks-report.json" "$$root"

# One sqlc.yaml per module that owns a SQLite schema. Commit the result.
sqlc: ## sqlc: regenerate internal/source/*/sqlitedb from each module's sqlc.yaml (pinned in tools/sqlc/go.mod)
	@for f in internal/source/*/sqlc.yaml; do \
		$(SQLC) generate -f "$$f" || exit 1; \
	done

# git diff alone misses a generated file that was never committed; ls-files
# --others lists only untracked, not-ignored files, so a file that is already
# staged does not trip the check. The pathspec ends in /*: a wildcard pathspec
# naming only the directory matches no file under it, so without the /* neither
# command ever reports anything.
sqlc-check: sqlc ## sqlc-check: fail if the committed sqlitedb code differs from what sqlc generates, or a generated file is untracked
	git diff --exit-code -- 'internal/source/*/sqlitedb/*'
	@untracked="$$(git ls-files --others --exclude-standard -- 'internal/source/*/sqlitedb/*')"; \
	if [ -n "$$untracked" ]; then \
		echo "sqlc-check: untracked generated files (git add them):"; echo "$$untracked"; exit 1; \
	fi

# TEST-006 (add-staging-branch-flow D3): a breaking change to the 3.0.3
# contract fails unless info.version got a major increase (oasdiff's
# MISSING-VERSION-BUMP; below 1.0.0 oasdiff counts the minor as the major).
# CI passes BASE: a pull request's target branch (master), or the previous
# master commit for a push to master or a tag. A BASE without the file has
# nothing to compare and passes.
# git show REF:PATH reads PATH from the repository root, not the current
# directory. The first form (./ makes it relative to server/) reads a BASE in
# the monorepo layout; the second reads a BASE from before the migration,
# where the repository root was the server.
api-breaking: ## api-breaking: TEST-006, breaking changes in api/openapi-3.0.yaml against BASE (default master) need a major version bump
	@base=$$(mktemp) && trap 'rm -f "$$base"' EXIT; \
	if ! git show "$(BASE):./api/openapi-3.0.yaml" >"$$base" 2>/dev/null \
		&& ! git show "$(BASE):api/openapi-3.0.yaml" >"$$base" 2>/dev/null; then \
		echo "api-breaking: $(BASE) has no api/openapi-3.0.yaml; nothing to compare"; exit 0; \
	fi; \
	$(OASDIFF) breaking "$$base" "$(REVISION)" --fail-on MISSING-VERSION-BUMP

# The licence files of every module linked into vulnfeed but our own, from
# the module graph (untrack-spikes-generate-licences D2), for the images and
# the release archives. go-licenses fails on a licence it cannot classify.
# log15's LICENSE is the Apache-2.0 short notice, which it cannot: that one
# module is left out of the classifier and its own file copied (owner
# decision O5).
licences: ## licences: licence files of every linked module into build/licences (go-licenses, pinned in tools/go-licenses/go.mod)
	$(GO_LICENSES) save ./cmd/vulnfeed --save_path=build/licences --force \
		--ignore github.com/d-bryan/vulnfeed/server --ignore github.com/inconshreveable/log15
	@d=$$(go list -m -f '{{.Dir}}' github.com/inconshreveable/log15) && \
		mkdir -p build/licences/github.com/inconshreveable/log15 && \
		cp "$$d/LICENSE" build/licences/github.com/inconshreveable/log15/LICENSE

# Release archives (add-goreleaser D2, D4; scripts/release-archives.sh since
# the monorepo, D3): linux, windows and darwin on amd64 and arm64, tar.gz (zip
# on Windows) with LICENSE, README.md and the generated licences, and a
# SHA-256 checksums.txt, into dist/. Nothing is published; release-server.yml
# attaches the archives to the release. Verify: cd dist && shasum -a 256 -c checksums.txt
release-snapshot: ## release-snapshot: build every release archive and checksums.txt into dist/ (named for the next patch, nothing published)
	scripts/release-archives.sh --snapshot --clean

# Checks latest-version.sh and release-archives.sh: archive names, layout and
# checksums for two platforms, with stub licences.
release-test: ## release-test: check the release scripts (tag choice, archive layout, checksums)
	scripts/release.test.sh

# The pre-commit rules (add-staging-branch-flow D5) live in the repository
# root's .githooks/ (MR-ROOT-052). core.hooksPath resolves from the top of the
# working tree, so this works from server/. Undo: git config --unset core.hooksPath.
git-hooks: ## git-hooks: enable the pre-commit rules in .githooks (staged secret scan, Go format, go mod tidy)
	git config core.hooksPath .githooks

hooks-test: ## hooks-test: table tests for the Claude Code hooks in the repository root's .claude/hooks (MR-ROOT-050)
	bash "$$(git rev-parse --show-toplevel)/.claude/hooks/test/run.sh"

tidy: ## tidy: fail if go.mod or go.sum is not tidy (prints the diff)
	go mod tidy -diff

check: lint test hooks-test image-targets-test release-test export-test spec api-breaking sqlc-check tidy secret-scan ## check: lint, test, hook tests, image target, release script and export tests, a stale committed spec (TEST-005), breaking changes (TEST-006), stale sqlc output, tidy, secret scan
	git diff --exit-code api/

# image builds serve and ingest only: the data image needs an export
# (image-data). It replaces only its own two tags at IMAGE_TAG.
image: check-build-version clean-image ## image: build the serve and ingest images as localhost/vulnfeed{,-ingest}:$(IMAGE_TAG) (default local, what compose runs)
	$(ENGINE) build --target serve -t $(SERVE_IMAGE) $(BINARY_BUILD_ARGS) -f Dockerfile .
	$(ENGINE) build --target ingest -t $(INGEST_IMAGE) $(BINARY_BUILD_ARGS) -f Dockerfile .

# The data stage copies an export into the image, so its build context is
# DEST, which only `make export` fills (data/ is git-ignored). The stage
# copies every item of a full export, plus the SHA256SUMS that
# scripts/verify-export-data.sh writes. Building replaces only this tag.
image-data: ## image-data: build localhost/vulnfeed-data:$(IMAGE_TAG) from the export in DEST (default ./data); run make export first
	@if [ ! -d '$(DEST)' ] || [ -z "$$(ls -A '$(DEST)' 2>/dev/null)" ]; then \
		echo "image-data: $(DEST) is missing or empty; run make export first (or set DEST)" >&2; exit 2; \
	fi
	$(ENGINE) build --target data -t $(DATA_IMAGE) $(IMAGE_BUILD_ARGS) -f $(CURDIR)/Dockerfile '$(DEST)'

# The demo data image (SRV-05): a small export anyone may pull, with the terms
# and notice of each feed (DATA-SOURCES.md). DEMO_SYNC is its feeds, each one
# `make export` SYNC, separated by `;`: the client's minimal set less Palo
# Alto, whose terms forbid redistribution. Measured 2026-12-10: 2.7 GiB on
# disk, 1.0 GiB gzip-compressed (deploy/README.md, Demo data image).
DEMO_DIR ?= build/data-demo
DEMO_SYNC ?= cve --feed mitre;oval --family debian --release 12;oval --family alpine --release 3.24;msrc;cpe --feed nvd
.PHONY: data-demo data-demo-export
# Always a fresh export: an item left from an earlier DEMO_SYNC would be
# published without its terms. Any item that fails stops it (no partial demo).
data-demo-export: ## data-demo-export: export DEMO_SYNC afresh into DEMO_DIR/data, beside DATA-SOURCES.md (the demo image's build context)
	@case '$(DEMO_DIR)' in build/?*) ;; *) echo "DEMO_DIR must be a directory under build/" >&2; exit 2 ;; esac
	rm -rf '$(DEMO_DIR)'
	@mkdir -p '$(DEMO_DIR)/data'
	@list='$(DEMO_SYNC)'; IFS=';'; for s in $$list; do \
		$(MAKE) --no-print-directory export SYNC="$$s" DEST='$(DEMO_DIR)/data' </dev/null || exit $$?; \
	done
	@if grep -l '"lastError":"[^"]' '$(DEMO_DIR)'/data/status/*.json; then \
		echo "data-demo-export: an item failed (lastError above); the demo needs every item" >&2; exit 1; \
	fi
	cp DATA-SOURCES.md '$(DEMO_DIR)/DATA-SOURCES.md'

data-demo: data-demo-export ## data-demo: build localhost/vulnfeed-data:$(IMAGE_TAG)-demo from a fresh demo export
	$(ENGINE) build --target data-demo -t $(DATA_IMAGE)-demo $(IMAGE_BUILD_ARGS) -f $(CURDIR)/Dockerfile '$(DEMO_DIR)'

# The version tags the charts stack loads (0.1.2, not v0.1.2): the latest
# server tag reachable from HEAD, without its server/ and v prefixes. The
# monorepo also holds sdk/, web/ and charts/ tags, which
# scripts/latest-version.sh leaves out (DEV-26). The binary inside still
# reports BUILD_VERSION, a snapshot of the commit built: only a release build
# reports the bare tag.
image-version: ## image-version: make image with IMAGE_TAG from the latest server tag (server/v0.1.2 or v0.1.2 builds :0.1.2)
	@tag=$$(scripts/latest-version.sh) || exit 2; \
		$(MAKE) --no-print-directory image IMAGE_TAG="$$tag"

# Checks image, image-data, image-version and clean-image against a stub
# engine: no image is built or removed.
image-targets-test: ## image-targets-test: check the image targets' tags and guards with a stub engine
	scripts/image-targets.test.sh

e2e: ## e2e: bring the compose deployment up and check it (TEST-017 in part, TEST-018)
	deploy/e2e.sh

# SOURCES: the sources to ingest in order, default "cve cpe"; for flags, run
# deploy/tests/full-ingest.sh directly.
full-ingest: ## full-ingest: full real ingests on the vulnfeed-test project, then down -v (deploy/tests/README.md)
	deploy/tests/full-ingest.sh $(SOURCES)

# up builds the images (image), starts serve, and returns once it is running.
# It loads no data: run `make sync` for that (add-make-up-sync O3).
up: image ## up: build the images and start the stack (no data is loaded; see sync)
	$(COMPOSE) up -d --wait

# SYNC: what `make sync` and `make export` load: `all` (default) or one source
# such as `msrc`. ingest exits 3 when some items loaded and others failed: they
# keep their old data and show as unavailable (ADR-006), so both warn and
# succeed; any other failure fails them (add-make-up-sync O1). INGEST_EXIT is
# that handling, run after `code=$$?`, shared so the two cannot drift.
INGEST_EXIT = case $$code in 0) ;; 3) echo "warning: ingest $(SYNC) was partial (exit 3): some items failed and keep their old data; see GET /v1/sources or examples/check-sources.sh" >&2 ;; *) exit $$code ;; esac

sync: ## sync: full synchronization from the feeds into the running stack (SYNC=all); a partial sync warns
	@$(COMPOSE) run --rm ingest $(SYNC); code=$$?; $(INGEST_EXIT)

# export runs the same ingest with VULNFEED_DATA set, so compose binds DEST in
# place of the vfdata volume (ingest-export E2). It needs no running stack.
# abspath because compose resolves a relative bind source against deploy/; a
# space would split DEST into two words, so it is refused. zsh leaves ~ in
# DEST=~/x unexpanded, which would make a directory literally named ~ here.
#
# On Linux (SRV-10) the image's UID 65532 cannot write a DEST your user owns,
# so export maps the writer to you, the way that works for the engine:
# - rootless Podman (`podman info` says so): deploy/compose.rootless.yaml maps
#   your UID and GID to 65532 (--userns keep-id); a plain user override would
#   still land on a subordinate UID;
# - a rootful engine: ingest runs as your UID and GID (VULNFEED_UID and
#   VULNFEED_GID; under sudo, SUDO_UID and SUDO_GID, and a DEST that sudo
#   creates is handed to you).
# With SELinux enforcing, the bind also needs :z (VULNFEED_DATA_MOUNT_OPTS),
# or neither can write. Values you set yourself win. Other systems keep the
# image's user: Podman's macOS machine already shows the files as yours.
# UNAME_S is a variable so export-test can play Linux.
UNAME_S ?= $(shell uname -s)
export: ## export: ingest $(SYNC) into the host directory DEST (default ./data) through the ingest image; a partial run warns
	@case '$(DEST)' in *' '*) echo "DEST must not contain spaces" >&2; exit 2 ;; esac
	@case '$(DEST)' in '~'*) echo "DEST must not start with ~ (your shell did not expand it): use \$$HOME or an absolute path" >&2; exit 2 ;; esac
	@new=0; [ -d '$(DEST)' ] || new=1; mkdir -p '$(DEST)' || exit 2; \
	files='-f deploy/compose.yaml'; \
	if [ '$(UNAME_S)' = Linux ]; then \
		if [ "$$($(ENGINE) info --format '{{.Host.Security.Rootless}}' 2>/dev/null)" = true ]; then \
			files="$$files -f deploy/compose.rootless.yaml"; \
		else \
			VULNFEED_UID=$${VULNFEED_UID:-$${SUDO_UID:-$$(id -u)}}; VULNFEED_GID=$${VULNFEED_GID:-$${SUDO_GID:-$$(id -g)}}; \
			export VULNFEED_UID VULNFEED_GID; \
			if [ "$$new" = 1 ] && [ -n "$${SUDO_UID:-}" ] && [ "$$(id -u)" = 0 ]; then chown "$$VULNFEED_UID:$$VULNFEED_GID" '$(DEST)'; fi; \
		fi; \
		if [ "$$(getenforce 2>/dev/null)" = Enforcing ]; then \
			VULNFEED_DATA_MOUNT_OPTS=$${VULNFEED_DATA_MOUNT_OPTS-:z}; export VULNFEED_DATA_MOUNT_OPTS; \
		fi; \
	fi; \
	VULNFEED_DATA='$(abspath $(DEST))' $(ENGINE) compose $$files run --rm ingest $(SYNC); code=$$?; $(INGEST_EXIT)

# Checks export's Linux handling (rootless, rootful, sudo, SELinux) against a
# stub engine and stub getenforce: nothing runs.
.PHONY: export-test
export-test: ## export-test: check make export's engine and SELinux handling with a stub engine
	scripts/export.test.sh

# --remove-orphans: a stack started before phase 4 still runs the removed
# postgres service (vulnfeed-db, restart: unless-stopped), which plain down
# leaves running, holding its volume and the project network. It removes only
# containers labelled with this file's project, vulnfeed-local.
down: ## down: stop the stack; the data volume is kept
	$(COMPOSE) down --remove-orphans

clean: ## clean: stop the stack and delete its data volume (vfdata, every published source) and bin/
	$(COMPOSE) down -v --remove-orphans
	rm -rf bin

# Removes only the two tags `make image` builds, never another tag or another
# image whose name contains vulnfeed: the charts stack loads version tags, and
# pulled GHCR images share the names. --force also removes a container that
# uses them, so `make up` on a running stack recreates serve. A tag that does
# not exist is skipped.
clean-image: ## clean-image: remove localhost/vulnfeed{,-ingest}:$(IMAGE_TAG) only (default local)
	@for ref in $(SERVE_IMAGE) $(INGEST_IMAGE); do \
		if $(ENGINE) image inspect "$$ref" >/dev/null 2>&1; then $(ENGINE) rmi --force "$$ref" || exit 1; fi; \
	done

schemas: ## schemas: dump the database schemas into the host directory SCHEMA_OUT (default ./schemas)
	./scripts/dump-schemas.sh $(DEST) $(SCHEMA_OUT)

