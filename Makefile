# Local entry points. `make check` is the local gate: lint, unit tests, hook
# tests, the committed spec (TEST-005), breaking changes against master
# (TEST-006), go mod tidy -diff, OpenSpec validation of the specs and the
# planning-complete changes, and the secret scan of the whole git history.
# CI (.github/workflows/ci.yml) runs lint, the unit tests, the spec diff, the
# breaking-change check and the secret scan, and nothing that needs a
# database: run `make test-integration` and `make e2e` by hand
# (simplify-ci-release).
ENGINE ?= podman
GOLANGCI_LINT := go tool -modfile=tools/golangci-lint/go.mod golangci-lint
# gitleaks has its own module file so its dependencies never move
# golangci-lint's (add-secret-scan D2).
GITLEAKS := go tool -modfile=tools/gitleaks/go.mod gitleaks
# oasdiff too has its own module file (add-staging-branch-flow D3).
OASDIFF := go tool -modfile=tools/oasdiff/go.mod oasdiff
GO_LICENSES := go tool -modfile=tools/go-licenses/go.mod go-licenses
GORELEASER := go tool -modfile=tools/goreleaser/go.mod goreleaser
# api-breaking compares REVISION with BASE's committed api/openapi-3.0.yaml.
BASE ?= master
REVISION ?= api/openapi-3.0.yaml
COMPOSE = $(ENGINE) compose -f deploy/compose.yaml
SYNC ?= all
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
.PHONY: build test test-integration lint spec tidy openspec check image e2e full-ingest hooks-test secret-scan api-breaking git-hooks licences release-snapshot release-check up sync down clean clean-image

help: ## Display available targets in alphabetical order
	@printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_.-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST) | sort

build: ## build: compile the single binary to bin/vulnfeed (NFR-004)
	go build -o bin/vulnfeed ./cmd/vulnfeed

test: ## test: run every unit test with the race detector
	go test -race ./...

test-integration: ## test-integration: unit and integration tests against PostgreSQL (testcontainers)
	$(INTEGRATION_ENV) go test -race -tags integration -timeout 15m ./...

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
secret-scan: ## secret-scan: gitleaks over the whole git history (pinned in tools/gitleaks/go.mod)
	$(GITLEAKS) git --log-opts=--all --redact --no-banner --verbose \
		--report-format json --report-path "$${TMPDIR:-/tmp}/vulnfeed-gitleaks-report.json" .

# TEST-006 (add-staging-branch-flow D3): a breaking change to the 3.0.3
# contract fails unless info.version got a major increase (oasdiff's
# MISSING-VERSION-BUMP; below 1.0.0 oasdiff counts the minor as the major).
# CI passes BASE: a pull request's target branch, or master for a push to
# staging. A BASE without the file has nothing to compare and passes.
api-breaking: ## api-breaking: TEST-006, breaking changes in api/openapi-3.0.yaml against BASE (default master) need a major version bump
	@base=$$(mktemp) && trap 'rm -f "$$base"' EXIT; \
	if ! git show "$(BASE):api/openapi-3.0.yaml" >"$$base" 2>/dev/null; then \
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
		--ignore github.com/d-bryan/vulnfeed --ignore github.com/inconshreveable/log15
	@d=$$(go list -m -f '{{.Dir}}' github.com/inconshreveable/log15) && \
		mkdir -p build/licences/github.com/inconshreveable/log15 && \
		cp "$$d/LICENSE" build/licences/github.com/inconshreveable/log15/LICENSE

# Release archives (add-goreleaser D2, D4): linux, windows and darwin on
# amd64 and arm64, tar.gz (zip on Windows) with LICENSE, README.md and the
# generated licences, and a SHA-256 checksums.txt, into dist/. Nothing is
# published. Verify: cd dist && shasum -a 256 -c checksums.txt
release-snapshot: ## release-snapshot: build every release archive and checksums.txt into dist/ (goreleaser, nothing published)
	$(GORELEASER) release --snapshot --clean

release-check: ## release-check: validate .goreleaser.yml
	$(GORELEASER) check

