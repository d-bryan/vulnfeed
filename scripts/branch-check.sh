#!/usr/bin/env bash
# Branch flow for the whole repository (MR-ROOT-040; SDK ADR-0023, the charts'
# rule): a pull request into master comes from a feature/<name> branch, from
# Dependabot (dependabot/..., the prefix it always uses) or from release-please
# (release-please--branches--master--components--<component>, the branch
# name it always uses for a release pull request; ADR-M003). master is never
# the source of a pull request, whatever the base. Anything else is refused.
# CI passes the pull request's refs through env (BASE_REF, HEAD_REF), never on
# the command line. BASE_REF is empty on a push or a local run, which passes.
set -euo pipefail

base=${BASE_REF:-}
head=${HEAD_REF:-}

if [ -n "$base" ] && [ "$head" = master ]; then
	echo "branch-check: master is never the source of a pull request (this pull request merges 'master' into '$base')" >&2
	exit 1
fi
if [ "$base" = master ]; then
	case "$head" in
	feature/?* | dependabot/?* | release-please--branches--master--components--?*) ;;
	*)
		echo "branch-check: only feature/<name> branches merge into master (this pull request merges '$head'; Dependabot's and release-please's branches are allowed too)" >&2
		exit 1
		;;
	esac
fi
echo "branch-check: ok${base:+ ($head into $base)}"
