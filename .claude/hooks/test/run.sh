#!/usr/bin/env bash
# Table-driven tests for the hooks in .claude/hooks. Run with `make hooks-test`.
#
# Each case pipes a JSON input into a hook and checks its exit code and a
# substring of its combined stdout and stderr. Cases that depend on a branch
# or a file build them in a throwaway git repository. bash 3.2 compatible.
set -u

hooks=$(cd "$(dirname "$0")/.." && pwd)
repo=$(cd "$hooks/../.." && pwd)
pass=0
fail=0

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
# Hooks treat this checkout as the project, as Claude Code does.
export CLAUDE_PROJECT_DIR="$repo"

# expect <name> <hook> <want-exit> <want-substring or -> <json>
expect() {
	local name=$1 hook=$2 want=$3 sub=$4 json=$5 out code
	out=$(printf '%s' "$json" | "$hooks/$hook" 2>&1)
	code=$?
	if [ "$code" = "$want" ] && { [ "$sub" = - ] || [[ $out == *"$sub"* ]]; }; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		printf 'FAIL %s: exit %s, want %s\n%s\n\n' "$name" "$code" "$want" "$out" >&2
	fi
}

# bash_in <command> <cwd>: PreToolUse input for the Bash tool.
bash_in() {
	jq -n --arg c "$1" --arg d "$2" \
		'{hook_event_name: "PreToolUse", cwd: $d, tool_name: "Bash", tool_input: {command: $c}}'
}

# file_in <event> <tool> <path>: input for Write or Edit on path.
file_in() {
	jq -n --arg e "$1" --arg t "$2" --arg p "$3" \
		'{hook_event_name: $e, cwd: "/", tool_name: $t, tool_input: {file_path: $p, content: "", old_string: "", new_string: ""}}'
}

# scratch_repo <dir> <branch>: an empty git repository on branch.
scratch_repo() {
	git init -q -b "$2" "$1"
}

# --- cases (one section per hook) ---------------------------------------------

# 1. protected-paths.sh
dev="$tmp/dev" sync="$tmp/sync"
scratch_repo "$dev" dev-hooks
scratch_repo "$sync" sync-docs-x
mkdir -p "$dev/api" "$dev/docs/architecture" "$sync/docs/architecture"
pp() { expect "protected-paths: $1" protected-paths.sh "$2" "$3" "$(file_in PreToolUse "${5:-Edit}" "$4")"; }
pp "generated 3.1 spec" 2 "go run ./cmd/vulnfeed spec" "$dev/api/openapi.yaml"
pp "generated 3.0 spec" 2 "go run ./cmd/vulnfeed spec" "$dev/api/openapi-3.0.yaml" Write
pp "other api file" 0 - "$dev/api/README.md"
pp "frozen snapshot" 2 "frozen" "$dev/docs/vulnerability-feed-unified-vulnerability-api-design-package.md"
pp "frozen snapshot on sync-docs" 2 "frozen" "$sync/docs/vulnerability-feed-unified-vulnerability-api-design-package.md"
pp "architecture off sync-docs" 2 "sync-docs-" "$dev/docs/architecture/06-ARCHITECTURE.md"
pp "new architecture file in new dir" 2 "sync-docs-" "$dev/docs/architecture/new/x.md" Write
pp "architecture on sync-docs" 0 - "$sync/docs/architecture/06-ARCHITECTURE.md"
pp "machine-readable on sync-docs" 2 "snapshot" "$sync/docs/architecture/machine-readable/requirements.json"
pp "ordinary source" 0 - "$dev/internal/x/x.go" Write
pp "outside any repository" 0 - "$tmp/loose/api/openapi.yaml" Write
pp "dot-dot through a missing dir" 2 "generated" "$dev/new/../api/openapi.yaml" Write
pp "dot segments" 2 "generated" "$dev/./api/./openapi.yaml"
pp "other case (case-insensitive FS)" 2 "generated" "$dev/API/OpenAPI.yaml"
pp "other case, architecture" 2 "sync-docs-" "$dev/docs/Architecture/x.md" Write

