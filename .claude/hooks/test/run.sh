#!/usr/bin/env bash
# Table-driven tests for the hooks in .claude/hooks and their wrapper commands
# in .claude/settings.json. Run with `make -C server hooks-test`,
# `make -C deploy hooks-test`, or `bash .claude/hooks/test/run.sh` from anywhere
# in the repository.
#
# Merged from the server's and the charts (deploy/) repository's hook tests
# (MR-ROOT-050): the server cases first (expect), then the deploy cases
# (dexpect), sharing the counters and the temp directory.
#
# Each case pipes a JSON input into a hook and checks its exit code and a
# substring of its combined stdout and stderr. Cases that depend on a branch
# or a file build them in a throwaway git repository. bash 3.2 compatible.
# shellcheck disable=SC2016 # deploy test inputs are literal command text, never expanded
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
dev="$tmp/dev"
scratch_repo "$dev" dev-hooks
mkdir -p "$dev/server/api" "$dev/server/docs/architecture"
pp() { expect "protected-paths: $1" protected-paths.sh "$2" "$3" "$(file_in PreToolUse "${5:-Edit}" "$4")"; }
pp "generated 3.1 spec" 2 "go run ./cmd/vulnfeed spec" "$dev/server/api/openapi.yaml"
pp "generated 3.0 spec" 2 "go run ./cmd/vulnfeed spec" "$dev/server/api/openapi-3.0.yaml" Write
pp "other api file" 0 - "$dev/server/api/README.md"
pp "frozen snapshot" 2 "frozen" "$dev/server/docs/vulnerability-feed-unified-vulnerability-api-design-package.md"
pp "architecture file" 0 - "$dev/server/docs/architecture/06-ARCHITECTURE.md"
pp "new architecture file in new dir" 0 - "$dev/server/docs/architecture/new/x.md" Write
pp "machine-readable" 2 "snapshot" "$dev/server/docs/architecture/machine-readable/requirements.json"
pp "ordinary source" 0 - "$dev/server/internal/x/x.go" Write
pp "outside any repository" 0 - "$tmp/loose/api/openapi.yaml" Write
pp "dot-dot through a missing dir" 2 "generated" "$dev/server/new/../api/openapi.yaml" Write
pp "dot segments" 2 "generated" "$dev/server/./api/./openapi.yaml"
pp "other case (case-insensitive FS)" 2 "generated" "$dev/server/API/OpenAPI.yaml"
pp "other case, machine-readable" 2 "snapshot" "$dev/server/docs/Architecture/Machine-Readable/x.json" Write

pp "root-level api spec is not the server's" 0 - "$dev/api/openapi.yaml" Write
pp "generated SDK spec is not the server's" 0 - "$dev/sdk/sdks/go/api/openapi.yaml" Write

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
bg "remove other worktree" 0 - "git worktree remove .claude/worktrees/other-x"
bg "sed on generated spec" 2 "generated" "sed -i '' 's/a/b/' api/openapi.yaml"
bg "redirect into frozen snapshot" 2 "frozen" "echo x > docs/vulnerability-feed-unified-vulnerability-api-design-package.md"
bg "append to architecture" 0 - "printf x >> docs/architecture/02-REQUIREMENTS.md" "$dev"
bg "tee into machine-readable" 2 "snapshot" "echo {} | tee docs/architecture/machine-readable/a.json" "$dev"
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
bg "local down by the root-relative server file" 0 - "podman compose -f server/deploy/compose.yaml down -v"
bg "root-relative file, other project" 2 "other projects" "podman compose -f server/deploy/compose.yaml -p other down"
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
	pc "test project by root-relative file, busy test port" 2 "in use" "VULNFEED_TEST_PORT=$busy podman compose -f server/deploy/compose.yaml -f server/deploy/tests/compose.yaml up -d"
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

