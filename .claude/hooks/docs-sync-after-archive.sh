#!/usr/bin/env bash
# PostToolUse hook (matcher Bash), wired in .claude/settings.json.
#
# After a `git commit` that archives an OpenSpec change (adds
# openspec/changes/archive/<date>-<name>/proposal.md), it scaffolds a docs
# follow-up change `sync-docs-<name>` in its own worktree and branch, based on
# that commit, and hands Claude the instruction to plan it: proposal, design
# and tasks in one pass, pausing only on owner decisions (additionalContext).
# The docs/architecture/ edits wait for the owner's review. The hook itself
# writes no prose: what the docs need is a judgement Claude makes from the
# archived change and the code.
#
# Skips: any other Bash command, commits that archive nothing, archives of
# docs changes themselves (sync-docs-*), and a
# follow-up whose branch or worktree already exists. Never fails the tool
# call: every problem is reported, not raised.
set -u

input=$(cat)
cmd=$(printf '%s' "$input" | jq -r '.tool_input.command // ""')
cwd=$(printf '%s' "$input" | jq -r '.cwd // ""')

case "$cmd" in
*"git commit"*) ;;
*) exit 0 ;;
esac
if [ -n "$cwd" ]; then cd "$cwd" 2>/dev/null || exit 0; fi
git rev-parse --git-dir >/dev/null 2>&1 || exit 0

head=$(git rev-parse HEAD 2>/dev/null) || exit 0
archived=$(git diff-tree --root --no-commit-id --name-only --no-renames --diff-filter=A -r "$head" |
	sed -nE 's#^openspec/changes/archive/([0-9]{4}-[0-9]{2}-[0-9]{2}-([a-z0-9][a-z0-9-]*))/proposal\.md$#\2 \1#p')
[ -n "$archived" ] || exit 0

# Worktrees live under the main checkout, whichever worktree committed.
main_root=$(dirname "$(git rev-parse --path-format=absolute --git-common-dir)")
short=$(git rev-parse --short "$head")

context=""
notes=""
while read -r name dir; do
	[ -n "$name" ] || continue
	case "$name" in
	sync-docs-*) continue ;;
	esac
	docs="sync-docs-$name"
	wt="$main_root/.claude/worktrees/$docs"

	if git show-ref --verify --quiet "refs/heads/$docs" || [ -e "$wt" ]; then
		notes="$notes $docs already exists (branch or $wt); left as it is."
		continue
	fi
	if ! err=$(git worktree add -q -b "$docs" "$wt" "$head" 2>&1); then
		notes="$notes Could not create worktree for $docs: $err"
		continue
	fi

	scaffold="scaffolded with \`openspec new change\` and \`skip_specs: true\`"
	if command -v openspec >/dev/null 2>&1 &&
		(cd "$wt" && openspec new change "$docs" >/dev/null 2>&1) &&
		[ -f "$wt/openspec/changes/$docs/.openspec.yaml" ]; then
		printf 'skip_specs: true\n' >>"$wt/openspec/changes/$docs/.openspec.yaml"
	else
		scaffold="NOT scaffolded (openspec unavailable or failed): run \`openspec new change $docs\` there and add \`skip_specs: true\` to its .openspec.yaml"
	fi

	context="${context}OpenSpec change \`$name\` was archived in commit $short. This hook created the docs follow-up change \`$docs\` on branch \`$docs\` in worktree $wt (based on $short), $scaffold.

When the user's current request is finished, plan that change:
1. Switch into the worktree: EnterWorktree with path $wt.
2. Run \`openspec instructions proposal --change $docs --json\` and follow it, including the project rules.
3. Find every update the archived change implies for docs/architecture/ (and for CLAUDE.md and openspec/config.yaml where they describe the design). Start from the doc-updates section of openspec/changes/archive/$dir/design.md, then check what was actually built: the commits \`git log --oneline --grep '^$name:'\`, corrections recorded during apply in that design.md and tasks.md, and docs/architecture/ as it stands now. Include what changed during implementation and what the docs now get wrong; say plainly when an item needs no change. Name each item's design ID (FR, NFR, ADR, Q, TEST, roadmap phase).
4. Write proposal.md, then design.md and tasks.md in order (specs are skipped), each from \`openspec instructions <artifact> --change $docs --json\`. Do not stop between artifacts. Pause only after an artifact that raises an owner decision (see CLAUDE.md, Workflow), giving the options, evidence and a recommended default, and continue once the owner answers. Do not edit docs/: those edits wait for the owner's review of this planning.
5. Commit each artifact in that worktree with the message \`$docs: <artifact> for $name\`, return to the previous working directory (EnterWorktree back to it, or ExitWorktree with action keep), and tell the owner the branch, the path and the decisions taken, or that there were none.

"
done <<EOF
$archived
EOF

[ -n "$context$notes" ] || exit 0
summary="Docs follow-up:${notes}"
if [ -n "$context" ]; then
	summary="Docs follow-up change scaffolded after the archive commit $short; see .claude/worktrees/sync-docs-*.${notes}"
fi
jq -n --arg ctx "${context}${notes}" --arg msg "$summary" \
	'{systemMessage: $msg, hookSpecificOutput: {hookEventName: "PostToolUse", additionalContext: $ctx}}'