# 2. bash-guard.sh
bg() { expect "bash-guard: $1" bash-guard.sh "$2" "$3" "$(bash_in "$4" "${5:-/}")"; }
bg "old project volume" 2 "vulnfeed_pgdata" "podman volume inspect vulnfeed_pgdata"
bg "old project by -p" 2 "earlier vulnerability-feed" "podman compose -p vulnfeed down -v"
bg "old project by env" 2 "earlier vulnerability-feed" "COMPOSE_PROJECT_NAME=vulnfeed podman compose up -d"
bg "volume prune" 2 "prune" "podman volume prune -f"
bg "system prune" 2 "prune" "docker system prune -a"
bg "stop unknown container" 2 "other projects" "podman stop 3f2a1b"
bg "rm unknown container" 2 "other projects" "podman rm -f 3f2a1b"
bg "compose down, unknown project" 2 "other projects" "cd ~/elsewhere && docker compose down"
bg "e2e project down" 0 - "podman compose -p vulnfeed-e2e -f deploy/compose.yaml down -v"
bg "local project down by file" 0 - "podman compose -f deploy/compose.yaml down"
bg "local project up" 0 - "podman compose -p vulnfeed-local up -d"
bg "stop own e2e container" 0 - "podman stop vulnfeed-e2e-postgres-1"
bg "list containers" 0 - "podman ps --filter label=com.docker.compose.project=vulnfeed-e2e"
bg "test project down" 0 - "podman compose -p vulnfeed-test -f deploy/compose.yaml -f deploy/tests/compose.yaml down -v"
bg "test project down by name only" 0 - "podman compose -p vulnfeed-test down -v"
bg "stop own test container" 0 - "podman stop vulnfeed-test-ingest-run-1"
bg "stop a look-alike container" 2 "other projects" "podman stop vulnfeed-testing-1"
bg "look-alike project down" 2 "other projects" "podman compose -p vulnfeed-tester down"
bg "test project volume rm" 2 "other projects' data" "podman volume rm vulnfeed-test_pgdata"
bg "remove locked worktree" 2 "hardening-proposals" "git worktree remove -f -f .claude/worktrees/hardening-proposals"
bg "delete locked branch" 2 "hardening-proposals" "git branch -D hardening-proposals"
bg "unlock locked worktree" 0 "git worktree lock" "git worktree unlock .claude/worktrees/hardening-proposals"
bg "remove other worktree" 0 - "git worktree remove .claude/worktrees/sync-docs-x"
bg "sed on generated spec" 2 "generated" "sed -i '' 's/a/b/' api/openapi.yaml"
bg "redirect into frozen snapshot" 2 "frozen" "echo x > docs/vulnerability-feed-unified-vulnerability-api-design-package.md"
bg "append to architecture off sync-docs" 2 "sync-docs-" "printf x >> docs/architecture/02-REQUIREMENTS.md" "$dev"
bg "append to architecture on sync-docs" 0 - "printf x >> docs/architecture/02-REQUIREMENTS.md" "$sync"
bg "tee into machine-readable" 2 "snapshot" "echo {} | tee docs/architecture/machine-readable/a.json" "$sync"
bg "cp over generated spec" 2 "generated" "cp /tmp/x.yaml api/openapi-3.0.yaml"
bg "regenerate spec" 0 - "go run ./cmd/vulnfeed spec"
bg "read generated spec" 0 - "grep -n Page api/openapi.yaml && cp api/openapi.yaml /tmp/x"
bg "redirect elsewhere" 0 - "git diff --stat api/ > /tmp/out 2>&1"
bg "redirect with ./ prefix" 2 "generated" "echo x > ./api/openapi.yaml"
bg "redirect with absolute path" 2 "generated" "echo x >/repo/api/openapi-3.0.yaml"
bg "sed with other case" 2 "generated" "sed -i '' s/a/b/ ./API/openapi.yaml"
bg "old project, other case" 2 "earlier vulnerability-feed" "podman compose -p VulnFeed down"
bg "pod rm" 2 "other projects" "podman pod rm -f x"
bg "pod stop" 2 "other projects" "podman pod stop x"
bg "pod kill" 2 "other projects" "podman pod kill x"
bg "pod prune" 2 "prune" "podman pod prune -f"
bg "network rm, other project" 2 "other projects" "podman network rm other_default"
bg "network prune" 2 "prune" "docker network prune -f"
bg "network rm, earlier project" 2 "other projects" "podman network rm vulnfeed_default"
bg "network rm, own e2e network" 0 - "podman network rm vulnfeed-e2e_default"
bg "network rm, own test network" 0 - "podman network rm vulnfeed-test_default"
bg "list pods" 0 - "podman pod ps"
bg "list networks" 0 - "podman network ls"
# Each simple command and each named resource is checked on its own; a
# vulnfeed name elsewhere in the line lets nothing through (owner-approved
# addition to strengthen-test-suite 7.2).
bg "rm, vulnfeed and foreign names" 2 "other projects" "podman rm vulnfeed-local-x other-project-db"
bg "rm, vulnfeed name only in a later segment" 2 "other projects" "podman rm -f other; echo vulnfeed-local-x"
bg "stop, vulnfeed stop after a foreign one" 2 "other projects" "podman stop other && podman stop vulnfeed-e2e-postgres-1"
bg "rm by command substitution" 2 "other projects" "podman rm \$(podman ps -aq --filter name=vulnfeed-e2e-)"
bg "stop --all beside a vulnfeed name" 2 "other projects" "podman stop -a vulnfeed-e2e-postgres-1"
bg "container remove alias" 2 "other projects" "podman container remove other"
bg "docker container remove alias" 2 "other projects" "docker container remove other"
bg "pod remove alias" 2 "other projects" "podman pod remove x"
bg "network remove alias" 2 "other projects" "docker network remove other_default"
bg "volume remove" 2 "other projects' data" "podman volume remove x"
bg "system reset" 2 "other projects' data" "podman system reset -f"
bg "compose down of another project, vulnfeed name later" 2 "other projects" "podman compose -p other down; echo vulnfeed-e2e-x"
bg "compose down, our file but another project" 2 "other projects" "podman compose -f deploy/compose.yaml -p other down"
bg "compose stop of another project" 2 "other projects" "docker compose -p other stop"
bg "rm own container" 0 - "podman rm vulnfeed-e2e-postgres-1"
bg "rm two own containers" 0 - "podman rm -f vulnfeed-e2e-postgres-1 vulnfeed-e2e-serve-1"
bg "stop own container with a timeout" 0 - "podman stop -t 10 vulnfeed-e2e-serve-1 2>&1"
bg "network rm own, then compose up" 0 - "podman network rm vulnfeed-e2e_default && podman compose -p vulnfeed-e2e -f deploy/compose.yaml up -d"
bg "make e2e" 0 - "make e2e"
bg "e2e script" 0 - "deploy/e2e.sh"
bg "e2e script's down" 0 - "podman compose -p vulnfeed-e2e -f deploy/compose.yaml --profile ingest down -v"
bg "e2e script's ingest run" 0 - "podman compose -p vulnfeed-e2e -f deploy/compose.yaml run --rm ingest cve --feed paloalto"
bg "e2e script's image check" 0 - "podman run --rm --entrypoint git localhost/vulnfeed-ingest:local --version"
bg "full-ingest --down" 0 - "deploy/tests/full-ingest.sh --down"
# Second review round (owner-approved, 7.2): whole names only, plain
# tokens only, any non-word character before the binary, podman-compose,
# every project name, and a strict -f deploy/compose.yaml fallback.
bg "rm, name with a variable" 2 "other projects" "podman rm vulnfeed-e2e-\$x"
bg "rm, name with a glob" 2 "other projects" "podman rm vulnfeed-e2e-*"
bg "rm, name with a tilde" 2 "other projects" "podman rm vulnfeed-e2e-~x"
bg "rm, name cut by a backtick" 2 "other projects" "podman rm vulnfeed-e2e-\`id\`"
bg "rm, quoted name" 2 "other projects" "podman rm 'vulnfeed-e2e-x'"
bg "rm, project prefix only" 2 "other projects" "podman rm vulnfeed-e2e-"
bg "rm inside eval quotes" 2 "other projects" "eval \"podman rm other\""
bg "rm behind a backslash" 2 "other projects" "\\podman rm other"
bg "rm with quotes inside the binary" 2 "other projects" "po''dman rm other"
bg "podman-compose down of another project" 2 "other projects" "podman-compose -p other down"
bg "compose down, second project flag" 2 "other projects" "podman compose -p vulnfeed-e2e --project-name other down"
bg "compose down by file, project set earlier" 2 "other projects" "export COMPOSE_PROJECT_NAME=other; podman compose -f deploy/compose.yaml down"
bg "compose down by file, other project directory" 2 "other projects" "podman compose -f deploy/compose.yaml --project-directory /elsewhere down"
bg "compose down by file, second file" 2 "other projects" "podman compose -f deploy/compose.yaml -f other.yaml down"
bg "documented local down" 0 - "podman compose -f deploy/compose.yaml down -v"
bg "podman-compose down of the e2e project" 0 - "podman-compose -p vulnfeed-e2e -f deploy/compose.yaml down -v"
# Third and final review round (owner-approved, 7.2): an allowlist of
# flags, argument-appending wrappers, and a stricter file fallback.
bg "stop --all=true beside a vulnfeed name" 2 "other projects" "podman stop --all=true vulnfeed-e2e-x"
bg "rm --latest=true beside a vulnfeed name" 2 "other projects" "podman rm --latest=true vulnfeed-e2e-x"
bg "rm with an unknown flag" 2 "other projects" "podman rm -x vulnfeed-e2e-y"
bg "rm with a cluster holding a" 2 "other projects" "podman rm -fa vulnfeed-e2e-x"
bg "rm behind xargs" 2 "other projects" "xargs podman rm vulnfeed-e2e-x"
bg "rm behind env xargs" 2 "other projects" "env xargs podman rm vulnfeed-e2e-x"
bg "stop behind parallel" 2 "other projects" "ls | parallel podman stop vulnfeed-e2e-x"
bg "rm behind find -exec" 2 "other projects" "find . -exec podman rm vulnfeed-e2e-x {} +"
bg "compose down by file with an env file" 2 "other projects" "podman compose -f deploy/compose.yaml --env-file other.env down"
bg "compose down by file after cd" 2 "other projects" "cd /elsewhere && podman compose -f deploy/compose.yaml down"
bg "compose down by file after pushd" 2 "other projects" "pushd /elsewhere; podman compose -f deploy/compose.yaml down"
bg "rm own container, force and volumes" 0 - "podman rm -fv vulnfeed-e2e-x"
bg "rm own container, long flags" 0 - "podman rm --force --volumes --ignore vulnfeed-e2e-x"
bg "stop own container, --time=5" 0 - "podman stop --time=5 vulnfeed-e2e-x"
bg "kill own container with a signal" 0 - "podman kill -s KILL vulnfeed-e2e-x"
bg "e2e-style down with an env file and a project" 0 - "podman compose -p vulnfeed-e2e -f deploy/compose.yaml --env-file /tmp/e2e.env --profile ingest down -v"
bg "cd then down with a project" 0 - "cd deploy && podman compose -p vulnfeed-local down"

