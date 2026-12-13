#!/usr/bin/env bash
# Branch flow: a pull request into master comes from a feature/<name> branch,
# or from Dependabot (dependabot/..., the prefix it always uses). Anything
# else, master itself included, is refused. CI passes the pull request's
# refs through env (BASE_REF, HEAD_REF), never on the command line. Both are
# empty on a push or a local run, which passes.
set -euo pipefail

base=${BASE_REF:-}
head=${HEAD_REF:-}

if [ "$base" = master ]; then
	case "$head" in
	feature/?* | dependabot/?*) ;;
	*)
		echo "branch-check: only feature/<name> branches merge into master (this pull request merges '$head')" >&2
		exit 1
		;;
	esac
fi
echo "branch-check: ok${base:+ ($head into $base)}"
