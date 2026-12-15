#!/usr/bin/env bash
# Tests for the root Makefile: <target>-<component> delegates to
# `make -C <component> <target>`, the aggregates reach exactly the
# components that have the target, and no release-<component> target exists
# (there is one release, `make release`, ADR-M009). $(MAKE) is replaced with a stub that records its arguments, so no
# component target runs. The last block checks the Makefile's component
# lists against the component Makefiles, so they cannot drift.
set -u
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/.." && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
stub="$tmp/make-stub"
log="$tmp/calls"
printf '#!/bin/sh\necho "$*" >>"%s"\n' "$log" >"$stub"
chmod +x "$stub"
fail=0

# run_case <description> <expected rc> <expected calls, one per line> <make args...>
run_case() {
	local desc=$1 want_rc=$2 want=$3 out rc got
	shift 3
	: >"$log"
	out=$(make --no-print-directory -C "$root" MAKE="$stub" "$@" 2>&1)
	rc=$?
	got=$(cat "$log")
	if [ "$rc" -ne "$want_rc" ]; then
		echo "FAIL $desc: exit $rc, want $want_rc"
	elif [ "$got" != "$want" ]; then
		echo "FAIL $desc: calls differ"
		printf 'want:\n%s\ngot:\n%s\n' "$want" "$got" | sed 's/^/     /'
	else
		echo "ok   $desc"
		return
	fi
	printf '%s\n' "$out" | sed 's/^/     /'
	fail=1
}

nl='
'
has_target() { grep -Eq "^$2:" "$root/$1/Makefile"; }
run_case "check-server delegates" 0 "-C server check" check-server
run_case "a hyphenated target keeps its name" 0 "-C sdk test-unit" test-unit-sdk
run_case "build-typescript-fetch-sdk" 0 "-C sdk build-typescript-fetch" build-typescript-fetch-sdk
run_case "web" 0 "-C web typecheck" typecheck-web
run_case "deploy" 0 "-C deploy compose-drift" compose-drift-deploy
run_case "charts is an alias for deploy" 0 "-C deploy lint" lint-charts
run_case "docs" 0 "-C docs sync" sync-docs
run_case "check-docs runs the docs CI list" 0 "-C docs test lint build test-site" check-docs
run_case "check: every component" 0 "-C server check${nl}-C sdk check${nl}-C web check${nl}-C deploy check${nl}-C docs test lint build test-site" check
run_case "build: no deploy" 0 "-C server build${nl}-C sdk build${nl}-C web build${nl}-C docs build" build
run_case "test: server, web, docs" 0 "-C server test${nl}-C web test${nl}-C docs test" test
run_case "lint: no sdk" 0 "-C server lint${nl}-C web lint${nl}-C deploy lint${nl}-C docs lint" lint
# package runs the script and no component target, so $(MAKE) is never called:
# a dry run shows the one command.
if [ "$(make --no-print-directory -C "$root" -n package 2>&1)" = "scripts/package.sh" ]; then
	echo "ok   package runs scripts/package.sh"
else
	echo "FAIL package: make -n does not print exactly scripts/package.sh"
	fail=1
fi
# release too: a dry run, so the script itself never starts. Its help line says
# whose command it is.
if [ "$(make --no-print-directory -C "$root" -n release 2>&1)" = "scripts/release.sh" ]; then
	echo "ok   release runs scripts/release.sh"
else
	echo "FAIL release: make -n does not print exactly scripts/release.sh"
	fail=1
fi
if make --no-print-directory -C "$root" help | grep -qE '^  release  .*only the owner'; then
	echo "ok   help says that only the owner runs release"
else
	echo "FAIL help: no release line that says only the owner runs it"
	fail=1
fi
# version runs the script with the version of the command line, and nothing
# without one (an exported VERSION is not a request). version-check runs its
# script. A dry run shows the commands; the real run of the refusal runs none.
if make --no-print-directory -C "$root" -n version VERSION=9.8.7 2>&1 | grep -qxF "env -u MAKEFLAGS -u MFLAGS scripts/set-version.sh '9.8.7'"; then
	echo "ok   version runs scripts/set-version.sh with VERSION"
