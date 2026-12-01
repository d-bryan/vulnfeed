#!/usr/bin/env bash
# Table-driven tests for the hooks in .claude/hooks and their wrapper commands
# in .claude/settings.json. Each case pipes a tool payload into a hook and
# checks the exit code and, optionally, a substring of its output.
# Run from anywhere inside the repo: bash .claude/hooks/test/run.sh
# shellcheck disable=SC2016 # test inputs are literal command text, never expanded
set -u
hooks=$(cd "$(dirname "$0")/.." && pwd -P)
root=$(git -C "$hooks" rev-parse --show-toplevel)
settings="$root/.claude/settings.json"
pass=0 fail=0

ok() { pass=$((pass + 1)); }
bad() {
	fail=$((fail + 1))
	printf 'FAIL %s\n' "$*"
}

# expect HOOK CODE SUBSTRING JSON
expect() {
	local hook=$1 want=$2 sub=$3 json=$4 out code
	out=$(printf '%s' "$json" | "$hooks/$hook" 2>&1)
	code=$?
	if [ "$code" = "$want" ] && { [ -z "$sub" ] || [[ $out == *"$sub"* ]]; }; then ok; else
		bad "$hook want=$want got=$code: $json"$'\n'"  $out"
	fi
}
bash_json() { jq -cn --arg c "$1" '{tool_name:"Bash",tool_input:{command:$c}}'; }
edit_json() { jq -cn --arg f "$1" '{tool_name:"Edit",tool_input:{file_path:$f}}'; }

# --- bash-guard: refused ---
for c in 'podman system prune -af' 'docker volume prune' 'podman image prune' \
	'podman volume rm vulnfeed_pgdata' 'podman system reset' 'podman machine rm default-machine' \
	'kind delete clusters --all' 'kind delete cluster' 'kind delete cluster --name other' \
	'kind delete cluster --name other; echo -n vulnfeed' \
	'kind delete cluster --name other && echo --name vulnfeed' \
	'kind delete cluster --name vulnfeed --name other' \
	'echo ok | kind delete cluster --name other' \
	'kubectl config use-context prod' 'kubectl config set-cluster x --server=y' \
	'kubectl config unset contexts.prod' 'kubectl config rename-context a b' \
	'kubectl config delete-user me' 'kubectl config set current-context prod' \
	'kubectl get pods' 'kubectl delete ns default' 'echo x | kubectl apply -f -' \
	'helm list' 'helm uninstall vulnfeed' 'helm install vulnfeed charts/vulnfeed' \
	'helm del vulnfeed' 'helm un vulnfeed' 'helm hist vulnfeed' 'helm --debug uninstall vulnfeed' \
	'kubectl get pods # --context kind-vulnfeed' 'kubectl get pods -l "a --context kind-vulnfeed"' \
	'pods=$(kubectl get pods)' '(kubectl delete ns x)' 'echo `kubectl get pods`' '"kubectl" get pods' \
	'kubectl delete ns x config view' 'kubectl delete ns x -h' 'kubectl version' \
	'x=$(kubectl --context kind-vulnfeed get pods -o name)' 'kubectl --context=`echo prod` get pods' \
	'kubectl --context $(echo kind-vulnfeed) get pods' 'kind delete cluster --name $(echo other)' \
	'podman "#" system prune' 'podman --log-level=debug system prune -f' 'docker --context x volume rm v' \
	'podman system prune>/dev/null' 'podman volume rm v>/dev/null' 'podman system reset</dev/null' \
	'kind delete cluster>/dev/null' '"kubectl" get pods --context=`echo prod`' "'helm' list --kube-context \$(echo x)" \
	'helm -n template uninstall x' 'kubectl delete ns x kubectl config view' \
	'helm template x y helm uninstall z' 'kubectl --context kind-vulnfeed get pods # --context prod' \
	'kubectl --context prod get pods' 'helm --kube-context=prod list' \
	'kubectl get pods --context="work"' 'kubectl --kubeconfig ~/.kube/work get pods' \
	'KUBECONFIG=$HOME/.kube/other kubectl get pods' 'helm list --kubeconfig=/etc/kube/admin.conf' \
	'kind delete cluster -nother' 'kind delete cluster -n=other' 'kind delete cluster -n vulnfeed -nother' \
	'kind delete cluster --name vulnfeed "-nother"' "kind delete cluster --name vulnfeed '--name=other'" \
	'kind delete cluster --name vulnfeed \-nother' 'KUBECONFIG=/tmp/no-such-dir-xyz/kc kubectl get pods' \
	'KUBECONFIG=/tmp/../Users/x/.kube/config kubectl get pods' \
	'kubectl --kubeconfig /tmp/a/../../etc/kube.conf get pods' \
	'KUBECONFIG=/tmp/a/kc:/Users/x/.kube/config kubectl get pods' \
	'kubectl --kubeconfig=/tmp/a:/etc/kube.conf get pods' 'KUBECONFIG=relative/kc kubectl get pods'; do
	expect bash-guard.sh 2 Refused "$(bash_json "$c")"