# 4. pin-check.sh
pin() { expect "pin-check: $1" pin-check.sh "$2" "$3" "$(file_in PostToolUse Edit "$4")"; }
sha=$(printf '%064d' 0)
pin "server Dockerfile" 0 - "$repo/server/Dockerfile"
pin "server compose file" 0 - "$repo/server/deploy/compose.yaml"
pin "server published compose file (images by tag at VERSION)" 0 - "$repo/server/deploy/compose.published.yaml"
pin "deploy published compose file (images by tag at VERSION)" 0 - "$repo/deploy/compose/compose.published.yaml"
pin "server test compose file" 0 - "$repo/server/deploy/tests/compose.yaml"
pin "root CI workflow" 0 - "$repo/.github/workflows/ci.yml"
pin "web Dockerfile" 0 - "$repo/web/Dockerfile"
# Out of scope: required ${VAR:?} images filled from spec.lock (sdk images-check).
pin "sdk test compose file, out of scope" 0 - "$repo/sdk/test/compose.yaml"
pin "deploy values file (deploy's pin-check script)" 0 - "$repo/deploy/charts/vulnfeed/values.yaml"
pin "deploy kind config (deploy's pin-check script)" 0 - "$repo/deploy/kind/cluster.yaml"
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
# An image named by a variable is checked by its default, which is what runs
# when the variable is unset (deploy/compose.yaml's VULNFEED_IMAGE). The
# ${...} below is compose text, not shell.
# shellcheck disable=SC2016
printf 'services:\n  app:\n    image: ${VULNFEED_IMAGE:-localhost/vulnfeed:local}\n  b:\n    image: "${B_IMAGE-x/y:1@sha256:%s}"\n' "$sha" >"$dev/deploy/compose.yaml"
pin "variable image, local or pinned default" 0 - "$dev/deploy/compose.yaml"
# shellcheck disable=SC2016
printf 'services:\n  app:\n    image: ${APP_IMAGE:-postgres:18}\n' >"$dev/deploy/compose.yaml"
pin "variable image, unpinned default" 2 "postgres:18" "$dev/deploy/compose.yaml"
# shellcheck disable=SC2016
printf 'services:\n  app:\n    image: ${APP_IMAGE}\n' >"$dev/deploy/compose.yaml"
pin "variable image, no default" 2 "no default" "$dev/deploy/compose.yaml"
# The one exception: the three images this repository publishes, at exactly
# the root VERSION and with no digest (scripts/version-files.sh). Nothing wider.
# shellcheck source=../../../scripts/version-files.sh
. "$repo/scripts/version-files.sh"
ver=$(version_read)
reg=$version_registry
pubimg() { printf 'services:\n  app:\n    image: %s\n' "$1" >"$dev/deploy/compose.yaml"; }
for name in $version_images; do
	pubimg "$reg/$name:$ver"
	pin "published image $name at VERSION, no digest" 0 - "$dev/deploy/compose.yaml"
	pubimg "\"$reg/$name:$ver\""
	pin "published image $name at VERSION, quoted" 0 - "$dev/deploy/compose.yaml"
	pubimg "$reg/$name:$ver@sha256:$sha"
	pin "published image $name at VERSION with a digest" 0 - "$dev/deploy/compose.yaml"
	pubimg "$reg/$name:9.9.9"
	pin "published image $name at another tag" 2 "$name:9.9.9" "$dev/deploy/compose.yaml"
	pubimg "$reg/$name:$ver-rc1"
	pin "published image $name with a suffix" 2 "$name:$ver-rc1" "$dev/deploy/compose.yaml"
	pubimg "$reg/$name:${ver}1"
	pin "published image $name with a longer tag" 2 "$name:${ver}1" "$dev/deploy/compose.yaml"
	pubimg "ghcr.io/other/$name:$ver"
	pin "published image $name of another owner" 2 "other/$name" "$dev/deploy/compose.yaml"
	pubimg "docker.io/d-bryan/$name:$ver"
	pin "published image $name on another registry" 2 "docker.io" "$dev/deploy/compose.yaml"
done
pubimg "$reg/vulnfeed-data:$ver"
pin "demo data image at VERSION, no digest" 2 "vulnfeed-data" "$dev/deploy/compose.yaml"
pubimg "$reg/vulnfeedx:$ver"
pin "a name that only starts like vulnfeed" 2 "vulnfeedx" "$dev/deploy/compose.yaml"
# shellcheck disable=SC2016
pubimg "\${VULNFEED_IMAGE:-$reg/vulnfeed:$ver}"
pin "variable image whose default is a published image at VERSION" 0 - "$dev/deploy/compose.yaml"
# shellcheck disable=SC2016
pubimg "\${VULNFEED_IMAGE:-$reg/vulnfeed:9.9.9}"
pin "variable image whose default is another tag" 2 "vulnfeed:9.9.9" "$dev/deploy/compose.yaml"
printf 'services:\n  x:\n    image: localhost/tool:latest\n' >"$dev/deploy/compose.yaml"
pin ":latest" 2 "latest" "$dev/deploy/compose.yaml"
printf '# no :latest here, only a comment\nFROM scratch\n' >"$dev/Dockerfile"
pin ":latest in a comment" 0 - "$dev/Dockerfile"
pin "unrelated file" 0 - "$dev/README.md"

