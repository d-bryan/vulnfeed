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
# the command line never lets another project's resource through:
# - a container or pod stop, kill or rm/remove, or a network rm/remove, must
#   name only this project's resources (ours_args in lib.sh);
# - a compose down, stop, kill or rm must name one of this repository's
#   projects with -p/--project-name (or COMPOSE_PROJECT_NAME), or, naming
#   none, use -f deploy/compose.yaml.
others="Stopping or removing containers, pods or networks is limited to this repository's compose projects (vulnfeed-local, vulnfeed-e2e, vulnfeed-test); never other projects'. Name the project with -p or -f deploy/compose.yaml, or each resource by its project prefix (vulnfeed-e2e-postgres-1, vulnfeed-e2e_default)."
re_res="(^|[[:space:]/])(podman|docker)$S(((container|pod)$S)?(stop|kill|rm|remove)|network$S(rm|remove))($S(.*))?$"
re_compose="(^|[[:space:]/])(docker-)?compose([[:space:]].*)?${S}(down|stop|kill|rm)$E"
re_project="((-p|--project-name)($S|=)|compose_project_name=)([^[:space:]]+)"
while IFS= read -r seg; do
	if [[ $seg =~ $re_res ]]; then
		ours_args "${BASH_REMATCH[9]}" || block "$others"
	fi
	if [[ $seg =~ $re_compose ]]; then
		if [[ $seg =~ $re_project ]]; then
			name=${BASH_REMATCH[4]//\"/}
			name=${name//\'/}
			[[ $name =~ ^vulnfeed-(local|e2e|test)$ ]] || block "$others"
		else
			re_file="-f${S}deploy/compose\.yaml$E"
			[[ $seg =~ $re_file ]] || block "$others"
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