done
# --- bash-guard: allowed ---
for c in 'ls -la' 'make down' 'kind delete cluster --name vulnfeed' 'kind delete cluster --name=vulnfeed' \
	'KIND_EXPERIMENTAL_PROVIDER=podman kind delete cluster -n vulnfeed' \
	'git status && kind delete cluster --name vulnfeed' \
	'kubectl --context kind-vulnfeed get pods' 'helm --kube-context=kind-vulnfeed list' \
	'kubectl config current-context' 'kubectl config view --minify' 'kubectl config get-contexts' \
	'podman ps -a 2>&1 | head' \
	'kind delete cluster -nvulnfeed' 'kind delete cluster -n=vulnfeed' 'kind delete cluster --name "vulnfeed"' \
	'kubectl version --client' 'kubectl kustomize charts' 'kubectl help' 'kubectl config get-clusters' \
	'helm version' 'helm dep update charts/vulnfeed' 'helm --debug template x charts/vulnfeed' \
	'echo "# not a comment" && ls' 'helm --namespace=x template y charts/z' 'echo $(date)' \
	'kubectl --context kind-vulnfeed get pods # a note' 'kubectl --context "kind-vulnfeed" get pods' \
	'helm template vulnfeed charts/vulnfeed' 'helm lint --strict charts/vulnfeed' 'helm package charts/vulnfeed -d dist' \
	'helm unittest charts/vulnfeed' 'helm show values charts/vulnfeed' \
	'helm install vulnfeed charts/vulnfeed --kube-context kind-vulnfeed' \
	'kubectl --context kind-vulnfeed apply -f x.yaml' \
	'kind get clusters' 'git status'; do
	expect bash-guard.sh 0 '' "$(bash_json "$c")"
done

tmp=$(mktemp -d)
wt="$tmp/wt"
cleanup() {
	git -C "$root" worktree remove --force "$wt" >/dev/null 2>&1
	rm -rf "$tmp"
}
trap cleanup EXIT

# --- bash-guard fails closed when it breaks ---
broken="$tmp/broken-hooks"
mkdir -p "$broken"
cp "$hooks/lib.sh" "$broken/"
sed 's/^check_all() {$/check_all() { : "$undefined_on_purpose"/' "$hooks/bash-guard.sh" >"$broken/bash-guard.sh"
chmod +x "$broken/bash-guard.sh"
out=$(bash_json 'ls' | "$broken/bash-guard.sh" 2>&1)
code=$?
if [ "$code" = 2 ] && [[ $out == *"guard itself failed"* ]]; then ok; else
	bad "broken guard: want fail-closed 2, got $code: $out"
fi