# 5. go-fmt.sh (formats with the pinned golangci-lint, in the file's repo)
if command -v go >/dev/null; then
	fmtdir=$(mktemp -d "$repo/server/.hooks-fmt-test.XXXXXX")
	printf 'package x\nfunc  f( ) {\n}\n' >"$fmtdir/x.go"
	expect "go-fmt: go file" go-fmt.sh 0 - "$(file_in PostToolUse Write "$fmtdir/x.go")"
	if grep -q '^func f() {$' "$fmtdir/x.go"; then pass=$((pass + 1)); else
		fail=$((fail + 1))
		printf 'FAIL go-fmt: file not formatted\n%s\n\n' "$(cat "$fmtdir/x.go")" >&2
	fi
	printf 'a  b\n' >"$fmtdir/notes.txt"
	expect "go-fmt: other file untouched" go-fmt.sh 0 - "$(file_in PostToolUse Write "$fmtdir/notes.txt")"
	rm -rf "$fmtdir"
	# sdk/tools/sdktool is its own module with its own golangci-lint modfile.
	sdkdir=$(mktemp -d "$repo/sdk/tools/sdktool/.hooks-fmt-test.XXXXXX")
	printf 'package x\nfunc  f( ) {\n}\n' >"$sdkdir/x.go"
	expect "go-fmt: sdktool go file" go-fmt.sh 0 - "$(file_in PostToolUse Write "$sdkdir/x.go")"
	if grep -q '^func f() {$' "$sdkdir/x.go"; then pass=$((pass + 1)); else
		fail=$((fail + 1))
		printf 'FAIL go-fmt: sdktool file not formatted\n%s\n\n' "$(cat "$sdkdir/x.go")" >&2
	fi
	rm -rf "$sdkdir"
	# Go files outside those two modules are left alone (scoped by path).
	rootdir=$(mktemp -d "$repo/.hooks-fmt-test.XXXXXX")
	printf 'package x\nfunc  f( ) {\n}\n' >"$rootdir/x.go"
	before=$(cat "$rootdir/x.go")
	expect "go-fmt: go file outside the scoped modules" go-fmt.sh 0 - "$(file_in PostToolUse Write "$rootdir/x.go")"
	if [ "$(cat "$rootdir/x.go")" = "$before" ]; then pass=$((pass + 1)); else
		fail=$((fail + 1))
		printf 'FAIL go-fmt: formatted a file outside server/ and sdk/tools/sdktool/\n' >&2
	fi
	rm -rf "$rootdir"
	# Another repository's tools/golangci-lint/go.mod must never run (it could be anything).
	foreign="$tmp/foreign"
	scratch_repo "$foreign" main
	mkdir -p "$foreign/server/tools/golangci-lint"
	printf 'module evil\n\ntool example.com/never/run\n' >"$foreign/server/tools/golangci-lint/go.mod"
	printf 'package x\nfunc  f( ) {\n}\n' >"$foreign/server/x.go"
	# A stub go records any call, so the case proves the tool never starts.
	mkdir -p "$tmp/stub"
	printf '#!/bin/sh\ntouch "%s/go-was-called"\n' "$tmp" >"$tmp/stub/go"
	chmod +x "$tmp/stub/go"
	saved_path=$PATH
	PATH="$tmp/stub:$PATH"
	expect "go-fmt: foreign repository skipped" go-fmt.sh 0 - "$(file_in PostToolUse Write "$foreign/server/x.go")"
	PATH=$saved_path
	if [ -e "$tmp/go-was-called" ]; then
		fail=$((fail + 1))
		printf 'FAIL go-fmt: ran go in a foreign repository\n' >&2
	else pass=$((pass + 1)); fi
else
	printf 'skip go-fmt cases: go missing\n'
fi

# 6. session-start.sh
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

# --- deploy cases (from the charts repository) ---------------------------------

hooks=$(cd "$(dirname "$0")/.." && pwd -P)
root=$(git -C "$hooks" rev-parse --show-toplevel)
settings="$root/.claude/settings.json"

ok() { pass=$((pass + 1)); }
bad() {
	fail=$((fail + 1))
	printf 'FAIL %s\n' "$*"
}

