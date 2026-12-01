# vulnfeed-client: the checks CI runs, one target each. `make check` runs
# them all, in the order .github/workflows/ci.yml does. The browser check of
# the done gate (/verify-change) needs the vulnfeed stack and stays manual.

PNPM ?= pnpm

.DEFAULT_GOAL := help
.PHONY: help install typecheck lint test format-check build check

help: ## Display available targets in alphabetical order
	@printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_.-]+:.*?##/ { printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST) | sort

install: ## install: dependencies from pnpm-lock.yaml; fails if the lockfile is stale
	$(PNPM) install --frozen-lockfile

typecheck: ## typecheck: tsc -b
	$(PNPM) typecheck

lint: ## lint: oxlint
	$(PNPM) lint

test: ## test: vitest run
	$(PNPM) test

format-check: ## format-check: prettier --check . (pnpm format writes)
	$(PNPM) exec prettier --check .

build: ## build: tsc -b && vite build, into dist/
	$(PNPM) build

check: typecheck lint test format-check build ## check: every CI check, in CI's order (run make install first)