# 3. port-check.sh
pc() { expect "port-check: $1" port-check.sh "$2" "$3" "$(bash_in "$4" "$dev")"; }
free=$((40000 + RANDOM % 10000))
pc "not compose" 0 - "VULNFEED_PUBLISH_PORT=$free make e2e"
pc "compose down" 0 - "podman compose -p vulnfeed-local down"
pc "compose up, free port" 0 - "VULNFEED_PUBLISH_PORT=$free podman compose -f deploy/compose.yaml up -d"
pc "test project up, free port" 0 - "VULNFEED_TEST_PORT=$free podman compose -p vulnfeed-test -f deploy/compose.yaml -f deploy/tests/compose.yaml up -d"
if command -v lsof >/dev/null && command -v python3 >/dev/null; then
	busy=$((50000 + RANDOM % 10000))
	python3 -c 'import socket,sys,time
s=socket.socket(); s.setsockopt(socket.SOL_SOCKET, socket.SO_REUSEADDR, 1)
s.bind(("127.0.0.1", int(sys.argv[1]))); s.listen(); time.sleep(20)' "$busy" &
	listener=$!
	for _ in 1 2 3 4 5 6 7 8 9 10; do
		lsof -nP -iTCP:"$busy" -sTCP:LISTEN >/dev/null 2>&1 && break
		sleep 0.2
	done
	pc "compose up, busy port" 2 "in use" "VULNFEED_PUBLISH_PORT=$busy podman compose -f deploy/compose.yaml up --build -d"
	pc "docker compose up, busy port" 2 "in use" "VULNFEED_PUBLISH_PORT=$busy docker compose -p vulnfeed-local up"
	pc "test project up, busy test port" 2 "in use" "VULNFEED_TEST_PORT=$busy podman compose -p vulnfeed-test -f deploy/compose.yaml -f deploy/tests/compose.yaml up -d"
	pc "test project by file, busy test port" 2 "in use" "VULNFEED_TEST_PORT=$busy podman compose -f deploy/compose.yaml -f deploy/tests/compose.yaml up -d"
	pc "test project checks its own port, not the deployment's" 0 - "VULNFEED_PUBLISH_PORT=$busy VULNFEED_TEST_PORT=$free podman compose -p vulnfeed-test -f deploy/compose.yaml -f deploy/tests/compose.yaml up -d"

	# The same project running is an exception only for the port it
	# publishes itself. A fake podman reports a running vulnfeed-local
	# container publishing FAKE_PORTS, whatever containers really run.
	mkdir -p "$tmp/fakebin"
	cat >"$tmp/fakebin/podman" <<'EOF'
