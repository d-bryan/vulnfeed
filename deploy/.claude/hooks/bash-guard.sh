#!/usr/bin/env bash
# PreToolUse hook (matcher Bash), wired in .claude/settings.json.
#
# The Podman machine and kubeconfig are shared with the owner's other projects.
# This repo only ever owns the kind cluster "vulnfeed" (context kind-vulnfeed),
# so this refuses (exit 2) commands that reach past it:
# - podman/docker prunes, volume removal, system reset, machine rm/reset;
# - kind delete for any cluster other than vulnfeed, and kind delete clusters;
# - kubectl config use-context/set-context/delete-context/delete-cluster;
# - --context / --kube-context naming anything other than kind-vulnfeed.
# Best effort: it matches the command text, not what the shell will run.
set -u
. "$(dirname "$0")/lib.sh"

cmd=$(field .tool_input.command)
[ -n "$cmd" ] || exit 0

engine='(podman|docker)'
re_prune="${engine}[[:space:]]+([a-z]+[[:space:]]+)?prune"
re_reset="${engine}[[:space:]]+system[[:space:]]+reset"
re_volrm="${engine}[[:space:]]+volume[[:space:]]+(rm|remove)"
re_machine='podman[[:space:]]+machine[[:space:]]+(rm|reset)'
re_kind_all='kind[[:space:]]+delete[[:space:]]+clusters'
re_kind='kind[[:space:]]+delete[[:space:]]+cluster([[:space:]]|$)'
re_kind_ok='kind[[:space:]]+delete[[:space:]]+cluster[[:space:]]+(.*[[:space:]])?(--name[[:space:]=]|-n[[:space:]]+)vulnfeed([[:space:]]|$)'
re_kcfg='kubectl[[:space:]]+config[[:space:]]+(use-context|set-context|delete-context|delete-cluster)'
re_ctx='--(kube-)?context[[:space:]=]+([^[:space:]]+)'

why='this repo only owns the kind cluster "vulnfeed" (context kind-vulnfeed); the Podman machine and kubeconfig are shared with other projects'

[[ $cmd =~ $re_prune ]] && block "Refused: prunes remove other projects' containers, images or volumes; $why. Remove the specific vulnfeed resource instead, or ask the owner."
[[ $cmd =~ $re_reset ]] && block "Refused: podman/docker system reset wipes every project; $why."
[[ $cmd =~ $re_volrm ]] && block "Refused: removing volumes by hand; $why. Use make down (it deletes only the vulnfeed cluster) or ask the owner."
[[ $cmd =~ $re_machine ]] && block "Refused: removing or resetting the Podman machine; $why."
[[ $cmd =~ $re_kind_all ]] && block "Refused: kind delete clusters deletes every kind cluster; $why. Use kind delete cluster --name vulnfeed or make down."
if [[ $cmd =~ $re_kind ]] && ! [[ $cmd =~ $re_kind_ok ]]; then
	block "Refused: kind delete cluster must name the vulnfeed cluster (--name vulnfeed); $why."
fi
[[ $cmd =~ $re_kcfg ]] && block "Refused: changing kubeconfig contexts; $why. Pass --context kind-vulnfeed to the command instead."

rest=$cmd
while [[ $rest =~ $re_ctx ]]; do
	ctx=${BASH_REMATCH[2]}
	ctx=${ctx%\"}
	ctx=${ctx#\"}
	ctx=${ctx%\'}
	ctx=${ctx#\'}
	[ "$ctx" = kind-vulnfeed ] || block "Refused: context '$ctx'; $why."
	rest=${rest#*"${BASH_REMATCH[0]}"}
done
exit 0