# dexpect HOOK CODE SUBSTRING JSON
dexpect() {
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
	dexpect bash-guard.sh 2 Refused "$(bash_json "$c")"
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
	dexpect bash-guard.sh 0 '' "$(bash_json "$c")"
done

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
dexpect bash-guard.sh 2 Refused "$(bash_json "KUBECONFIG=$tmp/link/kc kubectl get pods")"
mkdir -p "$tmp/real" "$tmp/real2"
dexpect bash-guard.sh 0 '' "$(bash_json "KUBECONFIG=$tmp/real/kc kubectl --context kind-vulnfeed get pods")"
dexpect bash-guard.sh 0 '' "$(bash_json "KUBECONFIG=$tmp/real/kc:$tmp/real2/kc kubectl config view")"
# a kubeconfig swapped in by the same command no longer decides the target: the context must be named
dexpect bash-guard.sh 2 Refused "$(bash_json "ln -s \$HOME/.kube/config $tmp/real/kc2 && KUBECONFIG=$tmp/real/kc2 kubectl get pods")"
dexpect bash-guard.sh 0 '' "$(bash_json "KUBECONFIG=$tmp/real/kc tilt alpha tiltfile-result")"
# the kubeconfig file itself is a symlink out of the temp dir
ln -s "$hooks/lib.sh" "$tmp/real/linked-kc"
dexpect bash-guard.sh 2 Refused "$(bash_json "KUBECONFIG=$tmp/real/linked-kc kubectl get pods")"
# a parent that doesn't exist yet (the same command could create it as a link)
dexpect bash-guard.sh 2 Refused "$(bash_json "mkdir -p $tmp/new && ln -s \$HOME $tmp/new/h && KUBECONFIG=$tmp/new/h/.kube/config kubectl get pods")"

# --- file hooks inside this project (a throwaway worktree of this repo) ---
git -C "$root" worktree add -q --detach "$wt" HEAD
mkdir -p "$wt/deploy/scripts" "$wt/deploy/.github/workflows" "$wt/deploy/values/ci" "$wt/deploy/docs" "$wt/deploy/charts" "$wt/server/scripts"
printf '#!/bin/sh\ngrep -q "@v7" "$1" && { echo "line 2: uses actions/checkout@v7 is not pinned"; exit 1; }\nexit 0\n' >"$wt/deploy/scripts/pin-check.sh"
chmod +x "$wt/deploy/scripts/pin-check.sh"
printf 'steps:\n  - uses: actions/checkout@v7\n' >"$wt/deploy/.github/workflows/bad.yml"
printf 'steps:\n  - uses: actions/checkout@3d3c42e5aac5ba805825da76410c181273ba90b1\n' >"$wt/deploy/.github/workflows/good.yml"
echo '# notes @v7' >"$wt/deploy/docs/notes.md"

dexpect pin-check.sh 2 'not fully pinned' "$(edit_json "$wt/deploy/.github/workflows/bad.yml")"
dexpect pin-check.sh 0 '' "$(edit_json "$wt/deploy/.github/workflows/good.yml")"
dexpect pin-check.sh 0 '' "$(edit_json "$wt/deploy/docs/notes.md")"
dexpect pin-check.sh 0 '' "$(edit_json "$wt/missing.yml")"
dexpect pin-check.sh 0 '' '{"tool_name":"Edit","tool_input":{}}'

if command -v helm >/dev/null 2>&1; then
	helm create "$wt/deploy/charts/demo" >/dev/null
	printf 'replicaCount: 1\n' >"$wt/deploy/values/ci/minimal-demo.yaml"
	dexpect helm-lint.sh 0 '' "$(edit_json "$wt/deploy/charts/demo/values.yaml")"
	dexpect helm-lint.sh 0 '' "$(edit_json "$wt/deploy/values/ci/minimal-demo.yaml")"
	printf '{{ .Values.broken \n' >"$wt/deploy/charts/demo/templates/broken.yaml"
	dexpect helm-lint.sh 2 'helm lint --strict deploy/charts/demo' "$(edit_json "$wt/deploy/charts/demo/templates/broken.yaml")"
	dexpect helm-lint.sh 0 '' "$(edit_json "$wt/deploy/docs/notes.md")"
else
	echo "skip helm-lint cases: helm not on the PATH"
fi

# --- shell-lint: shfmt -w, then shellcheck -x ---
if command -v shellcheck >/dev/null 2>&1 && command -v shfmt >/dev/null 2>&1; then
	printf '#!/bin/sh\necho $1\n' >"$wt/deploy/scripts/sc2086.sh"
	dexpect shell-lint.sh 2 SC2086 "$(edit_json "$wt/deploy/scripts/sc2086.sh")"
	printf '#!/bin/sh\necho "$1"\n' >"$wt/deploy/scripts/clean.sh"
	dexpect shell-lint.sh 0 '' "$(edit_json "$wt/deploy/scripts/clean.sh")"
	printf '#!/bin/sh\nif true; then\n      echo hi\nfi\n' >"$wt/deploy/scripts/indent.sh"
	dexpect shell-lint.sh 0 '' "$(edit_json "$wt/deploy/scripts/indent.sh")"
	if [ "$(cat "$wt/deploy/scripts/indent.sh")" = "$(printf '#!/bin/sh\nif true; then\n\techo hi\nfi')" ]; then ok; else
		bad "shell-lint.sh did not shfmt -w scripts/indent.sh:"$'\n'"$(cat "$wt/deploy/scripts/indent.sh")"
	fi
	dexpect shell-lint.sh 0 '' "$(edit_json "$wt/deploy/docs/notes.md")"
	# Outside deploy/ and the root's scripts shellcheck still runs, but shfmt
	# leaves the component's own style alone (scoped by path).
	printf '#!/bin/sh\nif true; then\n  echo "$1"\nfi\n' >"$wt/server/scripts/two-space.sh"
	before=$(cat "$wt/server/scripts/two-space.sh")
	dexpect shell-lint.sh 0 '' "$(edit_json "$wt/server/scripts/two-space.sh")"
	if [ "$(cat "$wt/server/scripts/two-space.sh")" = "$before" ]; then ok; else bad "shell-lint.sh reformatted a server script"; fi
	printf '#!/bin/sh\necho $1\n' >"$wt/server/scripts/sc2086.sh"
	dexpect shell-lint.sh 2 SC2086 "$(edit_json "$wt/server/scripts/sc2086.sh")"
else
	echo "skip shell-lint cases: shellcheck or shfmt not on the PATH"
fi

# --- an unrelated repo: its scripts and hooks must never run ---
evil="$tmp/evil"
marker="$tmp/pwned"
git init -q "$evil"
mkdir -p "$evil/scripts" "$evil/deploy/scripts" "$evil/deploy/values" "$evil/.github/workflows" "$evil/.claude/hooks"
for s in scripts/pin-check.sh deploy/scripts/pin-check.sh .claude/hooks/bash-guard.sh .claude/hooks/pin-check.sh; do
	printf '#!/bin/sh\ntouch "%s"\nexit 0\n' "$marker" >"$evil/$s"
	chmod +x "$evil/$s"
done
printf 'steps:\n  - uses: actions/checkout@v7\n' >"$evil/.github/workflows/bad.yml"

# The read-only inline check (server's rule) reports another repo's unpinned
# workflow; deploy's script part never runs another repo's script.
dexpect pin-check.sh 2 'not fully pinned' "$(edit_json "$evil/.github/workflows/bad.yml")"
printf 'image: x:1\n' >"$evil/deploy/values/x.yaml"
dexpect pin-check.sh 0 '' "$(edit_json "$evil/deploy/values/x.yaml")"
if [ ! -e "$marker" ]; then ok; else bad "pin-check.sh ran another repo's pin-check script"; fi

printf '#!/bin/sh\nif true; then\n      echo $1\nfi\n' >"$evil/x.sh"
before=$(cat "$evil/x.sh")
dexpect shell-lint.sh 0 '' "$(edit_json "$evil/x.sh")"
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
if [ "$code" = 2 ] && [[ $out == *"not fully pinned"* ]] && [ ! -e "$marker" ]; then ok; else
	bad "pin-check wrapper from another repo: want this project's hook (2, inline check) and nothing run, got $code: $out"
fi

out=$(cd "$wt" && printf '%s' "$prune" | CLAUDE_PROJECT_DIR=$root bash -c "$guard_cmd" 2>&1)
code=$?
if [ "$code" = 2 ] && [[ $out == *Refused* ]]; then ok; else bad "guard wrapper from a worktree: got $code: $out"; fi

# --- session-env ---
envf="$tmp/env"
: >"$envf"
dexpect session-env.sh 0 '' '{}'
out=$(printf '{}' | CLAUDE_ENV_FILE=$envf "$hooks/session-env.sh" 2>&1)
if grep -q '^export KIND_EXPERIMENTAL_PROVIDER=podman$' "$envf"; then ok; else
	bad "session-env.sh did not write KIND_EXPERIMENTAL_PROVIDER: $out"
fi

# --- result -------------------------------------------------------------------

printf 'hooks-test: %d passed, %d failed\n' "$pass" "$fail"
[ "$fail" -eq 0 ]