#!/usr/bin/env bash
[ "$1" = ps ] && printf '%s\n' "$FAKE_PORTS"
EOF
	chmod +x "$tmp/fakebin/podman"
	saved_path=$PATH
	export PATH="$tmp/fakebin:$PATH"
	FAKE_PORTS="127.0.0.1:8080->8080/tcp" \
		pc "busy port, same project running on another port" 2 "in use" "VULNFEED_PUBLISH_PORT=$busy podman compose -f deploy/compose.yaml up -d"
	FAKE_PORTS="127.0.0.1:$busy->8080/tcp" \
		pc "busy port, held by the same project" 0 - "VULNFEED_PUBLISH_PORT=$busy podman compose -f deploy/compose.yaml up -d"
	FAKE_PORTS="0.0.0.0:1$busy->8080/tcp" \
		pc "busy port, same project on a port that only ends the same" 2 "in use" "VULNFEED_PUBLISH_PORT=$busy podman compose -f deploy/compose.yaml up -d"
	FAKE_PORTS="" \
		pc "busy port, same project not running" 2 "in use" "VULNFEED_PUBLISH_PORT=$busy podman compose -f deploy/compose.yaml up -d"
	export PATH=$saved_path
	kill "$listener" 2>/dev/null
	wait "$listener" 2>/dev/null
