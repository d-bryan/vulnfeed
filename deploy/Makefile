# Works with GNU make 3.81 (the macOS default) as well as CI's newer make.
# 3.81 has no .SHELLFLAGS, so recipes stay short and anything that needs
# `set -euo pipefail` lives in scripts/.
SHELL := bash
.DEFAULT_GOAL := help

# The components live in the same repository: server/, web/ and sdk/ next to
# deploy/. The repository root is git's top level, so each worktree resolves to
# its own tree. Override REPO_ROOT (or a single *_SRC) to point elsewhere.
REPO_ROOT ?= $(shell git rev-parse --show-toplevel)
VULNFEED_SRC ?= $(REPO_ROOT)/server
CLIENT_SRC ?= $(REPO_ROOT)/web
SDK_SRC ?= $(REPO_ROOT)/sdk

KIND_CLUSTER := vulnfeed
KUBE_CONTEXT := kind-$(KIND_CLUSTER)
# Kubernetes version of the node image in kind/cluster.yaml.
KUBE_VERSION := 1.37.0

# Recipes use the versions pinned in mise.toml even when other copies (e.g.
# Homebrew's) come first on PATH. Without mise, PATH is left as it is.
export PATH := $(shell mise bin-paths 2>/dev/null | tr '\n' ':')$(PATH)

# kind drives Podman through the docker-compatible CLI.
export KIND_EXPERIMENTAL_PROVIDER := podman

# Helm plugins live in the repo (git-ignored), never in the user's Helm dirs.
export HELM_DATA_HOME := $(CURDIR)/.cache/helm
# helm-unittest release tarball; the hash is the one in its signed .prov file.
export HELM_UNITTEST_VERSION := 1.3.0
export HELM_UNITTEST_SHA256 := cc13dc1d4a50327f99472d9b058dda56024aa846e418358ccdf7d740fe544ed6

