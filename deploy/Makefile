# Works with GNU make 3.81 (the macOS default) as well as CI's newer make.
# 3.81 has no .SHELLFLAGS, so recipes stay short and anything that needs
# `set -euo pipefail` lives in scripts/.
SHELL := bash
.DEFAULT_GOAL := help

# Sibling checkouts are found from git's common dir, so the paths are the same
# from the main checkout and from any worktree under .claude/worktrees/.
VF_ROOT ?= $(abspath $(shell git rev-parse --path-format=absolute --git-common-dir)/../..)
VULNFEED_SRC ?= $(VF_ROOT)/vulnfeed
CLIENT_SRC ?= $(VF_ROOT)/vulnfeed-client
SDK_SRC ?= $(VF_ROOT)/vulnfeed-sdk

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

# What `make check` runs, and exactly the targets the CI workflow's jobs call
# (scripts/parity-check.sh compares them). sync-check is local only: CI has
# no vulnfeed checkout.
CHECK_TARGETS := branch-check lint render-check unit package repo-check

# Every tracked shell script except the upstream copy, which is never edited.
SHELL_FILES = $(filter-out charts/vulnfeed/files/10-roles.sh,$(shell git ls-files '*.sh'))

# Tilt builds through the Docker API, not the docker CLI. On Podman it needs
# the machine's API socket and BuildKit off (Podman's API has no BuildKit
# session endpoint). Looked up only when a Tilt target runs.
TILT_DOCKER_HOST = $(or $(DOCKER_HOST),$(shell scripts/podman-socket.sh))
# Tiltfile options, e.g. make up TILT_ARGS=--ingest-all
TILT_ARGS ?=
tilt_args = $(if $(strip $(TILT_ARGS)),-- $(TILT_ARGS))
define tilt_env_check
	@if [ -z '$(TILT_DOCKER_HOST)' ]; then echo "no container socket: start Podman (podman machine start) or set DOCKER_HOST" >&2; exit 1; fi
endef

# act runs .github/workflows/ci.yml locally in containers (.actrc maps
# ubuntu-24.04 to the runner image). It needs the same Docker API socket as
# Tilt. --container-daemon-socket=- stops act bind-mounting that socket path
# into the jobs: on macOS it doesn't exist inside the Podman VM, and the jobs
# don't need a container engine. act ignores host-reaching flags in a project
# .actrc, so the flag is passed here. When `gh auth token` has a token, it is
# handed over as the GITHUB_TOKEN secret (read from env, never on argv) so
# mise-action's downloads aren't rate-limited.
#
# --action-offline-mode reuses an action already in act's cache instead of
# re-fetching it for every job: parallel jobs re-fetching the same action
# raced and read it half-written. act runs in the directory
# scripts/act-tree.sh prints: this checkout, or, from a git worktree (whose
# .git is a file pointing outside what act copies), a temporary clone with the
# working tree laid over it, removed afterwards.
ACT_DOCKER_HOST = $(or $(DOCKER_HOST),$(shell scripts/podman-socket.sh))
# $(call act_run,<act arguments>)
define act_run
	@host='$(ACT_DOCKER_HOST)'; \
	if [ -z "$$host" ]; then echo "no container socket: start Podman (podman machine start) or set DOCKER_HOST" >&2; exit 1; fi; \
	secret=; GITHUB_TOKEN=$$(gh auth token 2>/dev/null || true); export GITHUB_TOKEN; \
	if [ -n "$$GITHUB_TOKEN" ]; then secret='-s GITHUB_TOKEN'; fi; \
	tree=$$(scripts/act-tree.sh) || exit 1; \
	echo "act $(1) $$secret  (in $$tree, DOCKER_HOST=$$host)"; \
	rc=0; (cd "$$tree" && DOCKER_HOST="$$host" act $(1) $$secret --action-offline-mode --container-daemon-socket=-) || rc=$$?; \
	if [ "$$tree" != "$$(pwd -P)" ]; then rm -rf "$$(dirname "$$tree")"; fi; \
	exit $$rc