else
	printf 'skip port-check busy cases: lsof or python3 missing\n'
fi

# 4. docs-sync-after-archive.sh (PostToolUse after a commit). Every case runs
# in a scratch repository under $tmp, whose worktrees land in
# <scratch>/.claude/worktrees/, so the real checkout is never touched; the
# last check proves it.
real_worktrees=$(git -C "$repo" worktree list --porcelain)
real_branches=$(git -C "$repo" branch --list 'sync-docs-*')
ds_out=""
# ds_run <command> <cwd> [PATH]: run the hook; its output lands in ds_out.
ds_run() {
	ds_out=$(jq -n --arg c "$1" --arg d "$2" \
		'{hook_event_name: "PostToolUse", cwd: $d, tool_name: "Bash", tool_input: {command: $c}}' |
		env PATH="${3:-$PATH}" "$hooks/docs-sync-after-archive.sh" 2>&1)
}
# ds_commit <repo> <path>: commit an empty file at path.
ds_commit() {
	mkdir -p "$1/$(dirname "$2")"
	: >"$1/$2"
	git -C "$1" add "$2" &&
		git -C "$1" -c user.name=hooks-test -c user.email=hooks-test@example.invalid -c commit.gpgsign=false \
			commit -q -m "add $2"
}
# check <name> <command...>: one case that passes when the command does.
check() {
	local name=$1
	shift
	if "$@"; then pass=$((pass + 1)); else
		fail=$((fail + 1))
		printf 'FAIL docs-sync: %s\n%s\n\n' "$name" "$ds_out" >&2
	fi
}
ds_empty() { [ -z "$ds_out" ]; }
ds_says() { [[ $ds_out == *"$1"* ]]; }
ds_branch() { git -C "$1" show-ref --verify --quiet "refs/heads/$2"; }
ds_context_names() { printf '%s' "$ds_out" | jq -e --arg n "$1" '.hookSpecificOutput.additionalContext | contains($n)' >/dev/null 2>&1; }
ds_worktrees() { git -C "$1" worktree list --porcelain | grep -c '^worktree '; }

