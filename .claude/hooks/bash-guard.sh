#!/usr/bin/env bash
# PreToolUse hook (matcher Bash), wired in .claude/settings.json.
#
# Merged from the server's and the charts (deploy/) repository's bash guards
# (MR-ROOT-050). Every rule of both is kept. Both rule sets run on every
# command, because the commands they guard (podman, compose, kind, kubectl,
# helm, writes to protected paths) are not tied to the directory they run in.
#
# Server rules (server_rules, on the lower-cased command):
# - touching the earlier vulnerability-feed project (compose project
#   `vulnfeed`, volumes vulnfeed_pgdata and vulnfeed_vfwork);
# - pruning or removing volumes, pruning containers, images, pods, networks
#   or the system, and podman's system reset;
# - stopping or removing containers, pods, networks or compose projects that
#   are not vulnfeed-local, vulnfeed-e2e or vulnfeed-test (compose names
#   their networks <project>_default), checked per simple command and per
#   named resource;
# - removing the locked hardening-proposals worktree or deleting its branch
#   (unlocking is allowed, with a reminder to re-lock);
# - shell writes to the paths protected-paths.sh guards for Write and Edit.
# Push, tags, PRs and releases are permissions.deny rules, not this hook.
# Best effort: it reads the command text, not what the shell will do.
#
# Deploy rules (check_all, on the command as written):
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
#
# Fails closed: Claude Code treats any exit but 2 as a non-blocking error and
# runs the command, so a bug in either rule set refuses the command.
set -u
. "$(dirname "$0")/lib.sh"

raw=$(field .tool_input.command)
[ -n "$raw" ] || exit 0
cmd=$raw
ctx_note=""

# refuse <message>: block with the same "Refused:" prefix the deploy rules use.
refuse() { block "Refused: $*"; }

