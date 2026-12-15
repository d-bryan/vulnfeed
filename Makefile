# vulnfeed monorepo: one entry point that delegates to the component
# Makefiles (owner decision 2026-12-14, amending D8). It defines no build
# steps of its own: each component's Makefile stays the source of its
# targets and assumes its own directory as cwd, which is why this file
# delegates with `make -C` instead of including them (they all define
# check, and several define build, lint, test and help). The mise tasks
# (`mise run check`) stay as they are. The targets of its own are `package`
# (scripts/package.sh), the version pair (scripts/set-version.sh and
# scripts/version-check.sh) and `release` (scripts/release.sh).
#
#   make <target>-<component>   make -C <component> <target>
#                               components: server sdk web deploy docs;
#                               charts is an alias for deploy
#   make check|build|test|lint  that target in every component that has it
#   make package                everything a release contains, into dist/ (a
#                               GoReleaser snapshot: nothing is published)
#   make version VERSION=X.Y.Z
#                               write the version everywhere (VERSION, the SDK,
#                               web, both charts, the image tags, a changelog
#                               section) and regenerate what carries it
#   make version-check          fail when those places disagree
#   make release                only the owner runs it: check that master may be
#                               released, then push vX.Y.Z and sdk/go/vX.Y.Z,
#                               which starts the release workflow
#   make help
#
# GNU make 3.81 compatible (the make macOS ships).
# scripts/root-makefile.test.sh checks the delegation and the lists below.

COMPONENTS := server sdk web deploy docs

# Which components have each aggregate target. The test fails when a
# component Makefile gains or loses one of these, so the lists stay true.
# docs has no check target: check-docs runs its CI list instead (00 §6,
# docs/mise.toml).
CHECK_COMPONENTS := server sdk web deploy docs
BUILD_COMPONENTS := server sdk web docs
TEST_COMPONENTS  := server web docs
LINT_COMPONENTS  := server web deploy docs

.DEFAULT_GOAL := help
.SUFFIXES:

.PHONY: help check build test lint package version version-check release
help: ## List the targets
	@printf 'Usage:\n  make <target>-<component>   make -C <component> <target> (%s; charts = deploy)\n\nTargets:\n' '$(COMPONENTS)'
	@printf '  %-18s %s\n' \
		check 'check in $(CHECK_COMPONENTS)' \
		build 'build in $(BUILD_COMPONENTS)' \
		test 'test in $(TEST_COMPONENTS)' \
		lint 'lint in $(LINT_COMPONENTS)' \
		version 'set the version everywhere: make version VERSION=X.Y.Z (scripts/set-version.sh)' \
		version-check 'fail when VERSION, the SDK, web, the charts, the image tags or CHANGELOG.md disagree' \
		package 'every archive, chart and checksums.txt of a release into dist/; nothing published (scripts/package.sh)' \
		release 'only the owner runs it: push the tags of VERSION, which publishes it (scripts/release.sh)' \
		help 'this list'

check: $(addprefix check-,$(CHECK_COMPONENTS))
build: $(addprefix build-,$(BUILD_COMPONENTS))
test: $(addprefix test-,$(TEST_COMPONENTS))
lint: $(addprefix lint-,$(LINT_COMPONENTS))

# Builds every component and packages it as a GoReleaser snapshot, with no
# image digests and nothing published (design section 8). The release stage
# calls scripts/package.sh --release itself.
package:
	scripts/package.sh

# VERSION must be given on the command line: an exported VERSION of the
# environment is not a request. The environment drops MAKEFLAGS so the command
# line variable does not reach the generators' Makefiles, which could read it
# as one of their own.
version:
	@test '$(origin VERSION)' = 'command line' || { echo 'usage: make version VERSION=X.Y.Z' >&2; exit 2; }
	env -u MAKEFLAGS -u MFLAGS scripts/set-version.sh '$(VERSION)'

version-check:
	scripts/version-check.sh

# Publishes, and cannot be undone: the pushed vX.Y.Z tag starts release.yml.
# The script refuses unless the commit is origin/master's and passed ci-ok.
release:
	scripts/release.sh

# docs has no check target; this is the list its CI job and mise task run.
.PHONY: check-docs
check-docs:
	$(MAKE) -C docs test lint build test-site

# There is one release (`make release` above) and no release-<component>:
# the one-version model has no per-component release (ADR-M009). The pattern
# rules below would send `make release-server` to `make -C server release`,
# which no component defines (scripts/root-makefile.test.sh checks that).
%-server:
	$(MAKE) -C server $*
%-sdk:
	$(MAKE) -C sdk $*
%-web:
	$(MAKE) -C web $*
%-deploy:
	$(MAKE) -C deploy $*
%-charts:
	$(MAKE) -C deploy $*
%-docs:
	$(MAKE) -C docs $*
