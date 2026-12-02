#!/usr/bin/env bash
# Branch flow: only staging merges into master. CI passes the pull request's
# refs through env (BASE_REF, HEAD_REF), never on the command line. Both are
# empty on a push or a local run, which passes.
set -euo pipefail

base=${BASE_REF:-}
head=${HEAD_REF:-}

if [ "$base" = master ] && [ "$head" != staging ]; then
	echo "branch-check: only staging merges into master (this pull request merges '$head')" >&2
	exit 1
fi
echo "branch-check: ok${base:+ ($head into $base)}"