server_rules() {
	local cmd
	# Match case-insensitively: macOS filesystems are, and so is intent.
	cmd=$(lower "$raw")
	S='[[:space:]]+'
	E='([[:space:]]|$|[;&|)])'

	# The earlier project's data.
	re="vulnfeed_(pgdata|vfwork)"
	if [[ $cmd =~ $re ]]; then
		refuse "This command names ${BASH_REMATCH[0]}, a volume of the earlier vulnerability-feed project. This repository never touches it; it uses the compose projects vulnfeed-local, vulnfeed-e2e and vulnfeed-test."
	fi
	re="((-p|--project-name)($S|=)|compose_project_name=)vulnfeed$E"
	if [[ $cmd =~ $re ]]; then
		refuse "Compose project 'vulnfeed' belongs to the earlier vulnerability-feed project. Use -p vulnfeed-local (server/deploy/compose.yaml's default), vulnfeed-e2e or vulnfeed-test."
	fi

	# Pruning and other projects' containers.
	re="(podman|docker)$S(volume$S(rm|remove|prune)|system$S(prune|reset)|(container|image|pod|network)${S}prune)"
	if [[ $cmd =~ $re ]]; then
		refuse "'${BASH_REMATCH[0]}' can delete other projects' data. Remove this project's resources with \`podman compose -p vulnfeed-e2e -f deploy/compose.yaml down -v\` (or vulnfeed-local, or deploy/tests/full-ingest.sh --down for vulnfeed-test) instead."
	fi
	# Each simple command is checked on its own, so a vulnfeed name elsewhere in
	# the command line never lets another project's resource through. A command
	# is recognised with backslashes and quotes removed, after any non-word
	# character (\podman, "podman, eval "podman ..."):
	# - a container or pod stop, kill or rm/remove, or a network rm/remove, must
	#   name only this project's resources (ours_args in lib.sh), written out
	#   plainly; one recognised only once quotes are removed is refused;
	# - a compose (docker compose, podman compose, docker-compose,
	#   podman-compose) down, stop, kill or rm must name only this repository's
	#   projects in every -p, --project-name and COMPOSE_PROJECT_NAME it holds;
	#   naming none, it must use exactly one compose file, -f deploy/compose.yaml,
	#   and the command line may hold no COMPOSE_PROJECT_NAME, --env-file,
	#   --project-directory, cd or pushd, so the file's own project name applies;
	# - a stop, kill or remove behind xargs, parallel or find -exec is refused.
	others="Stopping or removing containers, pods or networks is limited to this repository's compose projects (vulnfeed-local, vulnfeed-e2e, vulnfeed-test); never other projects'. Name the project with -p (or use only -f deploy/compose.yaml), or each resource by its full name (vulnfeed-e2e-postgres-1, vulnfeed-e2e_default)."
	re_res="(^|[^[:alnum:]_])(podman|docker)$S(((container|pod)$S)?(stop|kill|rm|remove)|network$S(rm|remove))($S(.*))?$"
	re_compose="(^|[^[:alnum:]_])(docker-|podman-)?compose([[:space:]].*)?${S}(down|stop|kill|rm)$E"
	re_project="(^|[[:space:]])(-p|--project-name)(=|$S)?([^[:space:]]+)"
	re_envname="compose_project_name=([^[:space:]]*)"
	re_file="(^|[[:space:]])(-f|--file)(=|$S)?[^[:space:]]+"
	re_ourfile="(^|[[:space:]])-f${S}(server/)?deploy/compose\.yaml$E"
	re_wrapper="(^|[^[:alnum:]_])(xargs|parallel|-exec|-execdir|-ok|-okdir)([^[:alnum:]_]|$)"
	re_cd="(^|[^[:alnum:]_-])(cd|pushd)([[:space:]]|$)"
	while IFS= read -r seg; do
		plain=${seg//\\/}
		plain=${plain//\'/}
		plain=${plain//\"/}
		if [[ $plain =~ $re_res ]]; then
			# A wrapper that appends arguments (xargs, parallel, find -exec)
			# adds names the guard cannot see.
			before=${plain%%"${BASH_REMATCH[0]}"*}
			[[ $before =~ $re_wrapper ]] && refuse "$others"
			if [[ $seg =~ $re_res ]]; then
				ours_args "${BASH_REMATCH[9]}" || refuse "$others"
			else
				refuse "$others"
			fi
		fi
		if [[ $plain =~ $re_compose ]]; then
			named=0
			rest=$plain
			while [[ $rest =~ $re_project ]]; do
				named=1
				[[ ${BASH_REMATCH[4]} =~ ^vulnfeed-(local|e2e|test)$ ]] || refuse "$others"
				rest=${rest#*"${BASH_REMATCH[0]}"}
			done
			rest=$plain
			while [[ $rest =~ $re_envname ]]; do
				named=1
				[[ ${BASH_REMATCH[1]} =~ ^vulnfeed-(local|e2e|test)$ ]] || refuse "$others"
				rest=${rest#*"${BASH_REMATCH[0]}"}
			done
			if [ "$named" = 0 ]; then
				[[ $cmd == *compose_project_name* || $cmd == *--env-file* || $cmd == *--project-directory* || $cmd =~ $re_cd ]] && refuse "$others"
				files=0
				rest=$plain
				while [[ $rest =~ $re_file ]]; do
					files=$((files + 1))
					rest=${rest#*"${BASH_REMATCH[0]}"}
				done
				[ "$files" = 1 ] && [[ $plain =~ $re_ourfile ]] || refuse "$others"
			fi
		fi
	done <<EOF
$(segments "$cmd")
EOF

	# The locked hardening-proposals worktree.
	if [[ $cmd == *hardening-proposals* ]]; then
		re="git${S}worktree$S(remove|move)$S"
		re_branch="git${S}branch$S([^;&|]*$S)?(-d|-D|--delete|-m|-M)$E"
		if [[ $cmd =~ $re || $cmd =~ $re_branch ]]; then
			refuse "hardening-proposals is locked on purpose for the final code and security review; its worktree and branch are kept until that phase."
		fi
		re="git${S}worktree${S}unlock$S"
		if [[ $cmd =~ $re ]]; then
			ctx_note="hardening-proposals is locked for the final code and security review. The owner's standing exception allows unlocking it to add harden-e2e-checks items; its lock is restored afterwards with: git worktree lock --reason \"Final pre-push code and security review (harden-e2e-checks, review-security-pass); keep until that phase\" .claude/worktrees/hardening-proposals"
		fi
	fi

	# Shell writes to protected paths (Write and Edit are covered by
	# protected-paths.sh).
	P='(api/openapi(-3\.0)?\.yaml|docs/vulnerability-feed-unified-vulnerability-api-design-package\.md|docs/architecture/[^[:space:];&|]*)'
	# Any path prefix may come first: ./api/..., /abs/repo/api/..., ../api/...
	X='[^[:space:];&|<>]*'
	target=""
	for re in \
		"(sed|perl)${S}[^;&|]*-i[^;&|]*[[:space:]]${X}${P}" \
		">>?[[:space:]]*$X$P" \
		"tee${S}[^;&|]*${X}${P}" \
		"(cp|mv|install)${S}[^;&|]*[[:space:]]${X}${P}[[:space:]]*($|[;&|])"; do
		if [[ $cmd =~ $re ]]; then
			target=$(printf '%s' "${BASH_REMATCH[0]}" | grep -oE "$P" | tail -n1)
			break
		fi
	done
	[ -n "$target" ] || return 0
	case "$target" in
	api/*)
		refuse "$target is generated. Regenerate it with \`make -C server spec\` (go run ./cmd/vulnfeed spec in server/) instead of writing it."
		;;
	docs/vulnerability-feed-*)
		refuse "$target is the frozen design package snapshot and is never edited."
		;;
	docs/architecture/machine-readable/*)
		refuse "$target belongs to the dated snapshot in docs/architecture/machine-readable/, which is not updated (sync-docs-catch-up D7)."
		;;
	esac
	return 0
}

# --- deploy rules ---------------------------------------------------------------

why='this repo only owns the kind cluster "vulnfeed" (context kind-vulnfeed); the Podman machine and kubeconfig are shared with other projects'

engine='(podman|docker)'
# Any tokens (global flags, stray words) may sit between the engine and the
# dangerous subcommand, which must be its own token.
re_prune="${engine}[[:space:]]+(.*[[:space:]])?prune([^[:alnum:]_-]|$)"
re_reset="${engine}[[:space:]]+(.*[[:space:]])?system[[:space:]]+reset([^[:alnum:]_-]|$)"
re_volrm="${engine}[[:space:]]+(.*[[:space:]])?volume[[:space:]]+(rm|remove)([^[:alnum:]_-]|$)"
re_machine='podman[[:space:]]+machine[[:space:]]+(rm|reset)'
re_kind_all='kind[[:space:]]+delete[[:space:]]+clusters'
re_kind='kind[[:space:]]+delete[[:space:]]+cluster([^[:alnum:]_s-]|$)'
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
# Only --flag=value (or --debug) may precede an exempt subcommand: a
# value-taking flag written as "-n template" must not pass its value off as
# the subcommand.
flags='([[:space:]]+--[a-z][a-z-]*=[^[:space:]]+|[[:space:]]+--debug)*'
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

# once RE TEXT: true when RE matches TEXT exactly once, so a local-only
# exemption for one call of a tool cannot cover a second call in the same part.
once() {
	local rest
	[[ $2 =~ $1 ]] || return 1
	rest=${2#*"${BASH_REMATCH[0]}"}
	! [[ $rest =~ $1 ]]
}

# check SEGMENT: refuse one simple command.
check() {
	local seg=$1 gate rest name names=0 ok=1 ctx kc
	# Two views of the segment.
	# - seg, for finding danger: quotes and backslashes dropped, so quoting
	#   cannot hide a command or a flag (bash -c "podman system prune").
	#   Comments are kept: extra text can only make this view stricter.
	# - gate, for deciding a required --context is present (it can only
	#   allow): quoted strings that contain spaces and comments are removed,
	#   so neither quoted text (-l "a --context kind-vulnfeed") nor a comment
	#   can stand in for the flag.
	gate=$(printf '%s' "$seg" | sed -E "s/\"[^\"]*[[:space:]][^\"]*\"//g; s/'[^']*[[:space:]][^']*'//g")
	gate=${gate//[\"\'\\]/}
	gate=$(printf '%s' "$gate" | sed -E 's/(^|[[:space:]])#.*$//')
	seg=${seg//[\"\'\\]/}
	[[ $seg =~ $re_prune ]] && block "Refused: prunes remove other projects' containers, images or volumes; $why. Remove the specific vulnfeed resource instead, or ask the owner."
	[[ $seg =~ $re_reset ]] && block "Refused: podman/docker system reset wipes every project; $why."
	[[ $seg =~ $re_volrm ]] && block "Refused: removing volumes by hand; $why. Use make -C deploy down (it deletes only the vulnfeed cluster) or ask the owner."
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
	if [[ $seg =~ $re_kubectl ]] && ! [[ $gate =~ $re_ctx ]] &&
		! { once "$re_kubectl" "$seg" && { [[ $seg =~ $re_kubectl_local ]] || [[ $seg =~ $re_kubectl_version ]]; }; }; then
		block "Refused: kubectl without --context kind-vulnfeed would use the kubeconfig's current context; $why. Add --context kind-vulnfeed."
	fi
	if [[ $seg =~ $re_helm ]] && ! [[ $gate =~ $re_ctx ]] &&
		! { once "$re_helm" "$seg" && [[ $seg =~ $re_helm_local ]]; }; then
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

re_tools='(^|[^[:alnum:]_-])(kubectl|helm|kind)([^[:alnum:]_-]|$)'
re_subst='`|\$\('

check_all() {
	local seg
	# Command substitution can put any value behind a flag, and splitting the
	# command around it can separate a flag from its value. With kubectl, helm
	# or kind in play the guard does not try to reason about it: it refuses.
	if [[ ${cmd//[\"\'\\]/} =~ $re_tools ]] && [[ $cmd =~ $re_subst ]]; then
		block "Refused: kubectl, helm or kind together with command substitution (\` or \$( ); the guard can't see which context or cluster it ends up naming. Run the kubectl/helm/kind command directly, with literal --context kind-vulnfeed / --name vulnfeed."
	fi
	while IFS= read -r seg || [ -n "$seg" ]; do
		check "$seg"
	done < <(printf '%s\n' "$cmd" | awk '{ gsub(/\|\||&&|;|\||&|\(|\)|`/, "\n"); print }')
}

# Fail closed (see the header).
(
	server_rules
	check_all
	[ -z "$ctx_note" ] || context PreToolUse "$ctx_note"
)
rc=$?
case $rc in
0 | 2) exit "$rc" ;;
*) block "Refused: the bash guard itself failed (exit $rc); fix .claude/hooks/bash-guard.sh (tests: .claude/hooks/test/run.sh)." ;;
esac
