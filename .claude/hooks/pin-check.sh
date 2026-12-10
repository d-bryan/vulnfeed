#!/usr/bin/env bash
# PostToolUse hook (matcher Write|Edit), wired in .claude/settings.json.
#
# "Pin everything" (CLAUDE.md): after an edit to a Dockerfile, a compose
# file under deploy/, or a GitHub Actions workflow, reads the whole file and
# reports to Claude (exit 2) any reference that is not pinned:
# - Dockerfile FROM: needs @sha256:, unless it names an earlier stage or scratch;
# - compose image: needs @sha256:, unless it is a localhost/ image built here;
#   an image named by a variable is checked by its default (${VAR:-default}),
#   and one with no default is refused;
# - workflow uses: needs a 40-hex commit SHA, unless it is a local ./ action;
# - anywhere outside comments: no :latest.
# go.mod is not checked: go.mod and go.sum already pin exact versions.
set -u
. "$(dirname "$0")/lib.sh"

file=$(field .tool_input.file_path)
[ -n "$file" ] && [ -f "$file" ] || exit 0
rel=$(lower "$(rel_path "$file")")
base=$(lower "$(basename "$file")")

kind=""
case "$base" in dockerfile*) kind=dockerfile ;; esac
case "$rel" in
deploy/compose*.yaml | deploy/compose*.yml | deploy/*/compose*.yaml | deploy/*/compose*.yml) kind=compose ;;
.github/workflows/*.yaml | .github/workflows/*.yml) kind=workflow ;;
esac
[ -n "$kind" ] || exit 0

issues=""
add() { issues="${issues}  line $1: $2"$'\n'; }
unquote() { local v=${1%\"}; v=${v#\"}; v=${v%\'}; printf '%s' "${v#\'}"; }

n=0
stages=" scratch "
while IFS= read -r line || [ -n "$line" ]; do
	n=$((n + 1))
	code=${line%%#*}
	case "$code" in *:latest*) add "$n" "uses :latest; pin an exact version and digest" ;; esac
	case "$kind" in
	dockerfile)
		re='^[[:space:]]*[Ff][Rr][Oo][Mm][[:space:]]+(--[^[:space:]]+[[:space:]]+)*([^[:space:]]+)([[:space:]]+[Aa][Ss][[:space:]]+([^[:space:]]+))?'
		if [[ $code =~ $re ]]; then
			image=${BASH_REMATCH[2]}
			stage=$(lower "${BASH_REMATCH[4]}")
			if [[ $stages != *" $(lower "$image") "* && $image != *@sha256:* ]]; then
				add "$n" "FROM $image has no @sha256: digest"
			fi
			[ -z "$stage" ] || stages="$stages$stage "
		fi
		;;
	compose)
		re='^[[:space:]]*image:[[:space:]]*([^[:space:]]+)'
		if [[ $code =~ $re ]]; then
			image=$(unquote "${BASH_REMATCH[1]}")
			# ${VAR:-default} or ${VAR-default}: the default is what runs
			# when VAR is unset, so it is what must be pinned.
			var_re='^\$\{[A-Za-z_][A-Za-z0-9_]*:?-(.+)\}$'
			if [[ $image =~ $var_re ]]; then
				image=${BASH_REMATCH[1]}
			elif [[ $image == \$* ]]; then
				add "$n" "image $image has no default; give it a pinned or localhost/ default"
				continue
			fi
			case "$image" in
			localhost/* | *@sha256:*) ;;
			*) add "$n" "image $image has no @sha256: digest" ;;
			esac
		fi
		;;
	workflow)
		re='^[[:space:]]*(-[[:space:]]+)?uses:[[:space:]]*([^[:space:]]+)'
		if [[ $code =~ $re ]]; then
			ref=$(unquote "${BASH_REMATCH[2]}")
			sha_re='@[0-9a-f]{40}$'
			case "$ref" in
			./*) ;;
			docker://*) [[ $ref == *@sha256:* ]] || add "$n" "uses $ref has no @sha256: digest" ;;
			*) [[ $ref =~ $sha_re ]] || add "$n" "uses $ref is not pinned to a 40-hex commit SHA" ;;
			esac
		fi
		;;
	esac
done <"$file"

[ -n "$issues" ] || exit 0
block "$rel is not fully pinned (CLAUDE.md: pin everything; images by digest, actions by SHA, no latest):
$issues"