else
	echo "FAIL version: make -n does not print the set-version command"
	fail=1
fi
out=$(VERSION=9.8.7 make --no-print-directory -C "$root" version 2>&1)
rc=$?
if [ "$rc" -eq 2 ] && [[ $out == *"usage: make version VERSION=X.Y.Z"* ]]; then
	echo "ok   version without VERSION on the command line refuses (exit 2), also with VERSION exported"
else
	echo "FAIL version without VERSION: exit $rc, out: $out"
	fail=1
fi
if [ "$(make --no-print-directory -C "$root" -n version-check 2>&1)" = "scripts/version-check.sh" ]; then
	echo "ok   version-check runs scripts/version-check.sh"
else
	echo "FAIL version-check: make -n does not print exactly scripts/version-check.sh"
	fail=1
fi
# The release is one command at the root. No per-component release exists: the
# root defines no release-<component> target, no component Makefile defines
# release or the targets it was built from, and the help names none.
per_component=$(grep -E '^([a-z-]+ )*release-[a-z]+( [a-z-]+)*:' "$root/Makefile" || true)
if [ -z "$per_component" ]; then
	echo "ok   the root Makefile defines no release-<component> target"
else
	echo "FAIL the root Makefile defines: $per_component"
	fail=1
fi
if make --no-print-directory -C "$root" help | grep -qE '^  release-[a-z]'; then
	echo "FAIL help lists a release-<component> target"
	fail=1
else
	echo "ok   help lists no release-<component> target"
fi
# The old per-component names must fail, not run anything: a pattern rule sends
# release-<component> to `make -C <component> release`, which does not exist.
# make -n only: should a rule ever appear, nothing is run, and the output must
# not reach the owner's release script either way.
for t in release-server release-sdk release-web release-deploy release-charts release-docs; do
	out=$(make --no-print-directory -C "$root" -n "$t" 2>&1)
	rc=$?
	if [ "$rc" -ne 0 ] && [[ $out != *scripts/release.sh* ]]; then
		echo "ok   make -n $t fails and never reaches scripts/release.sh"
	else
		echo "FAIL make -n $t: exit $rc, out: $out"
		fail=1
	fi
done
release_fail=0
for c in server sdk web deploy docs; do
	for target in release release-snapshot release-test ci-release; do
		if has_target "$c" "$target"; then
			echo "FAIL $c/Makefile still defines $target"
			release_fail=1
		fi
	done
done
if [ "$release_fail" -eq 0 ]; then
	echo "ok   no component Makefile defines a release target"
else
	fail=1
fi
run_case "no target prints help only" 0 ""
run_case "help" 0 "" help

# The lists match the component Makefiles: a component is in a list exactly
# when its Makefile defines the target. docs is in CHECK_COMPONENTS through
# check-docs, which is right only while docs has no check target.
lists_fail=0
list() { sed -n "s/^$1[[:space:]]*:=[[:space:]]*//p" "$root/Makefile"; }
for pair in CHECK_COMPONENTS:check BUILD_COMPONENTS:build TEST_COMPONENTS:test LINT_COMPONENTS:lint; do
	var=${pair%%:*} target=${pair#*:}
	members=" $(list "$var") "
	for c in server sdk web deploy docs; do
		in_list=no
		case "$members" in *" $c "*) in_list=yes ;; esac
		if [ "$var" = CHECK_COMPONENTS ] && [ "$c" = docs ]; then
			if has_target docs check; then
				echo "FAIL docs now defines check: delegate check-docs to it"
				lists_fail=1
			elif [ "$in_list" = no ]; then
				echo "FAIL docs left CHECK_COMPONENTS"
				lists_fail=1
			fi
			continue
		fi
		if has_target "$c" "$target"; then defined=yes; else defined=no; fi
		if [ "$in_list" != "$defined" ]; then
			echo "FAIL $var: $c in list=$in_list, $c/Makefile defines $target=$defined"
			lists_fail=1
		fi
	done
done
if [ "$lists_fail" -eq 0 ]; then
	echo "ok   component lists match the component Makefiles"
else
	fail=1
fi

exit $fail
