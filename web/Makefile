# vulnfeed-client: the checks CI runs, one target each. `make check` runs
# them all, in the order ../.github/workflows/web.yml does. The browser check
# of the done gate (/verify-change) needs the vulnfeed stack and stays manual.

PNPM ?= pnpm
PODMAN ?= podman
# The port test/stack.sh publishes the client on, on 127.0.0.1 only.
VULNFEED_CLIENT_TEST_PORT ?= 18090
export VULNFEED_CLIENT_TEST_PORT

# The workflows live at the repository root (../.github/workflows). act runs
# them from there, with the root .actrc (runner image) and the event files in
# ../.github/act. act needs a Docker API socket. DOCKER_HOST wins when set.
# Otherwise: the running Podman machine's local API socket (macOS; plain
# `podman machine inspect` assumes a machine named podman-machine-default),
# else Podman's own socket when it exists (Linux). Recursively expanded, so
# only the ci targets ask Podman.
podman_socket = $(shell \
	m=$$($(PODMAN) machine list --format '{{.Name}} {{.Running}}' 2>/dev/null | awk '$$2 == "true" { sub(/\*$$/, "", $$1); print $$1; exit }'); \
	if [ -n "$$m" ]; then p=$$($(PODMAN) machine inspect "$$m" --format '{{.ConnectionInfo.PodmanSocket.Path}}' 2>/dev/null); \
	else p=$$($(PODMAN) info --format '{{if .Host.RemoteSocket.Exists}}{{.Host.RemoteSocket.Path}}{{end}}' 2>/dev/null); fi; \
	if [ -n "$$p" ]; then echo "unix://$$p" | sed 's|^unix://unix://|unix://|'; fi)
ACT_DOCKER_HOST = $(or $(DOCKER_HOST),$(podman_socket))

REPO_ROOT = $(shell git rev-parse --show-toplevel)

# $(call act_run,<act arguments>): from the repository root, through
# deploy/scripts/act-run.sh. It runs act in a clone when this is a git
# worktree (act copies .git, and a worktree's .git is only a pointer), hands
# act GITHUB_TOKEN by name, and adds --container-daemon-socket=- (the socket
# path does not exist inside the Podman VM) and the container architecture;
# act ignores host-reaching flags in a project .actrc. ACT_ARGS adds act
# arguments: ACT_ARGS='-j changes' with `make ci-pr` (what the pull request
# would check).
define act_run
	@host='$(ACT_DOCKER_HOST)'; \
	if [ -z "$$host" ]; then echo "no container socket: start Podman (podman machine start) or set DOCKER_HOST" >&2; exit 1; fi; \
	cd '$(REPO_ROOT)' && DOCKER_HOST="$$host" deploy/scripts/act-run.sh $(1) $(ACT_ARGS)
endef

.DEFAULT_GOAL := help
.PHONY: help install typecheck lint test format-check links scripts-test build check ci ci-pr ci-release nginx-test test-integration

help: ## Display available targets in alphabetical order
	@printf "Usage:\n  make \033[36m<target>\033[0m\n\nTargets:\n"
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z0-9_.-]+:.*?##/ { printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2 }' $(MAKEFILE_LIST) | sort

# The SDK is a workspace package whose dist/ web imports. A first or frozen
# install builds it through the SDK's `prepare` script, but a no-op install
# (node_modules intact, dist/ deleted) does not, and typecheck then fails; so
# build it here too. It needs npm on PATH (it comes with node).
install: ## install: dependencies from the root pnpm-lock.yaml (fails if stale), then the workspace SDK's dist/
	$(PNPM) install --frozen-lockfile
	$(PNPM) --filter @d-bryan/vulnfeed-sdk-fetch run build

typecheck: ## typecheck: tsc -b
	$(PNPM) typecheck

lint: ## lint: oxlint
	$(PNPM) lint

test: ## test: vitest run
	$(PNPM) test

format-check: ## format-check: prettier --check . (pnpm format writes)
	$(PNPM) exec prettier --check .

links: ## links: README and CONTRIBUTING ../ links stay inside the repo and point at something that exists
	scripts/md-links.test.sh
	scripts/md-links.sh README.md CONTRIBUTING.md

scripts-test: ## scripts-test: the tests of the repo's shell scripts (release-check.sh)
	scripts/release-check.test.sh

build: ## build: tsc -b && vite build, into dist/
	$(PNPM) build

check: typecheck lint test format-check links scripts-test build ## check: every CI check, in CI's order (run make install first)

nginx-test: ## nginx-test: build the image and check its NGINX_* env handling (needs Podman; web.yml's image job, not in check)
	PODMAN='$(PODMAN)' scripts/nginx-env-test.sh

# The suite in integration/ renders every screen in jsdom and sends its requests
# through the client image's nginx to a real server on the invented dataset of
# ../sdk (make -C ../sdk dataset). It needs a container engine and the Go
# toolchain, so it is not part of check.
test-integration: ## test-integration: every screen through nginx against a real server (builds both images and the dataset; needs Podman or PODMAN=docker, not in check)
	$(MAKE) -C ../sdk ENGINE='$(PODMAN)' server-image dataset
	$(PODMAN) build -q -f Dockerfile -t localhost/vulnfeed-client:local .. >/dev/null
	PODMAN='$(PODMAN)' test/stack.sh $(PNPM) exec vitest run --config vitest.integration.config.ts

# web.yml is a reusable workflow that ci.yml calls with `if:` from the changed
# paths, so `ci` runs it directly as a workflow_call. -W names the workflow:
# act would otherwise run every workflow for the event. Only the check job:
# the image job needs a container engine, which act-run.sh withholds from the
# jobs (make nginx-test runs it on the host).
ci: ## ci: the web workflow's check job (../.github/workflows/web.yml) under act (needs Podman or DOCKER_HOST)
	$(call act_run,workflow_call -W .github/workflows/web.yml -j check)

# The root ci.yml as a pull request from a feature branch into master: its
# changes job decides which workflows run, as on GitHub. Jobs that need a
# container engine (the server and web image jobs, the SDK's generator and
# contract steps) fail here, since act-run.sh withholds it: pick others with
# ACT_ARGS.
ci-pr: ## ci-pr: the root CI workflow under act, as a pull request into master (event: ../.github/act/pull_request.json)
	$(call act_run,pull_request -W .github/workflows/ci.yml -e .github/act/pull_request.json)

# release-web.yml's gate for an existing local tag web/vX.Y.Z: the tag is on
# origin/master, and the manifest and web/package.json on its commit say its
# version. The release itself runs no checks of its own: it waits for
# master's ci-ok on that commit, which `make check` stands in for locally.
# Run it from a clone with origin/master.
ci-release: ## ci-release: the release gate (scripts/release-gate.sh) for TAG=web/vX.Y.Z (a local tag); nothing is published
	@case '$(TAG)' in web/v*.*.*) ;; *) echo "usage: make ci-release TAG=web/vX.Y.Z (an existing local tag)" >&2; exit 2 ;; esac
	cd '$(REPO_ROOT)' && scripts/release-gate.sh '$(TAG)' web
