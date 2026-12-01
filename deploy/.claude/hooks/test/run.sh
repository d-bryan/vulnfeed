#!/usr/bin/env bash
# Table-driven tests for the hooks in .claude/hooks. Each case pipes a tool
# payload into a hook and checks the exit code and, optionally, a substring of
# stderr. Run from anywhere: bash .claude/hooks/test/run.sh
set -u
hooks=$(cd "$(dirname "$0")/.." && pwd)
pass=0 fail=0

# expect HOOK CODE SUBSTRING JSON
expect() {
	local hook=$1 want=$2 sub=$3 json=$4 out code
	out=$(printf '%s' "$json" | "$hooks/$hook" 2>&1)
	code=$?
	if [ "$code" = "$want" ] && { [ -z "$sub" ] || [[ $out == *"$sub"* ]]; }; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		printf 'FAIL %s want=%s got=%s: %s\n  %s\n' "$hook" "$want" "$code" "$json" "$out"
	fi
}
bash_json() { jq -cn --arg c "$1" '{tool_name:"Bash",tool_input:{command:$c}}'; }
edit_json() { jq -cn --arg f "$1" '{tool_name:"Edit",tool_input:{file_path:$f}}'; }

# bash-guard: refused
for c in 'podman system prune -af' 'docker volume prune' 'podman image prune' \
	'podman volume rm vulnfeed_pgdata' 'podman system reset' 'podman machine rm default-machine' \
	'kind delete clusters --all' 'kind delete cluster' 'kind delete cluster --name other' \
	'kubectl config use-context prod' 'kubectl --context prod get pods' \
	'helm --kube-context=prod list' 'kubectl get pods --context="work"'; do
	expect bash-guard.sh 2 Refused "$(bash_json "$c")"
done
# bash-guard: allowed
for c in 'ls -la' 'make down' 'kind delete cluster --name vulnfeed' 'kind delete cluster --name=vulnfeed' \
	'KIND_EXPERIMENTAL_PROVIDER=podman kind delete cluster -n vulnfeed' 'kubectl --context kind-vulnfeed get pods' \
	'helm --kube-context=kind-vulnfeed list' 'kubectl config current-context' 'podman ps -a' \
	'kind get clusters' 'git status'; do
	expect bash-guard.sh 0 '' "$(bash_json "$c")"
done

# Fixture repo for the file hooks.
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
git -C "$tmp" init -q
mkdir -p "$tmp/scripts" "$tmp/.github/workflows" "$tmp/values/ci" "$tmp/docs"
printf '#!/bin/sh\ngrep -q "@v7" "$1" && { echo "line 3: uses actions/checkout@v7 is not pinned"; exit 1; }\nexit 0\n' >"$tmp/scripts/pin-check.sh"
chmod +x "$tmp/scripts/pin-check.sh"
printf 'steps:\n  - uses: actions/checkout@v7\n' >"$tmp/.github/workflows/bad.yml"
printf 'steps:\n  - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1\n' >"$tmp/.github/workflows/good.yml"
echo '# notes @v7' >"$tmp/docs/notes.md"

# pin-check
expect pin-check.sh 2 'not fully pinned' "$(edit_json "$tmp/.github/workflows/bad.yml")"
expect pin-check.sh 0 '' "$(edit_json "$tmp/.github/workflows/good.yml")"
expect pin-check.sh 0 '' "$(edit_json "$tmp/docs/notes.md")"
expect pin-check.sh 0 '' "$(edit_json "$tmp/missing.yml")"
expect pin-check.sh 0 '' '{"tool_name":"Edit","tool_input":{}}'

# helm-lint (needs helm on the PATH)
if command -v helm >/dev/null 2>&1; then
	mkdir -p "$tmp/charts"
	helm create "$tmp/charts/demo" >/dev/null
	printf 'replicaCount: 1\n' >"$tmp/values/ci/minimal-demo.yaml"
	expect helm-lint.sh 0 '' "$(edit_json "$tmp/charts/demo/values.yaml")"
	expect helm-lint.sh 0 '' "$(edit_json "$tmp/values/ci/minimal-demo.yaml")"
	printf '{{ .Values.broken \n' >"$tmp/charts/demo/templates/broken.yaml"
	expect helm-lint.sh 2 'helm lint --strict charts/demo' "$(edit_json "$tmp/charts/demo/templates/broken.yaml")"
	expect helm-lint.sh 0 '' "$(edit_json "$tmp/docs/notes.md")"
else
	echo "skip helm-lint cases: helm not on the PATH"
fi

# session-env
envf="$tmp/env"
: >"$envf"
expect session-env.sh 0 '' '{}'
CLAUDE_ENV_FILE=$envf expect session-env.sh 0 '' '{}'
if grep -q '^export KIND_EXPERIMENTAL_PROVIDER=podman$' "$envf"; then pass=$((pass + 1)); else
	fail=$((fail + 1))
	echo "FAIL session-env.sh: KIND_EXPERIMENTAL_PROVIDER not written"
fi

printf '%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