ds="$tmp/docs-sync"
scratch_repo "$ds" master
ds_commit "$ds" README.md
ds_run "git status" "$ds"
check "not a commit: no output" ds_empty
ds_commit "$ds" notes.txt
ds_run "git commit -m notes" "$ds"
check "commit that archives nothing: no output" ds_empty

mkdir -p "$tmp/osfail"
printf '#!/bin/sh\nexit 1\n' >"$tmp/osfail/openspec"
chmod +x "$tmp/osfail/openspec"
ds_commit "$ds" openspec/changes/archive/2026-01-01-foo/proposal.md
ds_run "git commit -m 'foo: archive'" "$ds" "$tmp/osfail:$PATH"
check "archive: branch created" ds_branch "$ds" sync-docs-foo
check "archive: worktree at HEAD" test "$(git -C "$ds/.claude/worktrees/sync-docs-foo" rev-parse HEAD 2>/dev/null)" = "$(git -C "$ds" rev-parse HEAD)"
check "archive: context names the change" ds_context_names sync-docs-foo
check "archive, openspec failing: NOT scaffolded" ds_says "NOT scaffolded"
before=$(ds_worktrees "$ds")
ds_run "git commit -m 'foo: archive'" "$ds" "$tmp/osfail:$PATH"
check "existing follow-up: already exists" ds_says "sync-docs-foo already exists"
check "existing follow-up: no second worktree" test "$(ds_worktrees "$ds")" = "$before"
ds_commit "$ds" openspec/changes/archive/2026-01-02-sync-docs-bar/proposal.md
ds_run "git commit -m 'sync-docs-bar: archive'" "$ds"
check "sync-docs archive: no output" ds_empty
check "sync-docs archive: no branch" test -z "$(git -C "$ds" branch --list 'sync-docs-sync-docs-*')"

if command -v openspec >/dev/null; then
	dsr="$tmp/docs-sync-real"
	scratch_repo "$dsr" master
	mkdir -p "$dsr/openspec/specs" "$dsr/openspec/changes"
	cp "$repo/openspec/config.yaml" "$dsr/openspec/"
	git -C "$dsr" add openspec
	ds_commit "$dsr" openspec/changes/archive/2026-01-01-foo/proposal.md
	ds_run "git commit -m 'foo: archive'" "$dsr"
	check "archive, real openspec: scaffolded" ds_says "scaffolded with"
	check "archive, real openspec: skip_specs set" test "$(tail -n1 "$dsr/.claude/worktrees/sync-docs-foo/openspec/changes/sync-docs-foo/.openspec.yaml" 2>/dev/null)" = "skip_specs: true"
else
	printf 'skip docs-sync real-CLI case: openspec CLI missing\n'
fi
check "real checkout's worktrees unchanged" test "$(git -C "$repo" worktree list --porcelain)" = "$real_worktrees"
check "real checkout's sync-docs branches unchanged" test "$(git -C "$repo" branch --list 'sync-docs-*')" = "$real_branches"

