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

# kind drives Podman, which answers to the docker CLI on this machine.
export KIND_EXPERIMENTAL_PROVIDER := podman

.PHONY: help
help: ## List the targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z_-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: tools
tools: ## Install the pinned tools from mise.toml
	mise install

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
