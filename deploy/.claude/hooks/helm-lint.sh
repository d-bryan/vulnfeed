#!/usr/bin/env bash
# PostToolUse hook (matcher Write|Edit), wired in .claude/settings.json.
#
# After an edit inside charts/<chart>/, or to values/{ci,dev}/<chart>.yaml,
# runs `helm lint --strict` on that chart and reports failures to Claude
# (exit 2). A chart is linted with values/ci/minimal-<chart>.yaml when it
# exists (the chart's defaults deliberately fail on required passwords and the
# client image); an edited values file is linted with that file.
set -u
. "$(dirname "$0")/lib.sh"

file=$(field '.tool_response.filePath // .tool_input.file_path')
[ -n "$file" ] && [ -f "$file" ] || exit 0
command -v helm >/dev/null 2>&1 || exit 0
file=$(physical "$file")
root=$(repo_of "$file")
[ -n "$root" ] && same_project "$root" || exit 0
rel=${file#"$root"/}

chart='' values=''
case "$rel" in
charts/*/*)
	chart=${rel#charts/}
	chart=${chart%%/*}
	[ -f "$root/values/ci/minimal-$chart.yaml" ] && values="$root/values/ci/minimal-$chart.yaml"
	;;
values/ci/minimal-*.yaml)
	chart=${rel#values/ci/minimal-}
	chart=${chart%.yaml}
	values=$file
	;;
values/dev/*.yaml)
	chart=${rel#values/dev/}
	chart=${chart%.yaml}
	values=$file
	;;
*) exit 0 ;;
esac
[ -f "$root/charts/$chart/Chart.yaml" ] || exit 0

if [ -n "$values" ]; then
	out=$(helm lint --strict "$root/charts/$chart" -f "$values" 2>&1)
else
	out=$(helm lint --strict "$root/charts/$chart" 2>&1)
fi || block "helm lint --strict charts/$chart${values:+ -f ${values#"$root"/}} failed:
$out"
exit 0
