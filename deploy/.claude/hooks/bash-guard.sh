#!/usr/bin/env bash
# PreToolUse hook (matcher Bash), wired in .claude/settings.json.
#
# The Podman machine and kubeconfig are shared with the owner's other projects.
# This repo only ever owns the kind cluster "vulnfeed" (context kind-vulnfeed),
# so this refuses (exit 2) commands that reach past it:
# - podman/docker prunes, volume removal, system reset, machine rm/reset;
# - kind delete for any cluster but vulnfeed, and kind delete clusters;
# - every kubectl config subcommand that changes the kubeconfig;
# - --context / --kube-context naming anything but kind-vulnfeed, and kubectl
#   or cluster-facing helm commands that don't name the context at all;
# - --kubeconfig / KUBECONFIG= pointing outside a temporary directory.
# The command is split on ; && || | & ( ) ` and newlines (so $(...) and
# subshells are seen), quotes, backslashes and comments are dropped, and each
# part is checked on its own, so a flag in one part cannot excuse another,
# and a comment or quoted text cannot stand in for a flag. Still best effort:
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
# Every spelling of the name flag at a token start: --name X, --name=X, -n X,
# -n=X and -nX (cobra accepts all of them). The value is group 5.
re_name='(^|[[:space:]])(--name([[:space:]]+|=)|-n([[:space:]]+|=)?)([^[:space:]]+)'
re_kcfg='kubectl[[:space:]]+(.*[[:space:]])?config[[:space:]]+(set|unset|set-[a-z-]+|use|use-context|rename-context|delete-[a-z-]+)([[:space:]]|$)'
# A context flag only counts as its own token. The value is group 3.
re_ctx='(^|[[:space:]])--(kube-)?context[[:space:]=]+([^[:space:]]+)'
re_kubeconfig='(--kubeconfig[[:space:]=]+|KUBECONFIG=)([^[:space:]]+)'
# kubectl and helm commands that reach a cluster must name the context, so the
# kubeconfig's current context (possibly another project's or work cluster)
# never decides where they go. Local-only forms are exempt.
# Exemptions are anchored to the subcommand position: only flag tokens may sit
# between the tool and its subcommand.
flags='([[:space:]]+-[^[:space:]]+)*'
re_kubectl='(^|[[:space:]/])kubectl([[:space:]]|$)'
re_kubectl_local="(^|[[:space:]/])kubectl${flags}[[:space:]]+(config[[:space:]]+(view|current-context|get-contexts|get-clusters|get-users)|kustomize|completion|help)([[:space:]]|$)"
re_kubectl_version="(^|[[:space:]/])kubectl${flags}[[:space:]]+version([[:space:]].*)?[[:space:]]--client(=true)?([[:space:]]|$)"
# helm: every subcommand needs the context except this local-only allowlist
# (aliases such as del, un and hist are therefore covered too).
re_helm='(^|[[:space:]/])helm([[:space:]]|$)'
re_helm_local="(^|[[:space:]/])helm${flags}[[:space:]]+(template|lint|package|show|inspect|unittest|repo|search|version|completion|env|plugin|dependency|dep|create|pull|fetch|verify|help)([[:space:]]|$)"