# --- bash-guard: a symlink inside a temp dir that points outside it ---
ln -s "$hooks" "$tmp/link"
expect bash-guard.sh 2 Refused "$(bash_json "KUBECONFIG=$tmp/link/kc kubectl get pods")"
mkdir -p "$tmp/real" "$tmp/real2"
expect bash-guard.sh 0 '' "$(bash_json "KUBECONFIG=$tmp/real/kc kubectl --context kind-vulnfeed get pods")"
expect bash-guard.sh 0 '' "$(bash_json "KUBECONFIG=$tmp/real/kc:$tmp/real2/kc kubectl config view")"
# a kubeconfig swapped in by the same command no longer decides the target: the context must be named
expect bash-guard.sh 2 Refused "$(bash_json "ln -s \$HOME/.kube/config $tmp/real/kc2 && KUBECONFIG=$tmp/real/kc2 kubectl get pods")"
expect bash-guard.sh 0 '' "$(bash_json "KUBECONFIG=$tmp/real/kc tilt alpha tiltfile-result")"
# the kubeconfig file itself is a symlink out of the temp dir
ln -s "$hooks/lib.sh" "$tmp/real/linked-kc"
expect bash-guard.sh 2 Refused "$(bash_json "KUBECONFIG=$tmp/real/linked-kc kubectl get pods")"
# a parent that doesn't exist yet (the same command could create it as a link)
expect bash-guard.sh 2 Refused "$(bash_json "mkdir -p $tmp/new && ln -s \$HOME $tmp/new/h && KUBECONFIG=$tmp/new/h/.kube/config kubectl get pods")"

# --- file hooks inside this project (a throwaway worktree of this repo) ---
git -C "$root" worktree add -q --detach "$wt" HEAD
mkdir -p "$wt/scripts" "$wt/.github/workflows" "$wt/values/ci" "$wt/docs" "$wt/charts"
printf '#!/bin/sh\ngrep -q "@v7" "$1" && { echo "line 2: uses actions/checkout@v7 is not pinned"; exit 1; }\nexit 0\n' >"$wt/scripts/pin-check.sh"
chmod +x "$wt/scripts/pin-check.sh"
printf 'steps:\n  - uses: actions/checkout@v7\n' >"$wt/.github/workflows/bad.yml"
printf 'steps:\n  - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1\n' >"$wt/.github/workflows/good.yml"
echo '# notes @v7' >"$wt/docs/notes.md"

expect pin-check.sh 2 'not fully pinned' "$(edit_json "$wt/.github/workflows/bad.yml")"
expect pin-check.sh 0 '' "$(edit_json "$wt/.github/workflows/good.yml")"
expect pin-check.sh 0 '' "$(edit_json "$wt/docs/notes.md")"
expect pin-check.sh 0 '' "$(edit_json "$wt/missing.yml")"
expect pin-check.sh 0 '' '{"tool_name":"Edit","tool_input":{}}'

if command -v helm >/dev/null 2>&1; then
	helm create "$wt/charts/demo" >/dev/null
	printf 'replicaCount: 1\n' >"$wt/values/ci/minimal-demo.yaml"
	expect helm-lint.sh 0 '' "$(edit_json "$wt/charts/demo/values.yaml")"
	expect helm-lint.sh 0 '' "$(edit_json "$wt/values/ci/minimal-demo.yaml")"
	printf '{{ .Values.broken \n' >"$wt/charts/demo/templates/broken.yaml"
	expect helm-lint.sh 2 'helm lint --strict charts/demo' "$(edit_json "$wt/charts/demo/templates/broken.yaml")"
	expect helm-lint.sh 0 '' "$(edit_json "$wt/docs/notes.md")"
else
	echo "skip helm-lint cases: helm not on the PATH"
fi

# --- shell-lint: shfmt -w, then shellcheck -x ---
roles="$wt/charts/vulnfeed/files/10-roles.sh"
if command -v shellcheck >/dev/null 2>&1 && command -v shfmt >/dev/null 2>&1; then
	printf '#!/bin/sh\necho $1\n' >"$wt/scripts/sc2086.sh"
	expect shell-lint.sh 2 SC2086 "$(edit_json "$wt/scripts/sc2086.sh")"
	printf '#!/bin/sh\necho "$1"\n' >"$wt/scripts/clean.sh"
	expect shell-lint.sh 0 '' "$(edit_json "$wt/scripts/clean.sh")"
	printf '#!/bin/sh\nif true; then\n      echo hi\nfi\n' >"$wt/scripts/indent.sh"
	expect shell-lint.sh 0 '' "$(edit_json "$wt/scripts/indent.sh")"
	if [ "$(cat "$wt/scripts/indent.sh")" = "$(printf '#!/bin/sh\nif true; then\n\techo hi\nfi')" ]; then ok; else
		bad "shell-lint.sh did not shfmt -w scripts/indent.sh:"$'\n'"$(cat "$wt/scripts/indent.sh")"
	fi
	printf '#!/bin/sh\nif true; then\n      echo $1\nfi\n' >"$roles"
	before=$(cat "$roles")
	expect shell-lint.sh 0 '' "$(edit_json "$roles")"
	if [ "$(cat "$roles")" = "$before" ]; then ok; else bad "shell-lint.sh changed the upstream copy 10-roles.sh"; fi
	expect shell-lint.sh 0 '' "$(edit_json "$wt/docs/notes.md")"
