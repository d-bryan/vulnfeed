#!/usr/bin/env bash
# PreToolUse hook (matcher Bash), wired in .claude/settings.json.
#
# Refuses commands that break the local-environment rules in CLAUDE.md:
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
set -u
. "$(dirname "$0")/lib.sh"

cmd=$(field .tool_input.command)
[ -n "$cmd" ] || exit 0
cwd=$(field .cwd)
# Match case-insensitively: macOS filesystems are, and so is intent.
cmd=$(lower "$cmd")
S='[[:space:]]+'
E='([[:space:]]|$|[;&|)])'

# The earlier project's data.
re="vulnfeed_(pgdata|vfwork)"
if [[ $cmd =~ $re ]]; then
	block "This command names ${BASH_REMATCH[0]}, a volume of the earlier vulnerability-feed project. This repository never touches it; it uses the compose projects vulnfeed-local, vulnfeed-e2e and vulnfeed-test."
fi
re="((-p|--project-name)($S|=)|compose_project_name=)vulnfeed$E"
if [[ $cmd =~ $re ]]; then
	block "Compose project 'vulnfeed' belongs to the earlier vulnerability-feed project. Use -p vulnfeed-local (deploy/compose.yaml's default), vulnfeed-e2e or vulnfeed-test."
fi

# Pruning and other projects' containers.
re="(podman|docker)$S(volume$S(rm|remove|prune)|system$S(prune|reset)|(container|image|pod|network)${S}prune)"
if [[ $cmd =~ $re ]]; then
	block "'${BASH_REMATCH[0]}' can delete other projects' data. Remove this project's resources with \`podman compose -p vulnfeed-e2e -f deploy/compose.yaml down -v\` (or vulnfeed-local, or deploy/tests/full-ingest.sh --down for vulnfeed-test) instead."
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
re_ourfile="(^|[[:space:]])-f${S}deploy/compose\.yaml$E"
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
		[[ $before =~ $re_wrapper ]] && block "$others"
		if [[ $seg =~ $re_res ]]; then
			ours_args "${BASH_REMATCH[9]}" || block "$others"
		else
			block "$others"
		fi
	fi
	if [[ $plain =~ $re_compose ]]; then
		named=0
		rest=$plain
		while [[ $rest =~ $re_project ]]; do
			named=1
			[[ ${BASH_REMATCH[4]} =~ ^vulnfeed-(local|e2e|test)$ ]] || block "$others"
			rest=${rest#*"${BASH_REMATCH[0]}"}
		done
		rest=$plain
		while [[ $rest =~ $re_envname ]]; do
			named=1
			[[ ${BASH_REMATCH[1]} =~ ^vulnfeed-(local|e2e|test)$ ]] || block "$others"
			rest=${rest#*"${BASH_REMATCH[0]}"}
		done
		if [ "$named" = 0 ]; then
			[[ $cmd == *compose_project_name* || $cmd == *--env-file* || $cmd == *--project-directory* || $cmd =~ $re_cd ]] && block "$others"
			files=0
			rest=$plain
			while [[ $rest =~ $re_file ]]; do
				files=$((files + 1))
				rest=${rest#*"${BASH_REMATCH[0]}"}
			done
			[ "$files" = 1 ] && [[ $plain =~ $re_ourfile ]] || block "$others"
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
		block "hardening-proposals is locked on purpose for the final code and security review; its worktree and branch are kept until that phase."
	fi
	re="git${S}worktree${S}unlock$S"
	if [[ $cmd =~ $re ]]; then
		context PreToolUse "hardening-proposals is locked for the final code and security review. The owner's standing exception allows unlocking it to add harden-e2e-checks items; its lock is restored afterwards with: git worktree lock --reason \"Final pre-push code and security review (harden-e2e-checks, review-security-pass); keep until that phase\" .claude/worktrees/hardening-proposals"
	fi
fi

# Shell writes to protected paths (Write and Edit are covered by
# protected-paths.sh).
P='(api/openapi(-3\.0)?\.yaml|docs/vulnerability-feed-unified-vulnerability-api-design-package\.md|docs/architecture/[^[:space:];&|]*)'
# Any path prefix may come first: ./api/..., /abs/repo/api/..., ../api/...
X='[^[:space:];&|<>]*'
target=""
for re in \
	"(sed|perl)$S[^;&|]*-i[^;&|]*[[:space:]]$X$P" \
	">>?[[:space:]]*$X$P" \
	"tee$S[^;&|]*$X$P" \
	"(cp|mv|install)$S[^;&|]*[[:space:]]$X$P[[:space:]]*($|[;&|])"; do
	if [[ $cmd =~ $re ]]; then
		target=$(printf '%s' "${BASH_REMATCH[0]}" | grep -oE "$P" | tail -n1)
		break
	fi
done
[ -n "$target" ] || exit 0
case "$target" in
api/*)
	block "$target is generated. Regenerate it with \`go run ./cmd/vulnfeed spec\` instead of writing it." ;;
docs/vulnerability-feed-*)
	block "$target is the frozen design package snapshot and is never edited." ;;
docs/architecture/machine-readable/*)
	block "$target belongs to the dated snapshot in docs/architecture/machine-readable/, which is not updated (sync-docs-catch-up D7)." ;;
docs/architecture/*)
	branch=$(branch_of "${cwd:-.}")
	case "$branch" in
	sync-docs-*) exit 0 ;;
	esac
	block "$target can only be edited by a sync-docs-<name> change (on a sync-docs-* branch); this is branch '${branch:-unknown}'." ;;
esac
exit 0