unquote() {
	local v=${1%\"}
	v=${v#\"}
	v=${v%\'}
	printf '%s' "${v#\'}"
}

# resolved DIR: DIR with symlinks resolved, or DIR itself when it doesn't exist.
resolved() {
	(cd "$1" 2>/dev/null && pwd -P) || printf '%s' "$1"
}

# temp_path PATH: true for an absolute path, with no .. segment, that is not
# itself a symlink, and whose parent directory already exists and resolves
# (symlinks followed) under a temporary directory. A parent that doesn't exist
# yet fails: the same command could create it as a link elsewhere.
temp_path() {
	local p=$1 dir root
	case $p in /*) ;; *) return 1 ;; esac
	case "/$p/" in */../*) return 1 ;; esac
	[ -L "$p" ] && return 1
	dir=$(dirname "$p")
	[ -d "$dir" ] || return 1
	dir=$(resolved "$dir")
	for root in /tmp /var/folders "${TMPDIR:-}" "${CLAUDE_JOB_DIR:-}"; do
		[ -n "$root" ] || continue
		root=$(resolved "${root%/}")
		case "$dir/" in "$root"/*) return 0 ;; esac
	done
	return 1
}

# temp_paths LIST: true when every ':'-separated element passes temp_path
# (KUBECONFIG is a list; kubectl merges every file in it).
temp_paths() {
	local rest=$1 el
	[ -n "$rest" ] || return 1
	while :; do
		el=${rest%%:*}
		temp_path "$el" || return 1
		[ "$el" = "$rest" ] && return 0
		rest=${rest#*:}
	done
}

# check SEGMENT: refuse one simple command.
check() {
	local seg=$1 gate rest name names=0 ok=1 ctx kc
	# Two views of the segment. A # at a token start begins a comment the shell
	# never runs, so both drop comments.
	# - seg, for finding danger: quotes and backslashes dropped, so quoting
	#   cannot hide a command or a flag (bash -c "podman system prune").
	# - gate, for deciding a required --context is present: quoted strings
	#   that contain spaces are removed first, so quoted text (-l "a --context
	#   kind-vulnfeed") cannot stand in for the flag.
	gate=$(printf '%s' "$seg" | sed -E "s/\"[^\"]*[[:space:]][^\"]*\"//g; s/'[^']*[[:space:]][^']*'//g")
	gate=${gate//[\"\'\\]/}
	gate=$(printf '%s' "$gate" | sed -E 's/(^|[[:space:]])#.*$//')
	seg=${seg//[\"\'\\]/}
	seg=$(printf '%s' "$seg" | sed -E 's/(^|[[:space:]])#.*$//')
	[[ $seg =~ $re_prune ]] && block "Refused: prunes remove other projects' containers, images or volumes; $why. Remove the specific vulnfeed resource instead, or ask the owner."
	[[ $seg =~ $re_reset ]] && block "Refused: podman/docker system reset wipes every project; $why."
	[[ $seg =~ $re_volrm ]] && block "Refused: removing volumes by hand; $why. Use make down (it deletes only the vulnfeed cluster) or ask the owner."
	[[ $seg =~ $re_machine ]] && block "Refused: removing or resetting the Podman machine; $why."
	[[ $seg =~ $re_kind_all ]] && block "Refused: kind delete clusters deletes every kind cluster; $why. Use kind delete cluster --name vulnfeed or make down."
	if [[ $seg =~ $re_kind ]]; then
		rest=$seg
		while [[ $rest =~ $re_name ]]; do
			names=$((names + 1))
			name=$(unquote "${BASH_REMATCH[5]}")
			[ "$name" = vulnfeed ] || ok=0
			rest=${rest#*"${BASH_REMATCH[0]}"}
		done
		[ "$names" -eq 1 ] && [ "$ok" -eq 1 ] ||
			block "Refused: kind delete cluster must name only the vulnfeed cluster (--name vulnfeed); $why."
	fi
	[[ $seg =~ $re_kcfg ]] && block "Refused: changing the kubeconfig (kubectl config ${BASH_REMATCH[2]}); $why. Pass --context kind-vulnfeed to the command instead."
	if [[ $seg =~ $re_kubectl ]] && ! [[ $seg =~ $re_kubectl_local ]] &&
		! [[ $seg =~ $re_kubectl_version ]] && ! [[ $gate =~ $re_ctx ]]; then
		block "Refused: kubectl without --context kind-vulnfeed would use the kubeconfig's current context; $why. Add --context kind-vulnfeed."
	fi
	if [[ $seg =~ $re_helm ]] && ! [[ $seg =~ $re_helm_local ]] && ! [[ $gate =~ $re_ctx ]]; then
		block "Refused: helm without --kube-context kind-vulnfeed would use the kubeconfig's current context; $why. Add --kube-context kind-vulnfeed (template, lint, package, show and other local subcommands don't need it)."
	fi
	rest=$seg
	while [[ $rest =~ $re_ctx ]]; do
		ctx=$(unquote "${BASH_REMATCH[3]}")
		[ "$ctx" = kind-vulnfeed ] || block "Refused: context '$ctx'; $why."
		rest=${rest#*"${BASH_REMATCH[0]}"}
	done
	rest=$seg
	while [[ $rest =~ $re_kubeconfig ]]; do
		kc=$(unquote "${BASH_REMATCH[2]}")
		temp_paths "$kc" || block "Refused: kubeconfig '$kc' outside a temporary directory; $why. Only throwaway kubeconfigs under a temp dir are allowed (absolute, no .., every ':' element)."
		rest=${rest#*"${BASH_REMATCH[0]}"}
	done
	return 0
}

check_all() {
	local seg
	while IFS= read -r seg || [ -n "$seg" ]; do
		check "$seg"
	done < <(printf '%s\n' "$cmd" | awk '{ gsub(/\|\||&&|;|\||&|\(|\)|`/, "\n"); print }')
}

# Fail closed: Claude Code treats any exit but 2 as a non-blocking error and
# runs the command, so a bug in this script must refuse, not allow.
(check_all)
rc=$?
case $rc in
0 | 2) exit "$rc" ;;
*) block "Refused: the bash guard itself failed (exit $rc); fix .claude/hooks/bash-guard.sh (tests: .claude/hooks/test/run.sh)." ;;
esac
