#!/usr/bin/env bash
# The breaking-change gate, called by server.yml's history job (MR-ROOT-040,
# ADR-M005): a breaking change to server/api/openapi-3.0.yaml against BASE
# passes only when it is announced. Announced means a Conventional Commit with
# `!` in the type (`feat(server)!: ...`) among the commits BASE..HEAD, and, on
# a pull request, the `breaking-api` label too. The same job separately
# requires a major info.version increase (make api-breaking).
#
# Env (CI passes pull request data through env, never on the command line):
#   BASE       the merge base to compare with (required)
#   EVENT      github.event_name; the label is required only for pull_request
#   PR_LABELS  the pull request's label names, comma-separated
#   OASDIFF_BREAKING  a command run as `<cmd> <base spec> <spec>` that exits 1
#              on a breaking change (tests); default: the server's pinned
#              oasdiff, `breaking --fail-on ERR`
#
# Exit 0: no breaking change, or an announced one. 1: an unannounced breaking
# change. 2: usage. Anything else: oasdiff failed.
set -euo pipefail

root=$(cd "$(dirname "$0")/.." && pwd)
cd "$root"

base=${BASE:-}
[ -n "$base" ] || {
	echo "usage: BASE=<commit> [EVENT=...] [PR_LABELS=a,b] contract-breaking.sh" >&2
	exit 2
}

old=$(mktemp)
trap 'rm -f "$old"' EXIT
# The second path is a BASE from before the migration, when the repository
# root was the server.
if ! git show "$base:server/api/openapi-3.0.yaml" >"$old" 2>/dev/null &&
	! git show "$base:api/openapi-3.0.yaml" >"$old" 2>/dev/null; then
	echo "contract-breaking: $base has no openapi-3.0.yaml; nothing to compare"
	exit 0
fi

rc=0
if [ -n "${OASDIFF_BREAKING:-}" ]; then
	$OASDIFF_BREAKING "$old" server/api/openapi-3.0.yaml || rc=$?
else
	(cd server && go tool -modfile=tools/oasdiff/go.mod oasdiff breaking "$old" api/openapi-3.0.yaml --fail-on ERR) || rc=$?
fi
case $rc in
0)
	echo "contract-breaking: no breaking change against $base"
	exit 0
	;;
1) ;;
*)
	echo "contract-breaking: oasdiff failed (exit $rc)" >&2
	exit "$rc"
	;;
esac

bad=0
subjects=$(git log --no-merges --format=%s "$base..HEAD")
if ! grep -Eq '^[a-z]+(\([^)]*\))?!:' <<<"$subjects"; then
	echo "contract-breaking: breaking API change, but no commit since $base has '!' in its type (e.g. 'feat(server)!: ...')" >&2
	bad=1
fi
if [ "${EVENT:-}" = pull_request ]; then
	case ",${PR_LABELS:-}," in
	*,breaking-api,*) ;;
	*)
		echo "contract-breaking: breaking API change, but the pull request has no 'breaking-api' label" >&2
		bad=1
		;;
	esac
fi
if [ "$bad" -ne 0 ]; then
	exit 1
fi
echo "contract-breaking: breaking API change against $base, announced ('!' commit${EVENT:+ and label})"
