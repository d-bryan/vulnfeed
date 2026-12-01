#!/usr/bin/env bash
# PreToolUse hook (matcher Bash), wired in .claude/settings.json.
#
# The Podman machine and kubeconfig are shared with the owner's other projects.
# This repo only ever owns the kind cluster "vulnfeed" (context kind-vulnfeed),
# so this refuses (exit 2) commands that reach past it:
# - podman/docker prunes, volume removal, system reset, machine rm/reset;
# - kind delete for any cluster but vulnfeed, and kind delete clusters;
# - every kubectl config subcommand that changes the kubeconfig;
# - --context / --kube-context naming anything but kind-vulnfeed;
# - --kubeconfig / KUBECONFIG= pointing outside a temporary directory.
# The command is split on ; && || | & and newlines, and each part is checked
# on its own, so a flag in one part cannot excuse another. Still best effort:
# it reads the command text and does not expand variables, aliases, eval or
# subshells, so it guards against mistakes, not against a determined author.
set -u
. "$(dirname "$0")/lib.sh"

cmd=$(field .tool_input.command)
[ -n "$cmd" ] || exit 0

why='this repo only owns the kind cluster "vulnfeed" (context kind-vulnfeed); the Podman machine and kubeconfig are shared with other projects'

engine='(podman|docker)'
re_prune="${engine}[[:space:]]+([a-z]+[[:space:]]+)?prune"
re_reset="${engine}[[:space:]]+system[[:space:]]+reset"
re_volrm="${engine}[[:space:]]+volume[[:space:]]+(rm|remove)"
re_machine='podman[[:space:]]+machine[[:space:]]+(rm|reset)'
re_kind_all='kind[[:space:]]+delete[[:space:]]+clusters'
re_kind='kind[[:space:]]+delete[[:space:]]+cluster([[:space:]]|$)'
re_name='(--name[[:space:]=]+|-n[[:space:]]+)([^[:space:]]+)'
re_kcfg='kubectl[[:space:]]+(.*[[:space:]])?config[[:space:]]+(set|unset|set-[a-z-]+|use|use-context|rename-context|delete-[a-z-]+)([[:space:]]|$)'
re_ctx='--(kube-)?context[[:space:]=]+([^[:space:]]+)'
re_kubeconfig='(--kubeconfig[[:space:]=]+|KUBECONFIG=)([^[:space:]]+)'

unquote() {
	local v=${1%\"}
	v=${v#\"}
	v=${v%\'}
	printf '%s' "${v#\'}"
}

# temp_path PATH: true for a path under a temporary directory.
temp_path() {
	case $1 in
	/tmp/* | /private/tmp/* | /var/folders/* | /private/var/folders/*) return 0 ;;
	esac
	[ -n "${TMPDIR:-}" ] && case $1 in "${TMPDIR%/}"/*) return 0 ;; esac
	[ -n "${CLAUDE_JOB_DIR:-}" ] && case $1 in "$CLAUDE_JOB_DIR"/*) return 0 ;; esac
	return 1
}

# check SEGMENT: refuse one simple command.
check() {
	local seg=$1 rest name names=0 ok=1 ctx kc
	[[ $seg =~ $re_prune ]] && block "Refused: prunes remove other projects' containers, images or volumes; $why. Remove the specific vulnfeed resource instead, or ask the owner."
	[[ $seg =~ $re_reset ]] && block "Refused: podman/docker system reset wipes every project; $why."
	[[ $seg =~ $re_volrm ]] && block "Refused: removing volumes by hand; $why. Use make down (it deletes only the vulnfeed cluster) or ask the owner."
	[[ $seg =~ $re_machine ]] && block "Refused: removing or resetting the Podman machine; $why."
	[[ $seg =~ $re_kind_all ]] && block "Refused: kind delete clusters deletes every kind cluster; $why. Use kind delete cluster --name vulnfeed or make down."
	if [[ $seg =~ $re_kind ]]; then
		rest=$seg
		while [[ $rest =~ $re_name ]]; do
			names=$((names + 1))
			name=$(unquote "${BASH_REMATCH[2]}")
			[ "$name" = vulnfeed ] || ok=0
			rest=${rest#*"${BASH_REMATCH[0]}"}
		done
		[ "$names" -eq 1 ] && [ "$ok" -eq 1 ] ||
			block "Refused: kind delete cluster must name only the vulnfeed cluster (--name vulnfeed); $why."
	fi
	[[ $seg =~ $re_kcfg ]] && block "Refused: changing the kubeconfig (kubectl config ${BASH_REMATCH[2]}); $why. Pass --context kind-vulnfeed to the command instead."
	rest=$seg
	while [[ $rest =~ $re_ctx ]]; do
		ctx=$(unquote "${BASH_REMATCH[2]}")
		[ "$ctx" = kind-vulnfeed ] || block "Refused: context '$ctx'; $why."
		rest=${rest#*"${BASH_REMATCH[0]}"}
	done
	rest=$seg
	while [[ $rest =~ $re_kubeconfig ]]; do
		kc=$(unquote "${BASH_REMATCH[2]}")
		temp_path "$kc" || block "Refused: kubeconfig '$kc' outside a temporary directory; $why. Only throwaway kubeconfigs under a temp dir are allowed."
		rest=${rest#*"${BASH_REMATCH[0]}"}
	done
	return 0
}

while IFS= read -r seg || [ -n "$seg" ]; do
	check "$seg"
done < <(printf '%s\n' "$cmd" | awk '{ gsub(/\|\||&&|;|\||&/, "\n"); print }')
exit 0