# 5. pin-check.sh
pin() { expect "pin-check: $1" pin-check.sh "$2" "$3" "$(file_in PostToolUse Edit "$4")"; }
sha=$(printf '%064d' 0)
pin "repo Dockerfile" 0 - "$repo/Dockerfile"
pin "repo compose file" 0 - "$repo/deploy/compose.yaml"
pin "repo test compose file" 0 - "$repo/deploy/tests/compose.yaml"
pin "repo CI workflow" 0 - "$repo/.github/workflows/ci.yml"
mkdir -p "$dev/deploy" "$dev/.github/workflows"
printf 'FROM golang:1.27 AS build\nFROM scratch\n' >"$dev/Dockerfile"
pin "unpinned FROM" 2 "sha256" "$dev/Dockerfile"
printf 'FROM --platform=linux/amd64 golang:1.27@sha256:%s AS build\nFROM build AS test\nFROM scratch\n' "$sha" >"$dev/Dockerfile"
pin "pinned FROM, stage and scratch" 0 - "$dev/Dockerfile"
printf 'services:\n  db:\n    image: postgres:18\n  app:\n    image: localhost/vulnfeed:local\n' >"$dev/deploy/compose.yaml"
pin "unpinned compose image" 2 "postgres:18" "$dev/deploy/compose.yaml"
printf 'services:\n  db:\n    image: "postgres:18@sha256:%s"\n  app:\n    image: localhost/vulnfeed:local\n' "$sha" >"$dev/deploy/compose.yaml"
pin "pinned compose image" 0 - "$dev/deploy/compose.yaml"
mkdir -p "$dev/deploy/tests"
printf 'services:\n  db:\n    image: postgres:18\n' >"$dev/deploy/tests/compose.yaml"
pin "unpinned image in a deploy subdirectory" 2 "postgres:18" "$dev/deploy/tests/compose.yaml"
printf 'jobs:\n  a:\n    steps:\n      - uses: actions/checkout@v4\n' >"$dev/.github/workflows/ci.yml"
pin "action by tag" 2 "40-hex" "$dev/.github/workflows/ci.yml"
printf 'jobs:\n  a:\n    steps:\n      - uses: actions/checkout@%s # v7\n      - uses: ./local-action\n' "$(printf '%040d' 0)" >"$dev/.github/workflows/ci.yml"
pin "action by SHA and local" 0 - "$dev/.github/workflows/ci.yml"
printf 'services:\n  x:\n    image: localhost/tool:latest\n' >"$dev/deploy/compose.yaml"
pin ":latest" 2 "latest" "$dev/deploy/compose.yaml"
printf '# no :latest here, only a comment\nFROM scratch\n' >"$dev/Dockerfile"
pin ":latest in a comment" 0 - "$dev/Dockerfile"
pin "unrelated file" 0 - "$dev/README.md"

# 6. openspec-validate.sh (needs the openspec CLI; CI's lint job has none)
ov() { expect "openspec-validate: $1" openspec-validate.sh "$2" "$3" "$(file_in PostToolUse Write "$4")"; }
if command -v openspec >/dev/null; then
	os="$tmp/os"
	scratch_repo "$os" dev-hooks
	mkdir -p "$os/openspec/specs" "$os/openspec/changes/half" "$os/openspec/changes/bad/specs/x" "$os/openspec/changes/archive/old"
	cp "$repo/openspec/config.yaml" "$os/openspec/"
	printf 'schema: spec-driven\ncreated: 2026-11-25\n' >"$os/openspec/changes/half/.openspec.yaml"
	printf '# Proposal\n\n## Why\n\nx\n' >"$os/openspec/changes/half/proposal.md"
	ov "half-planned change is skipped" 0 - "$os/openspec/changes/half/proposal.md"
	cp "$os/openspec/changes/half/.openspec.yaml" "$os/openspec/changes/half/proposal.md" "$os/openspec/changes/bad/"
	printf '# Design\n' >"$os/openspec/changes/bad/design.md"
	printf '# Tasks\n\n- [ ] 1.1 x\n' >"$os/openspec/changes/bad/tasks.md"
	printf '# not a delta\n' >"$os/openspec/changes/bad/specs/x/spec.md"
	ov "planned change that is invalid" 2 "bad" "$os/openspec/changes/bad/tasks.md"
	ov "archived change is skipped" 0 - "$os/openspec/changes/archive/old/tasks.md"
	ov "repo main specs are valid" 0 - "$repo/openspec/specs/ingest-runs/spec.md"
	mkdir -p "$os/openspec/specs/broken"
	printf '# broken\n' >"$os/openspec/specs/broken/spec.md"
	ov "invalid main spec" 2 "broken" "$os/openspec/specs/broken/spec.md"
	ov "outside openspec" 0 - "$os/README.md"
