#!/usr/bin/env bash
# PostToolUse hook (matcher Write|Edit), wired in .claude/settings.json.
#
# After an edit under openspec/, runs strict validation and reports any
# failure to Claude (exit 2):
# - openspec/specs/**           -> openspec validate --specs --strict
# - openspec/changes/<name>/**  -> openspec validate <name> --type change --strict,
#   only once the change's planning is complete (openspec status reports
#   isPlanningComplete), so changes paused at a proposal or design checkpoint
#   are not reported; archived changes are skipped
# - openspec/config.yaml        -> openspec validate --all --strict
# Uses the local openspec CLI (CI pins the same version through npx).
set -u
. "$(dirname "$0")/lib.sh"

file=$(field .tool_input.file_path)
[ -n "$file" ] || exit 0
rel=$(rel_path "$file")
case "$rel" in openspec/*) ;; *) exit 0 ;; esac
command -v openspec >/dev/null 2>&1 || exit 0
root=$(repo_root "$file")
[ -n "$root" ] || exit 0
cd "$root" || exit 0

case "$rel" in
openspec/specs/*)
	args="--specs" ;;
openspec/config.yaml | openspec/config.yml)
	args="--all" ;;
openspec/changes/archive/*)
	exit 0 ;;
openspec/changes/*/*)
	name=${rel#openspec/changes/}
	name=${name%%/*}
	done=$(openspec status --change "$name" --json 2>/dev/null | jq -r '.isPlanningComplete // .isComplete // false' 2>/dev/null)
	[ "$done" = true ] || exit 0
	args="$name --type change" ;;
*)
	exit 0 ;;
esac

# shellcheck disable=SC2086 # args holds separate words on purpose
out=$(openspec validate $args --strict --no-interactive 2>&1) && exit 0
block "openspec validate $args --strict failed after editing $rel:
$(printf '%s\n' "$out" | head -n 40)"
