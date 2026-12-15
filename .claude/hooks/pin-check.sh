#!/usr/bin/env bash
# PostToolUse hook (matcher Write|Edit), wired in .claude/settings.json.
#
# "Pin everything" (CLAUDE.md). Merged from the server's and the charts
# (deploy/) repository's pin-check hooks (MR-ROOT-050); both rule sets kept.
#
# 1. Inline check (server's): after an edit to a Dockerfile or a GitHub
#    Actions workflow anywhere, or a compose file under server/, web/ or
#    deploy/ (the server's and the full-stack compose files), reads the whole
#    file and reports to Claude (exit 2) any reference that is not pinned.
#    sdk/test/compose.yaml is out of scope: its images are required variables
#    (${VAR:?...}) filled from spec.lock digests, which sdk `make images-check`
#    verifies.
#    - Dockerfile FROM: needs @sha256:, unless it names an earlier stage or scratch;
#    - compose image: needs @sha256:, unless it is a localhost/ image built here
#      or one of the three images this repository publishes at exactly the
#      root VERSION with no digest (scripts/version-files.sh, design section 6;
#      any other tag, suffix, image, registry or owner needs its digest);
#      an image named by a variable is checked by its default (${VAR:-default}),
#      and one with no default is refused;
#    - workflow uses: needs a 40-hex commit SHA, unless it is a local ./ action;
#    - anywhere outside comments: no :latest.
#    It only reads the file, so it runs on any repository's files.
# 2. deploy/scripts/pin-check.sh (deploy's), for deploy's own files: its
#    workflows, kind config and values files, the same check its CI runs (it
#    also rejects -latest runners). Only from this project or its worktrees,
#    never another repo's script.
# go.mod is not checked: go.mod and go.sum already pin exact versions.
set -u
. "$(dirname "$0")/lib.sh"
# The exception above is this project's, wherever the edited file is: its
# references come from this hook's own repository, none without it.
published=""
if [ -f "$(dirname "$0")/../../scripts/version-files.sh" ]; then
	# shellcheck source=../../scripts/version-files.sh
	. "$(dirname "$0")/../../scripts/version-files.sh"
	published=$(version_image_refs)
fi

file=$(field '.tool_response.filePath // .tool_input.file_path')
[ -n "$file" ] && [ -f "$file" ] || exit 0
rel=$(lower "$(rel_path "$file")")
base=$(lower "$(basename "$file")")

kind=""
case "$base" in
dockerfile*) kind=dockerfile ;;
compose*.yaml | compose*.yml | docker-compose*.yaml | docker-compose*.yml)
	case "$rel" in server/* | web/* | deploy/*) kind=compose ;; esac
	;;
esac
case "$rel" in
.github/workflows/*.yaml | .github/workflows/*.yml | */.github/workflows/*.yaml | */.github/workflows/*.yml) kind=workflow ;;
esac

# deploy_check: deploy/scripts/pin-check.sh on deploy's own files.
deploy_check() {
	local phys root drel out
	phys=$(physical "$file")
	root=$(repo_of "$phys")
	[ -n "$root" ] && same_project "$root" && [ -x "$root/deploy/scripts/pin-check.sh" ] || return 0
	drel=${phys#"$root"/deploy/}
	[ "$drel" != "$phys" ] || return 0
	case "$drel" in
	.github/workflows/*.yml | .github/workflows/*.yaml) ;;
	kind/*.yml | kind/*.yaml) ;;
	values/*.yml | values/*.yaml) ;; # in a case pattern * also matches /
	charts/*/values*.yml | charts/*/values*.yaml) ;;
	*) return 0 ;;
	esac
	out=$(cd "$root/deploy" && scripts/pin-check.sh "$drel" 2>&1) ||
		block "deploy/$drel is not fully pinned (CLAUDE.md: actions by SHA, images by digest, no latest; localhost/ images are exempt):
$out"
}
deploy_check
[ -n "$kind" ] || exit 0

issues=""
add() { issues="${issues}  line $1: $2"$'\n'; }
unquote() {
	local v=${1%\"}
	v=${v#\"}
	v=${v%\'}
	printf '%s' "${v#\'}"
}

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
			*)
				[[ " $published " == *" $image "* ]] || add "$n" "image $image has no @sha256: digest"
				;;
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