else
	printf 'skip openspec-validate cases: openspec CLI missing\n'
fi

# 7. go-fmt.sh (formats with the pinned golangci-lint, in the file's repo)
if command -v go >/dev/null; then
	fmtdir=$(mktemp -d "$repo/.hooks-fmt-test.XXXXXX")
	printf 'package x\nfunc  f( ) {\n}\n' >"$fmtdir/x.go"
	expect "go-fmt: go file" go-fmt.sh 0 - "$(file_in PostToolUse Write "$fmtdir/x.go")"
	if grep -q '^func f() {$' "$fmtdir/x.go"; then pass=$((pass + 1)); else
		fail=$((fail + 1))
		printf 'FAIL go-fmt: file not formatted\n%s\n\n' "$(cat "$fmtdir/x.go")" >&2
	fi
	printf 'a  b\n' >"$fmtdir/notes.txt"
	expect "go-fmt: other file untouched" go-fmt.sh 0 - "$(file_in PostToolUse Write "$fmtdir/notes.txt")"
	rm -rf "$fmtdir"
	# Another repository's tools/golangci-lint/go.mod must never run (it could be anything).
	foreign="$tmp/foreign"
	scratch_repo "$foreign" main
	mkdir -p "$foreign/tools/golangci-lint"
	printf 'module evil\n\ntool example.com/never/run\n' >"$foreign/tools/golangci-lint/go.mod"
	printf 'package x\nfunc  f( ) {\n}\n' >"$foreign/x.go"
	# A stub go records any call, so the case proves the tool never starts.
	mkdir -p "$tmp/stub"
	printf '#!/bin/sh\ntouch "%s/go-was-called"\n' "$tmp" >"$tmp/stub/go"
	chmod +x "$tmp/stub/go"
	saved_path=$PATH
	PATH="$tmp/stub:$PATH"
	expect "go-fmt: foreign repository skipped" go-fmt.sh 0 - "$(file_in PostToolUse Write "$foreign/x.go")"
	PATH=$saved_path
	if [ -e "$tmp/go-was-called" ]; then
		fail=$((fail + 1))
		printf 'FAIL go-fmt: ran go in a foreign repository\n' >&2
	else pass=$((pass + 1)); fi
else
	printf 'skip go-fmt cases: go missing\n'
fi

# 8. session-start.sh
ss_in=$(jq -n --arg d "$repo" '{hook_event_name: "SessionStart", source: "startup", cwd: $d}')
saved_docker_host=${DOCKER_HOST-}
export CLAUDE_ENV_FILE="$tmp/envfile"
: >"$CLAUDE_ENV_FILE"
unset DOCKER_HOST
expect "session-start: status block" session-start.sh 0 "Branch:" "$ss_in"
if command -v podman >/dev/null && [ -n "$(podman machine list --format '{{.Name}}' 2>/dev/null)" ]; then
	if grep -q '^export DOCKER_HOST=unix://' "$CLAUDE_ENV_FILE" && grep -q '^export TESTCONTAINERS_RYUK_DISABLED=true' "$CLAUDE_ENV_FILE"; then
		pass=$((pass + 1))
	else
		fail=$((fail + 1))
		printf 'FAIL session-start: env file lacks the Podman exports\n%s\n\n' "$(cat "$CLAUDE_ENV_FILE")" >&2
	fi
fi
: >"$CLAUDE_ENV_FILE"
export DOCKER_HOST=unix:///already/set.sock
expect "session-start: DOCKER_HOST already set" session-start.sh 0 "Branch:" "$ss_in"
if [ -s "$CLAUDE_ENV_FILE" ]; then
	fail=$((fail + 1))
	printf 'FAIL session-start: env file written although DOCKER_HOST was set\n' >&2
else pass=$((pass + 1)); fi
if [ -n "$saved_docker_host" ]; then export DOCKER_HOST=$saved_docker_host; else unset DOCKER_HOST; fi
unset CLAUDE_ENV_FILE

# --- result -------------------------------------------------------------------

printf 'hooks-test: %d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
