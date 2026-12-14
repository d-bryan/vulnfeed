#!/usr/bin/env bash
# Tests for scripts/docs-sync-commit.sh in scratch repositories, with the docs
# sync replaced by a stub (DOCS_SYNC). bash 3.2 compatible.
set -u
here=$(cd "$(dirname "$0")" && pwd)
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
fail=0

# repo <dir>: a repository with docs/ and web/, one commit.
repo() {
	local d=$1
	mkdir -p "$d/scripts" "$d/docs" "$d/web"
	cp "$here/docs-sync-commit.sh" "$d/scripts/"
	echo a >"$d/docs/data.json"
	echo a >"$d/web/README.md"
	(cd "$d" && git init -q -b master && git config user.email t@example.invalid &&
		git config user.name t && git add -A && git commit -q -m base)
}

# run <name> <want rc> <dir> <stub command> [subject]
run() {
	local name=$1 want=$2 d=$3 stub=$4 subject=${5-chore(docs): sync} rc=0
	(cd "$d" && DOCS_SYNC="$stub" bash scripts/docs-sync-commit.sh "$subject" >"$tmp/out" 2>&1) || rc=$?
	if [ "$rc" -eq "$want" ]; then echo "ok   $name → $rc"; else
		echo "FAIL $name: exit $rc, want $want"
		sed 's/^/     /' "$tmp/out"
		fail=1
	fi
}
commits() { git -C "$1" rev-list --count HEAD; }

# Stub syncs, run from the repository root as the script runs them.
printf '#!/bin/sh\necho b >docs/data.json\n' >"$tmp/docs-only"
printf '#!/bin/sh\necho b >docs/data.json\necho b >web/README.md\n' >"$tmp/both"
chmod +x "$tmp/docs-only" "$tmp/both"

r=$tmp/change
repo "$r"
run docs-change 0 "$r" "$tmp/docs-only"
if [ "$(commits "$r")" = 2 ] && [ "$(git -C "$r" log -1 --format=%s)" = "chore(docs): sync" ]; then
	echo "ok   docs-change: one commit with the subject"
else
	echo "FAIL docs-change: commit missing or wrong subject"
	fail=1
fi
if [ -z "$(git -C "$r" status --porcelain)" ]; then echo "ok   docs-change: clean tree"; else
	echo "FAIL docs-change: tree not clean"
	fail=1
fi

r=$tmp/none
repo "$r"
run no-change 0 "$r" true
if [ "$(commits "$r")" = 1 ]; then echo "ok   no-change: no commit"; else
	echo "FAIL no-change: committed"
	fail=1
fi

r=$tmp/outside
repo "$r"
run outside-docs 1 "$r" "$tmp/both"
if [ "$(commits "$r")" = 1 ]; then echo "ok   outside-docs: no commit"; else
	echo "FAIL outside-docs: committed"
	fail=1
fi

r=$tmp/dirty
repo "$r"
echo dirty >"$r/web/README.md"
run dirty-tree 1 "$r" "$tmp/docs-only"

r=$tmp/failing
repo "$r"
run sync-fails 1 "$r" false

r=$tmp/usage
repo "$r"
run no-subject 2 "$r" true ""

exit $fail