CHARTS := $(notdir $(wildcard charts/*))

# What `make check` runs, and exactly the targets the jobs of the CI chain
# (deploy.yml, deploy-build.yml, deploy-test.yml, deploy-package.yml) call;
# scripts/parity-check.sh compares them. The branch rule is not here: it is
# the repository-wide job in the root branch-flow.yml (MR-DEP-013).
CHECK_TARGETS := version-check lint render-check unit package repo-check compose-drift

# Every tracked shell script.
SHELL_FILES = $(shell git ls-files '*.sh')

# Tilt builds through the Docker API, not the docker CLI. On Podman it needs
# the machine's API socket and BuildKit off (Podman's API has no BuildKit
# session endpoint). Looked up only when a Tilt target runs.
TILT_DOCKER_HOST = $(or $(DOCKER_HOST),$(shell scripts/podman-socket.sh))
# This checkout's Tiltfile, at the repository root (its paths are relative to
# it: charts and values are deploy/...), so make -C deploy up works from
# anywhere. REPO_ROOT only moves where the components are found.
TILTFILE ?= $(abspath $(CURDIR)/../Tiltfile)
# Tiltfile options, e.g. make up TILT_ARGS=--from-source (build serve from
# server/). VULNFEED_IMAGE_TAG picks the local images' tag (0.1.3).
TILT_ARGS ?=
tilt_args = $(if $(strip $(TILT_ARGS)),-- $(TILT_ARGS))
define tilt_env_check
	@if [ -z '$(TILT_DOCKER_HOST)' ]; then echo "no container socket: start Podman (podman machine start) or set DOCKER_HOST" >&2; exit 1; fi
endef

# act runs the repository root's .github/workflows locally in containers (the
# root .actrc maps ubuntu-24.04 to the runner image), through the same Podman
# socket as Tilt. scripts/act-run.sh runs it from the repository root and does
# the rest: the worktree clone, the token, the flags; see its header.
ACT_DOCKER_HOST = $(or $(DOCKER_HOST),$(shell scripts/podman-socket.sh))
act_run = DOCKER_HOST='$(ACT_DOCKER_HOST)' scripts/act-run.sh

.PHONY: help
help: ## List the targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_.-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: tools
tools: ## Install the pinned tools (mise.toml) and Helm plugins
	mise install
	scripts/install-helm-plugins.sh

.PHONY: check
check: $(CHECK_TARGETS) ## Run every check CI runs

.PHONY: version-check
version-check: ## The charts share one version, the manifest's (.release-please-manifest.json deploy), with release-please's marker
	scripts/version-check.sh

.PHONY: release
release: package ## release-charts.yml only: package, push the charts to GHCR, attach them to TAG's GitHub Release (a dry run off GitHub Actions)
	scripts/release.sh

.PHONY: package
package: ## helm package each chart into dist/
	helm package $(addprefix charts/,$(CHARTS)) -d dist/

.PHONY: repo-check
repo-check: pin-check parity-check script-test hooks-test shell-lint docs-check ## Pins, CI parity, script and hook tests, shell lint, chart READMEs

.PHONY: compose-drift
compose-drift: ## compose/compose.published.yaml keeps the hardening of server/deploy's compose files and compose/compose.yaml (needs podman or docker compose)
	scripts/compose-drift.sh

.PHONY: pin-check
pin-check: ## Actions by SHA, images by digest, no -latest runners or :latest tags
	scripts/pin-check.sh

.PHONY: parity-check
parity-check: ## The CI workflow's make targets equal CHECK_TARGETS
	scripts/parity-check.sh

.PHONY: docs
docs: ## Regenerate the chart READMEs from README.md.gotmpl, Chart.yaml and values.yaml (helm-docs)
	helm-docs --chart-search-root charts --sort-values-order file

.PHONY: docs-check
docs-check: ## The committed chart READMEs match what make docs generates
	scripts/docs-check.sh

.PHONY: hooks-test
hooks-test: ## Run the Claude Code hooks' tests (the repository root's .claude/hooks, MR-ROOT-050)
	bash "$$(git rev-parse --show-toplevel)/.claude/hooks/test/run.sh"

.PHONY: shell-lint
shell-lint: ## shellcheck and shfmt -d every tracked .sh
	shellcheck -x $(SHELL_FILES)
	shfmt -d $(SHELL_FILES)

.PHONY: lint
lint: ## helm lint --strict each chart with its minimal and dev values
	@for c in $(CHARTS); do \
		for v in values/ci/minimal-$$c.yaml values/dev/$$c.yaml; do \
			echo "helm lint --strict charts/$$c -f $$v"; \
			helm lint --strict --quiet "charts/$$c" -f "$$v" || exit 1; \
		done; \
	done

.PHONY: render-check
render-check: ## Render each chart and schema-check it; pin and Service-type checks
	KUBE_VERSION=$(KUBE_VERSION) scripts/render-check.sh $(CHARTS)

.PHONY: unit
unit: ## Run the charts' unit tests (helm-unittest)
	helm unittest $(addprefix charts/,$(CHARTS))

.PHONY: script-test
script-test: ## Run the shell scripts' tests (scripts/tests/*.test.sh)
	@for t in scripts/tests/*.test.sh; do \
		echo "== $$t"; \
		bash "$$t" || exit 1; \
	done

.PHONY: ci
ci: ## The charts' CI chain (deploy.yml) under act (needs Podman or DOCKER_HOST)
	$(act_run) workflow_dispatch -W .github/workflows/deploy.yml

.PHONY: ci-pr-master-bad
ci-pr-master-bad: ## Passes only if ci.yml's branch-flow job, under act, refuses a non-feature branch (staging) into master
	$(act_run) --expect-refusal "branch-check: only feature/<name> branches merge into master" \
		pull_request -W .github/workflows/ci.yml -e .github/act/pr-master-bad.json -j branch-flow

# The release for the charts' version tag, as a dry run: nothing is pushed or
# uploaded off GitHub Actions (scripts/release.sh prints the commands). It
# runs make release, the step release-charts.yml runs, without act: the
# workflow is only callable (workflow_call), so act has no event to start it
# with. The tag must be on master; locally the work usually isn't yet, so this
# checks it against the current branch.
CHART_VERSION = $(shell sed -nE 's/^version:[[:space:]]*"?([^"[:space:]]+)"?.*/\1/p' charts/vulnfeed/Chart.yaml)
.PHONY: ci-release
ci-release: ## The release (make release) for charts/v<chart version>, as a dry run
	RELEASE_DRY_RUN=1 TAG=charts/v$(CHART_VERSION) RELEASE_VERSION=$(CHART_VERSION) \
		RELEASE_BRANCH=$(shell git rev-parse --abbrev-ref HEAD) $(MAKE) release

.PHONY: up
up: cluster ## Create the cluster if needed and run tilt up (TILT_ARGS=--from-source builds serve)
	$(tilt_env_check)
	DOCKER_HOST='$(TILT_DOCKER_HOST)' DOCKER_BUILDKIT=0 tilt up --file '$(TILTFILE)' --context $(KUBE_CONTEXT) $(tilt_args)

.PHONY: e2e
e2e: cluster ## Create the cluster if needed and run tilt ci: exits 0 once the stack and smoke checks pass
	$(tilt_env_check)
	DOCKER_HOST='$(TILT_DOCKER_HOST)' DOCKER_BUILDKIT=0 tilt ci --file '$(TILTFILE)' --context $(KUBE_CONTEXT) --timeout 45m $(tilt_args)

.PHONY: down
down: ## tilt down, then delete the kind cluster
	-tilt down --file '$(TILTFILE)' --context $(KUBE_CONTEXT)
	$(MAKE) cluster-delete

.PHONY: cluster
cluster: ## Create the kind cluster "vulnfeed" if it doesn't exist
	@if kind get clusters | grep -qx '$(KIND_CLUSTER)'; then \
		echo "kind cluster $(KIND_CLUSTER) already exists"; \
	else \
		kind create cluster --name '$(KIND_CLUSTER)' --config kind/cluster.yaml --wait 120s; \
	fi

.PHONY: cluster-delete
cluster-delete: ## Delete the kind cluster "vulnfeed"
	kind delete cluster --name '$(KIND_CLUSTER)'
