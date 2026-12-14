.DEFAULT_GOAL := help
.PHONY: help dev build preview test test-site sync sync-check erd erd-check examples-check lint

help: ## Display available targets in alphabetical order
	@printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_.-]+:.*?##/ { printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST) | sort

dev: ## Run the astro server in dev mode 
	pnpm dev

build: ## Build and package the docs
	pnpm build

preview: ## Preview the build locally
	pnpm preview

test: ## Run the tests for the source
	node --test 'scripts/test/**/*.test.mjs'

test-site: ## Run the tests for the site
	node --test 'scripts/site-test/**/*.test.mjs'

sync: ## Sync the documentation from the other projects
	node scripts/sync-docs.mjs

sync-check: ## Pre-check for sync
	node scripts/sync-docs.mjs --check

erd: ## Build src/data/db.json from the synced src/data/schemas.json
	node scripts/erd.mjs

erd-check: ## Fail if src/data/db.json is stale
	node scripts/erd.mjs --check

# Local only: needs `MISE_ENV=examples mise install` once.
# LANG=<group> runs one group. LANG is also a shell locale variable, so only a command-line value counts.
examples-check: ## Check the SDK examples against the SDK (local only; LANG=<group> for one)
	MISE_ENV=examples mise exec -- node scripts/examples-check.mjs $(if $(filter command line,$(origin LANG)),--lang=$(LANG))

# The docs workflow lives at the repository root (MR-DOC-041); actionlint finds .github/workflows from the git root.
lint: ## Run actionlint on the docs workflow
	actionlint ../.github/workflows/docs.yml