endef

.PHONY: help
help: ## List the targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_.-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: tools
tools: ## Install the pinned tools (mise.toml) and Helm plugins
	mise install
	scripts/install-helm-plugins.sh

.PHONY: check
check: $(CHECK_TARGETS) sync-check ## Run every check CI runs, plus sync-check

.PHONY: branch-check
branch-check: ## Only staging merges into master (BASE_REF/HEAD_REF from CI's env)
	scripts/branch-check.sh

.PHONY: package
package: ## helm package each chart into dist/
	helm package $(addprefix charts/,$(CHARTS)) -d dist/

.PHONY: repo-check
repo-check: pin-check parity-check script-test hooks-test shell-lint ## Pins, CI parity, script and hook tests, shell lint

.PHONY: pin-check
pin-check: ## Actions by SHA, images by digest, no -latest runners or :latest tags
	scripts/pin-check.sh

.PHONY: parity-check
parity-check: ## The CI workflow's make targets equal CHECK_TARGETS
	scripts/parity-check.sh

.PHONY: hooks-test
hooks-test: ## Run the Claude Code hooks' tests
	bash .claude/hooks/test/run.sh

.PHONY: shell-lint
shell-lint: ## shellcheck and shfmt -d every tracked .sh (except the upstream 10-roles.sh)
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

.PHONY: sync
sync: ## Copy roles.sql and 10-roles.sh from the vulnfeed checkout
	cp "$(VULNFEED_SRC)/deploy/sql/roles.sql" charts/vulnfeed/files/roles.sql
	cp "$(VULNFEED_SRC)/deploy/initdb/10-roles.sh" charts/vulnfeed/files/10-roles.sh

.PHONY: sync-check
sync-check: ## Check the copied role files match the vulnfeed checkout
	VULNFEED_SRC="$(VULNFEED_SRC)" scripts/sync-check.sh

.PHONY: ci
ci: ## The CI workflow under act, as a push (needs Podman or DOCKER_HOST)
	$(call act_run,push)

.PHONY: ci-pr
ci-pr: ## The CI workflow under act, as a pull request into staging
	$(call act_run,pull_request -e .github/act/pr-staging.json)

.PHONY: ci-pr-master
ci-pr-master: ## The CI workflow under act, as a pull request from staging into master
	$(call act_run,pull_request -e .github/act/pr-master.json)

.PHONY: ci-pr-master-bad
ci-pr-master-bad: ## branch-flow under act must refuse a feature branch into master
	@if $(MAKE) --no-print-directory act-pr-master-bad; then \
		echo "ci-pr-master-bad: branch-flow accepted a feature branch into master" >&2; exit 1; \
	else \
		echo "ci-pr-master-bad: ok, branch-flow refused it"; \
	fi

.PHONY: act-pr-master-bad
act-pr-master-bad:
	$(call act_run,pull_request -e .github/act/pr-master-bad.json -j branch-flow)

.PHONY: up
up: cluster ## Create the cluster if needed and run tilt up (TILT_ARGS=--ingest-all loads everything)
	$(tilt_env_check)
	DOCKER_HOST='$(TILT_DOCKER_HOST)' DOCKER_BUILDKIT=0 tilt up --context $(KUBE_CONTEXT) $(tilt_args)

.PHONY: e2e
e2e: cluster ## Create the cluster if needed and run tilt ci: exits 0 once the stack and smoke checks pass
	$(tilt_env_check)
	DOCKER_HOST='$(TILT_DOCKER_HOST)' DOCKER_BUILDKIT=0 tilt ci --context $(KUBE_CONTEXT) --timeout 45m $(tilt_args)

.PHONY: down
down: ## tilt down, then delete the kind cluster
	-tilt down --context $(KUBE_CONTEXT)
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