# The pre-commit rules (add-staging-branch-flow D5) live in .githooks/; this
# points the clone's git at them. Undo: git config --unset core.hooksPath.
git-hooks: ## git-hooks: enable the pre-commit rules in .githooks (staged secret scan, Go format, go mod tidy)
	git config core.hooksPath .githooks

hooks-test: ## hooks-test: table tests for the Claude Code hooks in .claude/hooks
	.claude/hooks/test/run.sh

tidy: ## tidy: fail if go.mod or go.sum is not tidy (prints the diff)
	go mod tidy -diff

# The openspec-validate hook's rule (strengthen-test-suite O1): the specs,
# and each active change whose planning is complete; a change paused on an
# owner decision is skipped. Needs jq.
openspec: ## openspec: validate the specs and every planning-complete change (skipped without the CLI)
	@if ! command -v openspec >/dev/null 2>&1; then echo 'skip openspec validate: openspec CLI missing'; exit 0; fi; \
	openspec validate --specs --strict --no-interactive || exit 1; \
	for c in $$(openspec list --json | jq -r '.changes[].name'); do \
		planned=$$(openspec status --change "$$c" --json | jq -r '.isPlanningComplete // .isComplete // false'); \
		if [ "$$planned" = true ]; then openspec validate "$$c" --type change --strict --no-interactive || exit 1; \
		else echo "skip $$c: planning not complete"; fi; \
	done

check: lint test hooks-test spec api-breaking tidy openspec secret-scan ## check: lint, test, hook tests, a stale committed spec (TEST-005), breaking changes (TEST-006), tidy, OpenSpec, secret scan
	git diff --exit-code api/

image: clean-image ## image: remove, then build the serve and ingest images the compose file uses
	@$(ENGINE) build --target serve -t localhost/vulnfeed:local -f Dockerfile .
	@$(ENGINE) build --target ingest -t localhost/vulnfeed-ingest:local -f Dockerfile .
	@echo ""
	@$(ENGINE) image ls --format="{{.Repository}}:{{.Tag}}" | grep vulnfeed

e2e: ## e2e: bring the compose deployment up and check it (TEST-017 in part, TEST-018)
	deploy/e2e.sh

# SOURCES: the sources to ingest in order, default "cve cpe"; for flags, run
# deploy/tests/full-ingest.sh directly.
full-ingest: ## full-ingest: full real ingests on the vulnfeed-test project, then down -v (deploy/tests/README.md)
	deploy/tests/full-ingest.sh $(SOURCES)

# up builds the images (image), starts PostgreSQL and serve, and returns once
# PostgreSQL is healthy and serve is running. It loads no data: run
# `make sync` for that (add-make-up-sync O3).
up: image ## up: build the images and start the stack (no data is loaded; see sync)
	$(COMPOSE) up -d --wait

# SYNC: what `make sync` loads: `all` (default) or one source such as `msrc`.
# ingest exits 3 when some items loaded and others failed: they keep their
# old data and show as unavailable (ADR-006), so sync warns and succeeds;
# any other failure fails it (add-make-up-sync O1).
sync: ## sync: full synchronization from the feeds into the running stack (SYNC=all); a partial sync warns
	@$(COMPOSE) run --rm ingest $(SYNC); code=$$?; \
	case $$code in \
	0) ;; \
	3) echo "warning: ingest $(SYNC) was partial (exit 3): some items failed and keep their old data; see GET /v1/sources or examples/check-sources.sh" >&2 ;; \
	*) exit $$code ;; \
	esac

down: ## down: stop the stack; the data volume is kept
	$(COMPOSE) down

clean: ## clean: stop the stack and delete its data volume (every loaded source and the roles) and bin/
	$(COMPOSE) down -v
	rm -rf bin

# --force also removes any container that uses the images, so `make up` on a
# running stack recreates serve. -r: GNU xargs would otherwise run rmi once
# with no image when none exists; BSD xargs accepts it and skips anyway.
clean-image: ## clean-image: remove the built vulnfeed images
	@echo "Removing vulnfeed images..."
	@$(ENGINE) image ls --format="{{.Repository}}:{{.Tag}}" | grep vulnfeed | xargs -r $(ENGINE) rmi --force