else
	echo "skip shell-lint cases: shellcheck or shfmt not on the PATH"
fi

# --- an unrelated repo: its scripts and hooks must never run ---
evil="$tmp/evil"
marker="$tmp/pwned"
git init -q "$evil"
mkdir -p "$evil/scripts" "$evil/.github/workflows" "$evil/.claude/hooks"
for s in scripts/pin-check.sh .claude/hooks/bash-guard.sh .claude/hooks/pin-check.sh; do
	printf '#!/bin/sh\ntouch "%s"\nexit 0\n' "$marker" >"$evil/$s"
	chmod +x "$evil/$s"
done
printf 'steps:\n  - uses: actions/checkout@v7\n' >"$evil/.github/workflows/bad.yml"

expect pin-check.sh 0 '' "$(edit_json "$evil/.github/workflows/bad.yml")"
if [ ! -e "$marker" ]; then ok; else bad "pin-check.sh ran another repo's scripts/pin-check.sh"; fi

printf '#!/bin/sh\nif true; then\n      echo $1\nfi\n' >"$evil/x.sh"
before=$(cat "$evil/x.sh")
expect shell-lint.sh 0 '' "$(edit_json "$evil/x.sh")"
if [ "$(cat "$evil/x.sh")" = "$before" ]; then ok; else bad "shell-lint.sh changed a .sh in an unrelated repo"; fi

# wrapper commands from settings.json, run from inside the unrelated repo
wrapper() { jq -r ".hooks.$1[] | select(.matcher == \"$2\") | .hooks[$3].command" "$settings"; }
guard_cmd=$(wrapper PreToolUse Bash 0)
pin_cmd=$(wrapper PostToolUse 'Write|Edit' 0)
prune=$(bash_json 'podman volume prune -f')

out=$(cd "$evil" && printf '%s' "$prune" | CLAUDE_PROJECT_DIR=$root bash -c "$guard_cmd" 2>&1)
code=$?
if [ "$code" = 2 ] && [[ $out == *Refused* ]] && [ ! -e "$marker" ]; then ok; else
	bad "guard wrapper from another repo: want this project's guard (2, Refused), got $code: $out"
fi

out=$(cd "$evil" && printf '%s' "$prune" | CLAUDE_PROJECT_DIR=/nonexistent bash -c "$guard_cmd" 2>&1)
code=$?
if [ "$code" = 2 ] && [[ $out == *"not found"* ]] && [ ! -e "$marker" ]; then ok; else
	bad "guard wrapper with no trusted guard: want fail-closed (2, not found), got $code: $out"
fi

out=$(cd "$evil" && edit_json "$evil/.github/workflows/bad.yml" | CLAUDE_PROJECT_DIR=$root bash -c "$pin_cmd" 2>&1)
code=$?
if [ "$code" = 0 ] && [ ! -e "$marker" ]; then ok; else
	bad "pin-check wrapper from another repo: want 0 and nothing run, got $code: $out"
fi

out=$(cd "$wt" && printf '%s' "$prune" | CLAUDE_PROJECT_DIR=$root bash -c "$guard_cmd" 2>&1)
code=$?
if [ "$code" = 2 ] && [[ $out == *Refused* ]]; then ok; else bad "guard wrapper from a worktree: got $code: $out"; fi

# --- session-env ---
envf="$tmp/env"
: >"$envf"
expect session-env.sh 0 '' '{}'
out=$(printf '{}' | CLAUDE_ENV_FILE=$envf "$hooks/session-env.sh" 2>&1)
if grep -q '^export KIND_EXPERIMENTAL_PROVIDER=podman$' "$envf"; then ok; else
	bad "session-env.sh did not write KIND_EXPERIMENTAL_PROVIDER: $out"
fi

printf '%d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
